package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {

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