# EthioWallet FlutterFlow App

EthioWallet is a DeFi mobile app for the Ethiopian Sovereign Blockchain (BIRR), built with FlutterFlow AI.

## Prerequisites

- FlutterFlow AI account
- FlutterFlow CLI installed
- Go backend API running (see Backend section)

## Getting Started

### 1. Start Backend API

```bash
# Option 1: Run locally
cd C:\Users\PC\Documents\BIRR
go run ./cmd/api

# Option 2: Run with Docker
docker-compose up ethiowallet-api
```

The API will be available at `http://localhost:8081`

### 2. Build FlutterFlow App

Navigate to the FlutterFlow workspace:

```bash
cd C:\Users\PC\Documents\BIRR\dapps\ethiowallet\frontend
```

Use FlutterFlow AI to build the app. See `flutterflow-spec.md` for detailed specifications.

### 3. FlutterFlow AI Prompts

Use these prompts to build the app with FlutterFlow AI:

#### Theme Setup
```
Create a FlutterFlow app with an Ethiopian coffee-inspired design. Use deep coffee brown (#4B3621) as primary color, light coffee cream (#D4A574) as secondary, gold/amber (#C9A227) as accent, warm white (#FAF8F5) as background, and dark brown (#3E2723) for text. Use Poppins font family with bold headings and regular body text. Create rounded buttons with 12px corners and cards with 16px corners.
```

#### Authentication Screens
```
Create a login screen with email and password fields, forgot password link, create account link, and social login buttons for Google and Apple. Add a PIN setup screen with 4-digit input and biometric toggle. Use the Ethiopian coffee color scheme.
```

#### Wallet Screens
```
Create a wallet creation screen that displays a 12-word mnemonic phrase with copy button and confirmation checkbox. Create a wallet import screen with 12-word input field and paste button. Use the Ethiopian coffee color scheme.
```

#### Dashboard Screen
```
Create a dashboard screen with a network toggle (Testnet/Mainnet) at the top. Add a balance card showing ETBr and BIRR balances with icons. Add quick action buttons for Send, Receive, Lock, and Settings. Add a daily spending limit progress bar. Add a recent transactions list. Use the Ethiopian coffee color scheme.
```

#### Transfer Screen
```
Create a send screen with recipient address input, QR scan button, amount input, token selector (ETBr/BIRR), network fee estimate, and send/cancel buttons. Use the Ethiopian coffee color scheme.
```

#### API Integration
```
Add API integration to connect to a Go backend at http://localhost:8081. Implement endpoints for wallet creation, import, balance check, transfer, lock, unlock, and daily limits. Add proper error handling and loading states. Store API responses in app state variables.
```

## API Endpoints

### Base URL
- Development: `http://localhost:8081`
- Production: `https://api.ethiowallet.et`

### Available Endpoints

- `POST /api/v1/wallet/create` - Create new wallet
- `POST /api/v1/wallet/import` - Import existing wallet
- `GET /api/v1/wallet/balance` - Get wallet balance
- `POST /api/v1/wallet/transfer` - Transfer tokens
- `POST /api/v1/wallet/lock` - Lock wallet
- `POST /api/v1/wallet/unlock` - Unlock wallet
- `GET /api/v1/wallet/limits` - Get daily spending limits
- `POST /api/v1/wallet/limits/set` - Set daily spending limits
- `GET /api/v1/network/status` - Get network status
- `GET /api/v1/health` - Health check

## Design System

### Ethiopian Coffee Color Palette
- **Primary**: Deep Coffee Brown (#4B3621)
- **Secondary**: Light Coffee Cream (#D4A574)
- **Accent**: Gold/Amber (#C9A227)
- **Background**: Warm White (#FAF8F5)
- **Text**: Dark Brown (#3E2723)

### Typography
- **Headings**: Poppins Bold
- **Body**: Poppins Regular

## Features

- Wallet creation and import
- PIN authentication
- Biometric authentication (fingerprint/face)
- Social login (Google, Apple)
- ETBr and BIRR transfers
- Daily spending limits
- Wallet lock/unlock
- Testnet/Mainnet toggle
- QR code scanning
- Transaction history

## Testing

### Test Backend API

```bash
# Create wallet
curl -X POST http://localhost:8081/api/v1/wallet/create \
  -H "Content-Type: application/json"

# Get balance
curl http://localhost:8081/api/v1/wallet/balance?address=0xYOUR_ADDRESS

# Network status
curl http://localhost:8081/api/v1/network/status
```

### Test FlutterFlow App

1. Use FlutterFlow preview to test in browser
2. Use FlutterFlow mobile app to test on device
3. Build APK/IPA for device testing

## Deployment

### Backend Deployment

```bash
# Build Docker image
docker build -f cmd/api/Dockerfile -t ethiowallet-api:latest .

# Deploy to Kubernetes
kubectl apply -f k8s/api-deployment.yaml
```

### App Deployment

1. Build app in FlutterFlow
2. Download iOS and Android builds
3. Submit to App Store and Google Play

## Documentation

- Full specification: `flutterflow-spec.md`
- Backend API: `cmd/api/main.go`
- Developer portal: `../../docs/developer-portal.md`

## Support

- Email: support@ethiopia-chain.et
- Discord: https://discord.gg/ethiopia-chain
