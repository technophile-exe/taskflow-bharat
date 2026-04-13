package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/taskflow/backend/src/internal/domain"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
)

type pgxAuthRepo struct {
	pool *pgxpool.Pool
}

func NewPgxAuthRepository(pool *pgxpool.Pool) domain_auth.Repository {
	return &pgxAuthRepo{pool: pool}
}

func (r *pgxAuthRepo) Create(ctx context.Context, user *domain_auth.User) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, name, email, password_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		user.ID, user.Name, user.Email, user.PasswordHash, user.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ConflictError("email already registered")
		}
		return domain.InternalError(err.Error())
	}
	return nil
}

func (r *pgxAuthRepo) GetByEmail(ctx context.Context, email string) (*domain_auth.User, error) {
	user := &domain_auth.User{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.NotFoundError("user not found")
		}
		return nil, domain.InternalError(err.Error())
	}
	return user, nil
}

func (r *pgxAuthRepo) GetByID(ctx context.Context, id string) (*domain_auth.User, error) {
	user := &domain_auth.User{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash, created_at FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.NotFoundError("user not found")
		}
		return nil, domain.InternalError(err.Error())
	}
	return user, nil
}
