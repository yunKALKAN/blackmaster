package intent

import (
	"testing"
)

func TestIntentEngine_AnlamCikar(t *testing.T) {
	engine := NewIntentEngine()

	testler := []struct {
		girdi        string
		beklenenTur  IntentType
		minimumGuven float64
	}{
		{"Sistem aktif mi", IntentSistemDurumu, 0.90},
		{"runtime durumu nedir", IntentSistemDurumu, 0.75},
		{"bana yardım et", IntentYardim, 0.75},
		{"ping", IntentPing, 0.90},
		{"rastgele bir şey", IntentBilinmeyen, 0.0},
	}

	for _, tt := range testler {
		t.Run(tt.girdi, func(t *testing.T) {
			sonuc := engine.AnlamCikar(tt.girdi)
			if sonuc.Ad != tt.beklenenTur {
				t.Errorf("AnlamCikar(%q) = %v; beklenen %v", tt.girdi, sonuc.Ad, tt.beklenenTur)
			}
			if sonuc.Guven < tt.minimumGuven {
				t.Errorf("Güven skoru yetersiz (%f); beklenen en az %f", sonuc.Guven, tt.minimumGuven)
			}
		})
	}
}
