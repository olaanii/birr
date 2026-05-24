package consensus

import (
	"crypto/ecdsa"
	"sync"
)

// Validator represents a consensus validator
type Validator struct {
	ID     string
	PubKey *ecdsa.PublicKey
	Weight int
}

// ValidatorSet manages the set of validators
type ValidatorSet struct {
	validators map[string]*Validator
	weights    map[string]int
	mu         sync.RWMutex
}

// NewValidatorSet creates a new validator set
func NewValidatorSet() ValidatorSet {
	return ValidatorSet{
		validators: make(map[string]*Validator),
		weights:    make(map[string]int),
	}
}

// AddValidator adds a validator to the set
func (vs *ValidatorSet) AddValidator(id string, pubKey *ecdsa.PublicKey, weight int) {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	vs.validators[id] = &Validator{
		ID:     id,
		PubKey: pubKey,
		Weight: weight,
	}
	vs.weights[id] = weight
}

// RemoveValidator removes a validator from the set
func (vs *ValidatorSet) RemoveValidator(id string) {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	delete(vs.validators, id)
	delete(vs.weights, id)
}

// GetValidator retrieves a validator by ID
func (vs *ValidatorSet) GetValidator(id string) *Validator {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	return vs.validators[id]
}

// GetProposer returns the proposer for a given round (round-robin)
func (vs *ValidatorSet) GetProposer(round uint64) *Validator {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	if len(vs.validators) == 0 {
		return nil
	}

	ids := make([]string, 0, len(vs.validators))
	for id := range vs.validators {
		ids = append(ids, id)
	}

	proposerIndex := int(round) % len(ids)
	return vs.validators[ids[proposerIndex]]
}

// GetTotalWeight returns the total weight of all validators
func (vs *ValidatorSet) GetTotalWeight() int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	total := 0
	for _, weight := range vs.weights {
		total += weight
	}
	return total
}

// GetValidators returns all validators
func (vs *ValidatorSet) GetValidators() []*Validator {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	validators := make([]*Validator, 0, len(vs.validators))
	for _, v := range vs.validators {
		validators = append(validators, v)
	}
	return validators
}

// GetWeight returns the weight of a validator
func (vs *ValidatorSet) GetWeight(id string) int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	return vs.weights[id]
}

// SetWeight sets the weight of a validator
func (vs *ValidatorSet) SetWeight(id string, weight int) {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	if v, ok := vs.validators[id]; ok {
		v.Weight = weight
		vs.weights[id] = weight
	}
}

// Size returns the number of validators
func (vs *ValidatorSet) Size() int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	return len(vs.validators)
}

// Contains checks if a validator exists in the set
func (vs *ValidatorSet) Contains(id string) bool {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	_, exists := vs.validators[id]
	return exists
}
