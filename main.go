package main

import (
	"context"
	"log"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
)

func main() {
	conf := Newconfig()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(conf.DbPswd)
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
	token := NewTokenization([]byte(conf.JwtSecret))
	hand := NewUserHandler(repo, token)
	e.Validator = &customvalidator{validator.New()}
	gr := e.Group("/users", AuthMiddleware(token))
	gr.POST("/createuser", hand.Create)
	gr.GET("/Getuser/:id", hand.Get)
	gr.DELETE("/Deleteuser/:id", hand.Delete)
	gr.PATCH("/Updateuser", hand.Update)
	e.GET("/login", hand.Login)
	if err = e.Start(":11111"); err != nil {
		log.Fatal("fukc")
	}
}
