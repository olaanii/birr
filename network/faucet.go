package network

import (
	"errors"
	"math/big"
	"sync"
	"time"
)

var (
	ErrFaucetDisabled     = errors.New("faucet is disabled on this network")
	ErrFaucetCooldown     = errors.New("faucet cooldown: come back in 24h")
	ErrInvalidAddress     = errors.New("invalid address format")
	ErrFaucetExhausted    = errors.New("faucet balance exhausted")
)

// Faucet manages testnet token distribution
type Faucet struct {
	enabled      bool
	drip         map[string]int64 // address -> last drip timestamp
	dripAmount   *big.Int        // amount per drip (in native denom)
	birrAmount   *big.Int        // BIRR amount per drip
	cooldown     int64           // cooldown period in seconds
	maxDrops     int             // maximum drops per address
	dropCount    map[string]int  // address -> drop count
	maxBalance   *big.Int        // maximum faucet balance
	currentBalance *big.Int     // current faucet balance
	mu           sync.RWMutex
}

// NewFaucet creates a new faucet instance
func NewFaucet(enabled bool, dripAmount, birrAmount *big.Int, maxBalance *big.Int) *Faucet {
	return &Faucet{
		enabled:        enabled,
		drip:           make(map[string]int64),
		dripAmount:     dripAmount,
		birrAmount:     birrAmount,
		cooldown:       86400, // 24 hours
		maxDrops:       10,    // Maximum 10 drops per address
		dropCount:      make(map[string]int),
		maxBalance:     maxBalance,
		currentBalance: new(big.Int).Set(maxBalance),
	}
}

// RequestTokens requests tokens from the faucet
func (f *Faucet) RequestTokens(address string, stateDB StateDB) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.enabled {
		return ErrFaucetDisabled
	}

	// Validate address
	if address == "" {
		return ErrInvalidAddress
	}

	// Check cooldown
	lastDrip := f.drip[address]
	if time.Now().Unix()-lastDrip < f.cooldown {
		return ErrFaucetCooldown
	}

	// Check drop count
	if f.dropCount[address] >= f.maxDrops {
		return errors.New("maximum faucet drops reached for this address")
	}

	// Check faucet balance
	if f.currentBalance.Cmp(f.dripAmount) < 0 {
		return ErrFaucetExhausted
	}

	// Add native tokens (ETBr)
	err := stateDB.AddBalance(address, "uetbr", f.dripAmount)
	if err != nil {
		return err
	}

	// Add stable tokens (BIRR)
	err = stateDB.AddBalance(address, "ubirr", f.birrAmount)
	if err != nil {
		return err
	}

	// Update faucet state
	f.drip[address] = time.Now().Unix()
	f.dropCount[address]++
	f.currentBalance.Sub(f.currentBalance, f.dripAmount)

	return nil
}

// GetCooldownRemaining returns the remaining cooldown time for an address
func (f *Faucet) GetCooldownRemaining(address string) int64 {
	f.mu.RLock()
	defer f.mu.RUnlock()

	lastDrip := f.drip[address]
	remaining := f.cooldown - (time.Now().Unix() - lastDrip)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetDropCount returns the number of drops for an address
func (f *Faucet) GetDropCount(address string) int {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.dropCount[address]
}

// GetBalance returns the current faucet balance
func (f *Faucet) GetBalance() *big.Int {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return new(big.Int).Set(f.currentBalance)
}

// IsEnabled returns whether the faucet is enabled
func (f *Faucet) IsEnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.enabled
}

// SetEnabled enables or disables the faucet
func (f *Faucet) SetEnabled(enabled bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.enabled = enabled
}

// Refill refills the faucet balance
func (f *Faucet) Refill(amount *big.Int) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.currentBalance.Add(f.currentBalance, amount)
	if f.currentBalance.Cmp(f.maxBalance) > 0 {
		f.currentBalance.Set(f.maxBalance)
	}
}

// StateDB interface for faucet to interact with state
type StateDB interface {
	AddBalance(address, denom string, amount *big.Int) error
	GetBalance(address, denom string) *big.Int
}

// DefaultTestnetFaucet creates a default testnet faucet configuration
func DefaultTestnetFaucet() *Faucet {
	// 10,000 ETBr per drip (10,000,000,000 uetbr)
	dripAmount := big.NewInt(10_000_000_000_000)
	// 50,000 BIRR per drip (50,000,000,000 ubirr)
	birrAmount := big.NewInt(50_000_000_000_000)
	// Maximum faucet balance: 1,000,000 ETBr
	maxBalance := big.NewInt(1_000_000_000_000_000)

	return NewFaucet(true, dripAmount, birrAmount, maxBalance)
}
