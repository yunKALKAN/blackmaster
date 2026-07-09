package intent

import (
	"strings"
)

// IntentEngine kural tabanlı niyet çıkarımı (Seviye 1).
// LLM yok — deterministik eşleşme.
type IntentEngine struct {
	kurallar map[string]IntentType
}

// NewIntentEngine kuralları yüklü motor üretir.
func NewIntentEngine() *IntentEngine {
	ie := &IntentEngine{
		kurallar: make(map[string]IntentType),
	}
	ie.kurallariYukle()
	return ie
}

func (ie *IntentEngine) kurallariYukle() {
	// SISTEM_DURUMU tetikleyicileri
	ie.kurallar["sistem aktif mi"] = IntentSistemDurumu
	ie.kurallar["durum göster"] = IntentSistemDurumu
	ie.kurallar["çalışıyor musun"] = IntentSistemDurumu
	ie.kurallar["runtime durumu"] = IntentSistemDurumu

	// YARDIM tetikleyicileri
	ie.kurallar["yardım"] = IntentYardim
	ie.kurallar["komutları göster"] = IntentYardim
	ie.kurallar["neler yapabilirsin"] = IntentYardim

	// PING tetikleyicileri
	ie.kurallar["ping"] = IntentPing
	ie.kurallar["merhaba"] = IntentPing
	ie.kurallar["orada mısın"] = IntentPing
}

// AnlamCikar ham metinden Intent üretir.
// Tam eşleşme: guven 0.95 · Kısmi (contains): 0.80 · Bilinmeyen: 0.0
func (ie *IntentEngine) AnlamCikar(metin string) Intent {
	temizMetin := strings.TrimSpace(strings.ToLower(metin))

	if hedefIntent, ok := ie.kurallar[temizMetin]; ok {
		return Intent{
			Ad:    hedefIntent,
			Guven: 0.95,
		}
	}

	// Kısmi eşleşme: en uzun anahtar öncelikli (yanlış pozitif azaltma)
	var enIyi Intent
	enIyi.Ad = IntentBilinmeyen
	enIyi.Guven = 0.0
	enUzun := 0
	for anahtar, hedefIntent := range ie.kurallar {
		if strings.Contains(temizMetin, anahtar) && len(anahtar) > enUzun {
			enUzun = len(anahtar)
			enIyi = Intent{
				Ad:    hedefIntent,
				Guven: 0.80,
			}
		}
	}
	return enIyi
}
