package handler

import (
	"REST_API/internal/auth"
	"REST_API/internal/models"
	"REST_API/internal/repository"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type Customvalidator struct {
	Validator *validator.Validate
}
type UsrHandler interface {
	Create(c *echo.Context) error
	Delete(c *echo.Context) error
	Update(c *echo.Context) error
	Get(c *echo.Context) error
	Login(c *echo.Context) error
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
	return echo.NewHTTPError(http.StatusInternalServerError, "unidentified error")
}

type UserReq struct {
	Name   string `json:"name" validate:"required"`
	Age    int    `json:"age" validate:"required,min=10,max=78"`
	Gender string `json:"gender" validate:"required,oneof=male female gay"`
}
type Authstruct struct {
	Name      string `json:"name" validate:"required"`
	Passsword string `json:"pswd" validate:"required"`
}
type UserHandler struct {
	pl  *repository.PgPool
	tok *auth.Tokenization
}

func NewUserHandler(pl *repository.PgPool, tok *auth.Tokenization) *UserHandler {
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
	var us models.User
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
	token, err := u.tok.GenerateToken(1, "admin")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "cannot create token")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
