package intent

import "testing"

func TestPipelineExecute(t *testing.T) {

	p := NewPipeline()

	executed := false

	p.Register("wallet.list", func(i *Intent) error {
		executed = true
		return nil
	})

	intent := New(
		"pipeline-1",
		"wallet.list",
		"default",
		"user",
	)

	if err := p.Execute(intent); err != nil {
		t.Fatal(err)
	}

	if !executed {
		t.Fatal("pipeline did not execute handler")
	}
}
