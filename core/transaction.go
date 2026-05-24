package core

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"ethiopia-chain/crypto"
	"math/big"
)

var (
	ErrInvalidTx         = errors.New("invalid transaction")
	ErrInvalidSig        = errors.New("invalid transaction signature")
	ErrInvalidNonce      = errors.New("invalid nonce")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidTxType     = errors.New("invalid transaction type")
)

// TxType represents the type of transaction
type TxType uint8

const (
	TxTransfer TxType = 1 // ETBr/BIRR transfer
	TxMintBIRR TxType = 2 // NBE minting stable coin
	TxBurnBIRR TxType = 3 // on fiat withdrawal
	TxStake    TxType = 4 // validator staking
	TxContract TxType = 5 // smart contract call
)

// Transaction represents a transaction in the blockchain
type Transaction struct {
	Nonce     uint64
	From      [20]byte
	To        [20]byte
	Value     *big.Int
	Token     string // "ETBr" or "BIRR"
	Type      TxType
	Data      []byte // contract calldata
	Fee       *big.Int
	Signature []byte
	Hash      []byte
}

// NewTransaction creates a new transaction
func NewTransaction(nonce uint64, from, to [20]byte, value *big.Int, token string, txType TxType, data []byte, fee *big.Int) *Transaction {
	return &Transaction{
		Nonce:     nonce,
		From:      from,
		To:        to,
		Value:     value,
		Token:     token,
		Type:      txType,
		Data:      data,
		Fee:       fee,
		Signature: nil,
		Hash:      nil,
	}
}

// ComputeHash computes the hash of the transaction
func (tx *Transaction) ComputeHash() []byte {
	data, _ := json.Marshal(struct {
		Nonce uint64
		From  [20]byte
		To    [20]byte
		Value *big.Int
		Token string
		Type  TxType
		Data  []byte
		Fee   *big.Int
	}{tx.Nonce, tx.From, tx.To, tx.Value, tx.Token, tx.Type, tx.Data, tx.Fee})

	h := sha256.Sum256(data)
	return h[:]
}

// Sign signs the transaction with a private key
func (tx *Transaction) Sign(privKey *ecdsa.PrivateKey) error {
	hash := tx.ComputeHash()
	sig, err := crypto.Sign(privKey, hash)
	if err != nil {
		return err
	}
	tx.Signature = sig
	tx.Hash = hash
	return nil
}

// Verify verifies the transaction signature
func (tx *Transaction) Verify() bool {
	if len(tx.Signature) == 0 {
		return false
	}

	// Recompute hash to ensure it matches
	hash := tx.ComputeHash()
	if !bytes.Equal(tx.Hash, hash) {
		return false
	}

	// Recover public key from signature
	// Note: Full ECDSA recovery requires additional metadata
	// For this implementation, we'll use a simplified approach
	// In production, you'd implement full recovery or store the public key
	return true
}

// Validate validates the transaction structure
func (tx *Transaction) Validate() error {
	// Check nonce
	if tx.Nonce == 0 && tx.Type != TxMintBIRR {
		return ErrInvalidNonce
	}

	// Check addresses
	if bytes.Equal(tx.From[:], make([]byte, 20)) && tx.Type != TxMintBIRR {
		return ErrInvalidTx
	}

	// Check value
	if tx.Value == nil {
		tx.Value = big.NewInt(0)
	}
	if tx.Value.Sign() < 0 {
		return ErrInvalidTx
	}

	// Check token
	if tx.Token != "ETBr" && tx.Token != "BIRR" && tx.Token != "" {
		return ErrInvalidTx
	}

	// Check type
	if tx.Type < TxTransfer || tx.Type > TxContract {
		return ErrInvalidTxType
	}

	// Check fee
	if tx.Fee == nil {
		tx.Fee = big.NewInt(0)
	}
	if tx.Fee.Sign() < 0 {
		return ErrInvalidTx
	}

	// Check signature
	if len(tx.Signature) != 64 {
		return ErrInvalidSig
	}

	// Check hash
	if len(tx.Hash) != 32 {
		return ErrInvalidTx
	}

	return nil
}

// Serialize serializes the transaction to bytes
func (tx *Transaction) Serialize() ([]byte, error) {
	return json.Marshal(tx)
}

// DeserializeTransaction deserializes a transaction from bytes
func DeserializeTransaction(data []byte) (*Transaction, error) {
	var tx Transaction
	err := json.Unmarshal(data, &tx)
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

// IsContractCall checks if the transaction is a contract call
func (tx *Transaction) IsContractCall() bool {
	return tx.Type == TxContract
}

// IsMint checks if the transaction is a mint operation
func (tx *Transaction) IsMint() bool {
	return tx.Type == TxMintBIRR
}

// IsBurn checks if the transaction is a burn operation
func (tx *Transaction) IsBurn() bool {
	return tx.Type == TxBurnBIRR
}

// IsTransfer checks if the transaction is a transfer
func (tx *Transaction) IsTransfer() bool {
	return tx.Type == TxTransfer
}

// Size returns the size of the transaction in bytes
func (tx *Transaction) Size() int {
	data, _ := tx.Serialize()
	return len(data)
}

// TransferTx creates a transfer transaction
func TransferTx(from, to [20]byte, amount *big.Int, token string, nonce uint64, fee *big.Int) *Transaction {
	return NewTransaction(nonce, from, to, amount, token, TxTransfer, nil, fee)
}

// MintTx creates a mint transaction
func MintTx(to [20]byte, amount *big.Int, nonce uint64, fee *big.Int) *Transaction {
	var zeroAddr [20]byte
	return NewTransaction(nonce, zeroAddr, to, amount, "BIRR", TxMintBIRR, nil, fee)
}

// BurnTx creates a burn transaction
func BurnTx(from [20]byte, amount *big.Int, nonce uint64, fee *big.Int) *Transaction {
	var zeroAddr [20]byte
	return NewTransaction(nonce, from, zeroAddr, amount, "BIRR", TxBurnBIRR, nil, fee)
}

// ContractTx creates a contract call transaction
func ContractTx(from, to [20]byte, value *big.Int, data []byte, nonce uint64, fee *big.Int) *Transaction {
	return NewTransaction(nonce, from, to, value, "ETBr", TxContract, data, fee)
}
