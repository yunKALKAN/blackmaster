package runtime

import (
	"github.com/mucize/mios/internal/lifeos/autopilot"
	"github.com/mucize/mios/internal/lifeos/leakage"
	"github.com/mucize/mios/internal/lifeos/report"
	"github.com/mucize/mios/internal/lifeos/score"
	"github.com/mucize/mios/internal/lifeos/snapshot"
)

type Engine struct {
	score     *score.Engine
	leakage   *leakage.Engine
	autopilot *autopilot.Engine
	report    *report.Engine
}

func NewEngine() *Engine {

	return &Engine{
		score:     score.NewEngine(),
		leakage:   leakage.NewEngine(),
		autopilot: autopilot.NewEngine(),
		report:    report.NewEngine(),
	}
}

func (e *Engine) Analyze(
	s snapshot.FinancialSnapshot,
	tx []leakage.Transaction,
) report.LifeReport {

	scoreSnapshot := score.FinancialSnapshot{
		TotalBalance:   s.NetWorth,
		MonthlyIncome:  s.CashFlow.Income,
		MonthlyExpense: s.CashFlow.Expense,
		RiskExposure:   s.RiskScore,
		Liquidity:      calculateLiquidity(s),
		SecurityScore:  100,
	}

	lifeScore := e.score.Calculate(scoreSnapshot)

	findings := e.leakage.Analyze(tx)

	var leakageAmount float64

	for _, item := range findings {
		leakageAmount += item.Amount
	}

	actions := e.autopilot.Evaluate(
		float64(lifeScore.Total),
		leakageAmount,
	)

	return e.report.Build(
		float64(lifeScore.Total),
		findings,
		actions,
	)
}

func calculateLiquidity(
	s snapshot.FinancialSnapshot,
) float64 {

	if s.CashFlow.Expense <= 0 {
		return 100
	}

	months := s.NetWorth / s.CashFlow.Expense

	switch {
	case months >= 12:
		return 100

	case months >= 6:
		return 90

	case months >= 3:
		return 70

	case months >= 1:
		return 50

	default:
		return 20
	}
}
