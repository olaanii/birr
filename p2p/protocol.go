package p2p

import (
	"encoding/binary"
	"encoding/json"
	"errors"
)

var (
	ErrInvalidMessage = errors.New("invalid message")
)

// MsgType represents a P2P message type
type MsgType uint8

const (
	MSG_NEW_BLOCK  MsgType = 1
	MSG_NEW_TX     MsgType = 2
	MSG_VOTE       MsgType = 3
	MSG_PEER_LIST  MsgType = 4
	MSG_SYNC_REQ   MsgType = 5
	MSG_SYNC_RESP  MsgType = 6
	MSG_PING       MsgType = 7
	MSG_PONG       MsgType = 8
	MSG_HELLO      MsgType = 9
	MSG_DISCONNECT MsgType = 10
)

// Message represents a P2P message
type Message struct {
	Type    MsgType
	Payload []byte
}

// NewMessage creates a new message
func NewMessage(msgType MsgType, payload []byte) *Message {
	return &Message{
		Type:    msgType,
		Payload: payload,
	}
}

// Serialize serializes a message to bytes
func (m *Message) Serialize() ([]byte, error) {
	// Format: [type(1)][payload_len(4)][payload...]
	data := make([]byte, 1+4+len(m.Payload))
	data[0] = byte(m.Type)
	binary.BigEndian.PutUint32(data[1:5], uint32(len(m.Payload)))
	copy(data[5:], m.Payload)
	return data, nil
}

// DeserializeMessage deserializes a message from bytes
func DeserializeMessage(data []byte) (*Message, error) {
	if len(data) < 5 {
		return nil, ErrInvalidMessage
	}

	msgType := MsgType(data[0])
	payloadLen := binary.BigEndian.Uint32(data[1:5])

	if len(data) < 5+int(payloadLen) {
		return nil, errors.New("invalid message")
	}

	payload := data[5 : 5+payloadLen]

	return &Message{
		Type:    msgType,
		Payload: payload,
	}, nil
}

// NewBlockMessage creates a new block message
func NewBlockMessage(blockData []byte) *Message {
	return NewMessage(MSG_NEW_BLOCK, blockData)
}

// NewTxMessage creates a new transaction message
func NewTxMessage(txData []byte) *Message {
	return NewMessage(MSG_NEW_TX, txData)
}

// NewVoteMessage creates a new vote message
func NewVoteMessage(voteData []byte) *Message {
	return NewMessage(MSG_VOTE, voteData)
}

// NewPeerListMessage creates a peer list message
func NewPeerListMessage(peers []PeerInfo) (*Message, error) {
	data, err := json.Marshal(peers)
	if err != nil {
		return nil, err
	}
	return NewMessage(MSG_PEER_LIST, data), nil
}

// NewSyncRequestMessage creates a sync request message
func NewSyncRequestMessage(fromHeight uint64) *Message {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, fromHeight)
	return NewMessage(MSG_SYNC_REQ, data)
}

// NewSyncResponseMessage creates a sync response message
func NewSyncResponseMessage(blockData []byte) *Message {
	return NewMessage(MSG_SYNC_RESP, blockData)
}

// NewPingMessage creates a ping message
func NewPingMessage() *Message {
	return NewMessage(MSG_PING, []byte{})
}

// NewPongMessage creates a pong message
func NewPongMessage() *Message {
	return NewMessage(MSG_PONG, []byte{})
}

// NewHelloMessage creates a hello message
func NewHelloMessage(nodeID string, port uint16) (*Message, error) {
	hello := struct {
		NodeID string
		Port   uint16
	}{
		NodeID: nodeID,
		Port:   port,
	}
	data, err := json.Marshal(hello)
	if err != nil {
		return nil, err
	}
	return NewMessage(MSG_HELLO, data), nil
}

// PeerInfo represents peer information
type PeerInfo struct {
	ID      string
	Address string
	Port    uint16
	Height  uint64
}

// HelloMessage represents a hello message payload
type HelloMessage struct {
	NodeID string
	Port   uint16
}
