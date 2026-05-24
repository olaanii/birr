package consensus

import (
	"ethiopia-chain/crypto"
	"testing"
)

func TestNewValidatorSet(t *testing.T) {
	vs := NewValidatorSet()
	if vs.Size() != 0 {
		t.Fatal("validator set should be empty")
	}
}

func TestValidatorSetAddRemove(t *testing.T) {
	vs := NewValidatorSet()

	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	vs.AddValidator("validator1", &privKey.PublicKey, 10)
	if vs.Size() != 1 {
		t.Fatalf("size: got %d, want 1", vs.Size())
	}

	if !vs.Contains("validator1") {
		t.Fatal("should contain validator1")
	}

	vs.RemoveValidator("validator1")
	if vs.Size() != 0 {
		t.Fatalf("size: got %d, want 0", vs.Size())
	}
}

func TestValidatorSetGetProposer(t *testing.T) {
	vs := NewValidatorSet()

	privKey1, _ := crypto.GenerateKeyPair()
	privKey2, _ := crypto.GenerateKeyPair()

	vs.AddValidator("validator1", &privKey1.PublicKey, 10)
	vs.AddValidator("validator2", &privKey2.PublicKey, 10)

	proposer0 := vs.GetProposer(0)
	if proposer0 == nil {
		t.Fatal("proposer should not be nil")
	}

	proposer1 := vs.GetProposer(1)
	if proposer1 == nil {
		t.Fatal("proposer should not be nil")
	}

	if proposer0.ID == proposer1.ID {
		t.Fatal("proposers should be different for different rounds")
	}
}

func TestValidatorSetGetTotalWeight(t *testing.T) {
	vs := NewValidatorSet()

	privKey1, _ := crypto.GenerateKeyPair()
	privKey2, _ := crypto.GenerateKeyPair()

	vs.AddValidator("validator1", &privKey1.PublicKey, 10)
	vs.AddValidator("validator2", &privKey2.PublicKey, 20)

	total := vs.GetTotalWeight()
	if total != 30 {
		t.Fatalf("total weight: got %d, want 30", total)
	}
}

func TestNewConsensusEngine(t *testing.T) {
	vs := NewValidatorSet()
	ce := NewConsensusEngine(&vs, 0.67)

	if ce == nil {
		t.Fatal("consensus engine is nil")
	}
	if ce.GetRound() != 0 {
		t.Fatalf("round: got %d, want 0", ce.GetRound())
	}
	if ce.GetPhase() != PhasePropose {
		t.Fatalf("phase: got %v, want PROPOSE", ce.GetPhase())
	}
}

func TestConsensusEngineIsProposer(t *testing.T) {
	vs := NewValidatorSet()

	privKey1, _ := crypto.GenerateKeyPair()
	vs.AddValidator("validator1", &privKey1.PublicKey, 10)

	ce := NewConsensusEngine(&vs, 0.67)

	if !ce.IsProposer("validator1") {
		t.Fatal("validator1 should be proposer for round 0")
	}
}

func TestConsensusEngineStartRound(t *testing.T) {
	vs := NewValidatorSet()
	ce := NewConsensusEngine(&vs, 0.67)

	ce.StartRound(5)

	if ce.GetRound() != 5 {
		t.Fatalf("round: got %d, want 5", ce.GetRound())
	}
	if ce.GetPhase() != PhasePropose {
		t.Fatalf("phase: got %v, want PROPOSE", ce.GetPhase())
	}
}

func TestConsensusEngineTimeout(t *testing.T) {
	vs := NewValidatorSet()
	ce := NewConsensusEngine(&vs, 0.67)

	ce.Timeout()

	if ce.GetRound() != 1 {
		t.Fatalf("round: got %d, want 1", ce.GetRound())
	}
	if ce.GetPhase() != PhasePropose {
		t.Fatalf("phase: got %v, want PROPOSE", ce.GetPhase())
	}
}

