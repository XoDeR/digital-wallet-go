package middleware

import (
	"net/http"
	"strings"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	jwtpkg "github.com/XoDeR/digital-wallet-go/pkg/jwt"
	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "user_id"
	ContextEmailKey  = "email"
	ContextRoleKey   = "role"
)

type AuthMiddleware struct {
	jwt *jwtpkg.Manager
}

func NewAuthMiddleware(jwt *jwtpkg.Manager) *AuthMiddleware {
	return &AuthMiddleware{jwt: jwt}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, "missing bearer token", entity.ErrUnauthorized)
			c.Abort()
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := m.jwt.ValidateToken(token)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid token", err)
			c.Abort()
			return
		}
		c.Set(ContextUserIDKey, claims.UserID.String())
		c.Set(ContextEmailKey, claims.Email)
		c.Set(ContextRoleKey, claims.Role)
		ctx := c.Request.Context()
		ctx = contextWithValue(ctx, logger.UserIDKey, claims.UserID.String())
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func (m *AuthMiddleware) RequireRoles(roles ...entity.Role) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, r := range roles {
		allowed[string(r)] = struct{}{}
	}
	return func(c *gin.Context) {
		role, _ := c.Get(ContextRoleKey)
		roleStr, _ := role.(string)
		if _, ok := allowed[roleStr]; !ok {
			response.Error(c, http.StatusForbidden, "insufficient role", entity.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
