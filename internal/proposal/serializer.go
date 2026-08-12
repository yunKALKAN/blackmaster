package proposal

import (
	"encoding/json"
	"fmt"
)

// Serializer Proposal serializer'ı
type Serializer struct{}

// NewSerializer yeni bir Proposal serializer'ı oluşturur
func NewSerializer() *Serializer {
	return &Serializer{}
}

// Serialize Proposal'ı JSON formatına dönüştürür
func (s *Serializer) Serialize(proposal *Proposal) (string, error) {
	data, err := json.MarshalIndent(proposal, "", "  ")
	if err != nil {
		return "", fmt.Errorf("serialization hatası: %w", err)
	}
	return string(data), nil
}

// Deserialize JSON formatındaki veriyi Proposal'a dönüştürür
func (s *Serializer) Deserialize(data string) (*Proposal, error) {
	var proposal Proposal
	err := json.Unmarshal([]byte(data), &proposal)
	if err != nil {
		return nil, fmt.Errorf("deserialization hatası: %w", err)
	}
	return &proposal, nil
}
