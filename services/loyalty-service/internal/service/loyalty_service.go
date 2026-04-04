package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/fashion-platform/loyalty-service/internal/model"
	"github.com/fashion-platform/loyalty-service/internal/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	pointsPerRupee   = 1.0  // 1 point per ₹1 spent (base)
	pointsToRupee    = 0.25 // 1 point = ₹0.25 discount
	maxRedeemPercent = 0.10 // max 10% of order value redeemable
)

type LoyaltyService interface {
	GetAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.AccountResponse, error)
	EarnPoints(ctx context.Context, tenantID uuid.UUID, req *model.EarnPointsRequest) (*model.LoyaltyAccount, error)
	RedeemPoints(ctx context.Context, tenantID uuid.UUID, req *model.RedeemPointsRequest) (*model.RedeemResponse, error)
	AdjustPoints(ctx context.Context, tenantID uuid.UUID, req *model.AdjustPointsRequest) (*model.LoyaltyAccount, error)
	ListTransactions(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.PointTransaction, int64, error)
	UpsertRule(ctx context.Context, tenantID uuid.UUID, req *model.CreateRuleRequest) (*model.LoyaltyRule, error)
	ListRules(ctx context.Context, tenantID uuid.UUID) ([]model.LoyaltyRule, error)
	ProcessOrderEvent(ctx context.Context, tenantID, userID uuid.UUID, orderID string, amount float64) error
}

type loyaltyService struct {
	repo  repository.LoyaltyRepository
	redis *redis.Client
	log   *zap.Logger
}

func NewLoyaltyService(repo repository.LoyaltyRepository, rdb *redis.Client, log *zap.Logger) LoyaltyService {
	return &loyaltyService{repo: repo, redis: rdb, log: log}
}

func (s *loyaltyService) GetAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.AccountResponse, error) {
	acc, err := s.repo.GetOrCreateAccount(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.GetAccount: %w", err)
	}

	txns, _, err := s.repo.ListTransactions(ctx, tenantID, userID, 5, 0)
	if err != nil {
		txns = []model.PointTransaction{}
	}

	nextTier, pointsToNext := nextTierInfo(acc.LifetimePoints, acc.Tier)
	return &model.AccountResponse{
		Account:      acc,
		Transactions: txns,
		NextTier:     nextTier,
		PointsToNext: pointsToNext,
	}, nil
}

func (s *loyaltyService) EarnPoints(ctx context.Context, tenantID uuid.UUID, req *model.EarnPointsRequest) (*model.LoyaltyAccount, error) {
	userID, _ := uuid.Parse(req.UserID)
	acc, err := s.repo.GetOrCreateAccount(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.EarnPoints: %w", err)
	}

	// Get rule
	rule, _ := s.repo.GetRuleByEvent(ctx, tenantID, "purchase")
	multiplier := model.TierMultipliers[acc.Tier]
	ppu := pointsPerRupee
	maxPts := 0
	if rule != nil {
		if req.OrderAmount < rule.MinOrderAmount {
			return acc, nil // below minimum
		}
		ppu = rule.PointsPerUnit
		maxPts = rule.MaxPoints
	}

	earned := int(math.Floor(req.OrderAmount * ppu * multiplier))
	if maxPts > 0 && earned > maxPts {
		earned = maxPts
	}
	if earned <= 0 {
		return acc, nil
	}

	newBalance := acc.Points + earned
	newLifetime := acc.LifetimePoints + earned
	newTier := calculateTier(newLifetime)

	acc, err = s.repo.UpdateAccount(ctx, tenantID, userID, earned, earned, newTier)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.EarnPoints update: %w", err)
	}

	txn := &model.PointTransaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        model.TxnTypeEarn,
		Points:      earned,
		Balance:     newBalance,
		Reason:      model.TxnReasonPurchase,
		ReferenceID: req.OrderID,
		CreatedAt:   time.Now(),
	}
	s.repo.CreateTransaction(ctx, txn)

	// Cache balance in Redis
	s.cacheBalance(ctx, tenantID, userID, acc.Points)

	s.log.Info("points_earned",
		zap.String("user_id", userID.String()),
		zap.Int("earned", earned),
		zap.Int("balance", acc.Points),
		zap.String("tier", acc.Tier),
	)
	return acc, nil
}