func TestNewVote(t *testing.T) {
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	blockHash := make([]byte, 32)
	vote, err := NewVote(1, PhasePrevote, blockHash, "validator1", privKey)
	if err != nil {
		t.Fatalf("failed to create vote: %v", err)
	}

	if vote.Round != 1 {
		t.Fatalf("round: got %d, want 1", vote.Round)
	}
	if vote.Phase != PhasePrevote {
		t.Fatalf("phase: got %v, want PREVOTE", vote.Phase)
	}
	if len(vote.Signature) != 64 {
		t.Fatalf("signature length: got %d, want 64", len(vote.Signature))
	}
}

func TestVoteValidate(t *testing.T) {
	privKey, _ := crypto.GenerateKeyPair()
	blockHash := make([]byte, 32)

	vote, _ := NewVote(1, PhasePrevote, blockHash, "validator1", privKey)

	if err := vote.Validate(); err != nil {
		t.Fatalf("vote validation failed: %v", err)
	}

	// Test invalid vote
	invalidVote := &Vote{
		Round: 0,
		Phase: PhasePrevote,
	}

	if err := invalidVote.Validate(); err == nil {
		t.Fatal("invalid vote should fail validation")
	}
}

func TestVoteVerify(t *testing.T) {
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate key pair: %v", err)
	}

	blockHash := make([]byte, 32)
	vote, err := NewVote(1, PhasePrevote, blockHash, "validator1", privKey)
	if err != nil {
		t.Fatalf("failed to create vote: %v", err)
	}

	if !VerifyVote(vote, &privKey.PublicKey) {
		t.Fatal("vote verification failed")
	}
}

func TestVoteSet(t *testing.T) {
	vs := NewVoteSet()

	privKey, _ := crypto.GenerateKeyPair()
	blockHash := make([]byte, 32)
	vote, _ := NewVote(1, PhasePrevote, blockHash, "validator1", privKey)

	err := vs.Add(vote)
	if err != nil {
		t.Fatalf("failed to add vote: %v", err)
	}

	if vs.Size() != 1 {
		t.Fatalf("size: got %d, want 1", vs.Size())
	}

	retrieved, exists := vs.Get("validator1")
	if !exists {
		t.Fatal("vote should exist")
	}
	if !retrieved.Equals(vote) {
		t.Fatal("retrieved vote should equal original")
	}
}

func TestVoteSetCountByPhase(t *testing.T) {
	vs := NewVoteSet()

	privKey1, _ := crypto.GenerateKeyPair()
	privKey2, _ := crypto.GenerateKeyPair()
	blockHash := make([]byte, 32)

	vote1, _ := NewVote(1, PhasePrevote, blockHash, "validator1", privKey1)
	vote2, _ := NewVote(1, PhasePrecommit, blockHash, "validator2", privKey2)

	vs.Add(vote1)
	vs.Add(vote2)

	prevoteCount := vs.CountVotesByPhase(PhasePrevote)
	if prevoteCount != 1 {
		t.Fatalf("prevote count: got %d, want 1", prevoteCount)
	}

	precommitCount := vs.CountVotesByPhase(PhasePrecommit)
	if precommitCount != 1 {
		t.Fatalf("precommit count: got %d, want 1", precommitCount)
	}
}

func TestVoteSerializeDeserialize(t *testing.T) {
	privKey, _ := crypto.GenerateKeyPair()
	blockHash := make([]byte, 32)
	vote, _ := NewVote(1, PhasePrevote, blockHash, "validator1", privKey)

	data, err := vote.Serialize()
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	deserialized, err := DeserializeVote(data)
	if err != nil {
		t.Fatalf("deserialize failed: %v", err)
	}

	if !deserialized.Equals(vote) {
		t.Fatal("deserialized vote should equal original")
	}
}

func TestPhaseString(t *testing.T) {
	if PhasePropose.String() != "PROPOSE" {
		t.Fatalf("phase string: got %s, want PROPOSE", PhasePropose.String())
	}
	if PhasePrevote.String() != "PREVOTE" {
		t.Fatalf("phase string: got %s, want PREVOTE", PhasePrevote.String())
	}
	if PhasePrecommit.String() != "PRECOMMIT" {
		t.Fatalf("phase string: got %s, want PRECOMMIT", PhasePrecommit.String())
	}
	if PhaseCommit.String() != "COMMIT" {
		t.Fatalf("phase string: got %s, want COMMIT", PhaseCommit.String())
	}
}
