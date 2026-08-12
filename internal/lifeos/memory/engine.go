package memory

import "time"

type Decision struct {
	ID string

	Action string

	Reason string

	CreatedAt time.Time

	Confidence float64
}

type Engine struct {
	records []Decision
}

func NewEngine() *Engine {

	return &Engine{
		records: make([]Decision, 0),
	}

}

func (e *Engine) Add(decision Decision) {

	e.records = append(e.records, decision)

}

func (e *Engine) History() []Decision {

	return e.records

}
