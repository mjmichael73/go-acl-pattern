package errors

import "fmt"

type ErrorCode string

const (
	ErrNotFound       ErrorCode = "NOT_FOUND"
	ErrInvalidInput   ErrorCode = "INVALID_INPUT"
	ErrExternalSystem ErrorCode = "EXTERNAL_SYSTEM_ERROR"
	ErrTranslation    ErrorCode = "TRANSLATION_ERROR"
	ErrUnauthorized   ErrorCode = "UNAUTHORIZED"
	ErrInternalServer ErrorCode = "INTERNAL_SERVER_ERROR"
)

type DomainError struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *DomainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Cause
}

func New(code ErrorCode, message string) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
	}
}

func Wrap(code ErrorCode, message string, cause error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

func IsNotFoundError(err error) bool {
	if de, ok := err.(*DomainError); ok {
		return de.Code == ErrNotFound
	}
	return false
}

func IsExternalSystemError(err error) bool {
	if de, ok := err.(*DomainError); ok {
		return de.Code == ErrExternalSystem
	}
	return false
}
