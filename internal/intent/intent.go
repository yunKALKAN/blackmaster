package intent

import "time"

// Intent represents a validated user action.
type Intent struct {
	ID string

	Action string

	Target string

	Actor string

	CreatedAt time.Time

	Metadata map[string]string
}

func New(
	id string,
	action string,
	target string,
	actor string,
) *Intent {

	return &Intent{

		ID: id,

		Action: action,

		Target: target,

		Actor: actor,

		CreatedAt: time.Now().UTC(),

		Metadata: map[string]string{},
	}
}
