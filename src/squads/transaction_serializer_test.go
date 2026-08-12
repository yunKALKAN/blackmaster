package squads

import "testing"

func TestTransactionSerializer(t *testing.T) {

	serializer := NewTransactionSerializer()

	result, err := serializer.Serialize(
		[]byte{1, 2, 3, 4},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Format != "base64" {
		t.Fatal("invalid format")
	}

	if result.Encoded == "" {
		t.Fatal("empty encoded transaction")
	}
}

func TestTransactionSerializerRejectEmpty(t *testing.T) {

	serializer := NewTransactionSerializer()

	_, err := serializer.Serialize(
		[]byte{},
	)

	if err == nil {
		t.Fatal("expected empty message error")
	}
}
