package config

// NetworkConfig defines the configuration for a blockchain network
type NetworkConfig struct {
	ChainID         string   // Unique chain identifier
	NetworkName     string   // Human-readable network name
	GenesisFile     string   // Path to genesis file
	P2PPort         int      // P2P network port
	RPCPort         int      // JSON-RPC port
	WSPort          int      // WebSocket port
	BootstrapPeers  []string // Bootstrap peer addresses
	IsTestnet       bool     // Whether this is a testnet
	FaucetEnabled   bool     // Whether faucet is enabled
	BlockTime       int      // Block time in seconds
	MaxBlockSize    int      // Maximum block size in bytes
	GasLimit        uint64   // Block gas limit
	NativeDenom     string   // Native token denomination (e.g., "uetbr")
	StableDenom     string   // Stable token denomination (e.g., "ubirr")
}

// Mainnet is the production network configuration
var Mainnet = NetworkConfig{
	ChainID:      "ethiopia-1",
	NetworkName:  "EthiopiaChain Mainnet",
	GenesisFile:  "/etc/ethiopia-chain/genesis-mainnet.json",
	P2PPort:      26656,
	RPCPort:      8545,
	WSPort:       8546,
	IsTestnet:    false,
	FaucetEnabled: false,
	BlockTime:    4,
	MaxBlockSize: 2_000_000,
	GasLimit:     10_000_000,
	NativeDenom:  "uetbr", // micro-ETBr (1 ETBr = 1,000,000 uetbr)
	StableDenom:  "ubirr", // micro-BIRR
	BootstrapPeers: []string{
		"nbe-node-1.nbe.gov.et:26656",
		"cbe-validator.cbe.com.et:26656",
		"awash-validator.awashbank.com:26656",
	},
}

// Testnet is the development network configuration
var Testnet = NetworkConfig{
	ChainID:      "ethiopia-test",
	NetworkName:  "EthiopiaChain Testnet",
	GenesisFile:  "/etc/ethiopia-chain/genesis-testnet.json",
	P2PPort:      36656,
	RPCPort:      9545,
	WSPort:       9546,
	IsTestnet:    true,
	FaucetEnabled: true,
	BlockTime:    2, // Faster for development
	MaxBlockSize: 4_000_000, // Larger for testing
	GasLimit:     50_000_000,
	NativeDenom:  "uetbr",
	StableDenom:  "ubirr",
	BootstrapPeers: []string{
		"testnet-1.dev.ethiopia-chain.et:36656",
		"testnet-2.dev.ethiopia-chain.et:36656",
	},
}

// GetConfig returns the network configuration for the given chain ID
func GetConfig(chainID string) *NetworkConfig {
	switch chainID {
	case Mainnet.ChainID:
		return &Mainnet
	case Testnet.ChainID:
		return &Testnet
	default:
		return nil
	}
}
