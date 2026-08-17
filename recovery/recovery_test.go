package recovery

import (
	"context"
	"os"
	"testing"

	"keyrotation/repository"
)

func TestRecoveryNoPanic(t *testing.T) {
	dir, _ := os.MkdirTemp("", "rec")
	defer os.RemoveAll(dir)
	store, _ := repository.NewFileStore(dir)
	r := NewRecovery(store)
	if err := r.Recover(context.Background()); err != nil { t.Fatal(err) }
}
