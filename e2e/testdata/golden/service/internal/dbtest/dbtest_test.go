package dbtest_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/demo/internal/db"
	"github.com/O-Marsters-1997/demo/internal/dbtest"
)

func TestNewMigratesAFreshDatabase(t *testing.T) {
	q := db.New(dbtest.New(t))
	ctx := context.Background()

	created, err := q.CreateNote(ctx, "hello")
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}
	got, err := q.GetNote(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetNote: %v", err)
	}
	if diff := cmp.Diff(created, got); diff != "" {
		t.Errorf("GetNote mismatch (-created +got):\n%s", diff)
	}
}
