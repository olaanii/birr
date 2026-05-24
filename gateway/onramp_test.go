package gateway

import (
	"math/big"
	"testing"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
)

func TestNewOnRampGateway(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	if gateway == nil {
		t.Fatal("gateway is nil")
	}
	if gateway.GetNBERate() != 55.0 {
		t.Fatalf("NBE rate: got %f, want 55.0", gateway.GetNBERate())
	}
}

func TestOnRampGatewaySetNBERate(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	gateway.SetNBERate(60.0)
	if gateway.GetNBERate() != 60.0 {
		t.Fatalf("NBE rate: got %f, want 60.0", gateway.GetNBERate())
	}
}

func TestOnRampGatewayAuthorizedFX(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	gateway.AddAuthorizedFX("operator1")
	if !gateway.IsAuthorized("operator1") {
		t.Fatal("operator1 should be authorized")
	}

	gateway.RemoveAuthorizedFX("operator1")
	if gateway.IsAuthorized("operator1") {
		t.Fatal("operator1 should not be authorized after removal")
	}
}

func TestOnRampGatewayProcessInbound(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	// Add authorized operator
	gateway.AddAuthorizedFX("operator1")

	// Add minter role to gateway (simplified)
	var gatewayAddr [20]byte
	stateDB.AddRole(gatewayAddr, state.RoleMinter)

	// Process inbound
	var recipient [20]byte
	recipient[0] = 0xAB

	err = gateway.ProcessInbound("operator1", 100.0, "USD", recipient)
	if err != nil {
		t.Fatalf("ProcessInbound failed: %v", err)
	}

	// Check balance
	balance, _ := stateDB.GetBIRRBalance(recipient)
	if balance.Cmp(big.NewInt(5500)) != 0 {
		t.Fatalf("balance: got %d, want 5500", balance.Int64())
	}
}

func TestOnRampGatewayUnauthorizedFX(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	var recipient [20]byte
	err = gateway.ProcessInbound("unauthorized", 100.0, "USD", recipient)
	if err != ErrUnauthorizedFX {
		t.Fatalf("expected ErrUnauthorizedFX, got %v", err)
	}
}

func TestOnRampGatewayInvalidCurrency(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	gateway.AddAuthorizedFX("operator1")
	var recipient [20]byte

	err = gateway.ProcessInbound("operator1", 100.0, "BTC", recipient)
	if err != ErrInvalidCurrency {
		t.Fatalf("expected ErrInvalidCurrency, got %v", err)
	}
}

func TestAuditLog(t *testing.T) {
	auditLog := NewAuditLog()

	if auditLog.Size() != 0 {
		t.Fatal("audit log should be empty")
	}

	entry := AuditEntry{
		Timestamp:     1234567890,
		OperatorID:   "operator1",
		ForeignAmount: 100.0,
		Currency:     "USD",
		BIRRAmount:   big.NewInt(5500),
		Recipient:    [20]byte{0xAB},
	}

	auditLog.AddEntry(entry)

	if auditLog.Size() != 1 {
		t.Fatalf("audit log size: got %d, want 1", auditLog.Size())
	}

	entries := auditLog.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("entries length: got %d, want 1", len(entries))
	}
}

func TestAuditLogByOperator(t *testing.T) {
	auditLog := NewAuditLog()

	entry1 := AuditEntry{
		Timestamp:     1234567890,
		OperatorID:   "operator1",
		ForeignAmount: 100.0,
		Currency:     "USD",
		BIRRAmount:   big.NewInt(5500),
		Recipient:    [20]byte{0xAB},
	}

	entry2 := AuditEntry{
		Timestamp:     1234567891,
		OperatorID:   "operator2",
		ForeignAmount: 200.0,
		Currency:     "EUR",
		BIRRAmount:   big.NewInt(11000),
		Recipient:    [20]byte{0xCD},
	}

	auditLog.AddEntry(entry1)
	auditLog.AddEntry(entry2)

	entries := auditLog.GetEntriesByOperator("operator1")
	if len(entries) != 1 {
		t.Fatalf("entries length: got %d, want 1", len(entries))
	}
	if entries[0].OperatorID != "operator1" {
		t.Fatal("wrong operator")
	}
}

func TestAuditLogSerializeDeserialize(t *testing.T) {
	auditLog := NewAuditLog()

	entry := AuditEntry{
		Timestamp:     1234567890,
		OperatorID:   "operator1",
		ForeignAmount: 100.0,
		Currency:     "USD",
		BIRRAmount:   big.NewInt(5500),
		Recipient:    [20]byte{0xAB},
	}

	auditLog.AddEntry(entry)

	data, err := auditLog.Serialize()
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	deserialized, err := DeserializeAuditLog(data)
	if err != nil {
		t.Fatalf("deserialize failed: %v", err)
	}

	if deserialized.Size() != 1 {
		t.Fatalf("size: got %d, want 1", deserialized.Size())
	}
}

func TestOnRampGatewayGetTotalMinted(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	gateway := NewOnRampGateway(stateDB, 55.0)

	gateway.AddAuthorizedFX("operator1")
	var gatewayAddr [20]byte
	stateDB.AddRole(gatewayAddr, state.RoleMinter)

	var recipient [20]byte
	recipient[0] = 0xAB

	gateway.ProcessInbound("operator1", 100.0, "USD", recipient)
	gateway.ProcessInbound("operator1", 50.0, "USD", recipient)

	total := gateway.GetTotalMinted()
	if total.Cmp(big.NewInt(8250)) != 0 {
		t.Fatalf("total minted: got %d, want 8250", total.Int64())
	}
}
