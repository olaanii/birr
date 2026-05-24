package p2p

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"
)

var (
	ErrPeerDisconnected = errors.New("peer disconnected")
	ErrPeerTimeout      = errors.New("peer timeout")
)

// Peer represents a connected peer
type Peer struct {
	ID       string
	Addr     string
	Port     uint16
	conn     net.Conn
	outgoing chan *Message
	closed   bool
	mu       sync.RWMutex
}

// NewPeer creates a new peer
func NewPeer(id string, addr string, port uint16, conn net.Conn) *Peer {
	return &Peer{
		ID:       id,
		Addr:     addr,
		Port:     port,
		conn:     conn,
		outgoing: make(chan *Message, 100),
		closed:   false,
	}
}

// Send sends a message to the peer
func (p *Peer) Send(msg *Message) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		return ErrPeerDisconnected
	}

	select {
	case p.outgoing <- msg:
		return nil
	default:
		return errors.New("send buffer full")
	}
}

// Start starts the peer's message handlers
func (p *Peer) Start(handler func(*Peer, *Message)) {
	// Start outgoing message writer
	go p.writeLoop()

	// Start incoming message reader
	go p.readLoop(handler)
}

// writeLoop writes messages to the peer
func (p *Peer) writeLoop() {
	for msg := range p.outgoing {
		data, err := msg.Serialize()
		if err != nil {
			continue
		}

		p.mu.RLock()
		conn := p.conn
		p.mu.RUnlock()

		if conn == nil {
			return
		}

		_, err = conn.Write(data)
		if err != nil {
			p.Close()
			return
		}
	}
}

// readLoop reads messages from the peer
func (p *Peer) readLoop(handler func(*Peer, *Message)) {
	reader := bufio.NewReader(p.conn)

	for {
		p.mu.RLock()
		conn := p.conn
		p.mu.RUnlock()

		if conn == nil {
			return
		}

		// Read message type
		typeByte, err := reader.ReadByte()
		if err != nil {
			p.Close()
			return
		}

		// Read payload length
		lenBytes := make([]byte, 4)
		_, err = reader.Read(lenBytes)
		if err != nil {
			p.Close()
			return
		}

		payloadLen := int(lenBytes[0])<<24 | int(lenBytes[1])<<16 | int(lenBytes[2])<<8 | int(lenBytes[3])

		// Read payload
		payload := make([]byte, payloadLen)
		_, err = reader.Read(payload)
		if err != nil {
			p.Close()
			return
		}

		msg := &Message{
			Type:    MsgType(typeByte),
			Payload: payload,
		}

		handler(p, msg)
	}
}

// Close closes the peer connection
func (p *Peer) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}

	p.closed = true
	close(p.outgoing)

	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}
}

// IsClosed checks if the peer is closed
func (p *Peer) IsClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.closed
}

// RemoteAddr returns the remote address
func (p *Peer) RemoteAddr() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.conn != nil {
		return p.conn.RemoteAddr().String()
	}
	return p.Addr
}

// LocalAddr returns the local address
func (p *Peer) LocalAddr() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.conn != nil {
		return p.conn.LocalAddr().String()
	}
	return ""
}

// GetInfo returns peer information
func (p *Peer) GetInfo() PeerInfo {
	return PeerInfo{
		ID:      p.ID,
		Address: p.Addr,
		Port:    p.Port,
	}
}

// Ping sends a ping message
func (p *Peer) Ping() error {
	msg := NewPingMessage()
	return p.Send(msg)
}

// Pong sends a pong message
func (p *Peer) Pong() error {
	msg := NewPongMessage()
	return p.Send(msg)
}

// SendHello sends a hello message
func (p *Peer) SendHello(nodeID string, port uint16) error {
	msg, err := NewHelloMessage(nodeID, port)
	if err != nil {
		return err
	}
	return p.Send(msg)
}

// SendBlock sends a block message
func (p *Peer) SendBlock(blockData []byte) error {
	msg := NewBlockMessage(blockData)
	return p.Send(msg)
}

// SendTx sends a transaction message
func (p *Peer) SendTx(txData []byte) error {
	msg := NewTxMessage(txData)
	return p.Send(msg)
}

// SendVote sends a vote message
func (p *Peer) SendVote(voteData []byte) error {
	msg := NewVoteMessage(voteData)
	return p.Send(msg)
}

// SendPeerList sends a peer list message
func (p *Peer) SendPeerList(peers []PeerInfo) error {
	msg, err := NewPeerListMessage(peers)
	if err != nil {
		return err
	}
	return p.Send(msg)
}

// SendSyncRequest sends a sync request message
func (p *Peer) SendSyncRequest(fromHeight uint64) error {
	msg := NewSyncRequestMessage(fromHeight)
	return p.Send(msg)
}

// SendSyncResponse sends a sync response message
func (p *Peer) SendSyncResponse(blockData []byte) error {
	msg := NewSyncResponseMessage(blockData)
	return p.Send(msg)
}

// SetReadDeadline sets the read deadline
func (p *Peer) SetReadDeadline(deadline time.Time) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.conn == nil {
		return ErrPeerDisconnected
	}

	return p.conn.SetReadDeadline(deadline)
}

// SetWriteDeadline sets the write deadline
func (p *Peer) SetWriteDeadline(deadline time.Time) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.conn == nil {
		return ErrPeerDisconnected
	}

	return p.conn.SetWriteDeadline(deadline)
}

// GetPeerInfoFromHello parses a hello message
func GetPeerInfoFromHello(payload []byte) (string, uint16, error) {
	var hello HelloMessage
	err := json.Unmarshal(payload, &hello)
	if err != nil {
		return "", 0, err
	}
	return hello.NodeID, hello.Port, nil
}
