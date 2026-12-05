package handler

import (
	"REST_API/internal/auth"
	"REST_API/internal/models"
	"REST_API/internal/repository"
	"errors"
	"fmt"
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
func ErrortranslatorEcho(err error) error {
	switch {
	case errors.Is(err, models.ErrNoRows):
		return echo.NewHTTPError(http.StatusNotFound, "no rows found")
	case errors.Is(err, models.ErrConstraintViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "bad request")
	case errors.Is(err, models.ErrForeignKeyViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "foreignkey violation")
	case errors.Is(err, models.ErrUniqueViolation):
		return echo.NewHTTPError(http.StatusConflict, "Alresdy exists")
	}
	return fmt.Errorf("error: %w", err)
}

type UpdateReq struct {
	Id     int    `json:"id" validate:"required"`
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
type UserHandler struct {
	pl  *repository.UserRepo
	tok *auth.Tokenization
}

func NewUserHandler(pl *repository.UserRepo, tok *auth.Tokenization) *UserHandler {
	return &UserHandler{pl: pl, tok: tok}
}

func (u *UserHandler) Create(c *echo.Context) error {
	var req UserReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if err := c.Validate(&req); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	usr, err := u.pl.CreateUser(c.Request().Context(), req.Username, string(hash), req.Name, req.Age, req.Gender)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusCreated, usr)
}
func (u *UserHandler) Get(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.String(http.StatusBadRequest, "Not a number")
	}
	usr, err := u.pl.GetUser(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, usr)
}
func (u *UserHandler) Delete(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.String(http.StatusBadRequest, "Not a number")
	}
	err = u.pl.DeleteUser(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.NoContent(http.StatusNoContent)
}
func (u *UserHandler) Update(c *echo.Context) error {
	var us UpdateReq
	err := c.Bind(&us)
	if err != nil {
		return c.String(http.StatusBadRequest, "Bad Request")
	}
	if err = c.Validate(us); err != nil {
		return err
	}
	usr, err := u.pl.UpdateUser(c.Request().Context(), us.Id, us.Name, us.Age, us.Gender)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, usr)
}

func (u *UserHandler) Login(c *echo.Context) error {
	req := &AuthReq{}
	err := c.Bind(req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, "auth error")
	}
	cr, err := u.pl.GetCredentials(c.Request().Context(), req.UserName)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(cr.PasswordHash), []byte(req.Passsword)) != nil {
		return c.JSON(http.StatusBadRequest, "Bad Request")
	}
	token, err := u.tok.GenerateToken(cr.UserID, cr.Role)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "cannot create token")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
