package main

import "errors"

var (
	ErrUniqueviolation     = errors.New("not unique")
	ErrConstraintViolation = errors.New("Constraint")
	ErrForeighnKeyviol     = errors.New("Foreighnkey")
	ErrNorows              = errors.New("No rows")
)

type User struct {
	Id     int
	Name   string
	Age    int
	Gender string
}
