package busha

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

type APIError struct {
	Name       string `json:"name"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	RequestID  string `json:"-"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("busha api: %s: %s (status %d)", e.Name, e.Message, e.StatusCode)
}

func asAPIError(err error) (*APIError, bool) {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

func IsNotFound(err error) bool {
	ae, ok := asAPIError(err)
	return ok && ae.StatusCode == 404
}

func IsUnauthorized(err error) bool {
	ae, ok := asAPIError(err)
	return ok && (ae.StatusCode == 401 || ae.StatusCode == 403)
}

func IsValidation(err error) bool {
	ae, ok := asAPIError(err)
	return ok && (ae.StatusCode == 400 || ae.StatusCode == 422)
}

func IsInsufficientBalance(err error) bool {
	ae, ok := asAPIError(err)
	return ok && strings.Contains(strings.ToLower(ae.Message), "insufficient balance")
}

func WrapError(err error) error {
	if err == nil {
		return nil
	}
	var ae *APIError
	if errors.As(err, &ae) {
		return ae
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("provider Busha: request timed out")
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return fmt.Errorf("provider Busha: request timed out")
		}
		return fmt.Errorf("provider Busha: network error")
	}
	return fmt.Errorf("provider Busha: %w", err)
}
