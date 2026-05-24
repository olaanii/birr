# EthiopiaChain Developer Portal

Welcome to the Ethiopian Sovereign Blockchain developer documentation.

## Network Information

### Testnet
- **RPC URL**: https://testnet-rpc.ethiopia-chain.et:9545
- **WebSocket URL**: wss://testnet-rpc.ethiopia-chain.et:9546
- **Block Explorer**: https://explorer-test.ethiopia-chain.et
- **Chain ID**: ethiopia-test
- **Block Time**: 2 seconds
- **Gas Limit**: 50,000,000

### Mainnet
- **RPC URL**: https://rpc.ethiopia-chain.et:8545
- **WebSocket URL**: wss://rpc.ethiopia-chain.et:8546
- **Block Explorer**: https://explorer.ethiopia-chain.et
- **Chain ID**: ethiopia-1
- **Block Time**: 4 seconds
- **Gas Limit**: 10,000,000

## Getting Test Tokens

### Testnet Faucet
Request test tokens from the faucet:

```bash
curl -X POST https://faucet.ethiopia-chain.et/drip \
  -H "Content-Type: application/json" \
  -d '{"address": "0xYOUR_ADDRESS"}'
```

The faucet provides:
- 10,000 test ETBr (uetbr)
- 50,000 test BIRR (ubirr)

**Cooldown**: 24 hours per address

## Building from Source

### Prerequisites
- Go 1.21 or later
- Git

### Clone and Build
```bash
git clone https://github.com/ethiopia-chain/ethiopia-chain.git
cd ethiopia-chain
go mod download
go build -o ethiopia-chain ./cmd/node
```

## Running a Node

### Testnet Node
```bash
./ethiopia-chain \
  --network testnet \
  --datadir ./data \
  --genesis \
  --faucet
```

### Mainnet Node
```bash
./ethiopia-chain \
  --network mainnet \
  --datadir ./data
```

### Docker
```bash
docker-compose up -d ethiopia-chain-testnet
```

## Deploying Smart Contracts

### Compile Contract
```bash
ethiopia-chain-cli contract compile \
  --source ./mycontract.sol \
  --output ./mycontract.bin
```

### Deploy Contract
```bash
ethiopia-chain-cli contract deploy \
  --bytecode ./mycontract.bin \
  --network testnet \
  --from 0xYOUR_ADDRESS \
  --gas 5000000
```

## JSON-RPC API Reference

### Blockchain Methods

#### Get Block Number
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
```

#### Get Block by Number
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["0x1", true],"id":1}'
```

#### Get Transaction by Hash
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_getTransactionByHash","params":["0xTX_HASH"],"id":1}'
```

### Account Methods

#### Get Balance
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_getBalance","params":["0xADDRESS", "latest"],"id":1}'
```

#### Get Transaction Count (Nonce)
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_getTransactionCount","params":["0xADDRESS", "latest"],"id":1}'
```

### BIRR-Specific Methods

#### Mint BIRR (Permissioned)
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"birr_mint","params":["0xADDRESS", "1000000"], "id":1}'
```

#### Get Onramp Status
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"birr_getOnrampStatus","params":[],"id":1}'
```

### Network Methods

#### Get Peer Count
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'
```

#### Get Network Version
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_version","params":[],"id":1}'
```

### Admin Methods

#### Add Peer
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"admin_addPeer","params":["peer.address:port"],"id":1}'
```

#### Get Node Info
```bash
curl -X POST https://testnet-rpc.ethiopia-chain.et:9545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"admin_nodeInfo","params":[],"id":1}'
```

## dApp Development

### EthioWallet
Smart wallet with KYC levels, social recovery, and daily spending limits.

### EthioPay
Merchant payment system with automatic VAT deduction and multi-party payment splits.

### EthioLend
Collateralized lending platform with on-chain credit scoring.

## Mainnet Access

### Requirements
- NBE-issued integrator license
- Whitelisted IP address
- Security audit

### Apply for Access
Apply at: https://nbe.gov.et/blockchain-integration

## Support

- **Email**: support@ethiopia-chain.et
- **Discord**: https://discord.gg/ethiopia-chain
- **Documentation**: https://docs.ethiopia-chain.et
