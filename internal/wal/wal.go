package wal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry represents a single write-ahead log entry.
type Entry struct {
	Seq          int       `json:"seq"`
	Timestamp    time.Time `json:"timestamp"`
	Operation    string    `json:"operation"` // "edit", "create", "delete", "move", "batch"
	Path         string    `json:"path"`
	Diff         string    `json:"diff"`
	TxID         string    `json:"tx_id,omitempty"`
	VerifyResult string    `json:"verify_result,omitempty"` // "pass", "fail", ""
	Checkpoint   bool      `json:"checkpoint,omitempty"`
}

// WAL provides append-only write-ahead logging for edit operations.
// It enables crash recovery, atomic rollback, and session replay.
type WAL struct {
	mu       sync.Mutex
	dir      string
	file     *os.File
	writer   *bufio.Writer
	seq      int
	txActive bool
	txID     string
	txStart  int // seq at transaction start
}

// NewWAL creates or opens a WAL for the given session.
// The WAL is stored under {dataDir}/wal/{sessionID}.jsonl
func NewWAL(dataDir, sessionID string) (*WAL, error) {
	walDir := filepath.Join(dataDir, "wal")
	if err := os.MkdirAll(walDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating WAL directory: %w", err)
	}

	path := filepath.Join(walDir, sessionID+".jsonl")

	// Open for read+write, create if not exists
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("opening WAL file: %w", err)
	}

	// Count existing entries to determine next sequence number
	seq, err := countEntries(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("counting WAL entries: %w", err)
	}

	// Seek to end for appending
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		f.Close()
		return nil, fmt.Errorf("seeking WAL file: %w", err)
	}

	w := &WAL{
		dir:    walDir,
		file:   f,
		writer: bufio.NewWriter(f),
		seq:    seq,
	}

	return w, nil
}

// Append adds a new entry to the WAL and returns its sequence number.
func (w *WAL) Append(op Entry) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.appendLocked(op)
}

// appendLocked adds an entry without acquiring the lock (caller must hold it).
func (w *WAL) appendLocked(op Entry) (int, error) {
	w.seq++
	op.Seq = w.seq
	if op.Timestamp.IsZero() {
		op.Timestamp = time.Now().UTC()
	}

	data, err := json.Marshal(op)
	if err != nil {
		return 0, fmt.Errorf("marshaling WAL entry: %w", err)
	}

	if _, err := w.writer.Write(data); err != nil {
		return 0, fmt.Errorf("writing WAL entry: %w", err)
	}
	if _, err := w.writer.WriteString("\n"); err != nil {
		return 0, fmt.Errorf("writing WAL newline: %w", err)
	}

	if err := w.writer.Flush(); err != nil {
		return 0, fmt.Errorf("flushing WAL: %w", err)
	}

	return w.seq, nil
}

// BeginTx starts a new transaction. Returns the transaction ID.
// Only one transaction can be active at a time.
func (w *WAL) BeginTx() (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.txActive {
		return "", fmt.Errorf("transaction already active: %s", w.txID)
	}

	w.txID = fmt.Sprintf("tx_%d_%d", time.Now().UnixMilli(), w.seq+1)
	w.txActive = true
	w.txStart = w.seq + 1

	return w.txID, nil
}

// CommitTx marks the current transaction as committed.
func (w *WAL) CommitTx(txID string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.txActive {
		return fmt.Errorf("no active transaction")
	}
	if w.txID != txID {
		return fmt.Errorf("transaction ID mismatch: expected %s, got %s", w.txID, txID)
	}

	_, err := w.appendLocked(Entry{
		Operation: "commit",
		TxID:      w.txID,
	})

	w.txActive = false
	w.txID = ""
	return err
}

// RollbackTx marks the current transaction as rolled back and returns
// the entries that were part of the transaction (in order) for the caller
// to apply inverse diffs.
func (w *WAL) RollbackTx(txID string) ([]Entry, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.txActive {
		return nil, fmt.Errorf("no active transaction")
	}
	if w.txID != txID {
		return nil, fmt.Errorf("transaction ID mismatch: expected %s, got %s", w.txID, txID)
	}

	// Read entries in this transaction
	entries, err := w.entriesSinceLocked(w.txStart)
	if err != nil {
		return nil, fmt.Errorf("reading transaction entries: %w", err)
	}

	// Mark as rolled back
	_, err = w.appendLocked(Entry{
		Operation: "rollback",
		TxID:      w.txID,
	})

	w.txActive = false
	w.txID = ""
	return entries, err
}

// EntriesSince reads all entries with sequence numbers >= fromSeq.
func (w *WAL) EntriesSince(fromSeq int) ([]Entry, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.entriesSinceLocked(fromSeq)
}

func (w *WAL) entriesSinceLocked(fromSeq int) ([]Entry, error) {

	// Re-read the file from the beginning
	path := w.file.Name()
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening WAL for read: %w", err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	// Increase buffer size for large entries
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			slog.Warn("Skipping malformed WAL entry", "error", err)
			continue
		}
		if entry.Seq >= fromSeq {
			entries = append(entries, entry)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning WAL: %w", err)
	}

	return entries, nil
}

// LastSeq returns the last sequence number written.
func (w *WAL) LastSeq() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seq
}

// Checkpoint writes a checkpoint marker entry.
func (w *WAL) Checkpoint() error {
	_, err := w.Append(Entry{
		Operation:  "checkpoint",
		Checkpoint: true,
	})
	return err
}

// Close flushes and closes the WAL file.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.writer != nil {
		w.writer.Flush()
	}
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// countEntries counts the number of entries in a WAL file by scanning it.
func countEntries(f *os.File) (int, error) {
	_, err := f.Seek(0, io.SeekStart)
	if err != nil {
		return 0, err
	}
	defer func() {
		// Seek back — caller will handle final position
	}()

	count := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)
	for scanner.Scan() {
		if len(scanner.Bytes()) > 0 {
			count++
		}
	}
	return count, scanner.Err()
}

// Replay reads all entries from a WAL file and returns them in order.
// This is used for crash recovery to reconstruct the sequence of edits.
func Replay(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening WAL for replay: %w", err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			slog.Warn("Skipping malformed WAL entry during replay", "error", err)
			continue
		}
		// Skip commit/rollback/checkpoint markers
		if entry.Operation == "commit" || entry.Operation == "rollback" || entry.Operation == "checkpoint" {
			continue
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning WAL during replay: %w", err)
	}

	return entries, nil
}
