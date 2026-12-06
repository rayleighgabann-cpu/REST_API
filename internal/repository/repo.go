package repository

import (
	"REST_API/internal/models"
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var _ Querier = (*pgxpool.Pool)(nil)

type UserRepo struct {
	pool Querier
}

func NewRepo(pool Querier) *UserRepo {
	return &UserRepo{
		pool: pool,
	}
}

func ErrorTranslator(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNoRows
	}
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) {
		slog.Warn("postgres error",
			"code", pgerr.Code,
			"constraint", pgerr.ConstraintName,
			"table", pgerr.TableName,
			"message", pgerr.Message,
		)
		switch pgerr.Code {
		case pgerrcode.ForeignKeyViolation:
			return models.ErrForeignKeyViolation
		case pgerrcode.UniqueViolation:
			return models.ErrUniqueViolation
		case pgerrcode.CheckViolation:
			return models.ErrConstraintViolation
		}
	}
	return err
}

func (p *UserRepo) CreateUser(ctx context.Context, username, hash, name string, age int, gender string) (models.User, error) {
	var u models.User
	err := p.pool.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, name, age, gender)
         VALUES ($1, $2, $3, $4, $5)
         RETURNING id, name, age, gender`,
		username, hash, name, age, gender,
	).Scan(&u.Id, &u.Name, &u.Age, &u.Gender)
	if err != nil {
		return models.User{}, fmt.Errorf("repo.CreateUser: %w", ErrorTranslator(err))
	}
	return u, nil
}

func (p *UserRepo) GetUser(ctx context.Context, id int) (models.User, error) {
	var u models.User
	err := p.pool.QueryRow(
		ctx,
		"SELECT id, name, age, gender FROM users WHERE id = $1",
		id,
	).Scan(&u.Id, &u.Name, &u.Age, &u.Gender)
	if err != nil {
		return models.User{}, fmt.Errorf("repo.GetUser (id=%d): %w", id, ErrorTranslator(err))
	}
	return u, nil
}

func (p *UserRepo) DeleteUser(ctx context.Context, id int) error {
	tag, err := p.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("repo.DeleteUserPgx (id=%d): %w", id, ErrorTranslator(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("repo.DeleteUser (id=%d): %w", id, models.ErrNoRows)
	}
	return nil
}

func (p *UserRepo) UpdateUser(ctx context.Context, id int, name string, age int, gender string) (models.User, error) {
	var u models.User
	err := p.pool.QueryRow(
		ctx,
		"UPDATE users SET name = $1, age = $2, gender = $3 WHERE id = $4 RETURNING id, name, age, gender",
		name, age, gender, id,
	).Scan(&u.Id, &u.Name, &u.Age, &u.Gender)
	if err != nil {
		return models.User{}, fmt.Errorf("repo.UpdateUser (id=%d): %w", id, ErrorTranslator(err))
	}
	return u, nil
}

func (p *UserRepo) GetCredentials(ctx context.Context, username string) (models.Credentials, error) {
	var a models.Credentials
	err := p.pool.QueryRow(ctx,
		`SELECT id, role, password_hash FROM users WHERE username = $1`, username,
	).Scan(&a.UserID, &a.Role, &a.PasswordHash)
	if err != nil {
		return models.Credentials{}, fmt.Errorf("repo.GetAccount: %w", ErrorTranslator(err))
	}
	return a, nil
}
