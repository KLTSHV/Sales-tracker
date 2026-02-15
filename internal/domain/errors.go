package domain

import "errors"

var (
	ErrBadInput = errors.New("bad input")
	ErrNotFound = errors.New("not found")
	ErrBadSort  = errors.New("bad sort")
	ErrBadOrder = errors.New("bad order")
)
