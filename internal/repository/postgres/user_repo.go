package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"app/conscious-citizen/internal/domain"

	"github.com/jmoiron/sqlx"
)

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	query := `
        INSERT INTO users (
            login, email, password_hash, 
            first_name, last_name, patronymic, phone,
            city, avatar_url
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, created_at, updated_at
    `

	err := r.db.QueryRowContext(
		ctx, query,
		user.Login, user.Email, user.PasswordHash,
		user.FirstName, user.LastName, user.Patronymic, user.Phone,
		user.City, user.AvatarURL,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id int) (*domain.User, error) {
	var user domain.User
	query := `
        SELECT id, login, email, password_hash, role,
               first_name, last_name, patronymic, phone,
               city, avatar_url, created_at, updated_at
        FROM users WHERE id = $1
    `

	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	var user domain.User
	query := `
        SELECT id, login, email, password_hash, role,
               first_name, last_name, patronymic, phone,
               city, avatar_url, created_at, updated_at
        FROM users WHERE login = $1
    `

	err := r.db.GetContext(ctx, &user, query, login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) Update(ctx context.Context, userID int, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	query := "UPDATE users SET "
	args := make([]interface{}, 0)
	i := 1

	for field, value := range updates {
		if i > 1 {
			query += ", "
		}
		query += fmt.Sprintf("%s = $%d", field, i)
		args = append(args, value)
		i++
	}

	query += fmt.Sprintf(" WHERE id = $%d", i)
	args = append(args, userID)

	log.Printf("Executing update query: %s with args: %v", query, args)

	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	query := `SELECT * FROM users WHERE email = $1`
	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
