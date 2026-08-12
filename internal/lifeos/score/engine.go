package score

type FinancialSnapshot struct {
	TotalBalance float64

	MonthlyIncome  float64
	MonthlyExpense float64

	Debt float64

	RiskExposure float64

	Liquidity float64

	SecurityScore float64
}

type LifeScore struct {
	Total int

	Finance   int
	Liquidity int
	Risk      int
	Security  int

	Message string
}

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Calculate(snapshot FinancialSnapshot) LifeScore {

	finance := 100

	if snapshot.MonthlyExpense > snapshot.MonthlyIncome {
		finance -= 25
	}

	if snapshot.Debt > snapshot.TotalBalance {
		finance -= 20
	}

	liquidity := int(snapshot.Liquidity)

	risk := int(100 - snapshot.RiskExposure)

	if risk < 0 {
		risk = 0
	}

	security := int(snapshot.SecurityScore)

	total := (finance + liquidity + risk + security) / 4

	message := "Finansal durum stabil."

	if total < 60 {
		message = "Finansal risk artıyor."
	}

	if total > 85 {
		message = "Finansal durum sağlıklı."
	}

	return LifeScore{
		Total: total,

		Finance:   finance,
		Liquidity: liquidity,
		Risk:      risk,
		Security:  security,

		Message: message,
	}
}
