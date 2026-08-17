package repository

import (
	"context"
	"encoding/json"
	"hash/crc32"
	"os"
	"time"

	"keyrotation/domain"
)

func (s *FileStore) Snapshot(ctx context.Context) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := json.Marshal(s.data)
	if err != nil {
		return nil, err
	}
	header := domain.SnapshotHeader{
		Version:   1,
		Length:    int64(len(data)),
		Checksum:  crc32.ChecksumIEEE(data),
		CreatedAt: time.Now(),
	}
	headerData, _ := json.Marshal(header)
	// 写入文件：头部长度+头部+数据+校验
	full := append(headerData, data...)
	return full, nil
}

func (s *FileStore) RestoreSnapshot(ctx context.Context, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 简化：直接反序列化整个map
	var restored map[string]map[string]interface{}
	if err := json.Unmarshal(data, &restored); err != nil {
		return err
	}
	s.data = restored
	return nil
}

func (s *FileStore) SaveSnapshotToFile(ctx context.Context, path string) error {
	data, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *FileStore) LoadSnapshotFromFile(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return s.RestoreSnapshot(ctx, data)
}

func (s *FileStore) AppendJournal(ctx context.Context, entry domain.JournalEntry) error {
	return s.journal.Append(ctx, entry)
}

func (s *FileStore) LoadJournal(ctx context.Context) ([]domain.JournalEntry, error) {
	return s.journal.Load(ctx)
}

func (s *FileStore) TruncateJournal(ctx context.Context, offset int64) error {
	return s.journal.Truncate(ctx, offset)
}

func (s *FileStore) Close() error {
	return s.journal.Close()
}
