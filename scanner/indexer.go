package scanner

import (
	"encoding/hex"
	"math/big"
	"sync"
	"time"

	"ethiopia-chain/core"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
)

// BlockIndex stores indexed block data
type BlockIndex struct {
	Height     uint64
	Hash       string
	Timestamp  int64
	Proposer   string
	TxCount    int
	GasUsed    uint64
	GasLimit   uint64
	Size       int
	ParentHash string
}

// TxIndex stores indexed transaction data
type TxIndex struct {
	Hash      string
	Height    uint64
	From      string
	To        string
	Value     *big.Int
	Fee       *big.Int
	Status    string
	Timestamp int64
}

// AddressIndex stores indexed address data
type AddressIndex struct {
	Address      string
	Balance      *big.Int
	Nonce        uint64
	TxCount      int
	FirstSeen    int64
	LastSeen     int64
	ContractCode []byte
}

// Indexer manages blockchain data indexing
type Indexer struct {
	db           *storage.DB
	blocks       map[uint64]*BlockIndex
	transactions map[string]*TxIndex
	addresses    map[string]*AddressIndex
	mu           sync.RWMutex
	height       uint64
}

// NewIndexer creates a new blockchain indexer
func NewIndexer(db *storage.DB) *Indexer {
	return &Indexer{
		db:           db,
		blocks:       make(map[uint64]*BlockIndex),
		transactions: make(map[string]*TxIndex),
		addresses:    make(map[string]*AddressIndex),
		height:       0,
	}
}

// IndexBlock indexes a new block
func (i *Indexer) IndexBlock(block *core.Block, stateDB *state.StateDB) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	// Create block index
	blockIndex := &BlockIndex{
		Height:     block.Index,
		Hash:       hex.EncodeToString(block.Hash),
		Timestamp:  block.Timestamp,
		Proposer:   hex.EncodeToString(block.ValidatorSig),
		TxCount:    len(block.Transactions),
		GasUsed:    0,
		GasLimit:   0,
		Size:       0,
		ParentHash: hex.EncodeToString(block.PrevHash),
	}

	i.blocks[block.Index] = blockIndex
	i.height = block.Index

	// Index transactions
	for _, tx := range block.Transactions {
		txIndex := &TxIndex{
			Hash:      hex.EncodeToString(tx.Hash),
			Height:    block.Index,
			From:      hex.EncodeToString(tx.From[:]),
			To:        hex.EncodeToString(tx.To[:]),
			Value:     tx.Value,
			Fee:       tx.Fee,
			Status:    "success",
			Timestamp: block.Timestamp,
		}

		i.transactions[txIndex.Hash] = txIndex

		// Update address indexes
		i.updateAddress(txIndex.From, stateDB)
		if tx.To != [20]byte{} {
			i.updateAddress(txIndex.To, stateDB)
		}
	}

	// Persist to storage
	if err := i.persistBlock(blockIndex); err != nil {
		return err
	}

	return nil
}

// updateAddress updates address index
func (i *Indexer) updateAddress(address string, stateDB *state.StateDB) {
	addrBytes, _ := hex.DecodeString(address[2:])
	var addr [20]byte
	copy(addr[:], addrBytes)

	account, err := stateDB.GetAccount(addr)
	if err != nil {
		// Create new address index
		if _, exists := i.addresses[address]; !exists {
			i.addresses[address] = &AddressIndex{
				Address:   address,
				Balance:   big.NewInt(0),
				Nonce:     0,
				TxCount:   0,
				FirstSeen: time.Now().Unix(),
				LastSeen:  time.Now().Unix(),
			}
		}
		return
	}

	// Update existing address index
	if idx, exists := i.addresses[address]; exists {
		idx.Balance = account.ETBr
		idx.Nonce = account.Nonce
		idx.TxCount++
		idx.LastSeen = time.Now().Unix()
	} else {
		i.addresses[address] = &AddressIndex{
			Address:      address,
			Balance:      account.ETBr,
			Nonce:        account.Nonce,
			TxCount:      1,
			FirstSeen:    time.Now().Unix(),
			LastSeen:     time.Now().Unix(),
			ContractCode: account.Code,
		}
	}
}

// persistBlock persists block index to storage
func (i *Indexer) persistBlock(blockIndex *BlockIndex) error {
	// In production, this would persist to LevelDB
	// For now, keep in memory
	return nil
}

// GetBlock retrieves a block by height
func (i *Indexer) GetBlock(height uint64) (*BlockIndex, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	block, ok := i.blocks[height]
	if !ok {
		return nil, ErrBlockNotFound
	}
	return block, nil
}

// GetBlockByHash retrieves a block by hash
func (i *Indexer) GetBlockByHash(hash string) (*BlockIndex, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	for _, block := range i.blocks {
		if block.Hash == hash {
			return block, nil
		}
	}
	return nil, ErrBlockNotFound
}

// GetTransaction retrieves a transaction by hash
func (i *Indexer) GetTransaction(hash string) (*TxIndex, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	tx, ok := i.transactions[hash]
	if !ok {
		return nil, ErrTransactionNotFound
	}
	return tx, nil
}

// GetAddress retrieves address information
func (i *Indexer) GetAddress(address string) (*AddressIndex, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	addr, ok := i.addresses[address]
	if !ok {
		return nil, ErrAddressNotFound
	}
	return addr, nil
}

// GetLatestBlocks retrieves the latest N blocks
func (i *Indexer) GetLatestBlocks(n int) []*BlockIndex {
	i.mu.RLock()
	defer i.mu.RUnlock()

	blocks := make([]*BlockIndex, 0, n)
	for h := i.height; h > 0 && len(blocks) < n; h-- {
		if block, ok := i.blocks[h]; ok {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// GetTransactionsByAddress retrieves transactions for an address
func (i *Indexer) GetTransactionsByAddress(address string, limit int) []*TxIndex {
	i.mu.RLock()
	defer i.mu.RUnlock()

	txs := make([]*TxIndex, 0, limit)
	for _, tx := range i.transactions {
		if tx.From == address || tx.To == address {
			txs = append(txs, tx)
			if len(txs) >= limit {
				break
			}
		}
	}
	return txs
}

// GetHeight returns the current indexed height
func (i *Indexer) GetHeight() uint64 {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.height
}

// GetRichList returns top N addresses by balance
func (i *Indexer) GetRichList(n int) []*AddressIndex {
	i.mu.RLock()
	defer i.mu.RUnlock()

	addresses := make([]*AddressIndex, 0, len(i.addresses))
	for _, addr := range i.addresses {
		addresses = append(addresses, addr)
	}

	// Sort by balance (simple implementation)
	for i := 0; i < len(addresses); i++ {
		for j := i + 1; j < len(addresses); j++ {
			if addresses[j].Balance.Cmp(addresses[i].Balance) > 0 {
				addresses[i], addresses[j] = addresses[j], addresses[i]
			}
		}
	}

	if len(addresses) > n {
		addresses = addresses[:n]
	}

	return addresses
}

var (
	ErrBlockNotFound       = newError("block not found")
	ErrTransactionNotFound = newError("transaction not found")
	ErrAddressNotFound     = newError("address not found")
)

func newError(msg string) error {
	return &scannerError{msg: msg}
}

type scannerError struct {
	msg string
}

func (e *scannerError) Error() string {
	return e.msg
}
