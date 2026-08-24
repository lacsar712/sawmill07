package saw

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("sawmill retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	// Walk the wrap chain so a gateway Retryable fed through WrapRetryable
	// (e.g. "outbound: sawmill retryable") still classifies as retry along
	// the packaging chain. Using == here would disconnect Classify from the
	// DCS path and surface every wrapped failure as terminal.
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
