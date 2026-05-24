package consensus

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"
	"ethiopia-chain/crypto"
)

var (
	ErrInvalidVoteSignature = errors.New("invalid vote signature")
	ErrInvalidVoteRound     = errors.New("invalid vote round")
	ErrInvalidVotePhase     = errors.New("invalid vote phase")
)

// NewVote creates a new vote
func NewVote(round uint64, phase Phase, blockHash []byte, validatorID string, privKey *ecdsa.PrivateKey) (*Vote, error) {
	vote := &Vote{
		Round:      round,
		Phase:      phase,
		BlockHash:  blockHash,
		ValidatorID: validatorID,
		Signature:  nil,
		Timestamp:  time.Now().Unix(),
	}

	// Sign the vote
	signature, err := signVote(vote, privKey)
	if err != nil {
		return nil, err
	}

	vote.Signature = signature
	return vote, nil
}

// signVote signs a vote
func signVote(vote *Vote, privKey *ecdsa.PrivateKey) ([]byte, error) {
	data, err := json.Marshal(struct {
		Round     uint64
		Phase     Phase
		BlockHash []byte
		Timestamp int64
	}{vote.Round, vote.Phase, vote.BlockHash, vote.Timestamp})

	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(data)
	return crypto.Sign(privKey, hash[:])
}

// VerifyVote verifies a vote's signature
func VerifyVote(vote *Vote, pubKey *ecdsa.PublicKey) bool {
	if len(vote.Signature) == 0 {
		return false
	}

	data, err := json.Marshal(struct {
		Round     uint64
		Phase     Phase
		BlockHash []byte
		Timestamp int64
	}{vote.Round, vote.Phase, vote.BlockHash, vote.Timestamp})

	if err != nil {
		return false
	}

	hash := sha256.Sum256(data)
	return crypto.Verify(pubKey, hash[:], vote.Signature)
}

// Validate validates a vote
func (v *Vote) Validate() error {
	if v.Round == 0 {
		return ErrInvalidVoteRound
	}

	if v.Phase < PhasePropose || v.Phase > PhaseCommit {
		return ErrInvalidVotePhase
	}

	if len(v.BlockHash) != 32 {
		return errors.New("invalid block hash length")
	}

	if v.ValidatorID == "" {
		return errors.New("invalid validator ID")
	}

	if len(v.Signature) != 64 {
		return ErrInvalidVoteSignature
	}

	return nil
}

// Serialize serializes a vote to bytes
func (v *Vote) Serialize() ([]byte, error) {
	return json.Marshal(v)
}

// DeserializeVote deserializes a vote from bytes
func DeserializeVote(data []byte) (*Vote, error) {
	var vote Vote
	err := json.Unmarshal(data, &vote)
	if err != nil {
		return nil, err
	}
	return &vote, nil
}

// Equals checks if two votes are equal
func (v *Vote) Equals(other *Vote) bool {
	if v == nil || other == nil {
		return false
	}

	return v.Round == other.Round &&
		v.Phase == other.Phase &&
		bytes.Equal(v.BlockHash, other.BlockHash) &&
		v.ValidatorID == other.ValidatorID
}

// IsPrevote checks if the vote is a prevote
func (v *Vote) IsPrevote() bool {
	return v.Phase == PhasePrevote
}

// IsPrecommit checks if the vote is a precommit
func (v *Vote) IsPrecommit() bool {
	return v.Phase == PhasePrecommit
}

// IsCommit checks if the vote is a commit
func (v *Vote) IsCommit() bool {
	return v.Phase == PhaseCommit
}

// VoteSet represents a collection of votes
type VoteSet struct {
	votes map[string]*Vote
}

// NewVoteSet creates a new vote set
func NewVoteSet() *VoteSet {
	return &VoteSet{
		votes: make(map[string]*Vote),
	}
}

// Add adds a vote to the set
func (vs *VoteSet) Add(vote *Vote) error {
	if err := vote.Validate(); err != nil {
		return err
	}

	vs.votes[vote.ValidatorID] = vote
	return nil
}

// Get retrieves a vote by validator ID
func (vs *VoteSet) Get(validatorID string) (*Vote, bool) {
	vote, exists := vs.votes[validatorID]
	return vote, exists
}

// Has checks if a vote exists for a validator
func (vs *VoteSet) Has(validatorID string) bool {
	_, exists := vs.votes[validatorID]
	return exists
}

// Size returns the number of votes
func (vs *VoteSet) Size() int {
	return len(vs.votes)
}

// Clear clears all votes
func (vs *VoteSet) Clear() {
	vs.votes = make(map[string]*Vote)
}

// GetAll returns all votes
func (vs *VoteSet) GetAll() []*Vote {
	votes := make([]*Vote, 0, len(vs.votes))
	for _, vote := range vs.votes {
		votes = append(votes, vote)
	}
	return votes
}

// CountVotesByPhase counts votes by phase
func (vs *VoteSet) CountVotesByPhase(phase Phase) int {
	count := 0
	for _, vote := range vs.votes {
		if vote.Phase == phase {
			count++
		}
	}
	return count
}

// CountVotesByBlockHash counts votes for a specific block hash
func (vs *VoteSet) CountVotesByBlockHash(blockHash []byte) int {
	count := 0
	for _, vote := range vs.votes {
		if bytes.Equal(vote.BlockHash, blockHash) {
			count++
		}
	}
	return count
}
