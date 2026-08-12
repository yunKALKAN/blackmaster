package orchestrator

import (
	"time"

	"github.com/mucize/mios/internal/lifeos/autopilot"
	"github.com/mucize/mios/internal/lifeos/leakage"
	"github.com/mucize/mios/internal/lifeos/memory"
	"github.com/mucize/mios/internal/lifeos/score"
)

type Snapshot struct {
	Transactions []leakage.Transaction

	FinancialValue float64
}

type Report struct {
	Score float64

	Findings []leakage.Finding

	Actions []autopilot.Action

	GeneratedAt time.Time
}

type Engine struct {
	scoreEngine *score.Engine

	leakageEngine *leakage.Engine

	autopilotEngine *autopilot.Engine

	memoryEngine *memory.Engine
}

func NewEngine() *Engine {

	return &Engine{

		scoreEngine: score.NewEngine(),

		leakageEngine: leakage.NewEngine(),

		autopilotEngine: autopilot.NewEngine(),

		memoryEngine: memory.NewEngine(),
	}
}

func (e *Engine) Analyze(snapshot Snapshot) Report {

	findings := e.leakageEngine.Analyze(
		snapshot.Transactions,
	)

	scoreValue := 100.0

	if len(findings) > 0 {
		scoreValue -= float64(len(findings)) * 5
	}

	actions := e.autopilotEngine.Evaluate(
		scoreValue,
		float64(len(findings)),
	)

	return Report{

		Score: scoreValue,

		Findings: findings,

		Actions: actions,

		GeneratedAt: time.Now(),
	}
}
