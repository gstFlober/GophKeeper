package postgresql

import (
	"context"
	"database/sql"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/repository"
	"log"
)

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) repository.UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (u *UserRepositoryImpl) Create(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users (id, login, password_hash) VALUES ($1, $2, $3)`

	log.Printf("DB UserRepo: Creating user - ID: %s, Login: %s", user.ID, user.Login)
	log.Printf("DB UserRepo: Executing: %s with params: %s, %s, [HASH]", query, user.ID, user.Login)

	result, err := u.db.ExecContext(ctx, query, user.ID, user.Login, user.PasswordHash)
	if err != nil {
		log.Printf("DB UserRepo: ERROR creating user: %v", err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("DB UserRepo: User created successfully, rows affected: %d", rowsAffected)
	return nil
}
func (u *UserRepositoryImpl) FindByLogin(ctx context.Context, login string) (*domain.User, error) {
	query := `SELECT id, login, password_hash FROM users WHERE login = $1`
	row := u.db.QueryRowContext(ctx, query, login)
	return u.scanUser(row)
}

func (u *UserRepositoryImpl) FindByID(ctx context.Context, id string) (*domain.User, error) {
	query := `SELECT id, login, password_hash FROM users WHERE id = $1`
	row := u.db.QueryRowContext(ctx, query, id)
	return u.scanUser(row)
}

func (u *UserRepositoryImpl) scanUser(row *sql.Row) (*domain.User, error) {
	var user domain.User
	err := row.Scan(&user.ID, &user.Login, &user.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, domain.ErrUserNotFound
	} else if err != nil {
		return nil, err
	}
	return &user, nil
}
