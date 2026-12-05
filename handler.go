package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type customvalidator struct {
	validator *validator.Validate
}

func (c *customvalidator) Validate(v any) error {
	return c.validator.Struct(v)
}

func ErrortranslatorEcho(err error) error {
	switch {
	case errors.Is(err, ErrNoRows):
		return echo.NewHTTPError(http.StatusNotFound, "no rows found")
	case errors.Is(err, ErrConstraintViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "constraint violation")
	case errors.Is(err, ErrForeignKeyViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "foreign key violation")
	case errors.Is(err, ErrUniqueViolation):
		return echo.NewHTTPError(http.StatusConflict, "already exists")
	}
	return err
}

type UserReq struct {
	Name   string `json:"name" validate:"required"`
	Age    int    `json:"age" validate:"required,min=18,max=78"`
	Gender string `json:"gender" validate:"required,oneof=male female gay"`
}
type UserReqUpdate struct {
	Id     int    `json:"id" validate:"required,min=1"`
	Name   string `json:"name" validate:"required"`
	Age    int    `json:"age" validate:"required,min=18,max=78"`
	Gender string `json:"gender" validate:"required,oneof=male female gay"`
}
type Authstruct struct {
	Name     string `json:"name" validate:"required"`
	Password string `json:"pswd" validate:"required"`
}
type UserHandler struct {
	pl  *PgPool
	tok *Tokenization
}

func NewUserHandler(pl *PgPool, tok *Tokenization) *UserHandler {
	return &UserHandler{pl: pl, tok: tok}
}

func (u *UserHandler) Create(c *echo.Context) error {
	var us UserReq
	err := c.Bind(&us)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err = c.Validate(us); err != nil {
		return err
	}
	usr, err := u.pl.NewUserPgx(c.Request().Context(), us.Name, us.Age, us.Gender)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusCreated, usr)
}

func (u *UserHandler) Get(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	usr, err := u.pl.GetUserPgx(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, usr)
}

func (u *UserHandler) Delete(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	err = u.pl.DeleteUserPgx(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (u *UserHandler) Update(c *echo.Context) error {
	var us UserReqUpdate
	err := c.Bind(&us)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err = c.Validate(us); err != nil {
		return err
	}
	usr, err := u.pl.UpdateUserPgx(c.Request().Context(), us.Id, us.Name, us.Age, us.Gender)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, usr)
}

func (u *UserHandler) Login(c *echo.Context) error {
	req := &Authstruct{}
	err := c.Bind(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err = c.Validate(req); err != nil {
		return err
	}
	if req.Name != "Admin" || req.Password != "123456" {
		return echo.NewHTTPError(http.StatusUnauthorized, "wrong credentials")
	}
	token, err := u.tok.generateToken(1, "admin")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "cannot create token")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
