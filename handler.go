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
type UsrHandler interface {
	Create(c *echo.Context) error
	Delete(c *echo.Context) error
	Update(c *echo.Context) error
	Get(c *echo.Context) error
	Login(c *echo.Context) error
}

func (c *customvalidator) Validate(v any) error {
	if err := c.validator.Struct(v); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}
func ErrortranslatorEcho(err error) error {
	switch {
	case errors.Is(err, ErrNoRows):
		return echo.NewHTTPError(http.StatusNotFound, "no rows found")
	case errors.Is(err, ErrConstraintViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "bad request")
	case errors.Is(err, ErrForeignKeyViolation):
		return echo.NewHTTPError(http.StatusBadRequest, "foreignkey violation")
	case errors.Is(err, ErrUniqueViolation):
		return echo.NewHTTPError(http.StatusConflict, "Alresdy exists")
	}
	return echo.NewHTTPError(http.StatusInternalServerError, "unidentified error")
}

type UserReq struct {
	Name   string `json:"name" validate:"required"`
	Age    int    `json:"age" validate:"required,max=78"`
	Gender string `json:"gender" validate:"required,oneof=male female gay"`
}
type Authstruct struct {
	Name      string `json:"name"`
	Passsword string `json:"pswd"`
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
		return c.String(http.StatusBadRequest, "Bind error")
	}
	if err = c.Validate(us); err != nil {
		return err
	}
	usr, err := u.pl.NewUserPgx(c.Request().Context(), us.Name, us.Age, us.Gender)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, usr)
}
func (u *UserHandler) Get(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.String(http.StatusBadRequest, "Not a number")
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
		return c.String(http.StatusBadRequest, "Not a number")
	}
	err = u.pl.DeleteUserPgx(c.Request().Context(), id)
	if err != nil {
		return ErrortranslatorEcho(err)
	}
	return c.JSON(http.StatusOK, "deleted")
}
func (u *UserHandler) Update(c *echo.Context) error {
	var us User
	err := c.Bind(&us)
	if err != nil {
		return c.String(http.StatusBadRequest, "Bind error")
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
		return c.JSON(http.StatusInternalServerError, "auth error ")
	}
	if !(req.Name == "Admin") && !(req.Passsword == "123456") {
		return echo.NewHTTPError(http.StatusUnauthorized, "wrong credentials")
	}
	token, err := u.tok.generateToken(1, "admin")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "cannot create token")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
