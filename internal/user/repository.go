package user

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, u *User) (int64, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(ctx context.Context, u *User) (int64, error) {
	var id int64

	query := `
	INSERT INTO users (email, username, password)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	err := r.db.QueryRow(ctx, query, u.Email, u.Username, u.Password).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User

	query := `
	SELECT id, email, username, password, created_at, updated_at
	FROM users
	WHERE email = $1
	`

	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.Password,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &u, nil
}
