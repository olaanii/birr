package p2p

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"ethiopia-chain/crypto"
	"fmt"
	"net"
	"strconv"
	"sync"
)

var (
	ErrNodeRunning       = errors.New("node is already running")
	ErrNodeNotRunning    = errors.New("node is not running")
	ErrPeerAlreadyExists = errors.New("peer already exists")
)

// Node represents a P2P node
type Node struct {
	ID          string
	Addr        string
	Port        uint16
	Peers       map[string]*Peer
	Whitelist   *Whitelist
	listener    net.Listener
	mu          sync.RWMutex
	running     bool
	privKey     *ecdsa.PrivateKey
	blockchain  BlockchainHandler
	txHandler   TxHandler
	voteHandler VoteHandler
}

// BlockchainHandler handles blockchain-related messages
type BlockchainHandler interface {
	HandleBlock(blockData []byte) error
	GetBlock(height uint64) ([]byte, error)
	GetHeight() uint64
}

// TxHandler handles transaction messages
type TxHandler interface {
	HandleTransaction(txData []byte) error
}

// VoteHandler handles vote messages
type VoteHandler interface {
	HandleVote(voteData []byte) error
}

// BlockchainAdapter adapts core.Blockchain to p2p.BlockchainHandler
type BlockchainAdapter struct {
	blockchain interface{}
}

func NewBlockchainAdapter(blockchain interface{}) *BlockchainAdapter {
	return &BlockchainAdapter{blockchain: blockchain}
}

func (ba *BlockchainAdapter) HandleBlock(blockData []byte) error {
	// Implementation would deserialize and add block
	return nil
}

func (ba *BlockchainAdapter) GetBlock(height uint64) ([]byte, error) {
	// Implementation would serialize block
	return nil, nil
}

func (ba *BlockchainAdapter) GetHeight() uint64 {
	// Implementation would get height
	return 0
}

// NewNode creates a new P2P node
func NewNode(addr string, port uint16, privKey *ecdsa.PrivateKey) (*Node, error) {
	nodeID := generateNodeID(privKey)

	return &Node{
		ID:        nodeID,
		Addr:      addr,
		Port:      port,
		Peers:     make(map[string]*Peer),
		Whitelist: NewWhitelist(),
		privKey:   privKey,
		running:   false,
	}, nil
}

// generateNodeID generates a node ID from a private key
func generateNodeID(privKey *ecdsa.PrivateKey) string {
	if privKey == nil {
		// Generate random ID if no private key
		randomBytes := make([]byte, 32)
		for i := range randomBytes {
			randomBytes[i] = byte(i)
		}
		return hex.EncodeToString(randomBytes)
	}

	pubKeyBytes := crypto.PubKeyToHex(&privKey.PublicKey)
	hash := sha256.Sum256([]byte(pubKeyBytes))
	return hex.EncodeToString(hash[:])
}

// Start starts the P2P node
func (n *Node) Start() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.running {
		return ErrNodeRunning
	}

	addr := net.JoinHostPort(n.Addr, strconv.Itoa(int(n.Port)))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	n.listener = listener
	n.running = true

	// Start accepting connections
	go n.acceptLoop()

	return nil
}

// Stop stops the P2P node
func (n *Node) Stop() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if !n.running {
		return ErrNodeNotRunning
	}

	n.running = false

	// Close all peers
	for _, peer := range n.Peers {
		peer.Close()
	}

	// Close listener
	if n.listener != nil {
		n.listener.Close()
	}

	return nil
}

// acceptLoop accepts incoming connections
func (n *Node) acceptLoop() {
	for {
		conn, err := n.listener.Accept()
		if err != nil {
			if n.running {
				continue
			}
			return
		}

		// Check whitelist
		remoteAddr := conn.RemoteAddr().String()
		host, _, err := net.SplitHostPort(remoteAddr)
		if err != nil {
			host = remoteAddr
		}

		if !n.Whitelist.IsAllowed(host) {
			conn.Close()
			continue
		}

		// Create peer
		peer := NewPeer("", host, 0, conn)
		peer.Start(n.handleMessage)

		// Wait for hello message to get peer ID
		// For now, use remote address as ID
		peer.ID = remoteAddr

		n.mu.Lock()
		n.Peers[peer.ID] = peer
		n.mu.Unlock()
	}
}

// Connect connects to a peer
func (n *Node) Connect(addr string, port uint16) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	peerID := net.JoinHostPort(addr, strconv.Itoa(int(port)))
	if _, exists := n.Peers[peerID]; exists {
		return ErrPeerAlreadyExists
	}

	conn, err := net.Dial("tcp", net.JoinHostPort(addr, strconv.Itoa(int(port))))
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", peerID, err)
	}

	peer := NewPeer(peerID, addr, port, conn)
	peer.Start(n.handleMessage)

	// Send hello
	peer.SendHello(n.ID, n.Port)

	n.Peers[peerID] = peer

	return nil
}

