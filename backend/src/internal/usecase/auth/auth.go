package auth

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"github.com/taskflow/backend/src/internal/domain"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
	"github.com/taskflow/backend/src/utils"
)

type authUsecase struct {
	cfg      *utils.Config
	authRepo domain_auth.Repository
}

func NewAuthUsecase(cfg *utils.Config, authRepo domain_auth.Repository) domain_auth.Usecase {
	return &authUsecase{
		cfg:      cfg,
		authRepo: authRepo,
	}
}

func (u *authUsecase) Register(ctx context.Context, req domain_auth.RegisterRequest) (*domain_auth.TokenResponse, error) {
	// Reject duplicate emails
	existing, err := u.authRepo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, domain.InvalidParamsError("email already registered", nil)
	}
	if ae, ok := err.(*domain.AppError); !ok || ae.Key != domain.ERR_NOT_FOUND {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, domain.InternalError("failed to hash password")
	}

	user := &domain_auth.User{
		ID:           uuid.New().String(),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC(),
	}

	if err := u.authRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, domain.InternalError("failed to generate token")
	}

	return &domain_auth.TokenResponse{Token: token, User: user}, nil
}

func (u *authUsecase) Login(ctx context.Context, req domain_auth.LoginRequest) (*domain_auth.TokenResponse, error) {
	user, err := u.authRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Mask not-found as invalid credentials to avoid email enumeration
		if ae, ok := err.(*domain.AppError); ok && ae.Key == domain.ERR_NOT_FOUND {
			return nil, domain.UnauthorizedError("invalid credentials")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.UnauthorizedError("invalid credentials")
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, domain.InternalError("failed to generate token")
	}

	return &domain_auth.TokenResponse{Token: token, User: user}, nil
}

func (u *authUsecase) generateToken(user *domain_auth.User) (string, error) {
	claims := &domain_auth.Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(u.cfg.JWTExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.cfg.JWTSecret))
}
