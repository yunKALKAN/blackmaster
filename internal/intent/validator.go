package intent

import (
	"errors"
	"strings"
)

var (
	ErrMissingID     = errors.New("intent id is required")
	ErrMissingAction = errors.New("intent action is required")
	ErrMissingTarget = errors.New("intent target is required")
	ErrMissingActor  = errors.New("intent actor is required")
)

// Validate checks whether an Intent is structurally valid.
func Validate(i *Intent) error {

	if i == nil {
		return errors.New("intent is nil")
	}

	if strings.TrimSpace(i.ID) == "" {
		return ErrMissingID
	}

	if strings.TrimSpace(i.Action) == "" {
		return ErrMissingAction
	}

	if strings.TrimSpace(i.Target) == "" {
		return ErrMissingTarget
	}

	if strings.TrimSpace(i.Actor) == "" {
		return ErrMissingActor
	}

	return nil
}
