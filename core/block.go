package core

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"ethiopia-chain/crypto"
	"time"
)

var (
	ErrInvalidBlock     = errors.New("invalid block")
	ErrInvalidPrevHash  = errors.New("invalid previous hash")
	ErrInvalidStateRoot = errors.New("invalid state root")
	ErrInvalidTxRoot    = errors.New("invalid transaction root")
	ErrInvalidSignature = errors.New("invalid validator signature")
	ErrInvalidTimestamp = errors.New("invalid timestamp")
)

// Block represents a block in the blockchain
type Block struct {
	Index        uint64
	Timestamp    int64
	Transactions []*Transaction
	PrevHash     []byte
	Hash         []byte
	Nonce        uint64
	ValidatorSig []byte // signed by the block proposer
	StateRoot    []byte // Merkle root of world state
	TxRoot       []byte // Merkle root of transactions
}

// NewBlock creates a new block
func NewBlock(index uint64, prevHash []byte, txs []*Transaction, validatorSig []byte) *Block {
	return &Block{
		Index:        index,
		Timestamp:    time.Now().Unix(),
		Transactions: txs,
		PrevHash:     prevHash,
		Nonce:        0,
		ValidatorSig: validatorSig,
		StateRoot:    nil,
		TxRoot:       nil,
	}
}

// ComputeHash computes the hash of the block
func (b *Block) ComputeHash() []byte {
	data, _ := json.Marshal(struct {
		Index     uint64
		Timestamp int64
		PrevHash  []byte
		TxRoot    []byte
		StateRoot []byte
		Nonce     uint64
	}{b.Index, b.Timestamp, b.PrevHash, b.TxRoot, b.StateRoot, b.Nonce})

	h := sha256.Sum256(data)
	return h[:]
}

// ComputeTxRoot computes the Merkle root of transactions
func (b *Block) ComputeTxRoot() []byte {
	if len(b.Transactions) == 0 {
		h := sha256.Sum256([]byte{})
		return h[:]
	}

	// Simple Merkle tree implementation
	hashes := make([][]byte, len(b.Transactions))
	for i, tx := range b.Transactions {
		hashes[i] = tx.Hash
	}

	for len(hashes) > 1 {
		if len(hashes)%2 == 1 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}

		newHashes := make([][]byte, len(hashes)/2)
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i], hashes[i+1]...)
			hash := sha256.Sum256(combined)
			newHashes[i/2] = hash[:]
		}
		hashes = newHashes
	}

	return hashes[0]
}

// Sign signs the block with a validator's private key
func (b *Block) Sign(privKey *ecdsa.PrivateKey) error {
	hash := b.ComputeHash()
	sig, err := crypto.Sign(privKey, hash)
	if err != nil {
		return err
	}
	b.ValidatorSig = sig
	return nil
}

// VerifySignature verifies the validator's signature
func (b *Block) VerifySignature(pubKey *ecdsa.PublicKey) bool {
	if len(b.ValidatorSig) == 0 {
		return false
	}
	hash := b.ComputeHash()
	return crypto.Verify(pubKey, hash, b.ValidatorSig)
}

// Validate validates the block structure
func (b *Block) Validate() error {
	// Check index
	if b.Index == 0 {
		return ErrInvalidBlock
	}

	// Check timestamp
	if b.Timestamp <= 0 {
		return ErrInvalidTimestamp
	}

	// Check previous hash
	if len(b.PrevHash) != 32 {
		return ErrInvalidPrevHash
	}

	// Compute and verify hash
	computedHash := b.ComputeHash()
	if !bytes.Equal(b.Hash, computedHash) {
		return ErrInvalidBlock
	}

	// Compute and verify transaction root
	computedTxRoot := b.ComputeTxRoot()
	if !bytes.Equal(b.TxRoot, computedTxRoot) {
		return ErrInvalidTxRoot
	}

	// Check state root
	if len(b.StateRoot) != 32 {
		return ErrInvalidStateRoot
	}

	return nil
}

// Serialize serializes the block to bytes
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock deserializes a block from bytes
func DeserializeBlock(data []byte) (*Block, error) {
	var block Block
	err := json.Unmarshal(data, &block)
	if err != nil {
		return nil, err
	}
	return &block, nil
}

// GenesisBlock creates the genesis block
func GenesisBlock() *Block {
	stateHash := sha256.Sum256([]byte{})
	txHash := sha256.Sum256([]byte{})
	genesis := &Block{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Transactions: []*Transaction{},
		PrevHash:     make([]byte, 32), // All zeros for genesis
		Nonce:        0,
		ValidatorSig: []byte{},
		StateRoot:    stateHash[:],
		TxRoot:       txHash[:],
	}
	genesis.Hash = genesis.ComputeHash()
	return genesis
}

// IsGenesis checks if this is the genesis block
func (b *Block) IsGenesis() bool {
	return b.Index == 0 && bytes.Equal(b.PrevHash, make([]byte, 32))
}

// Size returns the size of the block in bytes
func (b *Block) Size() int {
	data, _ := b.Serialize()
	return len(data)
}
