package binance_credentials

import (
	e "binance/internal/errors"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	SignUp(ctx context.Context, user *User, bc *BinanceCredentials) error
	SignOut(ctx context.Context, telegramID int64) error
	GetUser(ctx context.Context, telegramID int64) (*BinanceCredentials, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{
		db: db,
	}
}

// по сути нужно принять данные юзера и сохранить user and binance credentials
func (r *repository) SignUp(ctx context.Context, user *User, bc *BinanceCredentials) error {
	query := `
		insert into users (id, telegram_id, username)
		values ($1, $2, $3)
		on conflict (telegram_id) do update
		set username = excluded.username, updated_at = now(), deleted_at = null
		where users.deleted_at is not null
		returning id
	`

	query2 := `
		insert into binance_credentials(user_id, api_key_encrypted, secret_encrypted)
		values ($1, $2, $3)
		on conflict (user_id) do update
		set api_key_encrypted = excluded.api_key_encrypted,
		    secret_encrypted = excluded.secret_encrypted,
		    updated_at = now(), deleted_at = null
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID
	err = tx.QueryRow(ctx, query, user.ID, user.TelegramID, user.Username).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return e.ErrUserAlreadyExists
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" { // unique violation
				return e.ErrUserAlreadyExists
			}
		}

		return fmt.Errorf("error inserting user: %w", err)
	}

	_, err = tx.Exec(ctx, query2, userID, bc.APIKey, bc.Secret)
	if err != nil {
		return fmt.Errorf("error inserting binance credentials: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}

func (r *repository) SignOut(ctx context.Context, telegramID int64) error {
	query := `
	update users set deleted_at = now(), updated_at = now() where telegram_id = $1 and deleted_at is null
	`

	query2 := `
	update binance_credentials set updated_at = now(), deleted_at = now() 
	  where user_id = (select id from users where telegram_id = $1)
	  and deleted_at is null
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, query, telegramID)
	if err != nil {
		return fmt.Errorf("error deleting user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return e.ErrUserNotFound
	}

	tag, err = tx.Exec(ctx, query2, telegramID)
	if err != nil {
		return fmt.Errorf("error deleting binance credentials: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("binance credentials not found for user %d", telegramID)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}

func (r *repository) GetUser(ctx context.Context, telegramID int64) (*BinanceCredentials, error) {
	query := `
		SELECT bc.user_id, bc.api_key_encrypted, bc.secret_encrypted
		FROM users u
		JOIN binance_credentials bc ON bc.user_id = u.id
		WHERE u.telegram_id = $1
		  AND u.deleted_at IS NULL
		  AND bc.deleted_at IS NULL;
	`

	var bc BinanceCredentials
	if err := r.db.QueryRow(ctx, query, telegramID).Scan(&bc.UserID, &bc.APIKey, &bc.Secret); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, e.ErrUserNotFound
		}

		return nil, fmt.Errorf("error getting binance credentials: %w", err)
	}

	return &bc, nil
}
