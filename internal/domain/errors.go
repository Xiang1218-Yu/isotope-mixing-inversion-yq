package domain

import "errors"

var (
	ErrNotFound       = errors.New("domain object not found")
	ErrConflict       = errors.New("optimistic version conflict")
	ErrQualityGate    = errors.New("quality gate rejected the workflow")
	ErrUnidentifiable = errors.New("model is not identifiable")
	ErrInvalidState   = errors.New("invalid domain state transition")
	ErrDuplicate      = errors.New("duplicate idempotency key")
)

type RuleError struct {
	Kind    error
	Message string
}

func (e RuleError) Error() string { return e.Message }

func (e RuleError) Unwrap() error { return e.Kind }

func IsRule(err error, target error) bool {
	var rule RuleError
	if errors.As(err, &rule) {
		return errors.Is(rule.Unwrap(), target)
	}
	return errors.Is(err, target)
}

func JoinRule(target error, message string) error {
	return RuleError{Kind: target, Message: message}
}
