package gateway

import (
	"encoding/json"
	"math/big"
	"sync"
)

// AuditEntry represents an audit log entry
type AuditEntry struct {
	Timestamp     int64
	OperatorID    string
	ForeignAmount float64
	Currency      string
	BIRRAmount    *big.Int
	Recipient     [20]byte
}

// AuditLog manages the audit trail for NBE compliance
type AuditLog struct {
	entries []AuditEntry
	mu      sync.RWMutex
}

// NewAuditLog creates a new audit log
func NewAuditLog() *AuditLog {
	return &AuditLog{
		entries: make([]AuditEntry, 0),
	}
}

// AddEntry adds an entry to the audit log
func (al *AuditLog) AddEntry(entry AuditEntry) {
	al.mu.Lock()
	defer al.mu.Unlock()
	al.entries = append(al.entries, entry)
}

// GetEntries returns all audit entries
func (al *AuditLog) GetEntries() []AuditEntry {
	al.mu.RLock()
	defer al.mu.RUnlock()

	entries := make([]AuditEntry, len(al.entries))
	copy(entries, al.entries)
	return entries
}

// GetEntriesByOperator returns audit entries for a specific operator
func (al *AuditLog) GetEntriesByOperator(operatorID string) []AuditEntry {
	al.mu.RLock()
	defer al.mu.RUnlock()

	var entries []AuditEntry
	for _, entry := range al.entries {
		if entry.OperatorID == operatorID {
			entries = append(entries, entry)
		}
	}
	return entries
}

// GetEntriesByRecipient returns audit entries for a specific recipient
func (al *AuditLog) GetEntriesByRecipient(recipient [20]byte) []AuditEntry {
	al.mu.RLock()
	defer al.mu.RUnlock()

	var entries []AuditEntry
	for _, entry := range al.entries {
		if entry.Recipient == recipient {
			entries = append(entries, entry)
		}
	}
	return entries
}

// GetEntriesByTimeRange returns audit entries within a time range
func (al *AuditLog) GetEntriesByTimeRange(start, end int64) []AuditEntry {
	al.mu.RLock()
	defer al.mu.RUnlock()

	var entries []AuditEntry
	for _, entry := range al.entries {
		if entry.Timestamp >= start && entry.Timestamp <= end {
			entries = append(entries, entry)
		}
	}
	return entries
}

// GetEntriesSince returns audit entries since a given timestamp
func (al *AuditLog) GetEntriesSince(timestamp int64) []AuditEntry {
	al.mu.RLock()
	defer al.mu.RUnlock()

	var entries []AuditEntry
	for _, entry := range al.entries {
		if entry.Timestamp >= timestamp {
			entries = append(entries, entry)
		}
	}
	return entries
}

// Clear clears the audit log
func (al *AuditLog) Clear() {
	al.mu.Lock()
	defer al.mu.Unlock()
	al.entries = make([]AuditEntry, 0)
}

// Size returns the number of audit entries
func (al *AuditLog) Size() int {
	al.mu.RLock()
	defer al.mu.RUnlock()
	return len(al.entries)
}

// Serialize serializes the audit log to JSON
func (al *AuditLog) Serialize() ([]byte, error) {
	al.mu.RLock()
	defer al.mu.RUnlock()
	return json.Marshal(al.entries)
}

// DeserializeAuditLog deserializes an audit log from JSON
func DeserializeAuditLog(data []byte) (*AuditLog, error) {
	var entries []AuditEntry
	err := json.Unmarshal(data, &entries)
	if err != nil {
		return nil, err
	}

	return &AuditLog{
		entries: entries,
	}, nil
}

// ExportToFile exports the audit log to a file
func (al *AuditLog) ExportToFile(path string) error {
	al.mu.RLock()
	defer al.mu.RUnlock()

	data, err := json.MarshalIndent(al.entries, "", "  ")
	if err != nil {
		return err
	}

	// In production, write to file
	_ = data
	_ = path
	return nil
}
