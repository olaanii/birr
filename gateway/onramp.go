package gateway

import (
	"errors"
	"math/big"
	"sync"
	"time"
	"ethiopia-chain/state"
)

var (
	ErrUnauthorizedFX = errors.New("unauthorized FX operator")
	ErrInvalidCurrency = errors.New("invalid currency")
)

// OnRampGateway handles one-way fiat onramp operations
type OnRampGateway struct {
	NBERate      float64
	AuthorizedFX map[string]bool // map of authorized FX operator IDs
	mu           sync.RWMutex
	auditLog     *AuditLog
	stateDB      *state.StateDB
}

// NewOnRampGateway creates a new onramp gateway
func NewOnRampGateway(stateDB *state.StateDB, nbeRate float64) *OnRampGateway {
	return &OnRampGateway{
		NBERate:      nbeRate,
		AuthorizedFX: make(map[string]bool),
		auditLog:     NewAuditLog(),
		stateDB:      stateDB,
	}
}

// SetNBERate sets the NBE exchange rate
func (g *OnRampGateway) SetNBERate(rate float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.NBERate = rate
}

// GetNBERate returns the current NBE exchange rate
func (g *OnRampGateway) GetNBERate() float64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.NBERate
}

// AddAuthorizedFX adds an authorized FX operator
func (g *OnRampGateway) AddAuthorizedFX(operatorID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.AuthorizedFX[operatorID] = true
}

// RemoveAuthorizedFX removes an authorized FX operator
func (g *OnRampGateway) RemoveAuthorizedFX(operatorID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.AuthorizedFX, operatorID)
}

// IsAuthorized checks if an FX operator is authorized
func (g *OnRampGateway) IsAuthorized(operatorID string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.AuthorizedFX[operatorID]
}

// ProcessInbound processes an inbound fiat deposit and mints BIRR
func (g *OnRampGateway) ProcessInbound(
	fxOperatorID string,
	foreignAmount float64,
	currency string,
	recipient [20]byte,
) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Check if FX operator is authorized
	if !g.AuthorizedFX[fxOperatorID] {
		return ErrUnauthorizedFX
	}

	// Convert foreign currency to ETB
	etbAmount, err := g.convertToETB(foreignAmount, currency)
	if err != nil {
		return err
	}

	// Mint BIRR to recipient
	birrAmount := big.NewInt(int64(etbAmount))
	if err := g.stateDB.MintBIRR(recipient, birrAmount); err != nil {
		return err
	}

	// Log for NBE audit trail
	entry := AuditEntry{
		Timestamp:     time.Now().Unix(),
		OperatorID:   fxOperatorID,
		ForeignAmount: foreignAmount,
		Currency:     currency,
		BIRRAmount:   birrAmount,
		Recipient:    recipient,
	}
	g.auditLog.AddEntry(entry)

	return nil
}

// convertToETB converts a foreign currency amount to Ethiopian Birr
func (g *OnRampGateway) convertToETB(amount float64, currency string) (float64, error) {
	// Simplified conversion rates (in production, use real-time rates)
	switch currency {
	case "USD":
		return amount * g.NBERate, nil
	case "EUR":
		return amount * g.NBERate * 1.1, nil // Approximate EUR to USD then to ETB
	case "GBP":
		return amount * g.NBERate * 1.25, nil
	default:
		return 0, ErrInvalidCurrency
	}
}

// GetAuditLog returns the audit log
func (g *OnRampGateway) GetAuditLog() *AuditLog {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.auditLog
}

// GetTotalMinted returns the total BIRR minted through the gateway
func (g *OnRampGateway) GetTotalMinted() *big.Int {
	g.mu.RLock()
	defer g.mu.RUnlock()

	total := big.NewInt(0)
	for _, entry := range g.auditLog.entries {
		total.Add(total, entry.BIRRAmount)
	}
	return total
}

// GetMintedByOperator returns the total BIRR minted by a specific operator
func (g *OnRampGateway) GetMintedByOperator(operatorID string) *big.Int {
	g.mu.RLock()
	defer g.mu.RUnlock()

	total := big.NewInt(0)
	for _, entry := range g.auditLog.entries {
		if entry.OperatorID == operatorID {
			total.Add(total, entry.BIRRAmount)
		}
	}
	return total
}
