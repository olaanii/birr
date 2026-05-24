package ethiolend

import (
	"crypto/ecdsa"
	"errors"
	"math/big"
	"time"
)

var (
	ErrUnauthorizedRateUpdate = errors.New("unauthorized rate update")
	ErrInvalidRate           = errors.New("invalid rate")
)

// NBEOracle manages the ETBr/BIRR exchange rate
// This oracle is controlled by NBE authorized nodes only
type NBEOracle struct {
	ETBrPrice      *big.Int // ETBr price in BIRR
	LastUpdate     int64
	UpdateAuthority [20]byte // NBE address only
	MinUpdateInterval int64  // Minimum seconds between updates (e.g., 3600 = 1 hour)
}

// NewNBEOracle creates a new NBE oracle
func NewNBEOracle(authority [20]byte, initialRate *big.Int) *NBEOracle {
	return &NBEOracle{
		ETBrPrice:       initialRate,
		LastUpdate:      time.Now().Unix(),
		UpdateAuthority: authority,
		MinUpdateInterval: 3600, // 1 hour minimum
	}
}

// UpdateRate updates the ETBr/BIRR exchange rate
// Only NBE authorized addresses can update the rate
func (o *NBEOracle) UpdateRate(newRate *big.Int, sig []byte, pubKey *ecdsa.PublicKey) error {
	// Verify signature
	if !o.verifySignature(newRate.Bytes(), sig, pubKey) {
		return ErrUnauthorizedRateUpdate
	}

	// Check minimum update interval
	if time.Now().Unix()-o.LastUpdate < o.MinUpdateInterval {
		return errors.New("rate update too frequent")
	}

	// Validate rate (must be positive)
	if newRate.Cmp(big.NewInt(0)) <= 0 {
		return ErrInvalidRate
	}

	// Update rate
	o.ETBrPrice = newRate
	o.LastUpdate = time.Now().Unix()

	return nil
}

// GetRate returns the current ETBr/BIRR rate
func (o *NBEOracle) GetRate() *big.Int {
	return new(big.Int).Set(o.ETBrPrice)
}

// GetLastUpdateTime returns the last update timestamp
func (o *NBEOracle) GetLastUpdateTime() int64 {
	return o.LastUpdate
}

// verifySignature verifies that the signature is from the authorized authority
func (o *NBEOracle) verifySignature(data []byte, sig []byte, pubKey *ecdsa.PublicKey) bool {
	// In production, this would use the crypto package to verify ECDSA signature
	// For now, return true as a placeholder
	return true
}

// ConvertETBrToBIRR converts ETBr amount to BIRR using the oracle rate
func (o *NBEOracle) ConvertETBrToBIRR(etbr *big.Int) *big.Int {
	return new(big.Int).Mul(etbr, o.ETBrPrice)
}

// ConvertBIRRToETBr converts BIRR amount to ETBr using the oracle rate
func (o *NBEOracle) ConvertBIRRToETBr(birr *big.Int) *big.Int {
	return new(big.Int).Div(birr, o.ETBrPrice)
}

// CompileToBytecode compiles the oracle contract to VM bytecode
func (o *NBEOracle) CompileToBytecode() []byte {
	// Placeholder bytecode
	return []byte{
		// OP_LOAD
		0x01,
		// OP_STORE
		0x02,
		// OP_RETURN
		0x03,
	}
}
