package autoclonectx_test

import (
	"testing"

	"github.com/fastly/cli/pkg/autoclonectx"
)

func TestRecordGetReset(t *testing.T) {
	autoclonectx.Reset()
	if _, ok := autoclonectx.Get(); ok {
		t.Fatal("expected no draft after reset")
	}

	autoclonectx.Record(1, 4)
	draft, ok := autoclonectx.Get()
	if !ok {
		t.Fatal("expected draft to be recorded")
	}
	if draft.SourceVersion != 1 || draft.DraftVersion != 4 {
		t.Fatalf("unexpected draft: %+v", draft)
	}

	autoclonectx.Reset()
	if _, ok := autoclonectx.Get(); ok {
		t.Fatal("expected draft cleared after reset")
	}
}