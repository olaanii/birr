package state

// journalEntry represents a single state change for rollback
type journalEntry struct {
	account  [20]byte
	prevData *Account
}

// StateJournal records state changes for potential rollback
type StateJournal struct {
	entries []journalEntry
}

// NewStateJournal creates a new state journal
func NewStateJournal() *StateJournal {
	return &StateJournal{
		entries: make([]journalEntry, 0),
	}
}

// Append records a state change
func (j *StateJournal) Append(address [20]byte, prevAccount *Account) {
	j.entries = append(j.entries, journalEntry{
		account:  address,
		prevData: prevAccount,
	})
}

// Revert reverts all recorded state changes
func (j *StateJournal) Revert(stateDB *StateDB) {
	for i := len(j.entries) - 1; i >= 0; i-- {
		entry := j.entries[i]
		if entry.prevData == nil {
			// Account was newly created, delete it
			delete(stateDB.Accounts, entry.account)
		} else {
			// Restore previous account state
			stateDB.Accounts[entry.account] = entry.prevData.Copy()
		}
	}
}

// Clear clears the journal
func (j *StateJournal) Clear() {
	j.entries = j.entries[:0]
}

// Len returns the number of entries in the journal
func (j *StateJournal) Len() int {
	return len(j.entries)
}
