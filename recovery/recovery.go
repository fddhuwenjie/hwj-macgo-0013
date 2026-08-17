package recovery

import (
	"context"
	"fmt"

	"keyrotation/domain"
)

type Recovery struct {
	store domain.Store
}

func NewRecovery(store domain.Store) *Recovery {
	return &Recovery{store: store}
}

func (r *Recovery) Recover(ctx context.Context) error {
	// 尝试从快照恢复
	snapshotPath := fmt.Sprintf("%s/snapshot.json", r.store.(interface{ Dir() string }).Dir())
	if err := r.store.(interface {
		LoadSnapshotFromFile(context.Context, string) error
	}).LoadSnapshotFromFile(ctx, snapshotPath); err == nil {
		// 快照恢复成功
	} else {
		// 无快照或损坏，从日志重放
		entries, err := r.store.LoadJournal(ctx)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			// 应用到store，需具体实现
			_ = entry
		}
	}
	return nil
}
