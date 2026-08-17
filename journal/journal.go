package journal

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"

	"keyrotation/domain"
)

type Journal struct {
	mu   sync.Mutex
	path string
	file *os.File
	seq  int64
}

func NewJournal(dir string) (*Journal, error) {
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "journal.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &Journal{path: path, file: f}, nil
}

func (j *Journal) Append(ctx context.Context, entry domain.JournalEntry) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	entry.Sequence = j.seq
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	entry.Checksum = crc32.ChecksumIEEE(data)
	data, _ = json.Marshal(entry)
	// 写入长度前缀和校验
	lenBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(lenBuf, uint64(len(data)))
	crcBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBuf, entry.Checksum)
	if _, err := j.file.Write(lenBuf); err != nil {
		return err
	}
	if _, err := j.file.Write(crcBuf); err != nil {
		return err
	}
	if _, err := j.file.Write(data); err != nil {
		return err
	}
	return j.file.Sync()
}

func (j *Journal) Load(ctx context.Context) ([]domain.JournalEntry, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.file.Sync()
	data, err := os.ReadFile(j.path)
	if err != nil {
		return nil, err
	}
	var entries []domain.JournalEntry
	offset := 0
	for offset < len(data) {
		if len(data)-offset < 12 {
			break
		}
		length := binary.BigEndian.Uint64(data[offset : offset+8])
		crc := binary.BigEndian.Uint32(data[offset+8 : offset+12])
		entryData := data[offset+12 : offset+12+int(length)]
		if int(length) > len(data)-offset-12 {
			// 尾部截断
			break
		}
		var entry domain.JournalEntry
		if err := json.Unmarshal(entryData, &entry); err != nil {
			return nil, domain.ErrCorruptJournal
		}
		storedChecksum := entry.Checksum
		entry.Checksum = 0
		canonical, err := json.Marshal(entry)
		if err != nil {
			return nil, domain.ErrCorruptJournal
		}
		entry.Checksum = storedChecksum
		if storedChecksum != crc || crc32.ChecksumIEEE(canonical) != crc {
			return nil, domain.ErrChecksumMismatch
		}
		entries = append(entries, entry)
		offset += 12 + int(length)
	}
	return entries, nil
}

func (j *Journal) Truncate(ctx context.Context, offset int64) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.file.Truncate(offset)
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.file.Close()
}
