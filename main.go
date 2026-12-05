package main

import (
	"context"
	"log"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
)

func NewPgx(ctx context.Context, cnnstr string) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(cnnstr)
	if err != nil {
		log.Fatal("config")
	}
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 15 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("pool err")
	}
	if err = pool.Ping(ctx); err != nil {
		log.Fatal("postgres died")
	}
	return pool
}
func NewEcho(hand UsrHandler, token *Tokenization) *echo.Echo {
	e := echo.New()
	e.Validator = &customvalidator{validator.New()}
	e.GET("/auth/login", hand.Login)
	gr := e.Group("/users", AuthMiddleware(token))
	gr.POST("/", hand.Create)
	gr.GET("/:id", hand.Get)
	gr.DELETE("/:id", hand.Delete)
	gr.PUT("/", hand.Update)

	return e
}
func main() {
	conf := Newconfig()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	pool := NewPgx(ctx, conf.DbPswd)
	defer pool.Close()

	repo := NewPool(pool)
	token := NewTokenization([]byte(conf.JwtSecret))
	hand := NewUserHandler(repo, token)

	e := NewEcho(hand, token)
	if err := e.Start(":8080"); err != nil {
		log.Fatal("start")
	}
}
