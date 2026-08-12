package autopilot

type Action struct {
	Title string

	Reason string

	Impact float64

	Risk string

	Approved bool
}

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Evaluate(
	score float64,
	leakageAmount float64,
) []Action {

	var actions []Action

	if leakageAmount > 10 {

		actions = append(actions, Action{
			Title:    "Gider optimizasyonu",
			Reason:   "Gereksiz finansal kayıp tespit edildi.",
			Impact:   leakageAmount,
			Risk:     "LOW",
			Approved: false,
		})
	}

	if score < 70 {

		actions = append(actions, Action{
			Title:    "Finansal iyileştirme planı",
			Reason:   "Finansal sağlık puanı düşük.",
			Impact:   0,
			Risk:     "LOW",
			Approved: false,
		})
	}

	return actions
}
