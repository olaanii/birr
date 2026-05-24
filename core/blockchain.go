package core

import (
	"bytes"
	"crypto/ecdsa"
	"errors"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
	"sync"
)

var (
	ErrChainAlreadyExists = errors.New("chain already exists")
	ErrInvalidChain       = errors.New("invalid chain")
	ErrBlockNotFound      = errors.New("block not found")
	ErrForkDetected       = errors.New("fork detected")
)

// Blockchain represents the blockchain
type Blockchain struct {
	Blocks     []*Block
	StateDB    *state.StateDB
	PendingTx  []*Transaction
	Validators ValidatorSet
	mu         sync.RWMutex
	DB         *storage.DB
}

// NewBlockchain creates a new blockchain
func NewBlockchain(db *storage.DB) *Blockchain {
	return &Blockchain{
		Blocks:     []*Block{},
		StateDB:    state.NewStateDB(db),
		PendingTx:  []*Transaction{},
		Validators: NewValidatorSet(),
		DB:         db,
	}
}

// Initialize initializes the blockchain with a genesis block
func (bc *Blockchain) Initialize(genesis *Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if len(bc.Blocks) > 0 {
		return ErrChainAlreadyExists
	}

	if err := genesis.Validate(); err != nil {
		return err
	}

	bc.Blocks = append(bc.Blocks, genesis)
	return nil
}

// AddBlock adds a block to the blockchain
func (bc *Blockchain) AddBlock(b *Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Validate block
	if err := b.Validate(); err != nil {
		return err
	}

	// Check if chain is empty
	if len(bc.Blocks) == 0 {
		return ErrInvalidChain
	}

	last := bc.Blocks[len(bc.Blocks)-1]

	// Check previous hash
	if !bytes.Equal(b.PrevHash, last.Hash) {
		return ErrInvalidPrevHash
	}

	// Check index
	if b.Index != last.Index+1 {
		return ErrInvalidBlock
	}

	// Verify validator signature
	if !bc.verifyValidatorSignature(b) {
		return ErrInvalidSignature
	}

	// Verify state root matches computed state
	if !bytes.Equal(b.StateRoot, bc.StateDB.ComputeRoot()) {
		return ErrInvalidStateRoot
	}

	// Apply transactions
	if err := bc.applyTransactions(b.Transactions); err != nil {
		return err
	}

	// Add block to chain
	bc.Blocks = append(bc.Blocks, b)

	// Commit state
	if err := bc.StateDB.Commit(); err != nil {
		return err
	}

	return nil
}

// verifyValidatorSignature verifies the block's validator signature
func (bc *Blockchain) verifyValidatorSignature(b *Block) bool {
	if len(b.ValidatorSig) == 0 {
		return false
	}

	// Get the validator who should have proposed this block
	validator := bc.Validators.GetProposer(b.Index)
	if validator == nil {
		return false
	}

	return b.VerifySignature(validator.PubKey)
}

// applyTransactions applies transactions to the state
func (bc *Blockchain) applyTransactions(txs []*Transaction) error {
	snapshot := bc.StateDB.Snapshot()

	for _, tx := range txs {
		if err := bc.applyTransaction(tx); err != nil {
			bc.StateDB.RevertToSnapshot(snapshot)
			return err
		}
	}

	return nil
}

// applyTransaction applies a single transaction to the state
func (bc *Blockchain) applyTransaction(tx *Transaction) error {
	// Validate transaction
	if err := tx.Validate(); err != nil {
		return err
	}

	// Get sender account
	sender := bc.StateDB.GetOrCreateAccount(tx.From)

	// Check nonce
	if sender.Nonce != tx.Nonce {
		return ErrInvalidNonce
	}

	// Process based on transaction type
	switch tx.Type {
	case TxTransfer:
		return bc.processTransfer(tx)
	case TxMintBIRR:
		return bc.processMint(tx)
	case TxBurnBIRR:
		return bc.processBurn(tx)
	case TxStake:
		return bc.processStake(tx)
	case TxContract:
		return bc.processContract(tx)
	default:
		return ErrInvalidTxType
	}
}

