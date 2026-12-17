package sync

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

// Ledger is the private 0600 ownership ledger tracking every managed symlink and rule block.
type Ledger struct {
	Schema         int                    `json:"schema"`
	Profile        string                 `json:"profile"`
	InstalledRev   string                 `json:"installed_revision"`
	DesiredRev     string                 `json:"desired_revision"`
	InstalledSeq   uint64                 `json:"installed_seq,omitempty"`
	MinReleaseSeq  uint64                 `json:"min_release_seq,omitempty"`
	RollbackPinSeq uint64                 `json:"rollback_pin_seq,omitempty"`
	LastTxID       string                 `json:"last_tx_id,omitempty"`
	UpdatedAt      string                 `json:"updated_at"`
	Entries        map[string]LedgerEntry `json:"entries"`
}

// LedgerEntry records exact ownership and post-apply identity for one destination.
type LedgerEntry struct {
	Destination string `json:"destination"`
	Kind        string `json:"kind"` // "skill_link" | "cli_link" | "rule_link" | "rule_block"
	Release     string `json:"release"`
	RawTarget   string `json:"raw_target,omitempty"`
	ContentSHA  string `json:"content_sha,omitempty"`
	Dev         uint64 `json:"dev"`
	Ino         uint64 `json:"ino"`
	Mode        uint32 `json:"mode"`
	TxID        string `json:"tx_id"`
}

// Preimage captures the exact state of a destination prior to mutation.
type Preimage struct {
	Exists     bool   `json:"exists"`
	IsSymlink  bool   `json:"is_symlink,omitempty"`
	IsRegular  bool   `json:"is_regular,omitempty"`
	RawTarget  string `json:"raw_target,omitempty"`
	ContentSHA string `json:"content_sha,omitempty"`
	Mode       uint32 `json:"mode,omitempty"`
	Dev        uint64 `json:"dev,omitempty"`
	Ino        uint64 `json:"ino,omitempty"`
	MtimeNsec  int64  `json:"mtime_nsec,omitempty"`
}

// JournalOp records one atomic step in a durable transaction journal.
type JournalOp struct {
	Index          int      `json:"index"`
	Action         Action   `json:"action"`
	Kind           string   `json:"kind"` // "skill_link" | "cli_link" | "rule_link" | "rule_block" | "quarantine"
	Client         string   `json:"client,omitempty"`
	Destination    string   `json:"destination"`
	ParentDir      string   `json:"parent_dir"`
	BaseName       string   `json:"base_name"`
	IntendedTarget string   `json:"intended_target,omitempty"`
	IntendedSHA    string   `json:"intended_sha,omitempty"`
	Preimage       Preimage `json:"preimage"`
	RecoveryPath   string   `json:"recovery_path,omitempty"`
	InFlight       bool     `json:"in_flight,omitempty"`
	Applied        bool     `json:"applied"`
	PostDev        uint64   `json:"post_dev,omitempty"`
	PostIno        uint64   `json:"post_ino,omitempty"`
	PostMode       uint32   `json:"post_mode,omitempty"`
	PostRawTarget  string   `json:"post_raw_target,omitempty"`
	PostContentSHA string   `json:"post_content_sha,omitempty"`
}

// Journal is fsynced to disk before any mutation so crashes and rollbacks are fully reversible.
type Journal struct {
	Schema         int         `json:"schema"`
	TxID           string      `json:"tx_id"`
	PlanID         string      `json:"plan_id"`
	Profile        string      `json:"profile"`
	Status         string      `json:"status"` // "pending" | "committed" | "rolled_back"
	CreatedAt      string      `json:"created_at"`
	UpdatedAt      string      `json:"updated_at"`
	PrevLedger     Ledger      `json:"prev_ledger"`
	NextRelease    string      `json:"next_release"`
	NextReleaseSeq uint64      `json:"next_release_seq,omitempty"`
	NextDesiredRev string      `json:"next_desired_revision"`
	RecoveryDir    string      `json:"recovery_dir"`
	Ops            []JournalOp `json:"ops"`
}

// Receipt records a verified committed transaction.
type Receipt struct {
	Schema            int    `json:"schema"`
	TxID              string `json:"tx_id"`
	PlanID            string `json:"plan_id"`
	Profile           string `json:"profile"`
	InstalledRevision string `json:"installed_revision"`
	DesiredRevision   string `json:"desired_revision"`
	ReleaseSeq        uint64 `json:"release_seq,omitempty"`
	Mutations         int    `json:"mutations"`
	Quarantines       int    `json:"quarantines"`
	CommittedAt       string `json:"committed_at"`
}

// StatusFile is written atomically to agent-catalog-status.json on sync/auto-update/rollback.
type StatusFile struct {
	Schema            int    `json:"schema"`
	Profile           string `json:"profile"`
	Status            string `json:"status"` // "ok" | "rolled_back" | "pinned_by_rollback" | "conflict"
	InstalledRevision string `json:"installed_revision"`
	DesiredRevision   string `json:"desired_revision"`
	ReleaseSeq        uint64 `json:"release_seq,omitempty"`
	MinReleaseSeq     uint64 `json:"min_release_seq,omitempty"`
	RollbackPinSeq    uint64 `json:"rollback_pin_seq,omitempty"`
	LastTxID          string `json:"last_tx_id,omitempty"`
	Conflicts         int    `json:"conflicts"`
	Quarantines       int    `json:"quarantines"`
	UpdatedAt         string `json:"updated_at"`
}

