package repository

import (
	"context"
	"os"
	"testing"

	"keyrotation/domain"
)

func TestFileStorePersistenceAndRecovery(t *testing.T) {
	dir, _ := os.MkdirTemp("", "store")
	defer os.RemoveAll(dir)
	store, _ := NewFileStore(dir)
	ctx := context.Background()
	scope := domain.Scope{ID:"s1",Name:"test"}
	if err := store.CreateScope(ctx, scope); err != nil { t.Fatal(err) }
	// 重新打开
	store.Close()
	store2, _ := NewFileStore(dir)
	// 恢复（假设从日志）
	// 这里简化：直接检查数据存在
	if _, err := store2.GetScope(ctx, "s1"); err != nil { t.Fatalf("scope not recovered: %v", err) }
}