// processTransfer processes a transfer transaction
func (bc *Blockchain) processTransfer(tx *Transaction) error {
	// Deduct fee
	if tx.Fee.Sign() > 0 {
		fromBalance, _ := bc.StateDB.GetBalance(tx.From)
		fromBalance.Sub(fromBalance, tx.Fee)
		if err := bc.StateDB.SetBalance(tx.From, fromBalance); err != nil {
			return err
		}
	}

	// Transfer based on token
	if tx.Token == "ETBr" {
		return bc.StateDB.TransferETBr(tx.From, tx.To, tx.Value)
	} else if tx.Token == "BIRR" {
		return bc.StateDB.TransferBIRR(tx.From, tx.To, tx.Value)
	}

	return ErrInvalidTx
}

// processMint processes a mint transaction
func (bc *Blockchain) processMint(tx *Transaction) error {
	// Check if sender has minter role
	if !bc.StateDB.HasRole(tx.From, state.RoleMinter) {
		return state.ErrUnauthorized
	}

	// Deduct fee
	if tx.Fee.Sign() > 0 {
		fromBalance, _ := bc.StateDB.GetBalance(tx.From)
		fromBalance.Sub(fromBalance, tx.Fee)
		if err := bc.StateDB.SetBalance(tx.From, fromBalance); err != nil {
			return err
		}
	}

	// Mint BIRR
	return bc.StateDB.MintBIRR(tx.To, tx.Value)
}

// processBurn processes a burn transaction
func (bc *Blockchain) processBurn(tx *Transaction) error {
	// Deduct fee
	if tx.Fee.Sign() > 0 {
		fromBalance, _ := bc.StateDB.GetBalance(tx.From)
		fromBalance.Sub(fromBalance, tx.Fee)
		if err := bc.StateDB.SetBalance(tx.From, fromBalance); err != nil {
			return err
		}
	}

	// Burn BIRR
	return bc.StateDB.BurnBIRR(tx.From, tx.Value)
}

// processStake processes a staking transaction
func (bc *Blockchain) processStake(tx *Transaction) error {
	// Deduct fee
	if tx.Fee.Sign() > 0 {
		fromBalance, _ := bc.StateDB.GetBalance(tx.From)
		fromBalance.Sub(fromBalance, tx.Fee)
		if err := bc.StateDB.SetBalance(tx.From, fromBalance); err != nil {
			return err
		}
	}

	// Transfer ETBr to staking (simplified: just transfer to validator address)
	return bc.StateDB.TransferETBr(tx.From, tx.To, tx.Value)
}

// processContract processes a contract call transaction
func (bc *Blockchain) processContract(tx *Transaction) error {
	// Deduct fee
	if tx.Fee.Sign() > 0 {
		fromBalance, _ := bc.StateDB.GetBalance(tx.From)
		fromBalance.Sub(fromBalance, tx.Fee)
		if err := bc.StateDB.SetBalance(tx.From, fromBalance); err != nil {
			return err
		}
	}

	// Transfer value
	if tx.Value.Sign() > 0 {
		if err := bc.StateDB.TransferETBr(tx.From, tx.To, tx.Value); err != nil {
			return err
		}
	}

	// Execute contract (to be implemented with VM)
	// For now, just return success
	return nil
}

// GetBlock retrieves a block by index
func (bc *Blockchain) GetBlock(index uint64) (*Block, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if index >= uint64(len(bc.Blocks)) {
		return nil, ErrBlockNotFound
	}

	return bc.Blocks[index], nil
}

// GetBlockByHash retrieves a block by hash
func (bc *Blockchain) GetBlockByHash(hash []byte) (*Block, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for _, block := range bc.Blocks {
		if bytes.Equal(block.Hash, hash) {
			return block, nil
		}
	}

	return nil, ErrBlockNotFound
}

// GetLatestBlock retrieves the latest block
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if len(bc.Blocks) == 0 {
		return nil
	}

	return bc.Blocks[len(bc.Blocks)-1]
}

// GetHeight returns the current blockchain height
func (bc *Blockchain) GetHeight() uint64 {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if len(bc.Blocks) == 0 {
		return 0
	}

	return bc.Blocks[len(bc.Blocks)-1].Index
}

// AddPendingTx adds a transaction to the pending pool
func (bc *Blockchain) AddPendingTx(tx *Transaction) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Validate transaction
	if err := tx.Validate(); err != nil {
		return err
	}

	bc.PendingTx = append(bc.PendingTx, tx)
	return nil
}

// GetPendingTx retrieves pending transactions
func (bc *Blockchain) GetPendingTx() []*Transaction {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	return bc.PendingTx
}

