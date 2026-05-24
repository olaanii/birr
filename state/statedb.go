package state

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"ethiopia-chain/storage"
	"ethiopia-chain/trie"
)

const (
	RoleMinter   = "MINTER"
	RoleValidator = "VALIDATOR"
	RoleAdmin    = "ADMIN"
)

// StateDB manages the blockchain state
type StateDB struct {
	Accounts map[[20]byte]*Account
	Roles    map[[20]byte]map[string]bool
	Trie     *trie.MPTrie
	DB       *storage.DB
	journal  *StateJournal
}

// NewStateDB creates a new state database
func NewStateDB(db *storage.DB) *StateDB {
	return &StateDB{
		Accounts: make(map[[20]byte]*Account),
		Roles:    make(map[[20]byte]map[string]bool),
		Trie:     trie.NewMPTrie(db),
		DB:       db,
		journal:  NewStateJournal(),
	}
}

// GetAccount retrieves an account by address
func (s *StateDB) GetAccount(address [20]byte) (*Account, error) {
	if account, ok := s.Accounts[address]; ok {
		return account, nil
	}
	return nil, ErrAccountNotFound
}

// GetOrCreateAccount retrieves an account or creates it if it doesn't exist
func (s *StateDB) GetOrCreateAccount(address [20]byte) *Account {
	if account, ok := s.Accounts[address]; ok {
		return account
	}

	account := NewAccount(address)
	s.Accounts[address] = account
	s.journal.Append(address, nil) // Record that this is a new account
	return account
}

// SetAccount sets an account in the state
func (s *StateDB) SetAccount(address [20]byte, account *Account) {
	prevAccount, exists := s.Accounts[address]
	if exists {
		s.journal.Append(address, prevAccount)
	} else {
		s.journal.Append(address, nil)
	}
	s.Accounts[address] = account
}

// DeleteAccount deletes an account from the state
func (s *StateDB) DeleteAccount(address [20]byte) error {
	prevAccount, exists := s.Accounts[address]
	if !exists {
		return ErrAccountNotFound
	}

	s.journal.Append(address, prevAccount)
	delete(s.Accounts, address)
	return nil
}

// GetBalance retrieves the ETBr balance of an account
func (s *StateDB) GetBalance(address [20]byte) (*big.Int, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return big.NewInt(0), err
	}
	return account.ETBr, nil
}

// SetBalance sets the ETBr balance of an account
func (s *StateDB) SetBalance(address [20]byte, balance *big.Int) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.ETBr = new(big.Int).Set(balance)
	return nil
}

// GetBIRRBalance retrieves the BIRR balance of an account
func (s *StateDB) GetBIRRBalance(address [20]byte) (*big.Int, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return big.NewInt(0), err
	}
	return account.BIRR, nil
}

// SetBIRRBalance sets the BIRR balance of an account
func (s *StateDB) SetBIRRBalance(address [20]byte, balance *big.Int) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.BIRR = new(big.Int).Set(balance)
	return nil
}

// GetNonce retrieves the nonce of an account
func (s *StateDB) GetNonce(address [20]byte) (uint64, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return 0, err
	}
	return account.Nonce, nil
}

// SetNonce sets the nonce of an account
func (s *StateDB) SetNonce(address [20]byte, nonce uint64) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.Nonce = nonce
	return nil
}

// GetCode retrieves the contract code of an account
func (s *StateDB) GetCode(address [20]byte) ([]byte, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return nil, err
	}
	return account.Code, nil
}

// SetCode sets the contract code of an account
func (s *StateDB) SetCode(address [20]byte, code []byte) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.Code = code
	return nil
}

// GetState retrieves a value from an account's storage
func (s *StateDB) GetState(address [20]byte, key []byte) ([]byte, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return nil, err
	}
	return account.GetStorage(key), nil
}

// SetState sets a value in an account's storage
func (s *StateDB) SetState(address [20]byte, key, value []byte) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.SetStorage(key, value)
	return nil
}

// GetKYCLevel retrieves the KYC level of an account
func (s *StateDB) GetKYCLevel(address [20]byte) (uint8, error) {
	account, err := s.GetAccount(address)
	if err != nil {
		return KYCUnverified, err
	}
	return account.KYCLevel, nil
}

