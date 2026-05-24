package ethiopay

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
)

var (
	ErrInvalidSplit = errors.New("invalid payment split: must sum to 100")
	ErrInvalidTax  = errors.New("invalid tax rate")
)

// Split represents a payment split to a recipient
type Split struct {
	Recipient [20]byte
	Percent   uint8 // Must sum to 100
}

// PayContract represents the EthioPay merchant payment contract
// This contract handles merchant payments with automatic tax deduction and multi-party splits
type PayContract struct {
	MerchantID   string
	MerchantAddr [20]byte
	TaxRate      uint8    // NBE-set (e.g., 15 = 15% VAT)
	Splits       []Split  // For multi-party payments
}

// NewPayContract creates a new payment contract
func NewPayContract(merchantID string, merchantAddr [20]byte, taxRate uint8) *PayContract {
	return &PayContract{
		MerchantID:   merchantID,
		MerchantAddr: merchantAddr,
		TaxRate:      taxRate,
		Splits:       []Split{},
	}
}

// AddSplit adds a payment split
func (p *PayContract) AddSplit(recipient [20]byte, percent uint8) error {
	// Check total percentage
	total := uint8(percent)
	for _, split := range p.Splits {
		total += split.Percent
	}
	if total > 100 {
		return ErrInvalidSplit
	}

	p.Splits = append(p.Splits, Split{
		Recipient: recipient,
		Percent:   percent,
	})
	return nil
}

// Pay executes a payment from buyer to merchant with tax and splits
func (p *PayContract) Pay(buyer [20]byte, amount *big.Int) (map[string]*big.Int, error) {
	if p.TaxRate > 100 {
		return nil, ErrInvalidTax
	}

	// Calculate tax amount
	taxAmount := new(big.Int).Div(
		new(big.Int).Mul(amount, big.NewInt(int64(p.TaxRate))),
		big.NewInt(100),
	)

	// Calculate net amount
	netAmount := new(big.Int).Sub(amount, taxAmount)

	// Prepare transfers
	transfers := make(map[string]*big.Int)

	// Tax goes to NBE treasury (hardcoded address)
	nbeTreasury := "0xNBE_TREASURY"
	transfers[nbeTreasury] = taxAmount

	// If no splits, all net amount goes to merchant
	if len(p.Splits) == 0 {
		transfers[string(p.MerchantAddr[:])] = netAmount
	} else {
		// Distribute splits
		for _, split := range p.Splits {
			share := new(big.Int).Div(
				new(big.Int).Mul(netAmount, big.NewInt(int64(split.Percent))),
				big.NewInt(100),
			)
			transfers[string(split.Recipient[:])] = share
		}
	}

	return transfers, nil
}

// PaymentRequest represents a QR code payment request
type PaymentRequest struct {
	MerchantAddr string  `json:"to"`
	Amount       string  `json:"amount"`  // in BIRR (e.g. "150.00")
	Reference    string  `json:"ref"`     // invoice/order ID
	ExpiresAt    int64   `json:"exp"`     // unix timestamp
	ChainID      string  `json:"chain"`   // "ethiopia-1" or "ethiopia-test"
}

// GeneratePaymentQR generates a QR code for payment
// Returns: ethio://pay?data=<base64(json)>
func GeneratePaymentQR(req PaymentRequest) (string, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	encoded := base64.URLEncoding.EncodeToString(data)
	return "ethio://pay?data=" + encoded, nil
}

// ParsePaymentQR parses a payment QR code
func ParsePaymentQR(qr string) (*PaymentRequest, error) {
	// Extract data from QR code
	const prefix = "ethio://pay?data="
	if len(qr) <= len(prefix) {
		return nil, errors.New("invalid QR format")
	}

	encoded := qr[len(prefix):]
	data, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}

	var req PaymentRequest
	err = json.Unmarshal(data, &req)
	if err != nil {
		return nil, err
	}

	return &req, nil
}

// MerchantSDK provides SDK functionality for merchants
type MerchantSDK struct {
	RPCURL string
	APIKey string
}

// NewMerchantSDK creates a new merchant SDK
func NewMerchantSDK(rpcURL, apiKey string) *MerchantSDK {
	return &MerchantSDK{
		RPCURL: rpcURL,
		APIKey: apiKey,
	}
}

// CreatePaymentRequest creates a payment request
func (m *MerchantSDK) CreatePaymentRequest(merchantAddr, amount, reference string, chainID string) (string, error) {
	req := PaymentRequest{
		MerchantAddr: merchantAddr,
		Amount:       amount,
		Reference:    reference,
		ExpiresAt:    0, // No expiration
		ChainID:      chainID,
	}
	return GeneratePaymentQR(req)
}

// WatchPayment watches for a payment by reference
// This would subscribe to blockchain events
func (m *MerchantSDK) WatchPayment(ref string, callback func(txHash string)) error {
	// In production, this would:
	// 1. Subscribe to Payment events from the blockchain
	// 2. Filter events by reference
	// 3. Call callback when payment is received
	return nil
}

// CompileToBytecode compiles the payment contract to VM bytecode
func (p *PayContract) CompileToBytecode() []byte {
	// Placeholder bytecode
	return []byte{
		// OP_SENDER
		0x01,
		// OP_VALUE
		0x02,
		// OP_LOAD
		0x03,
		// OP_STORE
		0x04,
		// OP_CALL
		0x05,
		// OP_RETURN
		0x06,
	}
}
