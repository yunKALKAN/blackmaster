package leakage

type Transaction struct {
	Type string

	Amount float64

	Fee float64

	Category string
}

type Finding struct {
	Title string

	Amount float64

	Severity string

	Message string
}

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Analyze(tx []Transaction) []Finding {

	var findings []Finding

	var totalFees float64

	for _, item := range tx {

		totalFees += item.Fee

		if item.Category == "subscription" {

			findings = append(findings, Finding{
				Title:    "Abonelik gideri",
				Amount:   item.Amount,
				Severity: "MEDIUM",
				Message:  "Düzenli ödeme tespit edildi.",
			})
		}

		if item.Fee > item.Amount*0.05 {

			findings = append(findings, Finding{
				Title:    "Yüksek işlem ücreti",
				Amount:   item.Fee,
				Severity: "HIGH",
				Message:  "İşlem maliyeti yüksek görünüyor.",
			})
		}
	}

	if totalFees > 100 {

		findings = append(findings, Finding{
			Title:    "Ağ ücretleri arttı",
			Amount:   totalFees,
			Severity: "MEDIUM",
			Message:  "Son işlemlerde yüksek fee oluştu.",
		})
	}

	return findings
}
