package query

import (
	"context"
	"os"
	"testing"
	"time"

	"keyrotation/domain"
	"keyrotation/repository"
)

func TestTodoSummarySorted(t *testing.T) {
	dir, _ := os.MkdirTemp("", "query")
	defer os.RemoveAll(dir)
	store, _ := repository.NewFileStore(dir)
	ctx := context.Background()
	// 创建几个版本
	scopes := []domain.Scope{{ID:"s1",Name:"a"},{ID:"s2",Name:"b"}}
	for _, s := range scopes { store.CreateScope(ctx, s) }
	store.CreateVersion(ctx, domain.KeyVersion{ID:"v1",ScopeID:"s1",State:domain.StateCandidate,EnabledUntil:&[]time.Time{time.Now().Add(2*time.Hour)}[0]})
	store.CreateVersion(ctx, domain.KeyVersion{ID:"v2",ScopeID:"s2",State:domain.StateCandidate,EnabledUntil:&[]time.Time{time.Now().Add(1*time.Hour)}[0]})
	store.CreateVersion(ctx, domain.KeyVersion{ID:"v3",ScopeID:"s1",State:domain.StateCandidate})
	q := NewService(store)
	items, err := q.TodoSummary(ctx)
	if err != nil { t.Fatal(err) }
	if len(items) != 3 { t.Fatalf("expected 3, got %d", len(items)) }
	// 验证排序：v2 (due 1h) 在 v1 (due 2h) 前
	if items[0].VersionID != "v2" { t.Fatalf("expected v2 first, got %s", items[0].VersionID) }
	if items[1].VersionID != "v1" { t.Fatalf("expected v1 second") }
}
