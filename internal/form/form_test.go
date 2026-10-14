package form_test

import (
	"context"
	"os"
	"testing"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/form"
)

func TestAskAboutRefusesBlankThenAccepts(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString("   \nA CLI for sync\n"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})

	f := &form.Form{Accessible: true}
	got, err := f.AskAbout(context.Background())
	if err != nil {
		t.Fatalf("AskAbout error = %v", err)
	}
	if want := "A CLI for sync"; got != want {
		t.Errorf("AskAbout() = %q, want %q", got, want)
	}
}
