package rpc

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"ethiopia-chain/core"
	"ethiopia-chain/state"
)

var (
	ErrInvalidRequest  = errors.New("invalid JSON-RPC request")
	ErrInvalidParams   = errors.New("invalid params")
	ErrMethodNotFound  = errors.New("method not found")
	ErrInternalError   = errors.New("internal error")
)

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params,omitempty"`
	ID      interface{}   `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server represents a JSON-RPC server
type Server struct {
	port        int
	blockchain  *core.Blockchain
	stateDB     *state.StateDB
	mu          sync.RWMutex
	handlers    map[string]RPCHandler
	middleware  []Middleware
	apiKey      string
}

// RPCHandler handles an RPC method
type RPCHandler func(params []interface{}) (interface{}, error)

// Middleware is a function that wraps an RPC handler
type Middleware func(handler RPCHandler) RPCHandler

// NewServer creates a new JSON-RPC server
func NewServer(port int, blockchain *core.Blockchain, stateDB *state.StateDB) *Server {
	server := &Server{
		port:       port,
		blockchain: blockchain,
		stateDB:    stateDB,
		handlers:   make(map[string]RPCHandler),
		middleware: make([]Middleware, 0),
	}

	server.registerHandlers()
	return server
}

// registerHandlers registers all RPC method handlers
func (s *Server) registerHandlers() {
	// Blockchain methods
	s.handlers["eth_getBlockByNumber"] = s.handleGetBlockByNumber
	s.handlers["eth_getBlockByHash"] = s.handleGetBlockByHash
	s.handlers["eth_blockNumber"] = s.handleBlockNumber
	s.handlers["eth_getBalance"] = s.handleGetBalance
	s.handlers["eth_getTransactionCount"] = s.handleGetTransactionCount
	s.handlers["eth_sendRawTransaction"] = s.handleSendRawTransaction
	s.handlers["eth_call"] = s.handleCall

	// BIRR-specific methods
	s.handlers["birr_mint"] = s.handleMintBIRR
	s.handlers["birr_getOnrampStatus"] = s.handleGetOnrampStatus

	// Network methods
	s.handlers["net_peerCount"] = s.handlePeerCount
	s.handlers["net_version"] = s.handleNetVersion

	// Admin methods
	s.handlers["admin_addPeer"] = s.handleAddPeer
	s.handlers["admin_nodeInfo"] = s.handleNodeInfo
}

// Start starts the RPC server
func (s *Server) Start() error {
	http.HandleFunc("/", s.handleHTTP)
	return http.ListenAndServe(fmt.Sprintf(":%d", s.port), nil)
}

// handleHTTP handles HTTP requests
func (s *Server) handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Check API key if set
	if s.apiKey != "" {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+s.apiKey {
			s.sendError(w, -32600, "Unauthorized")
			return
		}
	}

	var req JSONRPCRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		s.sendError(w, -32700, "Parse error")
		return
	}

	// Validate request
	if req.JSONRPC != "2.0" {
		s.sendError(w, -32600, "Unsupported JSON-RPC version")
		return
	}

	if req.Method == "" {
		s.sendError(w, -32600, "Method required")
		return
	}

	// Find handler
	handler, exists := s.handlers[req.Method]
	if !exists {
		s.sendError(w, -32601, "Method not found")
		return
	}

	// Apply middleware
	finalHandler := handler
	for i := len(s.middleware) - 1; i >= 0; i-- {
		finalHandler = s.middleware[i](finalHandler)
	}

	// Execute handler
	result, err := finalHandler(req.Params)
	if err != nil {
		s.sendError(w, -32603, err.Error())
		return
	}

	s.sendResult(w, result, req.ID)
}

// sendResult sends a successful response
func (s *Server) sendResult(w http.ResponseWriter, result interface{}, id interface{}) {
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      id,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// sendError sends an error response
func (s *Server) sendError(w http.ResponseWriter, code int, message string) {
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
		ID: nil,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SetAPIKey sets the API key for authentication
func (s *Server) SetAPIKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apiKey = key
}

// AddMiddleware adds a middleware function
func (s *Server) AddMiddleware(middleware Middleware) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.middleware = append(s.middleware, middleware)
}

// RegisterHandler registers a custom RPC handler
func (s *Server) RegisterHandler(method string, handler RPCHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = handler
}

// GetHandlers returns all registered handlers
func (s *Server) GetHandlers() map[string]RPCHandler {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	handlers := make(map[string]RPCHandler)
	for k, v := range s.handlers {
		handlers[k] = v
	}
	return handlers
}