// SetKYCLevel sets the KYC level of an account
func (s *StateDB) SetKYCLevel(address [20]byte, level uint8) error {
	if level > KYCFull {
		return ErrInvalidKYCLevel
	}

	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.KYCLevel = level
	return nil
}

// AddRole adds a role to an account
func (s *StateDB) AddRole(address [20]byte, role string) {
	if _, ok := s.Roles[address]; !ok {
		s.Roles[address] = make(map[string]bool)
	}
	s.Roles[address][role] = true
}

// RemoveRole removes a role from an account
func (s *StateDB) RemoveRole(address [20]byte, role string) {
	if roles, ok := s.Roles[address]; ok {
		delete(roles, role)
	}
}

// HasRole checks if an account has a specific role
func (s *StateDB) HasRole(address [20]byte, role string) bool {
	if roles, ok := s.Roles[address]; ok {
		return roles[role]
	}
	return false
}

// MintBIRR mints BIRR tokens to an account (restricted to MINTER role)
func (s *StateDB) MintBIRR(address [20]byte, amount *big.Int) error {
	if !s.HasRole(address, RoleMinter) {
		return ErrUnauthorized
	}

	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.AddBIRR(amount)
	return nil
}

// BurnBIRR burns BIRR tokens from an account
func (s *StateDB) BurnBIRR(address [20]byte, amount *big.Int) error {
	account := s.GetOrCreateAccount(address)
	if err := account.SubBIRR(amount); err != nil {
		return err
	}

	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	return nil
}

// TransferETBr transfers ETBr from one account to another
func (s *StateDB) TransferETBr(from, to [20]byte, amount *big.Int) error {
	fromAccount := s.GetOrCreateAccount(from)
	if err := fromAccount.SubETBr(amount); err != nil {
		return err
	}

	toAccount := s.GetOrCreateAccount(to)
	toAccount.AddETBr(amount)

	// Record changes
	s.journal.Append(from, fromAccount.Copy())
	s.journal.Append(to, toAccount.Copy())

	return nil
}

// TransferBIRR transfers BIRR from one account to another
func (s *StateDB) TransferBIRR(from, to [20]byte, amount *big.Int) error {
	fromAccount := s.GetOrCreateAccount(from)
	if err := fromAccount.SubBIRR(amount); err != nil {
		return err
	}

	toAccount := s.GetOrCreateAccount(to)
	toAccount.AddBIRR(amount)

	// Record changes
	s.journal.Append(from, fromAccount.Copy())
	s.journal.Append(to, toAccount.Copy())

	return nil
}

// IncrementNonce increments the nonce of an account
func (s *StateDB) IncrementNonce(address [20]byte) error {
	account := s.GetOrCreateAccount(address)
	prevAccount := account.Copy()
	s.journal.Append(address, prevAccount)
	account.IncrementNonce()
	return nil
}

// ComputeRoot computes the state root hash
func (s *StateDB) ComputeRoot() []byte {
	// Serialize all accounts and store in trie
	for address, account := range s.Accounts {
		if account.IsEmpty() {
			continue
		}

		key := address[:]
		value := s.serializeAccount(account)
		s.Trie.Put(key, value)
	}

	return s.Trie.GetRoot()
}

// serializeAccount serializes an account for storage in the trie
func (s *StateDB) serializeAccount(account *Account) []byte {
	var buf []byte

	// Address (20 bytes)
	buf = append(buf, account.Address[:]...)

	// ETBr balance (big.Int as bytes)
	etbrBytes := account.ETBr.Bytes()
	buf = append(buf, byte(len(etbrBytes)))
	buf = append(buf, etbrBytes...)

	// BIRR balance (big.Int as bytes)
	birrBytes := account.BIRR.Bytes()
	buf = append(buf, byte(len(birrBytes)))
	buf = append(buf, birrBytes...)

	// Nonce (8 bytes)
	nonceBytes := make([]byte, 8)
	for i := 0; i < 8; i++ {
		nonceBytes[i] = byte(account.Nonce >> (i * 8))
	}
	buf = append(buf, nonceBytes...)

	// Code length and code
	buf = append(buf, byte(len(account.Code)))
	buf = append(buf, account.Code...)

	// KYC level
	buf = append(buf, account.KYCLevel)

	return buf
}

