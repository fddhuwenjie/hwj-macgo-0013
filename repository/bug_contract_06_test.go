package repository

import (
	"context"
	"keyrotation/domain"
	"testing"
	"time"
)

func TestBug06VersionWindowIsolation(t *testing.T) {
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	start := time.Unix(100, 0)
	end := time.Unix(200, 0)
	if err = store.CreateVersion(ctx, domain.KeyVersion{ID: "v", ScopeID: "s", EnabledFrom: &start, EnabledUntil: &end}); err != nil {
		t.Fatal(err)
	}
	got, _ := store.GetVersion(ctx, "v")
	*got.EnabledFrom = time.Unix(999, 0)
	*got.EnabledUntil = time.Unix(1000, 0)
	again, _ := store.GetVersion(ctx, "v")
	if again.EnabledFrom.Unix() != 100 || again.EnabledUntil.Unix() != 200 {
		t.Fatalf("stored window mutated: %v %v", again.EnabledFrom, again.EnabledUntil)
	}
}
