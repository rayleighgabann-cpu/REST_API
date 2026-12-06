package handler

import (
	"REST_API/internal/auth"
	"REST_API/internal/models"
	"REST_API/internal/repository"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
)

type Customvalidator struct {
	Validator *validator.Validate
}

func (c *Customvalidator) Validate(v any) error {
	if err := c.Validator.Struct(v); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}
func ErrortranslatorEcho(logger *slog.Logger, err error) error {
	switch {
	case errors.Is(err, models.ErrNoRows):
		logger.Warn("resource not found", "error", err)
		return echo.NewHTTPError(http.StatusNotFound, "no rows found")
	case errors.Is(err, models.ErrConstraintViolation):
		logger.Warn("constraint violation", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bad request")
	case errors.Is(err, models.ErrForeignKeyViolation):
		logger.Warn("foreign key violation", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, "foreignkey violation")
	case errors.Is(err, models.ErrUniqueViolation):
		logger.Warn("unique constraint violation", "error", err)
		return echo.NewHTTPError(http.StatusConflict, "Alresdy exists")
	}
	logger.Error("unexpected error", "err", err)
	return fmt.Errorf("error: %w", err)
}

type UpdateReq struct {
	Name   string `json:"name" validate:"required"`
	Age    int    `json:"age" validate:"required,min=18"`
	Gender string `json:"gender" validate:"required"`
}
type UserReq struct {
	Username string `json:"username" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	Name     string `json:"name"     validate:"required"`
	Age      int    `json:"age"      validate:"required,min=10,max=78"`
	Gender   string `json:"gender"   validate:"required,oneof=male female other"`
}
type AuthReq struct {
	UserName  string `json:"username" validate:"required"`
	Passsword string `json:"password" validate:"required"`
}
type UserStore interface {
	CreateUser(ctx context.Context, username, hash, name string, age int, gender string) (models.User, error)
	GetUser(ctx context.Context, id int) (models.User, error)
	DeleteUser(ctx context.Context, id int) error
	UpdateUser(ctx context.Context, id int, name string, age int, gender string) (models.User, error)
	GetCredentials(ctx context.Context, username string) (models.Credentials, error)
}

var _ UserStore = (*repository.UserRepo)(nil)

type UserHandler struct {
	pl  UserStore
	tok *auth.Tokenization
}

func NewUserHandler(pl UserStore, tok *auth.Tokenization) *UserHandler {
	return &UserHandler{pl: pl, tok: tok}
}

func (u *UserHandler) Create(c *echo.Context) error {
	var req UserReq
	if err := c.Bind(&req); err != nil {
		c.Logger().Warn("create user: invalid request body", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if err := c.Validate(&req); err != nil {
		c.Logger().Warn("create user: validation failed", "username", req.Username, "error", err)
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.Logger().Error("create user: failed to hash password", "username", req.Username, "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	usr, err := u.pl.CreateUser(c.Request().Context(), req.Username, string(hash), req.Name, req.Age, req.Gender)
	if err != nil {
		return ErrortranslatorEcho(c.Logger(), err)
	}
	c.Logger().Info("user created", "user_id", usr.Id, "username", req.Username)
	return c.JSON(http.StatusCreated, usr)
}
func (u *UserHandler) Get(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Logger().Warn("get user: invalid id param", "id", c.Param("id"), "error", err)
		return c.String(http.StatusBadRequest, "Not a number")
	}
	usr, err := u.pl.GetUser(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(c.Logger(), err)
	}
	return c.JSON(http.StatusOK, usr)
}
func (u *UserHandler) Delete(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Logger().Warn("delete user: invalid id param", "id", c.Param("id"), "error", err)
		return c.String(http.StatusBadRequest, "Not a number")
	}
	err = u.pl.DeleteUser(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(c.Logger(), err)
	}
	c.Logger().Info("user deleted", "user_id", id)
	return c.NoContent(http.StatusNoContent)
}
func (u *UserHandler) Update(c *echo.Context) error {
	var us UpdateReq
	err := c.Bind(&us)
	if err != nil {
		c.Logger().Warn("update user: invalid request body", "error", err)
		return c.String(http.StatusBadRequest, "Bad Request")
	}
	if err = c.Validate(us); err != nil {
		c.Logger().Warn("update user: validation failed", "error", err)
		return err
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		slog.Warn("id is not a number", slog.Any("error:", err))
		return c.JSON(http.StatusBadRequest, "id must be a numbwer")
	}
	usr, err := u.pl.UpdateUser(c.Request().Context(), id, us.Name, us.Age, us.Gender)
	if err != nil {
		return ErrortranslatorEcho(c.Logger(), err)
	}
	c.Logger().Info("user updated", "user_id", usr.Id)
	return c.JSON(http.StatusOK, usr)
}

func (u *UserHandler) Login(c *echo.Context) error {
	var req AuthReq
	if err := c.Bind(&req); err != nil {
		c.Logger().Warn("login: invalid request body", "remote_ip", c.RealIP(), "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	req.UserName = strings.ToLower(strings.TrimSpace(req.UserName))
	if err := c.Validate(&req); err != nil {
		c.Logger().Warn("login: validation failed", "username", req.UserName, "remote_ip", c.RealIP(), "error", err)
		return err
	}
	cr, err := u.pl.GetCredentials(c.Request().Context(), req.UserName)
	switch {
	case errors.Is(err, models.ErrNoRows):
		c.Logger().Warn("login failed: user not found", "username", req.UserName, "remote_ip", c.RealIP())
		return echo.NewHTTPError(http.StatusUnauthorized, "wrong credentials")
	case err != nil:
		c.Logger().Error("get credentials", "username", req.UserName, "remote_ip", c.RealIP(), "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	if bcrypt.CompareHashAndPassword([]byte(cr.PasswordHash), []byte(req.Passsword)) != nil {
		c.Logger().Warn("login failed: wrong password", "user_id", cr.UserID, "username", req.UserName, "remote_ip", c.RealIP())
		return echo.NewHTTPError(http.StatusUnauthorized, "wrong credentials")
	}

	token, err := u.tok.GenerateToken(cr.UserID, cr.Role)
	if err != nil {
		c.Logger().Error("generate token", "user_id", cr.UserID, "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "cannot create token")
	}
	c.Logger().Info("user logged in", "user_id", cr.UserID, "role", cr.Role, "remote_ip", c.RealIP())
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
