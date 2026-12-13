package dlq

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var (
	// ErrEntryNotFound indicates the requested DLQ entry does not exist.
	ErrEntryNotFound = errors.New("dlq entry not found")
	// ErrAlreadyReplayed indicates a DLQ entry has already been redriven.
	ErrAlreadyReplayed = errors.New("dlq entry already replayed")
	// ErrInvalidReplay indicates a replay request is missing audit metadata.
	ErrInvalidReplay = errors.New("invalid dlq replay request")
)

// Entry represents a dead-lettered event captured for inspection and replay.
type Entry struct {
	ID            string
	Topic         string
	Partition     int32
	Offset        int64
	Key           string
	Payload       []byte
	FailureReason string
	Attempts      int32
	FailedAt      time.Time
	ReplayedAt    *time.Time
	ReplayedBy    string
	ReplayReason  string
}

// ReplayRequest captures the operator and justification for an audited redrive.
type ReplayRequest struct {
	EntryID    string
	OperatorID string
	Reason     string
	Now        time.Time
}

// Store manages dead-letter entries and enforces single-transition audited replay.
type Store struct {
	entries map[string]Entry
}

// NewStore creates an empty in-memory DLQ Store.
func NewStore() *Store {
	return &Store{entries: make(map[string]Entry)}
}

// Record stores or updates a failed entry while preserving existing replay state.
func (s *Store) Record(entry Entry) error {
	if strings.TrimSpace(entry.ID) == "" || strings.TrimSpace(entry.Topic) == "" {
		return fmt.Errorf("%w: id and topic are required", ErrInvalidReplay)
	}
	if existing, ok := s.entries[entry.ID]; ok && existing.ReplayedAt != nil {
		return ErrAlreadyReplayed
	}
	copied := entry
	copied.Payload = slices.Clone(entry.Payload)
	s.entries[entry.ID] = copied
	return nil
}

// ListPending returns un-replayed DLQ entries optionally filtered by topic,
// ordered newest failure first.
func (s *Store) ListPending(topic string) []Entry {
	pending := make([]Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		if entry.ReplayedAt != nil {
			continue
		}
		if topic != "" && entry.Topic != topic {
			continue
		}
		copied := entry
		copied.Payload = slices.Clone(entry.Payload)
		pending = append(pending, copied)
	}
	slices.SortFunc(pending, func(a, b Entry) int {
		if a.FailedAt.After(b.FailedAt) {
			return -1
		}
		if a.FailedAt.Before(b.FailedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return pending
}

// Replay marks an entry as replayed with audit metadata and returns a copy of
// the entry for republishing.
func (s *Store) Replay(req ReplayRequest) (Entry, error) {
	if strings.TrimSpace(req.EntryID) == "" ||
		strings.TrimSpace(req.OperatorID) == "" ||
		strings.TrimSpace(req.Reason) == "" {
		return Entry{}, fmt.Errorf("%w: entry_id, operator_id, and reason are required", ErrInvalidReplay)
	}

	entry, ok := s.entries[req.EntryID]
	if !ok {
		return Entry{}, ErrEntryNotFound
	}
	if entry.ReplayedAt != nil {
		return Entry{}, ErrAlreadyReplayed
	}

	ts := req.Now.UTC()
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	entry.ReplayedAt = &ts
	entry.ReplayedBy = req.OperatorID
	entry.ReplayReason = req.Reason
	s.entries[req.EntryID] = entry

	copied := entry
	copied.Payload = slices.Clone(entry.Payload)
	return copied, nil
}