// Disconnect disconnects from a peer
func (n *Node) Disconnect(peerID string) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	peer, exists := n.Peers[peerID]
	if !exists {
		return errors.New("peer not found")
	}

	peer.Close()
	delete(n.Peers, peerID)

	return nil
}

// Broadcast broadcasts a message to all peers
func (n *Node) Broadcast(msg *Message) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	for _, peer := range n.Peers {
		peer.Send(msg)
	}
}

// GetPeers returns all connected peers
func (n *Node) GetPeers() []*Peer {
	n.mu.RLock()
	defer n.mu.RUnlock()

	peers := make([]*Peer, 0, len(n.Peers))
	for _, peer := range n.Peers {
		peers = append(peers, peer)
	}
	return peers
}

// GetPeerCount returns the number of connected peers
func (n *Node) GetPeerCount() int {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return len(n.Peers)
}

// handleMessage handles incoming messages from peers
func (n *Node) handleMessage(peer *Peer, msg *Message) {
	switch msg.Type {
	case MSG_NEW_BLOCK:
		if n.blockchain != nil {
			n.blockchain.HandleBlock(msg.Payload)
		}
	case MSG_NEW_TX:
		if n.txHandler != nil {
			n.txHandler.HandleTransaction(msg.Payload)
		}
	case MSG_VOTE:
		if n.voteHandler != nil {
			n.voteHandler.HandleVote(msg.Payload)
		}
	case MSG_PEER_LIST:
		n.handlePeerList(msg.Payload)
	case MSG_SYNC_REQ:
		n.handleSyncRequest(peer, msg.Payload)
	case MSG_SYNC_RESP:
		if n.blockchain != nil {
			n.blockchain.HandleBlock(msg.Payload)
		}
	case MSG_PING:
		peer.Pong()
	case MSG_PONG:
		// Handle pong (keepalive)
	case MSG_HELLO:
		n.handleHello(peer, msg.Payload)
	case MSG_DISCONNECT:
		n.Disconnect(peer.ID)
	}
}

// handleHello handles a hello message
func (n *Node) handleHello(peer *Peer, payload []byte) {
	nodeID, port, err := GetPeerInfoFromHello(payload)
	if err != nil {
		return
	}

	n.mu.Lock()
	peer.ID = nodeID
	peer.Port = port
	n.mu.Unlock()
}

// handlePeerList handles a peer list message
func (n *Node) handlePeerList(payload []byte) {
	var peers []PeerInfo
	err := json.Unmarshal(payload, &peers)
	if err != nil {
		return
	}

	for _, peerInfo := range peers {
		if peerInfo.ID != n.ID {
			n.Connect(peerInfo.Address, peerInfo.Port)
		}
	}
}

// handleSyncRequest handles a sync request
func (n *Node) handleSyncRequest(peer *Peer, payload []byte) {
	if n.blockchain == nil {
		return
	}

	fromHeight := uint64(0)
	if len(payload) == 8 {
		fromHeight = uint64(payload[0])<<56 | uint64(payload[1])<<48 | uint64(payload[2])<<40 | uint64(payload[3])<<32 |
			uint64(payload[4])<<24 | uint64(payload[5])<<16 | uint64(payload[6])<<8 | uint64(payload[7])
	}

	currentHeight := n.blockchain.GetHeight()
	for height := fromHeight; height <= currentHeight; height++ {
		blockData, err := n.blockchain.GetBlock(height)
		if err != nil {
			continue
		}
		peer.SendSyncResponse(blockData)
	}
}

// SetBlockchainHandler sets the blockchain handler
func (n *Node) SetBlockchainHandler(handler BlockchainHandler) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.blockchain = handler
}

// SetTxHandler sets the transaction handler
func (n *Node) SetTxHandler(handler TxHandler) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.txHandler = handler
}

// SetVoteHandler sets the vote handler
func (n *Node) SetVoteHandler(handler VoteHandler) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.voteHandler = handler
}

// BroadcastBlock broadcasts a block to all peers
func (n *Node) BroadcastBlock(blockData []byte) {
	msg := NewBlockMessage(blockData)
	n.Broadcast(msg)
}

// BroadcastTx broadcasts a transaction to all peers
func (n *Node) BroadcastTx(txData []byte) {
	msg := NewTxMessage(txData)
	n.Broadcast(msg)
}

// BroadcastVote broadcasts a vote to all peers
func (n *Node) BroadcastVote(voteData []byte) {
	msg := NewVoteMessage(voteData)
	n.Broadcast(msg)
}

// RequestSync requests blockchain sync from peers
func (n *Node) RequestSync(fromHeight uint64) {
	msg := NewSyncRequestMessage(fromHeight)
	n.Broadcast(msg)
}

// IsRunning checks if the node is running
func (n *Node) IsRunning() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.running
}

// GetID returns the node ID
func (n *Node) GetID() string {
	return n.ID
}

// GetAddr returns the node address
func (n *Node) GetAddr() string {
	return n.Addr
}

// GetPort returns the node port
func (n *Node) GetPort() uint16 {
	return n.Port
}
