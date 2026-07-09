package intent

// IntentType niyet kimliği (deterministik çekirdek).
type IntentType string

const (
	IntentSistemDurumu IntentType = "SISTEM_DURUMU"
	IntentYardim       IntentType = "YARDIM"
	IntentPing         IntentType = "PING"
	IntentBilinmeyen   IntentType = "BILINMEYEN"
)

// Intent anlamsal niyet çıktısı.
type Intent struct {
	Ad    IntentType `json:"ad"`
	Guven float64    `json:"guven"`
}
