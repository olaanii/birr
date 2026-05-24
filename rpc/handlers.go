package rpc

import (
	"encoding/hex"
	"ethiopia-chain/core"
	"ethiopia-chain/state"
	"fmt"
	"math/big"
)

// handleGetBlockByNumber handles eth_getBlockByNumber
func (s *Server) handleGetBlockByNumber(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	blockNum, ok := params[0].(float64)
	if !ok {
		return nil, ErrInvalidParams
	}

	block, err := s.blockchain.GetBlock(uint64(blockNum))
	if err != nil {
		return nil, err
	}

	return s.serializeBlock(block), nil
}

// handleGetBlockByHash handles eth_getBlockByHash
func (s *Server) handleGetBlockByHash(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	hashStr, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	hash, err := hex.DecodeString(hashStr)
	if err != nil {
		return nil, ErrInvalidParams
	}

	block, err := s.blockchain.GetBlockByHash(hash)
	if err != nil {
		return nil, err
	}

	return s.serializeBlock(block), nil
}

// handleBlockNumber handles eth_blockNumber
func (s *Server) handleBlockNumber(params []interface{}) (interface{}, error) {
	height := s.blockchain.GetHeight()
	return fmt.Sprintf("0x%x", height), nil
}

// handleGetBalance handles eth_getBalance
func (s *Server) handleGetBalance(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	addrStr, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	addr, err := state.HexToAddress(addrStr)
	if err != nil {
		return nil, ErrInvalidParams
	}

	balance, err := s.stateDB.GetBalance(addr)
	if err != nil {
		return nil, err
	}

	return fmt.Sprintf("0x%x", balance), nil
}

// handleGetTransactionCount handles eth_getTransactionCount
func (s *Server) handleGetTransactionCount(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	addrStr, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	addr, err := state.HexToAddress(addrStr)
	if err != nil {
		return nil, ErrInvalidParams
	}

	nonce, err := s.stateDB.GetNonce(addr)
	if err != nil {
		return nil, err
	}

	return fmt.Sprintf("0x%x", nonce), nil
}

// handleSendRawTransaction handles eth_sendRawTransaction
func (s *Server) handleSendRawTransaction(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	txStr, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	txData, err := hex.DecodeString(txStr)
	if err != nil {
		return nil, ErrInvalidParams
	}

	tx, err := core.DeserializeTransaction(txData)
	if err != nil {
		return nil, err
	}

	if err := s.blockchain.AddPendingTx(tx); err != nil {
		return nil, err
	}

	return hex.EncodeToString(tx.Hash), nil
}

// handleCall handles eth_call
func (s *Server) handleCall(params []interface{}) (interface{}, error) {
	// Simplified implementation
	// In production, this would execute the call in the VM
	return "0x", nil
}

// handleMintBIRR handles birr_mint (permissioned)
func (s *Server) handleMintBIRR(params []interface{}) (interface{}, error) {
	if len(params) < 2 {
		return nil, ErrInvalidParams
	}

	toStr, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	amountStr, ok := params[1].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	to, err := state.HexToAddress(toStr)
	if err != nil {
		return nil, ErrInvalidParams
	}

	amount, ok := new(big.Int).SetString(amountStr, 0)
	if !ok {
		return nil, ErrInvalidParams
	}

	if err := s.stateDB.MintBIRR(to, amount); err != nil {
		return nil, err
	}

	return "0x1", nil
}

// handleGetOnrampStatus handles birr_getOnrampStatus
func (s *Server) handleGetOnrampStatus(params []interface{}) (interface{}, error) {
	// Return onramp status (placeholder)
	return map[string]interface{}{
		"active": true,
		"rate":   55.0,
	}, nil
}

// handlePeerCount handles net_peerCount
func (s *Server) handlePeerCount(params []interface{}) (interface{}, error) {
	// Return peer count (placeholder)
	return "0x0", nil
}

// handleNetVersion handles net_version
func (s *Server) handleNetVersion(params []interface{}) (interface{}, error) {
	return "1", nil
}

// handleAddPeer handles admin_addPeer
func (s *Server) handleAddPeer(params []interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, ErrInvalidParams
	}

	_, ok := params[0].(string)
	if !ok {
		return nil, ErrInvalidParams
	}

	// Add peer logic would go here
	return true, nil
}

// handleNodeInfo handles admin_nodeInfo
func (s *Server) handleNodeInfo(params []interface{}) (interface{}, error) {
	return map[string]interface{}{
		"id":      "node-id",
		"version": "1.0.0",
		"network": "ethiopia-chain",
	}, nil
}

// serializeBlock serializes a block for RPC response
func (s *Server) serializeBlock(block *core.Block) map[string]interface{} {
	return map[string]interface{}{
		"number":       fmt.Sprintf("0x%x", block.Index),
		"hash":         hex.EncodeToString(block.Hash),
		"parentHash":   hex.EncodeToString(block.PrevHash),
		"timestamp":    fmt.Sprintf("0x%x", block.Timestamp),
		"transactions": s.serializeTransactions(block.Transactions),
		"stateRoot":    hex.EncodeToString(block.StateRoot),
		"txRoot":       hex.EncodeToString(block.TxRoot),
		"nonce":        fmt.Sprintf("0x%x", block.Nonce),
	}
}

// serializeTransactions serializes transactions for RPC response
func (s *Server) serializeTransactions(txs []*core.Transaction) []map[string]interface{} {
	result := make([]map[string]interface{}, len(txs))
	for i, tx := range txs {
		result[i] = map[string]interface{}{
			"hash":  hex.EncodeToString(tx.Hash),
			"from":  state.AddressToHex(tx.From),
			"to":    state.AddressToHex(tx.To),
			"value": fmt.Sprintf("0x%x", tx.Value),
			"nonce": fmt.Sprintf("0x%x", tx.Nonce),
		}
	}
	return result
}
