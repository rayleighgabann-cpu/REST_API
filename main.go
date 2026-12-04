package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	cfg, err := pgxpool.ParseConfig("postgres://postgres:secret@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		log.Fatal("config")
	}
	cfg.MaxConns = 5
	cfg.MinConns = 2
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("pool err")
	}
	defer pool.Close()
	repo := NewPool(pool)
	e := echo.New()
	token := NewTokenization([]byte(os.Getenv("secret")))
	hand := NewUserHandler(repo, token)
	e.Validator = &customvalidator{validator.New()}
	gr := e.Group("/users", AuthMiddleware(token))
	gr.POST("/createuser", hand.Create)
	gr.GET("/Getuser/:id", hand.Get)
	gr.DELETE("/Deleteuser/:id", hand.Delete)
	gr.PATCH("/Updateuser", hand.Update)
	e.GET("/login", hand.loginHandler)
	if err = e.Start(":11111"); err != nil {
		log.Fatal("fukc")
	}

}
