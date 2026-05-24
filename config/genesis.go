package config

import (
	"encoding/json"
	"errors"
	"math/big"
)

// GenesisValidator represents a validator in the genesis block
type GenesisValidator struct {
	Address      string `json:"address"`
	PubKey       string `json:"pub_key"`
	Stake        string `json:"stake"` // in native denom
	ConsensusKey string `json:"consensus_key"`
}

// GenesisAccount represents an account in the genesis block
type GenesisAccount struct {
	Address string            `json:"address"`
	Balance map[string]string `json:"balance"` // denom -> amount
	Nonce   uint64            `json:"nonce"`
	Code    []byte            `json:"code,omitempty"`    // Contract bytecode
	Storage map[string]string `json:"storage,omitempty"` // Contract storage
}

// ChainParams defines the blockchain parameters
type ChainParams struct {
	MaxValidators    int     `json:"max_validators"`
	MinStake         string  `json:"min_stake"`          // e.g., "1000000uetbr"
	SlashFraction    string  `json:"slash_fraction"`     // e.g., "0.05"
	BIRRReserveRatio float64 `json:"birr_reserve_ratio"` // 1.0 = 100% backed
	MintAuthority    string  `json:"mint_authority"`     // NBE address
	GatewayAuthority string  `json:"gateway_authority"`  // Gateway operator address
	ProposerReward   string  `json:"proposer_reward"`    // Block reward
}

// GenesisState represents the genesis state of the blockchain
type GenesisState struct {
	ChainID     string             `json:"chain_id"`
	GenesisTime string             `json:"genesis_time"`
	Validators  []GenesisValidator `json:"validators"`
	Accounts    []GenesisAccount   `json:"accounts"`
	Params      ChainParams        `json:"params"`
}

// TestnetGenesis is the genesis state for the testnet
var TestnetGenesis = GenesisState{
	ChainID:     "ethiopia-test",
	GenesisTime: "2024-01-01T00:00:00Z",
	Params: ChainParams{
		MaxValidators:    5,
		MinStake:         "100000uetbr",
		SlashFraction:    "0.05",
		BIRRReserveRatio: 1.0,
		MintAuthority:    "0xNBE_TEST_AUTHORITY",
		GatewayAuthority: "0xGATEWAY_TEST_OPERATOR",
		ProposerReward:   "100uetbr",
	},
	Validators: []GenesisValidator{
		{
			Address:      "0xTEST_VALIDATOR_1",
			PubKey:       "test_pub_key_1",
			Stake:        "1000000uetbr",
			ConsensusKey: "test_consensus_key_1",
		},
		{
			Address:      "0xTEST_VALIDATOR_2",
			PubKey:       "test_pub_key_2",
			Stake:        "1000000uetbr",
			ConsensusKey: "test_consensus_key_2",
		},
	},
	Accounts: []GenesisAccount{
		{
			Address: "0xNBE_TEST_AUTHORITY",
			Balance: map[string]string{
				"uetbr": "1000000000000000", // 1,000,000 ETBr
				"ubirr": "5000000000000000", // 5,000,000 BIRR
			},
			Nonce: 0,
		},
		{
			Address: "0xGATEWAY_TEST_OPERATOR",
			Balance: map[string]string{
				"uetbr": "100000000000000", // 100,000 ETBr
				"ubirr": "500000000000000", // 500,000 BIRR
			},
			Nonce: 0,
		},
		// Test accounts for developers
		{
			Address: "0xDEV_ACCOUNT_1",
			Balance: map[string]string{
				"uetbr": "10000000000000", // 10,000 ETBr
				"ubirr": "50000000000000", // 50,000 BIRR
			},
			Nonce: 0,
		},
		{
			Address: "0xDEV_ACCOUNT_2",
			Balance: map[string]string{
				"uetbr": "10000000000000", // 10,000 ETBr
				"ubirr": "50000000000000", // 50,000 BIRR
			},
			Nonce: 0,
		},
	},
}

// MainnetGenesis is the genesis state for the mainnet
var MainnetGenesis = GenesisState{
	ChainID:     "ethiopia-1",
	GenesisTime: "2024-06-01T00:00:00Z",
	Params: ChainParams{
		MaxValidators:    21,
		MinStake:         "1000000uetbr",
		SlashFraction:    "0.05",
		BIRRReserveRatio: 1.0,
		MintAuthority:    "0xNBE_MAINNET_AUTHORITY",
		GatewayAuthority: "0xGATEWAY_MAINNET_OPERATOR",
		ProposerReward:   "100uetbr",
	},
	Validators: []GenesisValidator{
		// Production validators would be added here
		// These would be real NBE, CBE, and bank validators
	},
	Accounts: []GenesisAccount{
		{
			Address: "0xNBE_MAINNET_AUTHORITY",
			Balance: map[string]string{
				"uetbr": "1000000000000000000", // 1,000,000,000 ETBr
				"ubirr": "5000000000000000000", // 5,000,000,000 BIRR
			},
			Nonce: 0,
		},
		{
			Address: "0xGATEWAY_MAINNET_OPERATOR",
			Balance: map[string]string{
				"uetbr": "100000000000000000", // 100,000,000 ETBr
				"ubirr": "500000000000000000", // 500,000,000 BIRR
			},
			Nonce: 0,
		},
	},
}

// LoadGenesis loads genesis state from JSON bytes
func LoadGenesis(data []byte) (*GenesisState, error) {
	var genesis GenesisState
	err := json.Unmarshal(data, &genesis)
	if err != nil {
		return nil, err
	}
	return &genesis, nil
}

// SaveGenesis saves genesis state to JSON bytes
func SaveGenesis(genesis *GenesisState) ([]byte, error) {
	return json.MarshalIndent(genesis, "", "  ")
}

// GetGenesis returns the genesis state for the given chain ID
func GetGenesis(chainID string) *GenesisState {
	switch chainID {
	case Mainnet.ChainID:
		return &MainnetGenesis
	case Testnet.ChainID:
		return &TestnetGenesis
	default:
		return nil
	}
}

// ParseBalance parses a balance string to a big.Int
func ParseBalance(balance string) (*big.Int, error) {
	b := new(big.Int)
	_, ok := b.SetString(balance, 10)
	if !ok {
		return nil, errors.New("invalid balance format")
	}
	return b, nil
}