// deserializeAccount deserializes an account from trie storage
func (s *StateDB) deserializeAccount(data []byte) (*Account, error) {
	if len(data) < 20 {
		return nil, errors.New("invalid account data")
	}

	account := &Account{}

	// Address
	copy(account.Address[:], data[0:20])
	offset := 20

	// ETBr balance
	etbrLen := int(data[offset])
	offset++
	if offset+etbrLen > len(data) {
		return nil, errors.New("invalid ETBr balance")
	}
	account.ETBr = new(big.Int).SetBytes(data[offset : offset+etbrLen])
	offset += etbrLen

	// BIRR balance
	birrLen := int(data[offset])
	offset++
	if offset+birrLen > len(data) {
		return nil, errors.New("invalid BIRR balance")
	}
	account.BIRR = new(big.Int).SetBytes(data[offset : offset+birrLen])
	offset += birrLen

	// Nonce
	if offset+8 > len(data) {
		return nil, errors.New("invalid nonce")
	}
	account.Nonce = 0
	for i := 0; i < 8; i++ {
		account.Nonce += uint64(data[offset+i]) << (i * 8)
	}
	offset += 8

	// Code
	codeLen := int(data[offset])
	offset++
	if offset+codeLen > len(data) {
		return nil, errors.New("invalid code")
	}
	account.Code = make([]byte, codeLen)
	copy(account.Code, data[offset:offset+codeLen])
	offset += codeLen

	// KYC level
	if offset >= len(data) {
		return nil, errors.New("invalid KYC level")
	}
	account.KYCLevel = data[offset]

	account.Storage = make(map[string][]byte)

	return account, nil
}

// Commit commits the state to the trie and database
func (s *StateDB) Commit() error {
	// Compute and commit trie
	if err := s.Trie.Commit(); err != nil {
		return err
	}

	// Clear journal after successful commit
	s.journal.Clear()

	return nil
}

// Revert reverts the state to the last checkpoint
func (s *StateDB) Revert() {
	s.journal.Revert(s)
	s.journal.Clear()
}

// Snapshot creates a snapshot of the current state
func (s *StateDB) Snapshot() int {
	return s.journal.Len()
}

// RevertToSnapshot reverts the state to a specific snapshot
func (s *StateDB) RevertToSnapshot(snapshot int) {
	for len(s.journal.entries) > snapshot {
		entry := s.journal.entries[len(s.journal.entries)-1]
		if entry.prevData == nil {
			delete(s.Accounts, entry.account)
		} else {
			s.Accounts[entry.account] = entry.prevData.Copy()
		}
		s.journal.entries = s.journal.entries[:len(s.journal.entries)-1]
	}
}

// Copy creates a copy of the state database
func (s *StateDB) Copy() *StateDB {
	newState := &StateDB{
		Accounts: make(map[[20]byte]*Account),
		Roles:    make(map[[20]byte]map[string]bool),
		Trie:     trie.NewMPTrie(s.DB),
		DB:       s.DB,
		journal:  NewStateJournal(),
	}

	// Copy accounts
	for addr, acc := range s.Accounts {
		newState.Accounts[addr] = acc.Copy()
	}

	// Copy roles
	for addr, roles := range s.Roles {
		newRoles := make(map[string]bool)
		for role, has := range roles {
			newRoles[role] = has
		}
		newState.Roles[addr] = newRoles
	}

	return newState
}

// AddressToBytes converts an address to bytes
func AddressToBytes(address [20]byte) []byte {
	return address[:]
}

// BytesToAddress converts bytes to an address
func BytesToAddress(data []byte) [20]byte {
	var address [20]byte
	if len(data) >= 20 {
		copy(address[:], data[:20])
	}
	return address
}

// HexToAddress converts a hex string to an address
func HexToAddress(hexStr string) ([20]byte, error) {
	if len(hexStr) > 2 && hexStr[0:2] == "0x" {
		hexStr = hexStr[2:]
	}

	bytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return [20]byte{}, err
	}

	return BytesToAddress(bytes), nil
}

// AddressToHex converts an address to a hex string
func AddressToHex(address [20]byte) string {
	return "0x" + hex.EncodeToString(address[:])
}

// HashAddress computes the hash of an address
func HashAddress(address [20]byte) []byte {
	h := sha256.Sum256(address[:])
	return h[:]
}

// EqualAddresses checks if two addresses are equal
func EqualAddresses(a, b [20]byte) bool {
	return bytes.Equal(a[:], b[:])
}
