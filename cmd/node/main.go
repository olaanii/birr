package main

import (
	"crypto/ecdsa"
	"encoding/hex"
	"ethiopia-chain/config"
	"ethiopia-chain/consensus"
	"ethiopia-chain/core"
	"ethiopia-chain/crypto"
	"ethiopia-chain/gateway"
	"ethiopia-chain/p2p"
	"ethiopia-chain/rpc"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

var (
	dataDir      = flag.String("datadir", "./data", "Data directory")
	networkName  = flag.String("network", "testnet", "Network to join (mainnet/testnet)")
	port         = flag.Int("port", 0, "P2P port (overrides network config)")
	rpcPort      = flag.Int("rpcport", 0, "RPC port (overrides network config)")
	wsPort       = flag.Int("wsport", 0, "WebSocket port (overrides network config)")
	bootstrap    = flag.String("bootstrap", "", "Bootstrap peers (overrides network config)")
	whitelist    = flag.String("whitelist", "", "Whitelist file")
	nbeRate      = flag.Float64("nberate", 55.0, "NBE exchange rate")
	apiKey       = flag.String("apikey", "", "RPC API key")
	validatorID  = flag.String("validator", "", "Validator ID")
	genesis      = flag.Bool("genesis", false, "Create genesis block")
	enableFaucet = flag.Bool("faucet", false, "Enable faucet (testnet only)")
)

func main() {
	flag.Parse()

	// Load network configuration
	netConfig := config.GetConfig(*networkName)
	if netConfig == nil {
		log.Fatalf("invalid network: %s (use 'mainnet' or 'testnet')", *networkName)
	}

	// Override ports if specified
	p2pPort := netConfig.P2PPort
	if *port != 0 {
		p2pPort = *port
	}
	rpcServerPort := netConfig.RPCPort
	if *rpcPort != 0 {
		rpcServerPort = *rpcPort
	}
	wsServerPort := netConfig.WSPort
	if *wsPort != 0 {
		wsServerPort = *wsPort
	}
	_ = wsServerPort // WebSocket support to be added later

	// Override bootstrap peers if specified
	bootstrapPeers := netConfig.BootstrapPeers
	if *bootstrap != "" {
		bootstrapPeers = []string{*bootstrap}
	}

	// Create data directory
	if err := os.MkdirAll(*dataDir, 0755); err != nil {
		log.Fatalf("failed to create data directory: %v", err)
	}

	// Open storage
	db, err := storage.Open(filepath.Join(*dataDir, "chain"))
	if err != nil {
		log.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	// Initialize state DB
	stateDB := state.NewStateDB(db)

	// Initialize blockchain
	blockchain := core.NewBlockchain(db)

	// Load genesis from network config
	genesisState := config.GetGenesis(netConfig.ChainID)
	if genesisState == nil {
		log.Fatalf("failed to load genesis for network: %s", netConfig.ChainID)
	}

	// Check if genesis exists
	genesisPath := filepath.Join(*dataDir, "genesis")
	if _, err := os.Stat(genesisPath); os.IsNotExist(err) {
		if *genesis {
			// Create genesis block from network config
			genesisBlock := core.GenesisBlock()
			blockchain.Initialize(genesisBlock)

			// Initialize genesis accounts
			for _, acc := range genesisState.Accounts {
				// Convert string address to [20]byte
				addressBytes, err := hex.DecodeString(acc.Address[2:])
				if err != nil {
					log.Printf("failed to decode address %s: %v", acc.Address, err)
					continue
				}
				var address [20]byte
				copy(address[:], addressBytes)

				// Set ETBr balance (native token)
				if etbrBalanceStr, ok := acc.Balance["uetbr"]; ok {
					balance, err := config.ParseBalance(etbrBalanceStr)
					if err != nil {
						log.Printf("failed to parse ETBr balance for %s: %v", acc.Address, err)
					} else {
						stateDB.SetBalance(address, balance)
					}
				}

				// Set nonce
				account := stateDB.GetOrCreateAccount(address)
				account.Nonce = acc.Nonce
			}

			// Save genesis marker
			os.WriteFile(genesisPath, []byte(netConfig.ChainID), 0644)
			log.Printf("Genesis block created for %s", netConfig.NetworkName)
		} else {
			log.Fatal("Genesis block not found. Use -genesis flag to create it.")
		}
	} else {
		// Load existing chain
		log.Println("Loading existing blockchain...")
	}

	// Generate or load private key
	privKey, err := loadOrGenerateKey(filepath.Join(*dataDir, "node.key"))
	if err != nil {
		log.Fatalf("failed to load/generate key: %v", err)
	}

	// Initialize P2P node
	node, err := p2p.NewNode("0.0.0.0", uint16(p2pPort), privKey)
	if err != nil {
		log.Fatalf("failed to create P2P node: %v", err)
	}

	// Load whitelist if provided
	if *whitelist != "" {
		if err := node.Whitelist.LoadFromFile(*whitelist); err != nil {
			log.Printf("failed to load whitelist: %v", err)
		}
	}

	// Start P2P node
	if err := node.Start(); err != nil {
		log.Fatalf("failed to start P2P node: %v", err)
	}
	defer node.Stop()

	log.Printf("P2P node started on port %d", p2pPort)

	// Connect to bootstrap peers
	for _, peer := range bootstrapPeers {
		log.Printf("Connecting to bootstrap peer: %s", peer)
		// In production, actual connection logic would go here
	}

	// Initialize consensus
	validatorSet := consensus.NewValidatorSet()
	if *validatorID != "" {
		// Add this node as validator
		validatorSet.AddValidator(*validatorID, &privKey.PublicKey, 10)
	}
	consensusEngine := consensus.NewConsensusEngine(&validatorSet, 0.67)
	_ = consensusEngine // Used in production

	// Initialize gateway
	onrampGateway := gateway.NewOnRampGateway(stateDB, *nbeRate)
	log.Printf("Gateway initialized with NBE rate: %.2f", *nbeRate)
	_ = onrampGateway // Used in production

	// Initialize faucet for testnet (commented out temporarily)
	// var faucet *network.Faucet
	// if netConfig.IsTestnet && (*enableFaucet || netConfig.FaucetEnabled) {
	// 	faucet = network.DefaultTestnetFaucet()
	// 	log.Println("Testnet faucet enabled")
	// }
	// _ = faucet // Used in production

	// Set handlers for P2P node
	// Note: Using adapter for interface compatibility
	// adapter := p2p.NewBlockchainAdapter(blockchain)
	// node.SetBlockchainHandler(adapter)
	// node.SetVoteHandler(consensusEngine)

	// Initialize RPC server
	rpcServer := rpc.NewServer(rpcServerPort, blockchain, stateDB)
	if *apiKey != "" {
		rpcServer.SetAPIKey(*apiKey)
	}
	rpcServer.AddMiddleware(rpc.LoggingMiddleware)

	// Start RPC server
	go func() {
		log.Printf("RPC server started on port %d", rpcServerPort)
		if err := rpcServer.Start(); err != nil {
			log.Fatalf("RPC server error: %v", err)
		}
	}()

	// Print node info
	nodeID := node.GetID()
	fmt.Println("========================================")
	fmt.Println("Ethiopian Sovereign Blockchain Node")
	fmt.Println("========================================")
	fmt.Printf("Network: %s\n", netConfig.NetworkName)
	fmt.Printf("Chain ID: %s\n", netConfig.ChainID)
	fmt.Printf("Node ID: %s\n", nodeID)
	fmt.Printf("P2P Port: %d\n", p2pPort)
	fmt.Printf("RPC Port: %d\n", rpcServerPort)
	fmt.Printf("Data Dir: %s\n", *dataDir)
	fmt.Printf("Validator ID: %s\n", *validatorID)
	fmt.Println("========================================")

	// Keep node running
	select {}
}

// loadOrGenerateKey loads an existing key or generates a new one
func loadOrGenerateKey(path string) (*ecdsa.PrivateKey, error) {
	// Check if key file exists
	if _, err := os.Stat(path); err == nil {
		// Load existing key
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return crypto.HexToPrivKey(string(data))
	}

	// Generate new key
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	// Save key
	privKeyHex := crypto.PrivKeyToHex(privKey)
	if err := os.WriteFile(path, []byte(privKeyHex), 0600); err != nil {
		return nil, err
	}

	return privKey, nil
}