// ClearPendingTx clears the pending transaction pool
func (bc *Blockchain) ClearPendingTx() {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	bc.PendingTx = []*Transaction{}
}

// BuildBlock builds a new block from pending transactions
func (bc *Blockchain) BuildBlock(validatorPrivKey *ecdsa.PrivateKey) (*Block, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	last := bc.Blocks[len(bc.Blocks)-1]

	// Create new block
	block := NewBlock(last.Index+1, last.Hash, bc.PendingTx, nil)

	// Compute transaction root
	block.TxRoot = block.ComputeTxRoot()

	// Compute state root
	block.StateRoot = bc.StateDB.ComputeRoot()

	// Sign block
	if err := block.Sign(validatorPrivKey); err != nil {
		return nil, err
	}

	// Compute block hash
	block.Hash = block.ComputeHash()

	return block, nil
}

// Reorganize reorganizes the chain if a longer valid chain is found
func (bc *Blockchain) Reorganize(newBlocks []*Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if len(newBlocks) <= len(bc.Blocks) {
		return ErrInvalidChain
	}

	// Validate new chain
	for i, block := range newBlocks {
		if i > 0 && !bytes.Equal(block.PrevHash, newBlocks[i-1].Hash) {
			return ErrInvalidChain
		}
	}

	// Create a copy of state to test reorg
	testState := bc.StateDB.Copy()

	// Apply new blocks
	for _, block := range newBlocks {
		// Verify state root
		if !bytes.Equal(block.StateRoot, testState.ComputeRoot()) {
			return ErrInvalidStateRoot
		}

		// Apply transactions
		for _, tx := range block.Transactions {
			if err := bc.applyTransactionToState(testState, tx); err != nil {
				return err
			}
		}
	}

	// Reorg successful, apply to actual state
	bc.Blocks = newBlocks
	bc.StateDB = testState

	return nil
}

// applyTransactionToState applies a transaction to a specific state
func (bc *Blockchain) applyTransactionToState(s *state.StateDB, tx *Transaction) error {
	switch tx.Type {
	case TxTransfer:
		if tx.Token == "ETBr" {
			return s.TransferETBr(tx.From, tx.To, tx.Value)
		}
		return s.TransferBIRR(tx.From, tx.To, tx.Value)
	case TxMintBIRR:
		return s.MintBIRR(tx.To, tx.Value)
	case TxBurnBIRR:
		return s.BurnBIRR(tx.From, tx.Value)
	case TxStake:
		return s.TransferETBr(tx.From, tx.To, tx.Value)
	case TxContract:
		if tx.Value.Sign() > 0 {
			if err := s.TransferETBr(tx.From, tx.To, tx.Value); err != nil {
				return err
			}
		}
		return nil
	}
	return ErrInvalidTxType
}

// ValidatorSet manages the set of validators
type ValidatorSet struct {
	Validators map[string]*Validator
	Weights    map[string]int
}

// Validator represents a blockchain validator
type Validator struct {
	ID     string
	PubKey *ecdsa.PublicKey
	Weight int
}

// NewValidatorSet creates a new validator set
func NewValidatorSet() ValidatorSet {
	return ValidatorSet{
		Validators: make(map[string]*Validator),
		Weights:    make(map[string]int),
	}
}

// AddValidator adds a validator to the set
func (vs *ValidatorSet) AddValidator(id string, pubKey *ecdsa.PublicKey, weight int) {
	vs.Validators[id] = &Validator{
		ID:     id,
		PubKey: pubKey,
		Weight: weight,
	}
	vs.Weights[id] = weight
}

// RemoveValidator removes a validator from the set
func (vs *ValidatorSet) RemoveValidator(id string) {
	delete(vs.Validators, id)
	delete(vs.Weights, id)
}

// GetProposer returns the proposer for a given block index (round-robin)
func (vs *ValidatorSet) GetProposer(blockIndex uint64) *Validator {
	if len(vs.Validators) == 0 {
		return nil
	}

	ids := make([]string, 0, len(vs.Validators))
	for id := range vs.Validators {
		ids = append(ids, id)
	}

	proposerIndex := int(blockIndex) % len(ids)
	return vs.Validators[ids[proposerIndex]]
}

// GetTotalWeight returns the total weight of all validators
func (vs *ValidatorSet) GetTotalWeight() int {
	total := 0
	for _, weight := range vs.Weights {
		total += weight
	}
	return total
}
