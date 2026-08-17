package application

import (
	"context"
	"os"
	"testing"
	"time"

	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/repository"
	"keyrotation/scheduler"
)

func TestFullLifecycleAndRules(t *testing.T) {
	dir, _ := os.MkdirTemp("", "app")
	defer os.RemoveAll(dir)
	store, _ := repository.NewFileStore(dir)
	auditLog := audit.NewFileAuditLog(dir)
	sched := scheduler.NewScheduler(store, auditLog, time.Millisecond*10)
	app := NewService(store, auditLog, sched)
	ctx := context.Background()

	// 注册范围、密钥、版本
	if err := app.RegisterScope(ctx, "scope1", "s"); err != nil { t.Fatal(err) }
	if err := app.RegisterKey(ctx, "scope1", "key1", "AES", "enc"); err != nil { t.Fatal(err) }
	if err := app.RegisterVersion(ctx, "scope1", "key1", "v1"); err != nil { t.Fatal(err) }
	// 预启用
	if err := app.PreEnableVersion(ctx, "scope1", "v1", time.Now().Add(-time.Hour), time.Now().Add(time.Hour)); err != nil { t.Fatal(err) }
	// 候选
	if err := app.PromoteToCandidate(ctx, "scope1", "v1"); err != nil { t.Fatal(err) }
	// 切换主版本
	if err := app.SwitchPrimary(ctx, "scope1", "v1"); err != nil { t.Fatal(err) }
	// 校验主版本
	v, _ := store.GetVersion(ctx, "v1")
	if v.State != domain.StatePrimary { t.Fatalf("expected primary, got %s", v.State) }
	// 进入宽限
	if err := app.EnterGrace(ctx, "scope1", "v1"); err != nil { t.Fatal(err) }
	// 撤销
	if err := app.RevokeVersion(ctx, "scope1", "v1", "test"); err != nil { t.Fatal(err) }
	v, _ = store.GetVersion(ctx, "v1")
	if v.State != domain.StateRevoked { t.Fatalf("expected revoked") }
	// 尝试重新启用，应失败
	if err := app.PreEnableVersion(ctx, "scope1", "v1", time.Now(), time.Now().Add(time.Hour)); err == nil {
		t.Fatal("expected error re-enabling revoked version")
	}
	// 归档
	if err := app.ArchiveVersion(ctx, "scope1", "v1", "test"); err != nil { t.Fatal(err) }
	v, _ = store.GetVersion(ctx, "v1")
	if v.State != domain.StateArchived { t.Fatalf("expected archived") }

	// 测试切换失败不影响旧主版本：创建新版本并尝试切换但制造冲突
	if err := app.RegisterVersion(ctx, "scope1", "key1", "v2"); err != nil { t.Fatal(err) }
	if err := app.PreEnableVersion(ctx, "scope1", "v2", time.Now(), time.Now().Add(time.Hour)); err != nil { t.Fatal(err) }
	if err := app.PromoteToCandidate(ctx, "scope1", "v2"); err != nil { t.Fatal(err) }
	// 由于没有旧主版本（v1已归档），切换应该成功
	if err := app.SwitchPrimary(ctx, "scope1", "v2"); err != nil { t.Fatal(err) }
	// 现在创建v3并尝试切换但注入错误（通过直接修改存储）
	if err := app.RegisterVersion(ctx, "scope1", "key1", "v3"); err != nil { t.Fatal(err) }
	if err := app.PreEnableVersion(ctx, "scope1", "v3", time.Now(), time.Now().Add(time.Hour)); err != nil { t.Fatal(err) }
	if err := app.PromoteToCandidate(ctx, "scope1", "v3"); err != nil { t.Fatal(err) }
	// 模拟切换冲突：设置v2状态为Grace（非法），切换v3应失败
	v2, _ := store.GetVersion(ctx, "v2")
	v2.State = domain.StateGrace
	store.UpdateVersion(ctx, v2)
	if err := app.SwitchPrimary(ctx, "scope1", "v3"); err == nil {
		t.Fatal("expected switch conflict error")
	}
	// 确认v2状态未变
	v2After, _ := store.GetVersion(ctx, "v2")
	if v2After.State != domain.StateGrace { t.Fatalf("old primary state changed unexpectedly") }
}
