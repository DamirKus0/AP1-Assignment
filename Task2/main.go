package main

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID        int
	Available bool
}

var books = map[int]*Book{
	0: {ID: 0, Available: true},
	1: {ID: 1, Available: false},
}

type NotFoundError struct{ ID int }

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct{ Field, Problem string }

func (e ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Problem
}

var ErrUnavailable = errors.New("book is not available")

func FindBook(id int) (*Book, error) {
	book, ok := books[id]
	if !ok {
		return nil, &NotFoundError{ID: id}
	}
	return book, nil
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{Field: "member", Problem: "must not be empty"}
	}
	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}
	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}
	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	var validation ValidationError
	var validationPtr *ValidationError
	var missing *NotFoundError
	switch {
	case err == nil:
		return 200, "OK"
	case errors.As(err, &validation) || (errors.As(err, &validationPtr) && validationPtr != nil):
		return 400, "Bad Request: " + err.Error()
	case errors.As(err, &missing) && missing != nil:
		return 404, "Not Found: " + err.Error()
	case errors.Is(err, ErrUnavailable):
		return 409, "Conflict: " + err.Error()
	default:
		return 500, "Internal Server Error"
	}
}

func checkWrong(ok bool) error {
	var err *NotFoundError
	if !ok {
		err = &NotFoundError{ID: 0}
	}
	return err //checkWrong(true) == nil is false because the returned error still holds a type *NotFoundError,
	//even though the pointer is nil. checkRight(true) returns nil directly, so the comparison is true.
}

func checkRight(ok bool) error {
	if ok {
		return nil
	}
	return &NotFoundError{ID: 0}
}

func printBorrow(id int, member string) {
	err := BorrowBook(id, member)
	fmt.Printf("borrow(%d, %q): ", id, member)
	fmt.Println(Status(err))
}

func main() {
	printBorrow(1, "Aruzhan")
	printBorrow(1, "Dias")
	printBorrow(42, "Dias")
	printBorrow(2, " ")
	err := errors.New("unexpected failure")
	fmt.Print("unknown error: ")
	fmt.Println(Status(err))
	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
