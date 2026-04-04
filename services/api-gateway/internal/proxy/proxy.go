package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ReverseProxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
	logger *zap.Logger
}

func New(targetURL string, logger *zap.Logger) *ReverseProxy {
	target, _ := url.Parse(targetURL)

	p := httputil.NewSingleHostReverseProxy(target)

	// Custom transport with timeouts
	p.Transport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}

	// Custom error handler
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("proxy_error",
			zap.String("target", targetURL),
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"success":false,"error":{"code":"BAD_GATEWAY","message":"upstream service unavailable"}}`))
	}

	return &ReverseProxy{
		target: target,
		proxy:  p,
		logger: logger,
	}
}

func (rp *ReverseProxy) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Forward request ID
		rid := c.GetString("request_id")
		if rid != "" {
			c.Request.Header.Set("X-Request-ID", rid)
		}
		rp.proxy.ServeHTTP(c.Writer, c.Request)
	}
}