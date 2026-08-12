package squads

import (
	"encoding/base64"
	"errors"
)

var (
	ErrEmptyMessage = errors.New("empty transaction message")
)

type TransactionSerializer struct {
}

type SerializedTransaction struct {
	Encoded string
	Format  string
	Size    int
}

func NewTransactionSerializer() *TransactionSerializer {
	return &TransactionSerializer{}
}

func (s *TransactionSerializer) Serialize(
	message []byte,
) (*SerializedTransaction, error) {

	if len(message) == 0 {
		return nil, ErrEmptyMessage
	}

	encoded := base64.StdEncoding.EncodeToString(message)

	return &SerializedTransaction{
		Encoded: encoded,
		Format:  "base64",
		Size:    len(message),
	}, nil
}
