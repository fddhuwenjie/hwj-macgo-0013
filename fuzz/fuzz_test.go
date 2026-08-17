package fuzz

import (
	"context"
	"os"
	"testing"

	"keyrotation/repository"
)

func FuzzRestoreSnapshot(f *testing.F) {
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		dir, _ := os.MkdirTemp("", "fuzz")
		defer os.RemoveAll(dir)
		store, _ := repository.NewFileStore(dir)
		ctx := context.Background()
		_ = store.RestoreSnapshot(ctx, data)
	})
}
