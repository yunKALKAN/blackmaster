package intent

import "testing"

func TestValidateSuccess(t *testing.T) {

	i := New(
		"id-1",
		"payment.execute",
		"wallet-1",
		"user",
	)

	if err := Validate(i); err != nil {
		t.Fatal(err)
	}
}

func TestValidateMissingAction(t *testing.T) {

	i := New(
		"id-1",
		"",
		"wallet-1",
		"user",
	)

	if err := Validate(i); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateNil(t *testing.T) {

	if err := Validate(nil); err == nil {
		t.Fatal("expected nil validation error")
	}
}
