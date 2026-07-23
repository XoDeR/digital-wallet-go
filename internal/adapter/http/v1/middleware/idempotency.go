package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/gin-gonic/gin"
)

const IdempotencyHeader = "Idempotency-Key"

type IdempotencyMiddleware struct {
	repo repository.IdempotencyRepository
}

func NewIdempotencyMiddleware(repo repository.IdempotencyRepository) *IdempotencyMiddleware {
	return &IdempotencyMiddleware{repo: repo}
}

func (m *IdempotencyMiddleware) Require(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader(IdempotencyHeader)
		if key == "" {
			response.Error(c, http.StatusBadRequest, "Idempotency-Key header required", nil)
			c.Abort()
			return
		}
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "failed to read body", err)
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		hash := hashBody(body)

		existing, err := m.repo.Find(c.Request.Context(), scope, key)
		if err == nil {
			if existing.RequestHash != hash {
				response.Error(c, http.StatusConflict, "idempotency key conflict", usecase.ErrIdempotencyConflict)
				c.Abort()
				return
			}
			c.Data(existing.ResponseCode, "application/json", existing.ResponseBody)
			c.Abort()
			return
		}
		if !errors.Is(err, entity.ErrNotFound) {
			response.Error(c, http.StatusInternalServerError, "idempotency lookup failed", err)
			c.Abort()
			return
		}

		recorder := &bodyRecorder{ResponseWriter: c.Writer, status: http.StatusOK}
		c.Writer = recorder
		c.Set("idempotency_scope", scope)
		c.Set("idempotency_key", key)
		c.Set("idempotency_hash", hash)
		c.Next()

		if recorder.status >= 200 && recorder.status < 300 {
			var userID *uuidv7.UUID
			if raw, ok := c.Get(ContextUserIDKey); ok {
				if s, ok := raw.(string); ok {
					if id, err := uuidv7.Parse(s); err == nil {
						userID = &id
					}
				}
			}
			_ = m.repo.Save(c.Request.Context(), &repository.IdempotencyRecord{
				Scope: scope, Key: key, UserID: userID,
				RequestHash: hash, ResponseCode: recorder.status, ResponseBody: recorder.body.Bytes(),
			})
		}
	}
}

func hashBody(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

type bodyRecorder struct {
	gin.ResponseWriter
	body   bytes.Buffer
	status int
}

func (r *bodyRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *bodyRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
