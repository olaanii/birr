package scanner

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"ethiopia-chain/core"
	"ethiopia-chain/state"
)

// APIServer provides HTTP API for blockchain data
type APIServer struct {
	indexer    *Indexer
	blockchain *core.Blockchain
	stateDB    *state.StateDB
	port       int
}

// NewAPIServer creates a new API server
func NewAPIServer(indexer *Indexer, blockchain *core.Blockchain, stateDB *state.StateDB, port int) *APIServer {
	return &APIServer{
		indexer:    indexer,
		blockchain: blockchain,
		stateDB:    stateDB,
		port:       port,
	}
}

// Start starts the API server
func (s *APIServer) Start() error {
	// Register routes
	http.HandleFunc("/api/v1/block/", s.handleBlock)
	http.HandleFunc("/api/v1/block/height/", s.handleBlockByHeight)
	http.HandleFunc("/api/v1/block/latest", s.handleLatestBlocks)
	http.HandleFunc("/api/v1/tx/", s.handleTransaction)
	http.HandleFunc("/api/v1/address/", s.handleAddress)
	http.HandleFunc("/api/v1/address/tx/", s.handleAddressTransactions)
	http.HandleFunc("/api/v1/richlist", s.handleRichList)
	http.HandleFunc("/api/v1/stats", s.handleStats)
	http.HandleFunc("/api/v1/health", s.handleHealth)

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Scanner API server starting on %s", addr)
	return http.ListenAndServe(addr, nil)
}

// handleBlock handles block by hash requests
func (s *APIServer) handleBlock(w http.ResponseWriter, r *http.Request) {
	hash := r.URL.Path[len("/api/v1/block/"):]
	if hash == "" {
		s.writeError(w, "block hash required", http.StatusBadRequest)
		return
	}

	block, err := s.indexer.GetBlockByHash(hash)
	if err != nil {
		s.writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	s.writeJSON(w, block)
}

// handleBlockByHeight handles block by height requests
func (s *APIServer) handleBlockByHeight(w http.ResponseWriter, r *http.Request) {
	heightStr := r.URL.Path[len("/api/v1/block/height/"):]
	if heightStr == "" {
		s.writeError(w, "block height required", http.StatusBadRequest)
		return
	}

	height, err := strconv.ParseUint(heightStr, 10, 64)
	if err != nil {
		s.writeError(w, "invalid block height", http.StatusBadRequest)
		return
	}

	block, err := s.indexer.GetBlock(height)
	if err != nil {
		s.writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	s.writeJSON(w, block)
}

// handleLatestBlocks handles latest blocks requests
func (s *APIServer) handleLatestBlocks(w http.ResponseWriter, r *http.Request) {
	n := 10
	if nStr := r.URL.Query().Get("n"); nStr != "" {
		if parsed, err := strconv.Atoi(nStr); err == nil && parsed > 0 {
			n = parsed
		}
	}

	blocks := s.indexer.GetLatestBlocks(n)
	s.writeJSON(w, blocks)
}

// handleTransaction handles transaction requests
func (s *APIServer) handleTransaction(w http.ResponseWriter, r *http.Request) {
	hash := r.URL.Path[len("/api/v1/tx/"):]
	if hash == "" {
		s.writeError(w, "transaction hash required", http.StatusBadRequest)
		return
	}

	tx, err := s.indexer.GetTransaction(hash)
	if err != nil {
		s.writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	s.writeJSON(w, tx)
}

// handleAddress handles address requests
func (s *APIServer) handleAddress(w http.ResponseWriter, r *http.Request) {
	address := r.URL.Path[len("/api/v1/address/"):]
	if address == "" {
		s.writeError(w, "address required", http.StatusBadRequest)
		return
	}

	addr, err := s.indexer.GetAddress(address)
	if err != nil {
		s.writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	s.writeJSON(w, addr)
}

// handleAddressTransactions handles address transaction history
func (s *APIServer) handleAddressTransactions(w http.ResponseWriter, r *http.Request) {
	address := r.URL.Path[len("/api/v1/address/tx/"):]
	if address == "" {
		s.writeError(w, "address required", http.StatusBadRequest)
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	txs := s.indexer.GetTransactionsByAddress(address, limit)
	s.writeJSON(w, txs)
}

// handleRichList handles rich list requests
func (s *APIServer) handleRichList(w http.ResponseWriter, r *http.Request) {
	n := 100
	if nStr := r.URL.Query().Get("n"); nStr != "" {
		if parsed, err := strconv.Atoi(nStr); err == nil && parsed > 0 {
			n = parsed
		}
	}

	richList := s.indexer.GetRichList(n)
	s.writeJSON(w, richList)
}

// handleStats handles network statistics
func (s *APIServer) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"height":          s.indexer.GetHeight(),
		"total_blocks":    len(s.indexer.blocks),
		"total_txs":       len(s.indexer.transactions),
		"total_addresses": len(s.indexer.addresses),
		"timestamp":       time.Now().Unix(),
	}
	s.writeJSON(w, stats)
}

// handleHealth handles health check requests
func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// writeJSON writes JSON response
func (s *APIServer) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// writeError writes error response
func (s *APIServer) writeError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
