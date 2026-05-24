## Navigation Graph
```
DailyLimitPage (no outgoing navigation)
DashboardPage → DailyLimitPage, LockWalletPage, ReceivePage, SendPage, SettingsPage
LockWalletPage → UnlockWalletPage
PinSetupPage → DashboardPage
ReceivePage (no outgoing navigation)
ResetPasswordPage (no outgoing navigation)
SendPage (no outgoing navigation)
SettingsPage → DailyLimitPage, PinSetupPage
SignInPage [initial] → ResetPasswordPage, WalletCreatePage, WalletImportPage
UnlockWalletPage → DashboardPage
WalletCreatePage → PinSetupPage, WalletImportPage
WalletImportPage → PinSetupPage
```

