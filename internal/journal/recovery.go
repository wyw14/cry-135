package journal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func (s *Store) SaveSnapshot(value any) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := json.Marshal(value)
	if err != nil {
		return Snapshot{}, err
	}
	snapshot := Snapshot{Sequence: s.state.LastSequence(), State: encoded, SavedAt: time.Now().UTC()}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return Snapshot{}, err
	}
	temporary := s.snapshotPath + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return Snapshot{}, err
	}
	file, err := os.OpenFile(temporary, os.O_RDWR, 0o644)
	if err != nil {
		return Snapshot{}, err
	}
	err = file.Sync()
	closeErr := file.Close()
	if err != nil {
		return Snapshot{}, err
	}
	if closeErr != nil {
		return Snapshot{}, closeErr
	}
	if err := os.Rename(temporary, s.snapshotPath); err != nil {
		return Snapshot{}, err
	}
	s.state.SetSnapshot(snapshot)
	return snapshot, nil
}

func (s *Store) Paths() []string {
	return []string{filepath.Clean(s.eventsPath), filepath.Clean(s.snapshotPath)}
}

func (s *Store) Durable() bool {
	for _, path := range s.Paths() {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}
