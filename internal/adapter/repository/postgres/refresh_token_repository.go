package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/jmoiron/sqlx"
)

type RefreshTokenRepository struct {
	*BaseRepository
}

func NewRefreshTokenRepository(db *sqlx.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{BaseRepository: NewBaseRepository(db)}
}

type refreshTokenRow struct {
	ID         uuidv7.UUID  `db:"id"`
	UserID     uuidv7.UUID  `db:"user_id"`
	TokenHash  string       `db:"token_hash"`
	ExpiresAt  time.Time    `db:"expires_at"`
	RevokedAt  *time.Time   `db:"revoked_at"`
	ReplacedBy *uuidv7.UUID `db:"replaced_by"`
	CreatedAt  time.Time    `db:"created_at"`
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	return r.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, revoked_at, replaced_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.RevokedAt, token.ReplacedBy, token.CreatedAt)
}

func (r *RefreshTokenRepository) GetByHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	var row refreshTokenRow
	err := r.Get(ctx, &row, `
		SELECT id, user_id, token_hash, expires_at, revoked_at, replaced_by, created_at
		FROM refresh_tokens WHERE token_hash = $1
	`, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &entity.RefreshToken{
		ID:         row.ID,
		UserID:     row.UserID,
		TokenHash:  row.TokenHash,
		ExpiresAt:  row.ExpiresAt,
		RevokedAt:  row.RevokedAt,
		ReplacedBy: row.ReplacedBy,
		CreatedAt:  row.CreatedAt,
	}, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, id uuidv7.UUID, replacedBy *uuidv7.UUID) error {
	now := time.Now().UTC()
	return r.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2, replaced_by = $3
		WHERE id = $1 AND revoked_at IS NULL
	`, id, now, replacedBy)
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuidv7.UUID) error {
	now := time.Now().UTC()
	return r.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID, now)
}
