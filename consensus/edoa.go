package consensus

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"ethiopia-chain/core"
	"ethiopia-chain/crypto"
	"sync"
	"time"
)

var (
	ErrNotProposer     = errors.New("not the proposer for this round")
	ErrInvalidVote     = errors.New("invalid vote")
	ErrConsensusFailed = errors.New("consensus failed")
	ErrRoundTimeout    = errors.New("round timeout")
)

// Phase represents the consensus phase
type Phase int

const (
	PhasePropose Phase = iota
	PhasePrevote
	PhasePrecommit
	PhaseCommit
)

func (p Phase) String() string {
	switch p {
	case PhasePropose:
		return "PROPOSE"
	case PhasePrevote:
		return "PREVOTE"
	case PhasePrecommit:
		return "PRECOMMIT"
	case PhaseCommit:
		return "COMMIT"
	default:
		return "UNKNOWN"
	}
}

// Vote represents a consensus vote
type Vote struct {
	Round       uint64
	Phase       Phase
	BlockHash   []byte
	ValidatorID string
	Signature   []byte
	Timestamp   int64
}

// ConsensusEngine implements the Ethiopian Delegated Proof of Authority consensus
type ConsensusEngine struct {
	Round        uint64
	Phase        Phase
	Votes        map[string][]Vote
	Threshold    float64 // 0.67 (2/3 majority)
	ValidatorSet *ValidatorSet
	mu           sync.RWMutex
	timeout      time.Duration
	currentBlock *core.Block
}

// NewConsensusEngine creates a new consensus engine
func NewConsensusEngine(validatorSet *ValidatorSet, threshold float64) *ConsensusEngine {
	return &ConsensusEngine{
		Round:        0,
		Phase:        PhasePropose,
		Votes:        make(map[string][]Vote),
		Threshold:    threshold,
		ValidatorSet: validatorSet,
		timeout:      5 * time.Second,
		currentBlock: nil,
	}
}

// ProposeBlock proposes a new block (only the scheduled proposer can propose)
func (c *ConsensusEngine) ProposeBlock(validator *ecdsa.PrivateKey, block *core.Block) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if this validator is the proposer for this round
	proposer := c.ValidatorSet.GetProposer(c.Round)
	if proposer == nil {
		return ErrNotProposer
	}

	// Verify the validator matches the proposer
	proposerAddr := crypto.PubKeyToAddress(&validator.PublicKey)
	expectedAddr := crypto.PubKeyToAddress(proposer.PubKey)
	if !bytes.Equal(proposerAddr[:], expectedAddr[:]) {
		return ErrNotProposer
	}

	// Sign the block
	if err := block.Sign(validator); err != nil {
		return err
	}

	c.currentBlock = block
	c.Phase = PhasePrevote
	return nil
}

// AddVote adds a vote to the consensus
func (c *ConsensusEngine) AddVote(vote Vote) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Verify vote signature
	validator := c.ValidatorSet.GetValidator(vote.ValidatorID)
	if validator == nil {
		return ErrInvalidVote
	}

	hash := vote.BlockHash
	if !crypto.Verify(validator.PubKey, hash, vote.Signature) {
		return ErrInvalidVote
	}

	// Add vote
	c.Votes[vote.ValidatorID] = append(c.Votes[vote.ValidatorID], vote)

	// Check if we have enough votes to advance
	if c.checkThreshold(vote.Phase, vote.BlockHash) {
		c.advancePhase(vote.Phase)
	}

	return nil
}

// checkThreshold checks if we have enough votes for a phase
func (c *ConsensusEngine) checkThreshold(phase Phase, blockHash []byte) bool {
	totalWeight := c.ValidatorSet.GetTotalWeight()
	approveWeight := 0

	for _, votes := range c.Votes {
		for _, vote := range votes {
			if vote.Phase == phase && bytes.Equal(vote.BlockHash, blockHash) {
				validator := c.ValidatorSet.GetValidator(vote.ValidatorID)
				if validator != nil {
					approveWeight += validator.Weight
				}
			}
		}
	}

	return float64(approveWeight)/float64(totalWeight) >= c.Threshold
}

// advancePhase advances to the next consensus phase
func (c *ConsensusEngine) advancePhase(currentPhase Phase) {
	switch currentPhase {
	case PhasePrevote:
		c.Phase = PhasePrecommit
	case PhasePrecommit:
		c.Phase = PhaseCommit
	case PhaseCommit:
		c.Phase = PhasePropose
		c.Round++
		c.Votes = make(map[string][]Vote) // Clear votes for new round
	}
}

// CollectVotes collects votes for a specific block hash
func (c *ConsensusEngine) CollectVotes(blockHash []byte) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	totalWeight := c.ValidatorSet.GetTotalWeight()
	approveWeight := 0

	for _, votes := range c.Votes {
		for _, vote := range votes {
			if bytes.Equal(vote.BlockHash, blockHash) && vote.Phase == PhasePrecommit {
				validator := c.ValidatorSet.GetValidator(vote.ValidatorID)
				if validator != nil {
					approveWeight += validator.Weight
				}
			}
		}
	}

	return float64(approveWeight)/float64(totalWeight) >= c.Threshold
}

// IsProposer checks if a validator is the proposer for the current round
func (c *ConsensusEngine) IsProposer(validatorID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	proposer := c.ValidatorSet.GetProposer(c.Round)
	return proposer != nil && proposer.ID == validatorID
}

// GetPhase returns the current consensus phase
func (c *ConsensusEngine) GetPhase() Phase {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Phase
}

// GetRound returns the current consensus round
func (c *ConsensusEngine) GetRound() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Round
}

// GetCurrentBlock returns the current block being proposed
func (c *ConsensusEngine) GetCurrentBlock() *core.Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.currentBlock
}

// Reset resets the consensus engine for a new round
func (c *ConsensusEngine) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Round = 0
	c.Phase = PhasePropose
	c.Votes = make(map[string][]Vote)
	c.currentBlock = nil
}

// StartRound starts a new consensus round
func (c *ConsensusEngine) StartRound(round uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Round = round
	c.Phase = PhasePropose
	c.Votes = make(map[string][]Vote)
	c.currentBlock = nil
}

// Timeout advances the round after a timeout
func (c *ConsensusEngine) Timeout() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Round++
	c.Phase = PhasePropose
	c.Votes = make(map[string][]Vote)
	c.currentBlock = nil
}

// HandleVote handles a vote message (for p2p.VoteHandler interface)
func (c *ConsensusEngine) HandleVote(voteData []byte) error {
	var vote Vote
	err := json.Unmarshal(voteData, &vote)
	if err != nil {
		return err
	}
	return c.AddVote(vote)
}

// SetTimeout sets the timeout duration
func (c *ConsensusEngine) SetTimeout(duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.timeout = duration
}

// GetTimeout returns the timeout duration
func (c *ConsensusEngine) GetTimeout() time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.timeout
}
