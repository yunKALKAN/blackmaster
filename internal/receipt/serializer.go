package receipt

import (
	"encoding/json"
	"fmt"
)

// Serializer Receipt serializer'ı
type Serializer struct{}

// NewSerializer yeni bir Receipt serializer'ı oluşturur
func NewSerializer() *Serializer {
	return &Serializer{}
}

// Serialize Receipt'ı JSON formatına dönüştürür
func (s *Serializer) Serialize(receipt *Receipt) (string, error) {
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return "", fmt.Errorf("serialization hatası: %w", err)
	}
	return string(data), nil
}

// Deserialize JSON formatındaki veriyi Receipt'a dönüştürür
func (s *Serializer) Deserialize(data string) (*Receipt, error) {
	var receipt Receipt
	err := json.Unmarshal([]byte(data), &receipt)
	if err != nil {
		return nil, fmt.Errorf("deserialization hatası: %w", err)
	}
	return &receipt, nil
}
