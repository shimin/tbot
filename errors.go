package tbot

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	errQueueNoUpdates = errors.New("no updates")
)

type ErrStatusCode struct {
	Code   int
	Method string
}

func (e *ErrStatusCode) Error() string {
	return fmt.Sprintf("%s: status %d (%s)", e.Method, e.Code, http.StatusText(e.Code))
}
