package models

import "errors"

var (
	ErrUniqueViolation     = errors.New("not unique")
	ErrConstraintViolation = errors.New("constraint")
	ErrForeignKeyViolation = errors.New("foreign key")
	ErrNoRows              = errors.New("no rows")
)

type User struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"gender"`
}

type Credentials struct {
	UserID       int
	Role         string
	PasswordHash string
}
