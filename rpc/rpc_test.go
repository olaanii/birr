package rpc

import (
	"math/big"
	"testing"
	"ethiopia-chain/core"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
)

func TestNewServer(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	server := NewServer(8545, blockchain, stateDB)
	if server == nil {
		t.Fatal("server is nil")
	}

	if server.port != 8545 {
		t.Fatalf("port: got %d, want 8545", server.port)
	}
}

func TestServerRegisterHandler(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	server := NewServer(8545, blockchain, stateDB)

	customHandler := func(params []interface{}) (interface{}, error) {
		return "custom", nil
	}

	server.RegisterHandler("custom_method", customHandler)

	handlers := server.GetHandlers()
	if _, exists := handlers["custom_method"]; !exists {
		t.Fatal("custom handler not registered")
	}
}

func TestServerMiddleware(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	server := NewServer(8545, blockchain, stateDB)

	server.AddMiddleware(LoggingMiddleware)

	if len(server.middleware) != 1 {
		t.Fatalf("middleware count: got %d, want 1", len(server.middleware))
	}
}

func TestHandleBlockNumber(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	server := NewServer(8545, blockchain, stateDB)

	result, err := server.handleBlockNumber([]interface{}{})
	if err != nil {
		t.Fatalf("handleBlockNumber failed: %v", err)
	}

	if result != "0x0" {
		t.Fatalf("block number: got %s, want 0x0", result)
	}
}

func TestHandleGetBalance(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	var addr [20]byte
	addr[0] = 0xAB
	stateDB.SetBalance(addr, big.NewInt(100))

	server := NewServer(8545, blockchain, stateDB)

	result, err := server.handleGetBalance([]interface{}{state.AddressToHex(addr)})
	if err != nil {
		t.Fatalf("handleGetBalance failed: %v", err)
	}

	if result != "0x64" {
		t.Fatalf("balance: got %s, want 0x64", result)
	}
}

func TestHandleGetTransactionCount(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	var addr [20]byte
	addr[0] = 0xAB
	stateDB.SetNonce(addr, 5)

	server := NewServer(8545, blockchain, stateDB)

	result, err := server.handleGetTransactionCount([]interface{}{state.AddressToHex(addr)})
	if err != nil {
		t.Fatalf("handleGetTransactionCount failed: %v", err)
	}

	if result != "0x5" {
		t.Fatalf("nonce: got %s, want 0x5", result)
	}
}

func TestSerializeBlock(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	blockchain := core.NewBlockchain(db)
	genesis := core.GenesisBlock()
	blockchain.Initialize(genesis)

	server := NewServer(8545, blockchain, stateDB)

	block := blockchain.GetLatestBlock()
	serialized := server.serializeBlock(block)

	if serialized["number"] != "0x0" {
		t.Fatalf("block number: got %v, want 0x0", serialized["number"])
	}

	if _, ok := serialized["hash"]; !ok {
		t.Fatal("hash field missing")
	}
}

func TestRPCError(t *testing.T) {
	err := RPCError{
		Code:    -32601,
		Message: "Method not found",
	}

	if err.Code != -32601 {
		t.Fatalf("error code: got %d, want -32601", err.Code)
	}

	if err.Message != "Method not found" {
		t.Fatalf("error message: got %s, want Method not found", err.Message)
	}
}
