package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"ethiopia-chain/config"
	"ethiopia-chain/crypto"
)

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// WalletRequest represents a wallet creation request
type WalletRequest struct {
	Address string `json:"address"`
}

// TransferRequest represents a transfer request
type TransferRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount string `json:"amount"`
	Token  string `json:"token"` // "uetbr" or "ubirr"
}

// LockRequest represents a lock/unlock request
type LockRequest struct {
	Address string `json:"address"`
	Action  string `json:"action"` // "lock" or "unlock"
}

// LimitRequest represents a daily limit request
type LimitRequest struct {
	Address string `json:"address"`
	Limit   string `json:"limit"`
}

var (
	testnetRPC = "https://testnet-rpc.ethiopia-chain.et:9545"
	mainnetRPC = "https://rpc.ethiopia-chain.et:8545"
	currentRPC = testnetRPC
)

func main() {
	// Get network from environment variable
	network := os.Getenv("NETWORK")
	if network == "mainnet" {
		currentRPC = mainnetRPC
	}

	// Setup routes
	http.HandleFunc("/api/v1/wallet/create", handleCreateWallet)
	http.HandleFunc("/api/v1/wallet/import", handleImportWallet)
	http.HandleFunc("/api/v1/wallet/balance", handleGetBalance)
	http.HandleFunc("/api/v1/wallet/transfer", handleTransfer)
	http.HandleFunc("/api/v1/wallet/lock", handleLock)
	http.HandleFunc("/api/v1/wallet/unlock", handleUnlock)
	http.HandleFunc("/api/v1/wallet/limits", handleGetLimits)
	http.HandleFunc("/api/v1/wallet/limits/set", handleSetLimits)
	http.HandleFunc("/api/v1/network/status", handleNetworkStatus)
	http.HandleFunc("/api/v1/health", handleHealth)

	// CORS middleware
	handler := corsMiddleware(http.DefaultServeMux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("EthioWallet API Server starting on port %s", port)
	log.Printf("Connected to: %s", currentRPC)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, message string, code int) {
	w.WriteHeader(code)
	sendJSON(w, APIResponse{
		Success: false,
		Error:   message,
	})
}

func sendSuccess(w http.ResponseWriter, data interface{}) {
	sendJSON(w, APIResponse{
		Success: true,
		Data:    data,
	})
}

func handleCreateWallet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req WalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate new wallet key pair
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		sendError(w, "Failed to generate wallet", http.StatusInternalServerError)
		return
	}

	pubKey := &privKey.PublicKey
	address := crypto.PubKeyToAddress(pubKey)
	addressHex := crypto.AddressToHex(address)

	sendSuccess(w, map[string]interface{}{
		"address":     "0x" + addressHex,
		"public_key":  crypto.PubKeyToHex(pubKey),
		"private_key": crypto.PrivKeyToHex(privKey), // In production, this should be encrypted
	})
}

func handleImportWallet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req WalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate address format (basic check)
	if len(req.Address) != 42 || req.Address[:2] != "0x" {
		sendError(w, "Invalid address format", http.StatusBadRequest)
		return
	}

	sendSuccess(w, map[string]interface{}{
		"address":  req.Address,
		"imported": true,
	})
}

func handleGetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	address := r.URL.Query().Get("address")
	if address == "" {
		sendError(w, "Address parameter required", http.StatusBadRequest)
		return
	}

	// In production, this would query the blockchain via RPC
	// For now, return mock data
	sendSuccess(w, map[string]interface{}{
		"address": address,
		"uetbr":   "10000000000", // 10,000 ETBr
		"ubirr":   "50000000000", // 50,000 BIRR
		"nonce":   0,
	})
}

func handleTransfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.From == "" || req.To == "" || req.Amount == "" || req.Token == "" {
		sendError(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	if req.Token != "uetbr" && req.Token != "ubirr" {
		sendError(w, "Invalid token type", http.StatusBadRequest)
		return
	}

	// In production, this would:
	// 1. Validate sender has sufficient balance
	// 2. Check daily spending limit
	// 3. Sign transaction
	// 4. Broadcast to blockchain
	// 5. Return transaction hash

	txHash := fmt.Sprintf("0x%x", time.Now().UnixNano())

	sendSuccess(w, map[string]interface{}{
		"tx_hash":   txHash,
		"from":      req.From,
		"to":        req.To,
		"amount":    req.Amount,
		"token":     req.Token,
		"status":    "pending",
		"timestamp": time.Now().Unix(),
	})
}

func handleLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sendSuccess(w, map[string]interface{}{
		"address": req.Address,
		"locked":  true,
	})
}

func handleUnlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sendSuccess(w, map[string]interface{}{
		"address": req.Address,
		"locked":  false,
	})
}

func handleGetLimits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	address := r.URL.Query().Get("address")
	if address == "" {
		sendError(w, "Address parameter required", http.StatusBadRequest)
		return
	}

	// In production, this would query the blockchain
	sendSuccess(w, map[string]interface{}{
		"address":     address,
		"daily_limit": "100000000", // 100 BIRR
		"spent_today": "25000000",  // 25 BIRR
		"remaining":   "75000000",  // 75 BIRR
		"reset_time":  time.Now().Add(24 * time.Hour).Unix(),
	})
}

func handleSetLimits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LimitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sendSuccess(w, map[string]interface{}{
		"address":     req.Address,
		"daily_limit": req.Limit,
		"updated":     true,
	})
}

func handleNetworkStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	network := "testnet"
	if currentRPC == mainnetRPC {
		network = "mainnet"
	}

	sendSuccess(w, map[string]interface{}{
		"network":      network,
		"rpc_url":      currentRPC,
		"chain_id":     config.GetConfig(network).ChainID,
		"block_height": 12345, // In production, query blockchain
		"connected":    true,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	sendSuccess(w, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}
