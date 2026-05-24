package state

import (
	"ethiopia-chain/storage"
	"math/big"
	"testing"
)

func TestNewAccount(t *testing.T) {
	var addr [20]byte
	account := NewAccount(addr)

	if account.ETBr.Sign() != 0 {
		t.Fatal("ETBr balance should be 0")
	}
	if account.BIRR.Sign() != 0 {
		t.Fatal("BIRR balance should be 0")
	}
	if account.Nonce != 0 {
		t.Fatal("nonce should be 0")
	}
	if len(account.Code) != 0 {
		t.Fatal("code should be empty")
	}
	if account.KYCLevel != KYCUnverified {
		t.Fatal("KYC level should be unverified")
	}
}

func TestAccountCopy(t *testing.T) {
	var addr [20]byte
	account := NewAccount(addr)
	account.ETBr = big.NewInt(100)
	account.BIRR = big.NewInt(200)
	account.Nonce = 5
	account.Code = []byte("contract code")
	account.Storage["key"] = []byte("value")
	account.KYCLevel = KYCFull

	copied := account.Copy()

	if copied.ETBr.Cmp(account.ETBr) != 0 {
		t.Fatal("ETBr not copied correctly")
	}
	if copied.BIRR.Cmp(account.BIRR) != 0 {
		t.Fatal("BIRR not copied correctly")
	}
	if copied.Nonce != account.Nonce {
		t.Fatal("nonce not copied correctly")
	}
	if string(copied.Code) != string(account.Code) {
		t.Fatal("code not copied correctly")
	}
	if copied.KYCLevel != account.KYCLevel {
		t.Fatal("KYC level not copied correctly")
	}

	// Verify deep copy
	copied.ETBr = big.NewInt(999)
	if account.ETBr.Cmp(big.NewInt(100)) != 0 {
		t.Fatal("deep copy failed for ETBr")
	}
}

func TestAccountAddSubETBr(t *testing.T) {
	var addr [20]byte
	account := NewAccount(addr)
	account.ETBr = big.NewInt(100)

	err := account.SubETBr(big.NewInt(50))
	if err != nil {
		t.Fatalf("SubETBr failed: %v", err)
	}
	if account.ETBr.Cmp(big.NewInt(50)) != 0 {
		t.Fatal("ETBr balance incorrect after subtraction")
	}

	account.AddETBr(big.NewInt(25))
	if account.ETBr.Cmp(big.NewInt(75)) != 0 {
		t.Fatal("ETBr balance incorrect after addition")
	}

	err = account.SubETBr(big.NewInt(100))
	if err != ErrInsufficientBalance {
		t.Fatalf("expected ErrInsufficientBalance, got %v", err)
	}
}

func TestAccountAddSubBIRR(t *testing.T) {
	var addr [20]byte
	account := NewAccount(addr)
	account.BIRR = big.NewInt(100)

	err := account.SubBIRR(big.NewInt(50))
	if err != nil {
		t.Fatalf("SubBIRR failed: %v", err)
	}
	if account.BIRR.Cmp(big.NewInt(50)) != 0 {
		t.Fatal("BIRR balance incorrect after subtraction")
	}

	account.AddBIRR(big.NewInt(25))
	if account.BIRR.Cmp(big.NewInt(75)) != 0 {
		t.Fatal("BIRR balance incorrect after addition")
	}
}

func TestNewStateDB(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	if stateDB == nil {
		t.Fatal("stateDB is nil")
	}
	if stateDB.Accounts == nil {
		t.Fatal("accounts map is nil")
	}
	if stateDB.Roles == nil {
		t.Fatal("roles map is nil")
	}
	if stateDB.Trie == nil {
		t.Fatal("trie is nil")
	}
}

func TestStateDBGetOrCreateAccount(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	// Create account
	account1 := stateDB.GetOrCreateAccount(addr)
	if account1 == nil {
		t.Fatal("account is nil")
	}

	// Retrieve same account
	account2 := stateDB.GetOrCreateAccount(addr)
	if account1 != account2 {
		t.Fatal("should return same account instance")
	}
}

