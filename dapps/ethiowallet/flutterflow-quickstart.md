# FlutterFlow AI Quick Start Guide

## Prerequisites

- FlutterFlow AI workspace initialized at `C:\Users\PC\Documents\BIRR\dapps\ethiowallet\frontend`
- Go backend API running on `http://localhost:8081`

## Start Backend API

```bash
cd C:\Users\PC\Documents\BIRR
go run ./cmd/api
```

API will be available at `http://localhost:8081`

## Navigate to FlutterFlow Workspace

```bash
cd C:\Users\PC\Documents\BIRR\dapps\ethiowallet\frontend
```

## Build App with FlutterFlow AI

Use these prompts in order to build the EthioWallet app:

### Step 1: Theme Setup
```
Create a FlutterFlow app with an Ethiopian coffee-inspired design. Use deep coffee brown (#4B3621) as primary color, light coffee cream (#D4A574) as secondary, gold/amber (#C9A227) as accent, warm white (#FAF8F5) as background, and dark brown (#3E2723) for text. Use Poppins font family with bold headings and regular body text. Create rounded buttons with 12px corners and cards with 16px corners. Configure for both iOS and Android platforms.
```

### Step 2: Authentication Screens
```
Create a login screen with email and password input fields, forgot password link, create account link, and social login buttons for Google and Apple. Add a PIN setup screen with 4-digit PIN input and biometric toggle switch. Use the Ethiopian coffee color scheme. Add proper validation and error handling.
```

### Step 3: Wallet Creation/Import
```
Create a wallet creation screen that displays a 12-word mnemonic phrase with a copy to clipboard button and confirmation checkbox. Create a wallet import screen with 12-word input field and paste from clipboard button. Add proper validation to ensure 12 words are entered. Use the Ethiopian coffee color scheme.
```

### Step 4: Dashboard
```
Create a dashboard screen with a network toggle switch (Testnet/Mainnet) at the top. Add a balance card showing ETBr and BIRR balances with respective icons. Add quick action buttons for Send, Receive, Lock, and Settings. Add a daily spending limit progress bar showing spent vs remaining. Add a recent transactions list showing the last 5 transactions. Use the Ethiopian coffee color scheme.
```

### Step 5: Send/Transfer
```
Create a send screen with recipient address input field, QR code scan button, amount input field, token selector dropdown (ETBr/BIRR), network fee estimate display, and send/cancel buttons. Add proper validation for address format and amount. Use the Ethiopian coffee color scheme.
```

### Step 6: Receive
```
Create a receive screen with wallet address display, QR code of the address, copy address button, and share button. Add token selector (ETBr/BIRR). Use the Ethiopian coffee color scheme.
```

### Step 7: Daily Spending Limit
```
Create a daily spending limit screen showing current limit, amount spent today, remaining amount, and reset time countdown. Add an edit limit button that opens a dialog to set a new limit. Add a limit history list. Use the Ethiopian coffee color scheme.
```

### Step 8: Lock/Unlock
```
Create a lock wallet screen with a warning message, PIN input field, biometric option, and lock/cancel buttons. Create an unlock wallet screen with PIN input field, biometric option, and unlock button. Use the Ethiopian coffee color scheme.
```

### Step 9: Settings
```
Create a settings screen with profile section, network toggle, security settings (PIN change, biometric settings), daily limit settings, about section, and logout button. Use the Ethiopian coffee color scheme.
```

### Step 10: API Integration
```
Add API integration to connect to the Go backend at http://localhost:8081. Implement the following endpoints:
- POST /api/v1/wallet/create - Create new wallet
- POST /api/v1/wallet/import - Import existing wallet
- GET /api/v1/wallet/balance?address=0x... - Get wallet balance
- POST /api/v1/wallet/transfer - Transfer tokens
- POST /api/v1/wallet/lock - Lock wallet
- POST /api/v1/wallet/unlock - Unlock wallet
- GET /api/v1/wallet/limits?address=0x... - Get daily spending limits
- POST /api/v1/wallet/limits/set - Set daily spending limits
- GET /api/v1/network/status - Get network status
- GET /api/v1/health - Health check

Add proper error handling, loading states, and store API responses in app state variables. Use the Ethiopian coffee color scheme for loading and error states.
```

## Test the Backend API

```bash
# Health check
curl http://localhost:8081/api/v1/health

# Create wallet
curl -X POST http://localhost:8081/api/v1/wallet/create \
  -H "Content-Type: application/json"

# Get balance
curl "http://localhost:8081/api/v1/wallet/balance?address=0x1234567890123456789012345678901234567890"

# Network status
curl http://localhost:8081/api/v1/network/status
```

## Next Steps After FlutterFlow Build

1. Test the app in FlutterFlow preview
2. Test on iOS simulator and Android emulator
3. Build APK/IPA for device testing
4. Test API integration with running backend
5. Deploy backend to production
6. Submit app to App Store and Google Play

## Documentation

- Full specification: `flutterflow-spec.md`
- Backend API: `cmd/api/main.go`
- README: `README.md`
