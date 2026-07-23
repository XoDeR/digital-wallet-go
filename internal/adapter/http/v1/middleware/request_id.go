package middleware

import (
	"context"

	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/gin-gonic/gin"
)

const RequestIDHeader = "X-Request-ID"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if id == "" {
			id = uuidv7.New().String()
		}
		c.Set(string(logger.RequestIDKey), id)
		c.Writer.Header().Set(RequestIDHeader, id)
		ctx := context.WithValue(c.Request.Context(), logger.RequestIDKey, id)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
