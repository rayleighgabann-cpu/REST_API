package main

import (
	"REST_API/internal/auth"
	"REST_API/internal/config"
	"REST_API/internal/handler"
	"REST_API/internal/repository"
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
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
	pingctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err = pool.Ping(pingctx); err != nil {
		log.Fatal("postgres died")
	}
	return pool
}
func NewEcho(hand *handler.UserHandler, token *auth.Tokenization) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogURI:       true,
		LogStatus:    true,
		LogLatency:   true,
		LogRequestID: true,
		HandleError:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			attrs := []any{
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency,
				"request_id", v.RequestID,
			}
			switch {
			case v.Status >= 500:
				slog.Error("request", attrs...)
			case v.Status >= 400:
				slog.Warn("request", attrs...)
			default:
				slog.Info("request", attrs...)
			}
			return nil
		},
	}))
	e.Validator = &handler.Customvalidator{Validator: validator.New()}
	e.GET("/auth/login", hand.Login)
	e.POST("/", hand.Create)
	gr := e.Group("/users", handler.AuthMiddleware(token))
	gr.GET("/:id", hand.Get)
	gr.DELETE("/:id", hand.Delete, handler.RequireSelfOrRole("admin"))
	gr.PUT("/", hand.Update)
	return e
}
func main() {
	logger := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(logger))
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	conf := config.Newconfig()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	pool := NewPgx(ctx, conf.DbPswd)
	defer pool.Close()

	repo := repository.NewRepo(pool)
	token := auth.NewTokenization([]byte(conf.JwtSecret))
	hand := handler.NewUserHandler(repo, token)

	e := NewEcho(hand, token)
	slog.Info("Start:8080")
	sc := echo.StartConfig{Address: ":8080", GracefulTimeout: 10 * time.Second}
	return sc.Start(ctx, e)
}
