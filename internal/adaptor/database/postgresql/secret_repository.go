package postgresql

import (
	"context"
	"database/sql"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/repository"
	"log"
)

type SecretRepositoryImpl struct {
	db *sql.DB
}

func NewSecretRepositoryImpl(db *sql.DB) repository.SecretRepository {
	return &SecretRepositoryImpl{db: db}
}

func (s *SecretRepositoryImpl) Create(ctx context.Context, secret *domain.Secret) error {
	query := `INSERT INTO secrets (id, user_id, type, data, meta, version, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := s.db.ExecContext(ctx, query,
		secret.ID, secret.UserID, secret.Type, secret.Data, secret.Meta,
		secret.Version, secret.CreatedAt, secret.UpdatedAt)
	return err
}

func (s *SecretRepositoryImpl) FindByUserID(ctx context.Context, userID string) ([]*domain.Secret, error) {
	query := `SELECT id, user_id, type, data, meta, version, created_at, updated_at
              FROM secrets WHERE user_id = $1 ORDER BY created_at DESC`

	log.Printf("Finding secrets for user: %s", userID)

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		log.Printf("Error querying secrets: %v", err)
		return nil, err
	}
	defer rows.Close()

	var secrets []*domain.Secret
	count := 0
	for rows.Next() {
		secret, err := s.scanSecretFromRows(rows)
		if err != nil {
			log.Printf("Error scanning secret: %v", err)
			return nil, err
		}
		secrets = append(secrets, secret)
		count++
		log.Printf("Found secret: ID=%s, Type=%d, Meta=%s", secret.ID, secret.Type, secret.Meta)
	}

	log.Printf("Total secrets found for user %s: %d", userID, count)
	return secrets, nil
}

func (s *SecretRepositoryImpl) Update(ctx context.Context, secret *domain.Secret) error {
	query := `UPDATE secrets 
              SET type=$1, data=$2, meta=$3, version=$4, updated_at=$5
              WHERE id=$6 AND user_id=$7`

	result, err := s.db.ExecContext(ctx, query,
		secret.Type, secret.Data, secret.Meta, secret.Version, secret.UpdatedAt,
		secret.ID, secret.UserID)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return domain.ErrSecretNotFound
	}

	return nil
}

func (s *SecretRepositoryImpl) Delete(ctx context.Context, secretID, userID string) error {
	query := `DELETE FROM secrets WHERE id=$1 AND user_id=$2`
	_, err := s.db.ExecContext(ctx, query, secretID, userID)
	return err
}

func (s *SecretRepositoryImpl) FindByIDAndUserID(ctx context.Context, id, userID string) (*domain.Secret, error) {
	query := `SELECT id, user_id, type, data, meta, version, created_at, updated_at
			  FROM secrets WHERE id = $1 AND user_id = $2`
	row := s.db.QueryRowContext(ctx, query, id, userID)
	return s.scanSecret(row)
}

func (s *SecretRepositoryImpl) scanSecret(row *sql.Row) (*domain.Secret, error) {
	var secret domain.Secret
	err := row.Scan(
		&secret.ID, &secret.UserID, &secret.Type, &secret.Data, &secret.Meta,
		&secret.Version, &secret.CreatedAt, &secret.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrSecretNotFound
	}
	if err != nil {
		return nil, err
	}
	return &secret, nil
}

func (s *SecretRepositoryImpl) scanSecretFromRows(rows *sql.Rows) (*domain.Secret, error) {
	var secret domain.Secret
	err := rows.Scan(
		&secret.ID, &secret.UserID, &secret.Type, &secret.Data, &secret.Meta,
		&secret.Version, &secret.CreatedAt, &secret.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &secret, nil
}
