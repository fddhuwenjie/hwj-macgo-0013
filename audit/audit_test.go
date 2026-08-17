package audit

import (
	"context"
	"os"
	"testing"
)

func TestFileAuditLogAppendRead(t *testing.T) {
	dir, _ := os.MkdirTemp("", "audit")
	defer os.RemoveAll(dir)
	log := NewFileAuditLog(dir)
	ctx := context.Background()
	log.Append(ctx, Record{Operation: "test", Entity: "e", EntityID: "1"})
	records, err := log.Read(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Operation != "test" {
		t.Fatalf("unexpected records: %v", records)
	}
}
