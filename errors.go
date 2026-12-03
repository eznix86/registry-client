package registryclient

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrNotFound matches, through errors.Is, every error for a resource the registry does not have.
var ErrNotFound = errors.New("not found")

// StatusError is returned when the registry answers with an unexpected HTTP status.
type StatusError struct {
	Op         string
	StatusCode int
	Status     string
	Body       string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s failed: %s - %s", e.Op, e.Status, e.Body)
}

func (e *StatusError) Is(target error) bool {
	return target == ErrNotFound && e.StatusCode == http.StatusNotFound
}

func newStatusError(op string, resp *http.Response) *StatusError {
	body, _ := io.ReadAll(resp.Body)

	return &StatusError{Op: op, StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
}
