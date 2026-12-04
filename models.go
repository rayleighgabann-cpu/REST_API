package main

import "errors"

var (
	ErrUniqueViolation     = errors.New("not unique")
	ErrConstraintViolation = errors.New("Constraint")
	ErrForeignKeyViolation = errors.New("Foreign key")
	ErrNoRows              = errors.New("No rows")
)

type User struct {
	Id     int
	Name   string
	Age    int
	Gender string
}
