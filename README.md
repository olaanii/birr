# Ethiopian Sovereign Blockchain

A 100% proprietary Ethiopian Sovereign Blockchain built from scratch in Go.

## Features

- **Custom Consensus**: Ethiopian Delegated Proof of Authority (EDoA) with round-robin proposers and 2/3 majority
- **Dual Token System**: ETBr (native token) and BIRR (stable coin pegged to Ethiopian Birr)
- **Merkle Patricia Trie**: Custom implementation for state storage
- **Custom Bytecode VM**: Simpler instruction set with compiler
- **Permissioned P2P Network**: TCP-based with IP whitelisting
- **One-Way Fiat Gateway**: NBE-compliant onramp with audit trail
- **JSON-RPC API**: Full external integrator API
- **Custom Storage**: LevelDB-compatible disk storage layer

## Project Structure

```
ethiopia-chain/
├── cmd/
│   └── node/
│       └── main.go          # CLI interface
├── consensus/
│   ├── edoa.go               # EDoA consensus engine
│   ├── validator.go         # Validator set management
│   └── vote.go               # Vote handling
├── core/
│   ├── block.go              # Block structure
│   ├── blockchain.go         # Chain management
│   └── transaction.go        # Transaction types
├── crypto/
│   ├── hash.go               # SHA-256 hashing
│   └── keys.go               # ECDSA key management
├── gateway/
│   ├── audit.go              # NBE audit log
│   └── onramp.go             # Fiat onramp
├── p2p/
│   ├── discovery.go          # Peer discovery
│   ├── node.go               # P2P node
│   ├── peer.go               # Peer connection
│   ├── protocol.go           # P2P protocol
│   ├── sync.go               # Chain synchronization
│   └── whitelist.go          # IP whitelisting
├── rpc/
│   ├── handlers.go           # RPC method handlers
│   ├── middleware.go         # RPC middleware
│   └── server.go             # JSON-RPC server
├── state/
│   ├── account.go            # Account structure
│   ├── errors.go             # State errors
│   ├── journal.go            # State journal
│   └── statedb.go            # State database
├── storage/
│   ├── batch.go              # Batch operations
│   ├── leveldb.go            # LevelDB-compatible storage
│   ├── sstable.go            # SSTable implementation
│   └── wal.go                # Write-Ahead Log
├── trie/
│   ├── encoding.go           # Nibble encoding
│   ├── mpt.go                # Merkle Patricia Trie
│   └── node.go               # Trie nodes
└── vm/
    ├── compiler/
    │   ├── codegen.go        # Code generation
    │   ├── lexer.go          # Lexical analysis
    │   └── parser.go         # Parsing
    ├── memory.go             # VM memory
    ├── opcodes.go            # VM opcodes
    ├── stack.go              # VM stack
    └── vm.go                 # Virtual Machine
```

## Building

```bash
go build -o ethiopia-chain ./cmd/node
```

## Running

```bash
# Create genesis block
./ethiopia-chain -genesis -datadir ./data

# Start node
./ethiopia-chain -datadir ./data -port 30303 -rpcport 8545
```

## CLI Flags

- `-datadir`: Data directory (default: ./data)
- `-port`: P2P port (default: 30303)
- `-rpcport`: RPC port (default: 8545)
- `-bootstrap`: Bootstrap peers
- `-whitelist`: Whitelist file
- `-nberate`: NBE exchange rate (default: 55.0)
- `-apikey`: RPC API key
- `-validator`: Validator ID
- `-genesis`: Create genesis block

## JSON-RPC API

### Blockchain Methods

- `eth_getBlockByNumber`: Get block by number
- `eth_getBlockByHash`: Get block by hash
- `eth_blockNumber`: Get current block number
- `eth_getBalance`: Get account balance
- `eth_getTransactionCount`: Get transaction count (nonce)
- `eth_sendRawTransaction`: Send raw transaction
- `eth_call`: Execute contract call

### BIRR-Specific Methods

- `birr_mint`: Mint BIRR (permissioned)
- `birr_getOnrampStatus`: Get onramp status

### Network Methods

- `net_peerCount`: Get peer count
- `net_version`: Get network version

### Admin Methods

- `admin_addPeer`: Add peer
- `admin_nodeInfo`: Get node information

## Testing

```bash
go test ./...
```

## License

Proprietary - Ethiopian Sovereign Blockchain
