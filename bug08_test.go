package diffpack_test

import (
	"context"
	"testing"
)

func TestBug08_StatsAfterDelete(t *testing.T) {
	p := newPacker(t)
	_, _ = p.BuildDelta(context.Background(), "d1", []byte("a"), []byte("b"))
	if p.Stats().JobsTotal != 1 {
		t.Fatal("start")
	}
	if err := p.DeleteJob("d1"); err != nil {
		t.Fatal(err)
	}
	if p.Stats().JobsTotal != 0 {
		t.Fatalf("total=%d", p.Stats().JobsTotal)
	}
}
