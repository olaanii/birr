package ethiowallet

import (
	"errors"
	"math/big"
	"time"
)

var (
	ErrNotOwner           = errors.New("not the wallet owner")
	ErrInvalidGuardian    = errors.New("invalid guardian address")
	ErrDailyLimitExceeded = errors.New("daily spending limit exceeded")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// WalletContract represents the EthioWallet smart contract
// This contract provides KYC levels, social recovery, and daily spending limits
type WalletContract struct {
	Owner      [20]byte
	KYCLevel   uint8          // 0=none, 1=basic, 2=full (NBE-verified)
	Guardians  [][20]byte     // Social recovery addresses
	DailyLimit *big.Int       // Spending limit in ubirr
	Spent      *big.Int       // Amount spent today
	LastReset  int64          // Timestamp of last daily reset
	Locked     bool           // Whether wallet is locked
}

// NewWalletContract creates a new wallet contract
func NewWalletContract(owner [20]byte, kycLevel uint8, dailyLimit *big.Int) *WalletContract {
	return &WalletContract{
		Owner:      owner,
		KYCLevel:   kycLevel,
		Guardians:  make([][20]byte, 0),
		DailyLimit: dailyLimit,
		Spent:      big.NewInt(0),
		LastReset:  time.Now().Unix(),
		Locked:     false,
	}
}

// Transfer transfers tokens from the wallet
func (w *WalletContract) Transfer(to [20]byte, amount *big.Int, token string, balance *big.Int) error {
	if w.Locked {
		return errors.New("wallet is locked")
	}

	// Check balance
	if balance.Cmp(amount) < 0 {
		return ErrInsufficientBalance
	}

	// Check daily limit for BIRR
	if token == "ubirr" {
		w.resetDailyIfNeeded()
		newSpent := new(big.Int).Add(w.Spent, amount)
		if newSpent.Cmp(w.DailyLimit) > 0 {
			return ErrDailyLimitExceeded
		}
		w.Spent = newSpent
	}

	// Transfer would be executed by VM
	return nil
}

// AddGuardian adds a social recovery guardian
func (w *WalletContract) AddGuardian(guardian [20]byte) error {
	if len(w.Guardians) >= 5 {
		return errors.New("maximum guardians reached")
	}
	w.Guardians = append(w.Guardians, guardian)
	return nil
}

// RemoveGuardian removes a social recovery guardian
func (w *WalletContract) RemoveGuardian(guardian [20]byte) error {
	for i, g := range w.Guardians {
		if g == guardian {
			w.Guardians = append(w.Guardians[:i], w.Guardians[i+1:]...)
			return nil
		}
	}
	return errors.New("guardian not found")
}

// RecoverAccount allows guardians to recover the wallet
func (w *WalletContract) RecoverAccount(newOwner [20]byte, approvals int) error {
	if approvals < len(w.Guardians)/2+1 {
		return errors.New("insufficient guardian approvals")
	}
	w.Owner = newOwner
	w.Locked = false
	return nil
}

// SetDailyLimit updates the daily spending limit
func (w *WalletContract) SetDailyLimit(limit *big.Int) error {
	if w.KYCLevel < 2 {
		return errors.New("full KYC required to change daily limit")
	}
	w.DailyLimit = limit
	return nil
}

// Lock locks the wallet (emergency stop)
func (w *WalletContract) Lock() {
	w.Locked = true
}

// Unlock unlocks the wallet
func (w *WalletContract) Unlock() {
	w.Locked = false
}

// resetDailyIfNeeded resets the daily spending counter if 24 hours have passed
func (w *WalletContract) resetDailyIfNeeded() {
	if time.Now().Unix()-w.LastReset > 86400 {
		w.Spent = big.NewInt(0)
		w.LastReset = time.Now().Unix()
	}
}

// GetStatus returns the current wallet status
func (w *WalletContract) GetStatus() map[string]interface{} {
	w.resetDailyIfNeeded()
	return map[string]interface{}{
		"owner":       w.Owner,
		"kyc_level":    w.KYCLevel,
		"guardians":    w.Guardians,
		"daily_limit":  w.DailyLimit.String(),
		"spent_today":  w.Spent.String(),
		"remaining":    new(big.Int).Sub(w.DailyLimit, w.Spent).String(),
		"locked":       w.Locked,
	}
}

// CompileToBytecode compiles the wallet contract to VM bytecode
// This is a placeholder - actual compilation would use the VM compiler
func (w *WalletContract) CompileToBytecode() []byte {
	// In production, this would:
	// 1. Convert contract logic to high-level language
	// 2. Use VM compiler to generate bytecode
	// 3. Return the bytecode for deployment
	
	// Placeholder bytecode
	return []byte{
		// OP_SENDER
		0x01,
		// OP_LOAD
		0x02,
		// OP_STORE
		0x03,
		// OP_CALL
		0x04,
		// OP_RETURN
		0x05,
	}
}
