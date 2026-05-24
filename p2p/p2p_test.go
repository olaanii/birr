package p2p

import (
	"testing"
)

func TestNewWhitelist(t *testing.T) {
	wl := NewWhitelist()
	if wl == nil {
		t.Fatal("whitelist is nil")
	}
	if wl.Size() != 0 {
		t.Fatal("whitelist should be empty")
	}
}

func TestWhitelistAddRemove(t *testing.T) {
	wl := NewWhitelist()

	wl.AddIP("192.168.1.1")
	if !wl.IsAllowed("192.168.1.1") {
		t.Fatal("IP should be allowed")
	}

	wl.RemoveIP("192.168.1.1")
	if wl.IsAllowed("192.168.1.1") {
		t.Fatal("IP should not be allowed after removal")
	}
}

func TestWhitelistCIDR(t *testing.T) {
	wl := NewWhitelist()

	err := wl.AddCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("failed to add CIDR: %v", err)
	}

	if !wl.IsAllowed("192.168.1.100") {
		t.Fatal("IP in CIDR range should be allowed")
	}

	if wl.IsAllowed("10.0.0.1") {
		t.Fatal("IP outside CIDR range should not be allowed")
	}
}

func TestNewMessage(t *testing.T) {
	msg := NewMessage(MSG_NEW_BLOCK, []byte("test"))
	if msg.Type != MSG_NEW_BLOCK {
		t.Fatalf("message type: got %d, want %d", msg.Type, MSG_NEW_BLOCK)
	}
	if string(msg.Payload) != "test" {
		t.Fatalf("payload: got %s, want test", msg.Payload)
	}
}

func TestMessageSerializeDeserialize(t *testing.T) {
	original := NewMessage(MSG_NEW_TX, []byte("transaction"))

	data, err := original.Serialize()
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	deserialized, err := DeserializeMessage(data)
	if err != nil {
		t.Fatalf("deserialize failed: %v", err)
	}

	if deserialized.Type != original.Type {
		t.Fatalf("type mismatch")
	}
	if string(deserialized.Payload) != string(original.Payload) {
		t.Fatalf("payload mismatch")
	}
}

func TestNewPingMessage(t *testing.T) {
	msg := NewPingMessage()
	if msg.Type != MSG_PING {
		t.Fatalf("message type: got %d, want %d", msg.Type, MSG_PING)
	}
}

func TestNewPongMessage(t *testing.T) {
	msg := NewPongMessage()
	if msg.Type != MSG_PONG {
		t.Fatalf("message type: got %d, want %d", msg.Type, MSG_PONG)
	}
}

func TestNewSyncRequestMessage(t *testing.T) {
	msg := NewSyncRequestMessage(100)
	if msg.Type != MSG_SYNC_REQ {
		t.Fatalf("message type: got %d, want %d", msg.Type, MSG_SYNC_REQ)
	}
}

func TestPeerInfo(t *testing.T) {
	info := PeerInfo{
		ID:      "peer1",
		Address: "192.168.1.1",
		Port:    8080,
		Height:  100,
	}

	if info.ID != "peer1" {
		t.Fatal("ID mismatch")
	}
	if info.Address != "192.168.1.1" {
		t.Fatal("Address mismatch")
	}
	if info.Port != 8080 {
		t.Fatal("Port mismatch")
	}
	if info.Height != 100 {
		t.Fatal("Height mismatch")
	}
}
