package core

import (
	"bytes"
	"ethiopia-chain/crypto"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
	"math/big"
	"testing"
)

func TestGenesisBlock(t *testing.T) {
	genesis := GenesisBlock()

	if genesis.Index != 0 {
		t.Fatal("genesis index should be 0")
	}
	if !bytes.Equal(genesis.PrevHash, make([]byte, 32)) {
		t.Fatal("genesis prev hash should be all zeros")
	}
	if len(genesis.Transactions) != 0 {
		t.Fatal("genesis should have no transactions")
	}
}

func TestBlockComputeHash(t *testing.T) {
	block := &Block{
		Index:     1,
		Timestamp: 1234567890,
		PrevHash:  make([]byte, 32),
		TxRoot:    make([]byte, 32),
		StateRoot: make([]byte, 32),
		Nonce:     0,
	}

	hash1 := block.ComputeHash()
	hash2 := block.ComputeHash()

	if !bytes.Equal(hash1, hash2) {
		t.Fatal("hash should be deterministic")
	}

	if len(hash1) != 32 {
		t.Fatal("hash should be 32 bytes")
	}
}

func TestBlockComputeTxRoot(t *testing.T) {
	block := &Block{
		Transactions: []*Transaction{
			{Hash: []byte{1, 2, 3}},
			{Hash: []byte{4, 5, 6}},
		},
	}

	root := block.ComputeTxRoot()
	if len(root) != 32 {
		t.Fatal("tx root should be 32 bytes")
	}
}

func TestBlockValidate(t *testing.T) {
	block := GenesisBlock()
	block.Hash = block.ComputeHash()
	block.TxRoot = block.ComputeTxRoot()

	if err := block.Validate(); err != nil {
		t.Fatalf("genesis validation failed: %v", err)
	}
}

func TestNewTransaction(t *testing.T) {
	var from, to [20]byte
	from[0] = 1
	to[0] = 2

	tx := NewTransaction(1, from, to, big.NewInt(100), "ETBr", TxTransfer, nil, big.NewInt(1))

	if tx.Nonce != 1 {
		t.Fatal("nonce mismatch")
	}
	if tx.Token != "ETBr" {
		t.Fatal("token mismatch")
	}
	if tx.Type != TxTransfer {
		t.Fatal("type mismatch")
	}
}

func TestTransactionComputeHash(t *testing.T) {
	var from, to [20]byte
	tx := NewTransaction(1, from, to, big.NewInt(100), "ETBr", TxTransfer, nil, big.NewInt(1))

	hash1 := tx.ComputeHash()
	hash2 := tx.ComputeHash()

	if !bytes.Equal(hash1, hash2) {
		t.Fatal("hash should be deterministic")
	}

	if len(hash1) != 32 {
		t.Fatal("hash should be 32 bytes")
	}
}

func TestTransactionValidate(t *testing.T) {
	var from, to [20]byte
	from[0] = 1
	to[0] = 2

	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	tx := NewTransaction(1, from, to, big.NewInt(100), "ETBr", TxTransfer, nil, big.NewInt(1))
	tx.Sign(privKey)

	if err := tx.Validate(); err != nil {
		t.Fatalf("transaction validation failed: %v", err)
	}
}

func TestNewBlockchain(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	bc := NewBlockchain(db)
	if bc == nil {
		t.Fatal("blockchain is nil")
	}
	if bc.Blocks == nil {
		t.Fatal("blocks is nil")
	}
	if bc.StateDB == nil {
		t.Fatal("stateDB is nil")
	}
}

func TestBlockchainInitialize(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	bc := NewBlockchain(db)
	genesis := GenesisBlock()

	if err := bc.Initialize(genesis); err != nil {
		t.Fatalf("initialize failed: %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatalf("blocks length: got %d, want 1", len(bc.Blocks))
	}
}

func TestBlockchainAddBlock(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	bc := NewBlockchain(db)
	genesis := GenesisBlock()
	bc.Initialize(genesis)

	// Create a validator
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	validatorAddr := crypto.PubKeyToAddress(&privKey.PublicKey)
	bc.Validators.AddValidator("validator1", &privKey.PublicKey, 1)
	bc.StateDB.AddRole(validatorAddr, state.RoleValidator)

	// Create a block
	block := NewBlock(1, genesis.Hash, []*Transaction{}, nil)
	block.TxRoot = block.ComputeTxRoot()
	block.StateRoot = bc.StateDB.ComputeRoot()
	block.Sign(privKey)
	block.Hash = block.ComputeHash()

	if err := bc.AddBlock(block); err != nil {
		t.Fatalf("add block failed: %v", err)
	}

	if len(bc.Blocks) != 2 {
		t.Fatalf("blocks length: got %d, want 2", len(bc.Blocks))
	}
}

func TestBlockchainGetBlock(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	bc := NewBlockchain(db)
	genesis := GenesisBlock()
	bc.Initialize(genesis)

	block, err := bc.GetBlock(0)
	if err != nil {
		t.Fatalf("get block failed: %v", err)
	}
	if block == nil {
		t.Fatal("block is nil")
	}

	_, err = bc.GetBlock(999)
	if err != ErrBlockNotFound {
		t.Fatalf("expected ErrBlockNotFound, got %v", err)
	}
}

func TestBlockchainGetHeight(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	bc := NewBlockchain(db)
	genesis := GenesisBlock()
	bc.Initialize(genesis)

	height := bc.GetHeight()
	if height != 0 {
		t.Fatalf("height: got %d, want 0", height)
	}
}

func TestValidatorSet(t *testing.T) {
	vs := NewValidatorSet()

	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	vs.AddValidator("validator1", &privKey.PublicKey, 10)

	if len(vs.Validators) != 1 {
		t.Fatal("validators length should be 1")
	}

	proposer := vs.GetProposer(0)
	if proposer == nil {
		t.Fatal("proposer is nil")
	}

	totalWeight := vs.GetTotalWeight()
	if totalWeight != 10 {
		t.Fatalf("total weight: got %d, want 10", totalWeight)
	}

	vs.RemoveValidator("validator1")
	if len(vs.Validators) != 0 {
		t.Fatal("validators length should be 0 after removal")
	}
}

func TestTransferTx(t *testing.T) {
	var from, to [20]byte
	from[0] = 1
	to[0] = 2

	tx := TransferTx(from, to, big.NewInt(100), "ETBr", 1, big.NewInt(1))

	if tx.Type != TxTransfer {
		t.Fatal("type should be TxTransfer")
	}
	if tx.Token != "ETBr" {
		t.Fatal("token should be ETBr")
	}
}

func TestMintTx(t *testing.T) {
	var to [20]byte
	to[0] = 1

	tx := MintTx(to, big.NewInt(100), 1, big.NewInt(1))

	if tx.Type != TxMintBIRR {
		t.Fatal("type should be TxMintBIRR")
	}
	if tx.Token != "BIRR" {
		t.Fatal("token should be BIRR")
	}
}

func TestBurnTx(t *testing.T) {
	var from [20]byte
	from[0] = 1

	tx := BurnTx(from, big.NewInt(100), 1, big.NewInt(1))

	if tx.Type != TxBurnBIRR {
		t.Fatal("type should be TxBurnBIRR")
	}
	if tx.Token != "BIRR" {
		t.Fatal("token should be BIRR")
	}
}