// LedgerPath returns the path to the 0600 ownership ledger under stateDir.
func LedgerPath(stateDir string) string {
	return filepath.Join(stateDir, "ledger.json")
}

// StatusPath returns the path to agent-catalog-status.json under stateDir.
func StatusPath(stateDir string) string {
	return filepath.Join(stateDir, "agent-catalog-status.json")
}

// AcquireSyncLock acquires an exclusive non-blocking per-user lock shared with timer jobs.
func AcquireSyncLock(stateDir string) (*os.File, error) {
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(stateDir, "sync.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("sync lock busy: another catalog sync is running: %w", err)
	}
	return f, nil
}

// LoadLedger reads the 0600 ownership ledger, returning an empty initialized ledger if absent.
func LoadLedger(stateDir, profile string) (Ledger, bool, error) {
	p := LedgerPath(stateDir)
	data, info, err := runtime.ReadRegularLimit(p, 8<<20)
	if errors.Is(err, os.ErrNotExist) {
		return Ledger{
			Schema:  schema.Version,
			Profile: profile,
			Entries: make(map[string]LedgerEntry),
		}, false, nil
	}
	if err != nil {
		return Ledger{}, false, fmt.Errorf("read ledger %s: %w", p, err)
	}
	if info.Mode().Perm()&0077 != 0 {
		return Ledger{}, false, fmt.Errorf("ledger %s has insecure permissions %04o (require 0600)", p, info.Mode().Perm())
	}
	var l Ledger
	if err := schema.Decode(data, &l); err != nil {
		return Ledger{}, false, fmt.Errorf("decode ledger: %w", err)
	}
	if l.Schema != schema.Version {
		return Ledger{}, false, fmt.Errorf("unsupported ledger schema %d", l.Schema)
	}
	if l.Entries == nil {
		l.Entries = make(map[string]LedgerEntry)
	}
	return l, true, nil
}

// SaveLedger atomically persists the ledger with strict 0600 permissions.
func SaveLedger(stateDir string, l Ledger) error {
	l.Schema = schema.Version
	if l.Entries == nil {
		l.Entries = make(map[string]LedgerEntry)
	}
	l.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(l, json.Deterministic(true))
	if err != nil {
		return err
	}
	return runtime.WriteFileAtomic(LedgerPath(stateDir), append(raw, '\n'), 0600)
}

func cloneLedger(l Ledger) Ledger {
	cp := l
	cp.Entries = make(map[string]LedgerEntry, len(l.Entries))
	for k, v := range l.Entries {
		cp.Entries[k] = v
	}
	return cp
}

// SaveJournal atomically writes journal.json with 0600 permissions and fsyncs it.
func SaveJournal(stateDir string, j Journal) error {
	j.Schema = schema.Version
	j.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	txDir := filepath.Join(stateDir, "transactions", j.TxID)
	if err := os.MkdirAll(txDir, 0700); err != nil {
		return err
	}
	raw, err := json.Marshal(j, json.Deterministic(true))
	if err != nil {
		return err
	}
	return runtime.WriteFileAtomic(filepath.Join(txDir, "journal.json"), append(raw, '\n'), 0600)
}

// LoadJournal loads a transaction journal by ID.
func LoadJournal(stateDir, txID string) (Journal, error) {
	if !schema.ValidPath(txID) || filepath.Base(txID) != txID {
		return Journal{}, fmt.Errorf("invalid transaction id %q", txID)
	}
	p := filepath.Join(stateDir, "transactions", txID, "journal.json")
	data, info, err := runtime.ReadRegularLimit(p, 16<<20)
	if err != nil {
		return Journal{}, err
	}
	if info.Mode().Perm()&0077 != 0 {
		return Journal{}, fmt.Errorf("journal %s has insecure permissions %04o", p, info.Mode().Perm())
	}
	var j Journal
	if err := schema.Decode(data, &j); err != nil {
		return Journal{}, fmt.Errorf("decode journal %s: %w", txID, err)
	}
	if j.Schema != schema.Version || j.TxID != txID {
		return Journal{}, fmt.Errorf("corrupt journal metadata for %s", txID)
	}
	return j, nil
}

// FindPendingJournal returns the TxID of any unresolved pending journal under stateDir.
func FindPendingJournal(stateDir string) (string, error) {
	txRoot := filepath.Join(stateDir, "transactions")
	entries, err := os.ReadDir(txRoot)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	for _, name := range names {
		j, err := LoadJournal(stateDir, name)
		if err != nil {
			return name, fmt.Errorf("unreadable transaction journal %s: %w", name, err)
		}
		if j.Status == "pending" {
			return j.TxID, nil
		}
	}
	return "", nil
}

// SaveReceipt writes a committed transaction receipt with 0600 permissions.
func SaveReceipt(stateDir string, r Receipt) error {
	r.Schema = schema.Version
	txDir := filepath.Join(stateDir, "transactions", r.TxID)
	if err := os.MkdirAll(txDir, 0700); err != nil {
		return err
	}
	raw, err := json.Marshal(r, json.Deterministic(true))
	if err != nil {
		return err
	}
	return runtime.WriteFileAtomic(filepath.Join(txDir, "receipt.json"), append(raw, '\n'), 0600)
}

// SaveStatusFile atomically updates agent-catalog-status.json with 0600 permissions.
func SaveStatusFile(stateDir string, st StatusFile) error {
	st.Schema = schema.Version
	st.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(st, json.Deterministic(true))
	if err != nil {
		return err
	}
	return runtime.WriteFileAtomic(StatusPath(stateDir), append(raw, '\n'), 0600)
}
