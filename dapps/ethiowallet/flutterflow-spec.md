# EthioWallet FlutterFlow App Specification

## Design System

### Ethiopian Coffee Color Palette
- **Primary Color**: Deep Coffee Brown (#4B3621)
- **Secondary Color**: Light Coffee Cream (#D4A574)
- **Accent Color**: Gold/Amber (#C9A227)
- **Background Color**: Warm White (#FAF8F5)
- **Text Color**: Dark Brown (#3E2723)
- **Success Color**: Green (#2E7D32)
- **Error Color**: Red (#C62828)
- **Warning Color**: Orange (#F57C00)

### Typography
- **Headings**: Poppins Bold (24px, 20px, 16px)
- **Body**: Poppins Regular (14px, 12px)
- **Buttons**: Poppins Semi-Bold (16px, 14px)

### Components
- **Primary Button**: Coffee brown background, white text, rounded corners (12px)
- **Secondary Button**: Coffee cream background, dark brown text, rounded corners (12px)
- **Card**: White background, subtle shadow, rounded corners (16px)
- **Input Field**: Light gray border, rounded corners (8px), coffee brown text
- **Toggle**: Coffee brown when active, gray when inactive

## Screen Specifications

### 1. Splash Screen
- Logo centered (EthioWallet branding)
- Ethiopian coffee bean pattern background
- Loading spinner in accent color
- Auto-transition to login screen after 2 seconds

### 2. Login/Signup Screen
- Logo at top
- Email/phone input field
- Password input field
- "Forgot Password" link
- "Create Account" link
- Primary button: "Login"
- Social login buttons: Google, Apple
- Biometric login option (fingerprint/face icon)

### 3. PIN Setup Screen
- Title: "Create PIN"
- 4-digit PIN input (dots)
- Confirm PIN input
- "Use Biometrics" toggle
- Primary button: "Continue"

### 4. Wallet Creation Screen
- Title: "Create New Wallet"
- Warning: "Save your recovery phrase securely"
- 12-word mnemonic phrase display (tap to reveal)
- "Copy to Clipboard" button
- "I've saved my phrase" checkbox
- Primary button: "Continue"

### 5. Wallet Import Screen
- Title: "Import Wallet"
- Recovery phrase input (12 words)
- "Paste from Clipboard" button
- Primary button: "Import Wallet"

### 6. Dashboard Screen
- Header: Network toggle (Testnet/Mainnet)
- Balance card:
  - ETBr balance with icon
  - BIRR balance with icon
  - Total value in BIRR
- Quick actions row:
  - Send button
  - Receive button
  - Lock button
  - Settings button
- Daily spending limit progress bar
- Recent transactions list (last 5)
- Bottom navigation: Home, Send, Receive, Settings

### 7. Send/Transfer Screen
- Title: "Send"
- Recipient address input field
- QR code scan button
- Amount input field
- Token selector (ETBr/BIRR)
- Network fee estimate
- Primary button: "Send"
- Secondary button: "Cancel"

### 8. Receive Screen
- Title: "Receive"
- Wallet address display
- QR code of address
- "Copy Address" button
- "Share" button
- Token selector (ETBr/BIRR)

### 9. Daily Spending Limit Screen
- Title: "Daily Spending Limit"
- Current limit display
- Spent today display
- Remaining display
- Edit limit button
- Limit history list
- Reset time countdown

### 10. Lock/Unlock Screen
- Title: "Lock Wallet"
- Warning message
- PIN input
- Biometric option
- Primary button: "Lock"
- Secondary button: "Cancel"

### 11. Unlock Screen
- Title: "Unlock Wallet"
- PIN input
- Biometric option
- Primary button: "Unlock"

### 12. Settings Screen
- Profile section
- Network toggle
- Security settings
- PIN change
- Biometric settings
- Daily limit settings
- About section
- Logout button

## API Integration

### Base URL
- Development: `http://localhost:8080`
- Production: `https://api.ethiowallet.et`

### Endpoints

#### Create Wallet
```
POST /api/v1/wallet/create
Response: {
  "success": true,
  "data": {
    "address": "0x...",
    "public_key": "...",
    "private_key": "..."
  }
}
```

#### Import Wallet
```
POST /api/v1/wallet/import
Request: { "address": "0x..." }
Response: {
  "success": true,
  "data": { "address": "0x...", "imported": true }
}
```

#### Get Balance
```
GET /api/v1/wallet/balance?address=0x...
Response: {
  "success": true,
  "data": {
    "address": "0x...",
    "uetbr": "10000000000",
    "ubirr": "50000000000",
    "nonce": 0
  }
}
```

#### Transfer
```
POST /api/v1/wallet/transfer
Request: {
  "from": "0x...",
  "to": "0x...",
  "amount": "1000000",
  "token": "ubirr"
}
Response: {
  "success": true,
  "data": {
    "tx_hash": "0x...",
    "from": "0x...",
    "to": "0x...",
    "amount": "1000000",
    "token": "ubirr",
    "status": "pending",
    "timestamp": 1234567890
  }
}
```

#### Lock Wallet
```
POST /api/v1/wallet/lock
Request: { "address": "0x..." }
Response: {
  "success": true,
  "data": { "address": "0x...", "locked": true }
}
```

#### Unlock Wallet
```
POST /api/v1/wallet/unlock
Request: { "address": "0x..." }
Response: {
  "success": true,
  "data": { "address": "0x...", "locked": false }
}
```

#### Get Limits
```
GET /api/v1/wallet/limits?address=0x...
Response: {
  "success": true,
  "data": {
    "address": "0x...",
    "daily_limit": "100000000",
    "spent_today": "25000000",
    "remaining": "75000000",
    "reset_time": 1234567890
  }
}
```

#### Set Limits
```
POST /api/v1/wallet/limits/set
Request: {
  "address": "0x...",
  "limit": "100000000"
}
Response: {
  "success": true,
  "data": {
    "address": "0x...",
    "daily_limit": "100000000",
    "updated": true
  }
}
```

#### Network Status
```
GET /api/v1/network/status
Response: {
  "success": true,
  "data": {
    "network": "testnet",
    "rpc_url": "https://testnet-rpc.ethiopia-chain.et:9545",
    "chain_id": "ethiopia-test",
    "block_height": 12345,
    "connected": true
  }
}
```

## Authentication Flow

### PIN Authentication
1. User enters 4-digit PIN
2. PIN is hashed and stored securely
3. PIN is required for sensitive operations (send, lock, settings)
4. PIN timeout after 3 failed attempts (lock for 5 minutes)

### Biometric Authentication
1. User enables biometrics in settings
2. Fingerprint or Face ID used for quick unlock
3. Falls back to PIN if biometrics fail
4. Biometrics optional but recommended

### Social Login
1. Google OAuth integration
2. Apple Sign-In integration
3. Social login creates account but wallet still requires PIN
4. Social login used for account recovery

## Security Features

### Secure Storage
- Private keys encrypted and stored in secure storage
- PIN hashed with bcrypt
- Biometric data never stored (uses device biometrics)

### Transaction Security
- All transactions require PIN/biometric confirmation
- Daily spending limits enforced
- Wallet lock prevents all transactions

### Network Security
- SSL/TLS for all API calls
- Certificate pinning for production
- API key authentication

## FlutterFlow Implementation Steps

### Step 1: Create Project Structure
- Create FlutterFlow project with iOS and Android
- Set up custom theme with Ethiopian coffee colors
- Define custom fonts (Poppins)

### Step 2: Create Design System
- Add custom colors to FlutterFlow theme
- Create reusable components (buttons, cards, inputs)
- Set up typography styles

### Step 3: Build Authentication Screens
- Splash screen
- Login/Signup screen
- PIN setup screen
- Biometric integration

### Step 4: Build Wallet Screens
- Wallet creation screen
- Wallet import screen
- Dashboard screen
- Send/Receive screens

### Step 5: Build Management Screens
- Daily spending limit screen
- Lock/Unlock screens
- Settings screen

### Step 6: API Integration
- Add API client to FlutterFlow
- Implement all API endpoints
- Add error handling
- Add loading states

### Step 7: Testing
- Test on iOS simulator
- Test on Android emulator
- Test on physical devices
- Test API integration

### Step 8: Deployment
- Build iOS app
- Build Android app
- Submit to App Store
- Submit to Google Play

## FlutterFlow AI Prompts

Use these prompts with FlutterFlow AI to build the app:

### Theme Setup
"Create a FlutterFlow app with an Ethiopian coffee-inspired design. Use deep coffee brown (#4B3621) as primary color, light coffee cream (#D4A574) as secondary, gold/amber (#C9A227) as accent, warm white (#FAF8F5) as background, and dark brown (#3E2723) for text. Use Poppins font family with bold headings and regular body text. Create rounded buttons with 12px corners and cards with 16px corners."

### Authentication Screens
"Create a login screen with email and password fields, forgot password link, create account link, and social login buttons for Google and Apple. Add a PIN setup screen with 4-digit input and biometric toggle. Use the Ethiopian coffee color scheme."

### Wallet Screens
"Create a wallet creation screen that displays a 12-word mnemonic phrase with copy button and confirmation checkbox. Create a wallet import screen with 12-word input field and paste button. Use the Ethiopian coffee color scheme."

### Dashboard Screen
"Create a dashboard screen with a network toggle (Testnet/Mainnet) at the top. Add a balance card showing ETBr and BIRR balances with icons. Add quick action buttons for Send, Receive, Lock, and Settings. Add a daily spending limit progress bar. Add a recent transactions list. Use the Ethiopian coffee color scheme."

### Transfer Screen
"Create a send screen with recipient address input, QR scan button, amount input, token selector (ETBr/BIRR), network fee estimate, and send/cancel buttons. Use the Ethiopian coffee color scheme."

### API Integration
"Add API integration to connect to a Go backend at http://localhost:8080. Implement endpoints for wallet creation, import, balance check, transfer, lock, unlock, and daily limits. Add proper error handling and loading states. Store API responses in app state variables."

## Next Steps

1. Use FlutterFlow AI to create the app structure
2. Build screens using the specifications above
3. Integrate with the Go backend API
4. Test on both iOS and Android
5. Deploy to app stores
