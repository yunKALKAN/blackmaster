package report

import (
	"time"

	"github.com/mucize/mios/internal/lifeos/autopilot"
	"github.com/mucize/mios/internal/lifeos/leakage"
)

type LifeReport struct {
	Score float64

	Findings []leakage.Finding

	Actions []autopilot.Action

	Status string

	CreatedAt time.Time
}

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Build(
	score float64,
	findings []leakage.Finding,
	actions []autopilot.Action,
) LifeReport {

	status := "HEALTHY"

	if score < 70 {
		status = "WARNING"
	}

	if score < 40 {
		status = "CRITICAL"
	}

	return LifeReport{

		Score: score,

		Findings: findings,

		Actions: actions,

		Status: status,

		CreatedAt: time.Now(),
	}
}
