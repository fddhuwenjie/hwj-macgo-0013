package journal

import (
	"context"
	"os"
	"testing"

	"keyrotation/domain"
)

func TestJournalAppendLoad(t *testing.T) {
	dir, _ := os.MkdirTemp("", "journal")
	defer os.RemoveAll(dir)
	j, err := NewJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	entry := domain.JournalEntry{Operation: "put", Entity: "test", EntityID: "1", Data: []byte("data")}
	if err := j.Append(ctx, entry); err != nil {
		t.Fatal(err)
	}
	entries, err := j.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Operation != "put" {
		t.Fatalf("unexpected entries: %v", entries)
	}
}