func (s *loyaltyService) RedeemPoints(ctx context.Context, tenantID uuid.UUID, req *model.RedeemPointsRequest) (*model.RedeemResponse, error) {
	userID, _ := uuid.Parse(req.UserID)
	acc, err := s.repo.GetOrCreateAccount(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.RedeemPoints: %w", err)
	}

	if acc.Points < req.Points {
		return nil, fmt.Errorf("insufficient points: have %d, requested %d", acc.Points, req.Points)
	}

	discount := float64(req.Points) * pointsToRupee
	newBalance := acc.Points - req.Points

	acc, err = s.repo.UpdateAccount(ctx, tenantID, userID, -req.Points, 0, "")
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.RedeemPoints update: %w", err)
	}

	txn := &model.PointTransaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        model.TxnTypeRedeem,
		Points:      -req.Points,
		Balance:     newBalance,
		Reason:      model.TxnReasonRedemption,
		ReferenceID: req.OrderID,
		CreatedAt:   time.Now(),
	}
	s.repo.CreateTransaction(ctx, txn)
	s.cacheBalance(ctx, tenantID, userID, acc.Points)

	s.log.Info("points_redeemed",
		zap.String("user_id", userID.String()),
		zap.Int("redeemed", req.Points),
		zap.Float64("discount", discount),
	)
	return &model.RedeemResponse{
		PointsRedeemed:  req.Points,
		DiscountAmount:  discount,
		RemainingPoints: newBalance,
	}, nil
}

func (s *loyaltyService) AdjustPoints(ctx context.Context, tenantID uuid.UUID, req *model.AdjustPointsRequest) (*model.LoyaltyAccount, error) {
	userID, _ := uuid.Parse(req.UserID)
	acc, err := s.repo.GetOrCreateAccount(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.AdjustPoints: %w", err)
	}

	if req.Points < 0 && acc.Points+req.Points < 0 {
		return nil, fmt.Errorf("adjustment would result in negative balance")
	}

	lifetimeDelta := 0
	if req.Points > 0 {
		lifetimeDelta = req.Points
	}
	newLifetime := acc.LifetimePoints + lifetimeDelta
	newTier := calculateTier(newLifetime)

	acc, err = s.repo.UpdateAccount(ctx, tenantID, userID, req.Points, lifetimeDelta, newTier)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.AdjustPoints update: %w", err)
	}

	txnType := model.TxnTypeAdjust
	txn := &model.PointTransaction{
		ID:        uuid.New(),
		TenantID:  tenantID,
		UserID:    userID,
		Type:      txnType,
		Points:    req.Points,
		Balance:   acc.Points,
		Reason:    req.Reason,
		CreatedAt: time.Now(),
	}
	s.repo.CreateTransaction(ctx, txn)
	s.cacheBalance(ctx, tenantID, userID, acc.Points)
	return acc, nil
}

func (s *loyaltyService) ListTransactions(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.PointTransaction, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	txns, total, err := s.repo.ListTransactions(ctx, tenantID, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("LoyaltyService.ListTransactions: %w", err)
	}
	if txns == nil {
		txns = []model.PointTransaction{}
	}
	return txns, total, nil
}

func (s *loyaltyService) UpsertRule(ctx context.Context, tenantID uuid.UUID, req *model.CreateRuleRequest) (*model.LoyaltyRule, error) {
	rule := &model.LoyaltyRule{
		ID:             uuid.New(),
		TenantID:       tenantID,
		Name:           req.Name,
		EventType:      req.EventType,
		PointsPerUnit:  req.PointsPerUnit,
		MinOrderAmount: req.MinOrderAmount,
		MaxPoints:      req.MaxPoints,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := s.repo.UpsertRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("LoyaltyService.UpsertRule: %w", err)
	}
	return rule, nil
}

func (s *loyaltyService) ListRules(ctx context.Context, tenantID uuid.UUID) ([]model.LoyaltyRule, error) {
	rules, err := s.repo.ListRules(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("LoyaltyService.ListRules: %w", err)
	}
	if rules == nil {
		rules = []model.LoyaltyRule{}
	}
	return rules, nil
}

func (s *loyaltyService) ProcessOrderEvent(ctx context.Context, tenantID, userID uuid.UUID, orderID string, amount float64) error {
	req := &model.EarnPointsRequest{
		UserID:      userID.String(),
		OrderID:     orderID,
		OrderAmount: amount,
		Reason:      model.TxnReasonPurchase,
	}
	_, err := s.EarnPoints(ctx, tenantID, req)
	return err
}

func (s *loyaltyService) cacheBalance(ctx context.Context, tenantID, userID uuid.UUID, balance int) {
	key := fmt.Sprintf("loyalty:%s:%s:balance", tenantID, userID)
	s.redis.Set(ctx, key, balance, 24*time.Hour)
}

func calculateTier(lifetimePoints int) string {
	switch {
	case lifetimePoints >= model.TierThresholds[model.TierPlatinum]:
		return model.TierPlatinum
	case lifetimePoints >= model.TierThresholds[model.TierGold]:
		return model.TierGold
	case lifetimePoints >= model.TierThresholds[model.TierSilver]:
		return model.TierSilver
	default:
		return model.TierBronze
	}
}

func nextTierInfo(lifetimePoints int, currentTier string) (string, int) {
	switch currentTier {
	case model.TierBronze:
		return model.TierSilver, model.TierThresholds[model.TierSilver] - lifetimePoints
	case model.TierSilver:
		return model.TierGold, model.TierThresholds[model.TierGold] - lifetimePoints
	case model.TierGold:
		return model.TierPlatinum, model.TierThresholds[model.TierPlatinum] - lifetimePoints
	default:
		return "", 0
	}
}
