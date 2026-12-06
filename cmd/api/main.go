package main

import (
	"REST_API/internal/auth"
	"REST_API/internal/config"
	"REST_API/internal/handler"
	"REST_API/internal/repository"
	"context"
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
		slog.Error("failed to parse database config", "error", err)
		os.Exit(1)
	}
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 15 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		slog.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}
	pingctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err = pool.Ping(pingctx); err != nil {
		slog.Error("failed to ping postgresql", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to postgresql", "min_conns", cfg.MinConns, "max_conn_lifetime", cfg.MaxConnLifetime)
	return pool
}
func NewEcho(hand *handler.UserHandler, token *auth.Tokenization) *echo.Echo {
	e := echo.New()
	e.Logger = slog.Default()
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if reqID := c.Response().Header().Get(echo.HeaderXRequestID); reqID != "" {
				c.SetLogger(c.Logger().With(slog.String("request_id", reqID)))
			}
			return next(c)
		}
	})
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:       true,
		LogURI:          true,
		LogStatus:       true,
		LogLatency:      true,
		LogRemoteIP:     true,
		LogResponseSize: true,
		HandleError:     true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			attrs := []any{
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency,
				"bytes_out", v.ResponseSize,
				"remote_ip", v.RemoteIP,
			}
			if v.Error != nil {
				attrs = append(attrs, "error", v.Error.Error())
			}
			switch {
			case v.Status >= 500:
				c.Logger().Error("request", attrs...)
			case v.Status >= 400:
				c.Logger().Warn("request", attrs...)
			default:
				c.Logger().Info("request", attrs...)
			}
			return nil
		},
	}))
	e.Validator = &handler.Customvalidator{Validator: validator.New()}
	e.GET("/auth/login", hand.Login)
	e.POST("/", hand.Create)
	gr := e.Group("/users", handler.AuthMiddleware(token), handler.RequireSelfOrRole("admin"))
	gr.GET("/:id", hand.Get)
	gr.DELETE("/:id", hand.Delete)
	gr.PUT("/:id", hand.Update)
	return e
}
func main() {
	logger := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(logger))
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}
func run() error {
	conf := config.Newconfig()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	pool := NewPgx(ctx, conf.DbPswd)
	defer func() {
		pool.Close()
		slog.Info("database pool closed")
	}()

	repo := repository.NewRepo(pool)
	token := auth.NewTokenization([]byte(conf.JwtSecret))
	hand := handler.NewUserHandler(repo, token)

	e := NewEcho(hand, token)
	sc := echo.StartConfig{
		HideBanner:      true,
		HidePort:        true,
		Address:         ":8080",
		GracefulTimeout: 10 * time.Second,
		OnShutdownError: func(err error) {
			slog.Error("graceful shutdown error", "error", err)
		},
	}
	slog.Info("starting HTTP server", "address", sc.Address)
	err := sc.Start(ctx, e)
	if err == nil {
		slog.Info("HTTP server stopped gracefully")
	}
	return err
}
