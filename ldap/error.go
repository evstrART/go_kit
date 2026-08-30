package ldap

import "errors"

type (
	Error struct {
		InnerErr error
		Message  string
	}
)

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.InnerErr
}

func newError(err error, message string) error {
	return &Error{
		InnerErr: err,
		Message:  message,
	}
}

var (
	ErrUserNotFound     = newError(errors.New("user not found"), "User not found")
	ErrWrongCredentials = newError(errors.New("wrong credentials"), "Wrong credentials")
	ErrGroupNotFound    = newError(errors.New("ldap group not found"), "LDAP group not found")
)
