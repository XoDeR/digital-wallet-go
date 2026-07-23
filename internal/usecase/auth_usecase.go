package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	jwtpkg "github.com/XoDeR/digital-wallet-go/pkg/jwt"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

var (
	ErrEmailTaken       = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidRefresh   = errors.New("invalid refresh token")
)

type AuthUseCase struct {
	users    repository.UserRepository
	tokens   repository.RefreshTokenRepository
	jwt      *jwtpkg.Manager
	txManager database.TransactionManager
}

func NewAuthUseCase(
	users repository.UserRepository,
	tokens repository.RefreshTokenRepository,
	jwt *jwtpkg.Manager,
	txManager database.TransactionManager,
) *AuthUseCase {
	return &AuthUseCase{users: users, tokens: tokens, jwt: jwt, txManager: txManager}
}

type AuthResult struct {
	User         *entity.User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

func (uc *AuthUseCase) Register(ctx context.Context, email, password string) (*AuthResult, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	user, err := entity.NewUser(email, hash, entity.RoleCustomer)
	if err != nil {
		return nil, err
	}
	if err := uc.users.Create(ctx, user); err != nil {
		if errors.Is(err, entity.ErrConflict) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return uc.issueTokens(ctx, user)
}

func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.IsActive() {
		return nil, entity.ErrUserDisabled
	}
	if !VerifyPassword(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}
	return uc.issueTokens(ctx, user)
}

func (uc *AuthUseCase) Refresh(ctx context.Context, rawRefresh string) (*AuthResult, error) {
	hash := HashRefreshToken(rawRefresh)
	var result *AuthResult
	err := uc.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		stored, err := uc.tokens.GetByHash(ctx, hash)
		if err != nil {
			if errors.Is(err, entity.ErrNotFound) {
				return ErrInvalidRefresh
			}
			return err
		}
		if !stored.IsValid() {
			return ErrInvalidRefresh
		}
		user, err := uc.users.GetByID(ctx, stored.UserID)
		if err != nil {
			return err
		}
		if !user.IsActive() {
			return entity.ErrUserDisabled
		}

		newRaw, err := NewRefreshTokenRaw()
		if err != nil {
			return err
		}
		newHash := HashRefreshToken(newRaw)
		newToken := entity.NewRefreshToken(user.ID, newHash, time.Now().UTC().Add(uc.jwt.RefreshTTL()))
		if err := uc.tokens.Create(ctx, newToken); err != nil {
			return err
		}
		if err := uc.tokens.Revoke(ctx, stored.ID, &newToken.ID); err != nil {
			return err
		}

		access, expiresAt, err := uc.jwt.GenerateAccessToken(user.ID, user.Email, string(user.Role))
		if err != nil {
			return err
		}
		result = &AuthResult{
			User:         user,
			AccessToken:  access,
			RefreshToken: newRaw,
			ExpiresAt:    expiresAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, rawRefresh string) error {
	hash := HashRefreshToken(rawRefresh)
	stored, err := uc.tokens.GetByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil
		}
		return err
	}
	return uc.tokens.Revoke(ctx, stored.ID, nil)
}

func (uc *AuthUseCase) issueTokens(ctx context.Context, user *entity.User) (*AuthResult, error) {
	access, expiresAt, err := uc.jwt.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	raw, err := NewRefreshTokenRaw()
	if err != nil {
		return nil, err
	}
	token := entity.NewRefreshToken(user.ID, HashRefreshToken(raw), time.Now().UTC().Add(uc.jwt.RefreshTTL()))
	if err := uc.tokens.Create(ctx, token); err != nil {
		return nil, err
	}
	return &AuthResult{
		User:         user,
		AccessToken:  access,
		RefreshToken: raw,
		ExpiresAt:    expiresAt,
	}, nil
}

func (uc *AuthUseCase) GetUser(ctx context.Context, id uuidv7.UUID) (*entity.User, error) {
	return uc.users.GetByID(ctx, id)
}
