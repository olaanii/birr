package p2p

import (
	"sync"
)

// Sync manages blockchain synchronization
type Sync struct {
	node        *Node
	syncing     bool
	targetHeight uint64
	currentHeight uint64
	mu          sync.RWMutex
}

// NewSync creates a new sync manager
func NewSync(node *Node) *Sync {
	return &Sync{
		node: node,
		syncing: false,
	}
}

// StartSync starts blockchain synchronization
func (s *Sync) StartSync(targetHeight uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.syncing {
		return
	}

	s.syncing = true
	s.targetHeight = targetHeight

	go s.syncLoop()
}

// StopSync stops blockchain synchronization
func (s *Sync) StopSync() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.syncing = false
}

// syncLoop runs the synchronization loop
func (s *Sync) syncLoop() {
	for {
		s.mu.RLock()
		syncing := s.syncing
		currentHeight := s.currentHeight
		targetHeight := s.targetHeight
		s.mu.RUnlock()

		if !syncing {
			break
		}

		if currentHeight >= targetHeight {
			s.StopSync()
			break
		}

		// Request blocks from current height
		s.node.RequestSync(currentHeight + 1)

		// Wait for blocks to arrive
		// In production, implement proper waiting mechanism
	}
}

// UpdateHeight updates the current sync height
func (s *Sync) UpdateHeight(height uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentHeight = height
}

// IsSyncing checks if sync is in progress
func (s *Sync) IsSyncing() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.syncing
}

// GetProgress returns sync progress
func (s *Sync) GetProgress() (current, target uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.currentHeight, s.targetHeight
}
