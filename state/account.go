package state

import (
	"math/big"
)

const (
	KYCUnverified = 0
	KYCBasic      = 1
	KYCFull       = 2
)

// Account represents an account in the blockchain state
type Account struct {
	Address  [20]byte
	ETBr     *big.Int // Native coin balance
	BIRR     *big.Int // Stable coin balance
	Nonce    uint64
	Code     []byte  // Contract bytecode if contract account
	Storage  map[string][]byte
	KYCLevel uint8 // 0=unverified, 1=basic, 2=full (for NBE compliance)
}

// NewAccount creates a new account
func NewAccount(address [20]byte) *Account {
	return &Account{
		Address:  address,
		ETBr:     big.NewInt(0),
		BIRR:     big.NewInt(0),
		Nonce:    0,
		Code:     nil,
		Storage:  make(map[string][]byte),
		KYCLevel: KYCUnverified,
	}
}

// IsContract checks if the account is a contract
func (a *Account) IsContract() bool {
	return len(a.Code) > 0
}

// IsEmpty checks if the account is empty (no balance, no code, no storage)
func (a *Account) IsEmpty() bool {
	if a.ETBr.Sign() != 0 {
		return false
	}
	if a.BIRR.Sign() != 0 {
		return false
	}
	if a.Nonce != 0 {
		return false
	}
	if len(a.Code) > 0 {
		return false
	}
	if len(a.Storage) > 0 {
		return false
	}
	return true
}

// Copy creates a deep copy of the account
func (a *Account) Copy() *Account {
	storageCopy := make(map[string][]byte, len(a.Storage))
	for k, v := range a.Storage {
		storageCopy[k] = append([]byte{}, v...)
	}

	codeCopy := make([]byte, len(a.Code))
	copy(codeCopy, a.Code)

	return &Account{
		Address:  a.Address,
		ETBr:     new(big.Int).Set(a.ETBr),
		BIRR:     new(big.Int).Set(a.BIRR),
		Nonce:    a.Nonce,
		Code:     codeCopy,
		Storage:  storageCopy,
		KYCLevel: a.KYCLevel,
	}
}

// AddETBr adds ETBr to the account
func (a *Account) AddETBr(amount *big.Int) {
	a.ETBr.Add(a.ETBr, amount)
}

// SubETBr subtracts ETBr from the account
func (a *Account) SubETBr(amount *big.Int) error {
	if a.ETBr.Cmp(amount) < 0 {
		return ErrInsufficientBalance
	}
	a.ETBr.Sub(a.ETBr, amount)
	return nil
}

// AddBIRR adds BIRR to the account
func (a *Account) AddBIRR(amount *big.Int) {
	a.BIRR.Add(a.BIRR, amount)
}

// SubBIRR subtracts BIRR from the account
func (a *Account) SubBIRR(amount *big.Int) error {
	if a.BIRR.Cmp(amount) < 0 {
		return ErrInsufficientBalance
	}
	a.BIRR.Sub(a.BIRR, amount)
	return nil
}

// SetStorage sets a value in the account's storage
func (a *Account) SetStorage(key, value []byte) {
	a.Storage[string(key)] = append([]byte{}, value...)
}

// GetStorage gets a value from the account's storage
func (a *Account) GetStorage(key []byte) []byte {
	if val, ok := a.Storage[string(key)]; ok {
		return append([]byte{}, val...)
	}
	return nil
}

// IncrementNonce increments the account's nonce
func (a *Account) IncrementNonce() {
	a.Nonce++
}
