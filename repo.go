package main

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgPool struct {
	pool *pgxpool.Pool
}

func NewPool(pool *pgxpool.Pool) *PgPool {
	return &PgPool{
		pool: pool,
	}
}

func Errortranslator(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNorows
	}
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) {
		switch pgerr.Code {
		case pgerrcode.ForeignKeyViolation:
			return ErrForeighnKeyviol
		case pgerrcode.UniqueViolation:
			return ErrUniqueviolation
		case pgerrcode.CheckViolation:
			return ErrConstraintViolation
		}
	}
	return err
}

func (p *PgPool) NewUserPgx(ctx context.Context, name string, age int, gender string) (User, error) {
	var u User
	err := p.pool.QueryRow(ctx, "INSERT INTO users(name, age, gender) VALUES($1, $2, $3) RETURNING id ,name, age, gender", name, age, gender).Scan(&u.Id, &u.Name, &u.Age, &u.Gender)
	if err != nil {
		return User{}, Errortranslator(err)
	}
	return u, nil
}
func (p *PgPool) GetUserPgx(ctx context.Context, id int) (User, error) {
	var u User
	err := p.pool.QueryRow(ctx, "SELECT * FROM users WHERE id = $1", id).Scan(&u.Id, &u.Gender, &u.Age, &u.Name)
	if err != nil {
		return User{}, Errortranslator(err)
	}
	return u, nil
}
func (p *PgPool) DeleteUserPgx(ctx context.Context, id int) error {
	_, err := p.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return Errortranslator(err)
	}
	return nil
}
func (p *PgPool) UpdateUserPgx(ctx context.Context, id int, name string, age int, gender string) (User, error) {
	var u User
	err := p.pool.QueryRow(ctx, "UPDATE users SET name = $1, age = $2, gender = $3 WHERE id = $4 RETURNING id, name, age, gender", name, age, gender, id).Scan(&u.Id, &u.Name, &u.Age, &u.Gender)
	if err != nil {
		return User{}, Errortranslator(err)
	}
	return u, nil
}
