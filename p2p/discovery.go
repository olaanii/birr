package p2p

import (
	"sync"
	"time"
)

// Discovery manages peer discovery
type Discovery struct {
	bootstrapPeers []string
	knownPeers     map[string]PeerInfo
	mu             sync.RWMutex
	node           *Node
}

// NewDiscovery creates a new discovery manager
func NewDiscovery(node *Node, bootstrapPeers []string) *Discovery {
	return &Discovery{
		bootstrapPeers: bootstrapPeers,
		knownPeers:     make(map[string]PeerInfo),
		node:           node,
	}
}

// Start starts the discovery process
func (d *Discovery) Start() {
	// Connect to bootstrap peers
	for _, addr := range d.bootstrapPeers {
		host, port := parseAddress(addr)
		d.node.Connect(host, port)
	}

	// Start periodic peer discovery
	go d.discoveryLoop()
}

// Stop stops the discovery process
func (d *Discovery) Stop() {
	// Stop discovery loop
}

// discoveryLoop runs periodic peer discovery
func (d *Discovery) discoveryLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		d.discoverPeers()
	}
}

// discoverPeers discovers new peers
func (d *Discovery) discoverPeers() {
	peers := d.node.GetPeers()

	// Request peer lists from connected peers
	peerListMsg, err := NewPeerListMessage(d.getPeerInfos())
	if err != nil {
		return
	}

	for _, peer := range peers {
		peer.Send(peerListMsg)
	}
}

// getPeerInfos returns information about known peers
func (d *Discovery) getPeerInfos() []PeerInfo {
	d.mu.RLock()
	defer d.mu.RUnlock()

	infos := make([]PeerInfo, 0, len(d.knownPeers))
	for _, info := range d.knownPeers {
		infos = append(infos, info)
	}
	return infos
}

// AddPeer adds a peer to the known peers list
func (d *Discovery) AddPeer(peerInfo PeerInfo) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.knownPeers[peerInfo.ID] = peerInfo
}

// RemovePeer removes a peer from the known peers list
func (d *Discovery) RemovePeer(peerID string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	delete(d.knownPeers, peerID)
}

// GetKnownPeers returns all known peers
func (d *Discovery) GetKnownPeers() []PeerInfo {
	d.mu.RLock()
	defer d.mu.RUnlock()

	peers := make([]PeerInfo, 0, len(d.knownPeers))
	for _, peer := range d.knownPeers {
		peers = append(peers, peer)
	}
	return peers
}

// parseAddress parses an address string
func parseAddress(addr string) (string, uint16) {
	// Simple parsing - assumes format "host:port"
	// In production, use proper parsing
	return addr, 8080 // Default port
}
