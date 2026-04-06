package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"backend-project/internal/domain"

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
			city, street, house, apartment, avatar_url
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx, query,
		user.Login, user.Email, user.PasswordHash,
		user.FirstName, user.LastName, user.Patronymic, user.Phone,
		user.City, user.Street, user.House, user.Apartment, user.AvatarURL,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id int) (*domain.User, error) {
	var user domain.User
	query := `
        SELECT id, login, email, password_hash, role,
               first_name, last_name, patronymic, phone,
               city, street, house, apartment, avatar_url, 
               created_at, updated_at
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

// GetByLogin - обновленный запрос
func (r *UserRepo) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	var user domain.User
	query := `
        SELECT id, login, email, password_hash, role,
               first_name, last_name, patronymic, phone,
               city, street, house, apartment, avatar_url, 
               created_at, updated_at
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

// GetByEmail - обновленный запрос
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	query := `
        SELECT id, login, email, password_hash, role,
               first_name, last_name, patronymic, phone,
               city, street, house, apartment, avatar_url, 
               created_at, updated_at
        FROM users WHERE email = $1
    `
	err := r.db.GetContext(ctx, &user, query, email)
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

func (r *UserRepo) SaveResetCode(ctx context.Context, email, code string) error {
	// Сначала удаляем старый код для этого email
	deleteQuery := `DELETE FROM password_resets WHERE email = $1`
	_, err := r.db.ExecContext(ctx, deleteQuery, email)
	if err != nil {
		log.Printf("[ERROR] Delete old reset code: %v", err)
		return err
	}

	// Вставляем новый код
	insertQuery := `
        INSERT INTO password_resets (email, code, expires_at)
        VALUES ($1, $2, NOW() + INTERVAL '15 minutes')
    `
	_, err = r.db.ExecContext(ctx, insertQuery, email, code)
	if err != nil {
		log.Printf("[ERROR] Insert reset code: %v", err)
		return err
	}

	return nil
}

// VerifyResetCode проверяет код восстановления
func (r *UserRepo) VerifyResetCode(ctx context.Context, email, code string) (bool, error) {
	var valid bool
	query := `
        SELECT EXISTS(
            SELECT 1 FROM password_resets
            WHERE email = $1 
            AND code = $2 
            AND expires_at > NOW() 
            AND used = false
        )
    `
	err := r.db.GetContext(ctx, &valid, query, email, code)
	return valid, err
}

// MarkResetCodeUsed отмечает код как использованный
func (r *UserRepo) MarkResetCodeUsed(ctx context.Context, email string) error {
	query := `UPDATE password_resets SET used = true WHERE email = $1`
	_, err := r.db.ExecContext(ctx, query, email)
	return err
}

func (r *UserRepo) GetResetCodeHash(ctx context.Context, email string) (string, error) {
	var hash string
	query := `
        SELECT code FROM password_resets
        WHERE email = $1 AND expires_at > NOW() AND used = false
        ORDER BY id DESC LIMIT 1
    `
	err := r.db.GetContext(ctx, &hash, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return hash, nil
}
