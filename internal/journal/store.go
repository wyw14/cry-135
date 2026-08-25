package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	mu           sync.Mutex
	directory    string
	eventsPath   string
	snapshotPath string
	state        *State
}

func Open(directory string) (*Store, error) {
	if directory == "" {
		return nil, errors.New("journal directory is required")
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	store := &Store{directory: directory, eventsPath: filepath.Join(directory, "events.jsonl"), snapshotPath: filepath.Join(directory, "snapshot.json"), state: NewState()}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) load() error {
	file, err := os.Open(s.eventsPath)
	if errors.Is(err, os.ErrNotExist) {
		return s.loadSnapshot()
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		s.state.Append(event)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return s.loadSnapshot()
}

func (s *Store) loadSnapshot() error {
	data, err := os.ReadFile(s.snapshotPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return err
	}
	s.state.SetSnapshot(snapshot)
	return nil
}

func (s *Store) Append(kind, ringID string, payload any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "" || ringID == "" {
		return "", errors.New("journal event identity is incomplete")
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	event := Event{ID: uuid.NewString(), Sequence: s.state.LastSequence() + 1, Kind: kind, RingID: ringID, Payload: encoded, RecordedAt: time.Now().UTC()}
	line, err := json.Marshal(event)
	if err != nil {
		return "", err
	}
	file, err := os.OpenFile(s.eventsPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	if _, err = file.Write(append(line, '\n')); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	s.state.Append(event)
	return event.ID, nil
}

func (s *Store) State() *State {
	return s.state
}

func (s *Store) Directory() string {
	return s.directory
}
