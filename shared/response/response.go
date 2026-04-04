package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *APIError   `json:"error,omitempty"`
	Meta      *Meta       `json:"meta,omitempty"`
	RequestID string      `json:"request_id"`
	Timestamp time.Time   `json:"timestamp"`
}

type APIError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalPages int   `json:"total_pages"`
	TotalItems int64 `json:"total_items"`
}

func OK(c *gin.Context, data interface{}, meta ...*Meta) {
	r := &APIResponse{
		Success:   true,
		Data:      data,
		RequestID: c.GetString("request_id"),
		Timestamp: time.Now(),
	}
	if len(meta) > 0 {
		r.Meta = meta[0]
	}
	c.JSON(200, r)
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(201, &APIResponse{
		Success:   true,
		Data:      data,
		RequestID: c.GetString("request_id"),
		Timestamp: time.Now(),
	})
}

func Fail(c *gin.Context, httpStatus int, code, msg string, fields ...map[string]string) {
	e := &APIError{Code: code, Message: msg}
	if len(fields) > 0 {
		e.Fields = fields[0]
	}
	c.JSON(httpStatus, &APIResponse{
		Success:   false,
		Error:     e,
		RequestID: c.GetString("request_id"),
		Timestamp: time.Now(),
	})
}