func TestStateDBSetBalance(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	err = stateDB.SetBalance(addr, big.NewInt(100))
	if err != nil {
		t.Fatalf("SetBalance failed: %v", err)
	}

	balance, err := stateDB.GetBalance(addr)
	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}
	if balance.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("balance mismatch: got %v, want 100", balance)
	}
}

func TestStateDBTransferETBr(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr1, addr2 [20]byte
	addr1[0] = 1
	addr2[0] = 2

	// Set initial balance
	stateDB.SetBalance(addr1, big.NewInt(100))

	// Transfer
	err = stateDB.TransferETBr(addr1, addr2, big.NewInt(50))
	if err != nil {
		t.Fatalf("TransferETBr failed: %v", err)
	}

	balance1, _ := stateDB.GetBalance(addr1)
	balance2, _ := stateDB.GetBalance(addr2)

	if balance1.Cmp(big.NewInt(50)) != 0 {
		t.Fatalf("addr1 balance mismatch: got %v, want 50", balance1)
	}
	if balance2.Cmp(big.NewInt(50)) != 0 {
		t.Fatalf("addr2 balance mismatch: got %v, want 50", balance2)
	}
}

func TestStateDBRoles(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	if stateDB.HasRole(addr, RoleMinter) {
		t.Fatal("should not have role initially")
	}

	stateDB.AddRole(addr, RoleMinter)
	if !stateDB.HasRole(addr, RoleMinter) {
		t.Fatal("should have role after adding")
	}

	stateDB.RemoveRole(addr, RoleMinter)
	if stateDB.HasRole(addr, RoleMinter) {
		t.Fatal("should not have role after removing")
	}
}

func TestStateDBMintBIRR(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	// Should fail without role
	err = stateDB.MintBIRR(addr, big.NewInt(100))
	if err != ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	// Add role and try again
	stateDB.AddRole(addr, RoleMinter)
	err = stateDB.MintBIRR(addr, big.NewInt(100))
	if err != nil {
		t.Fatalf("MintBIRR failed: %v", err)
	}

	balance, _ := stateDB.GetBIRRBalance(addr)
	if balance.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("BIRR balance mismatch: got %v, want 100", balance)
	}
}

func TestStateDBSnapshot(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	stateDB.SetBalance(addr, big.NewInt(100))
	snapshot := stateDB.Snapshot()

	stateDB.SetBalance(addr, big.NewInt(200))
	balance, _ := stateDB.GetBalance(addr)
	if balance.Cmp(big.NewInt(200)) != 0 {
		t.Fatal("balance should be 200")
	}

	stateDB.RevertToSnapshot(snapshot)
	balance, _ = stateDB.GetBalance(addr)
	if balance.Cmp(big.NewInt(100)) != 0 {
		t.Fatal("balance should be reverted to 100")
	}
}

func TestStateDBComputeRoot(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := NewStateDB(db)
	var addr [20]byte

	stateDB.SetBalance(addr, big.NewInt(100))
	root := stateDB.ComputeRoot()

	if len(root) != 32 {
		t.Fatalf("root hash length: got %d, want 32", len(root))
	}
}

func TestAddressConversions(t *testing.T) {
	var addr [20]byte
	for i := 0; i < 20; i++ {
		addr[i] = byte(i)
	}

	// Address to bytes
	bytes := AddressToBytes(addr)
	if len(bytes) != 20 {
		t.Fatalf("bytes length: got %d, want 20", len(bytes))
	}

	// Bytes to address
	addr2 := BytesToAddress(bytes)
	if !EqualAddresses(addr, addr2) {
		t.Fatal("addresses should be equal")
	}

	// Address to hex
	hex := AddressToHex(addr)
	if len(hex) != 42 { // 0x + 40 hex chars
		t.Fatalf("hex length: got %d, want 42", len(hex))
	}

	// Hex to address
	addr3, err := HexToAddress(hex)
	if err != nil {
		t.Fatalf("HexToAddress failed: %v", err)
	}
	if !EqualAddresses(addr, addr3) {
		t.Fatal("addresses should be equal after hex conversion")
	}
}
