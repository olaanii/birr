package state

import "errors"

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrInsufficientBalance  = errors.New("insufficient balance")
	ErrInvalidNonce         = errors.New("invalid nonce")
	ErrUnauthorized         = errors.New("unauthorized operation")
	ErrInvalidKYCLevel      = errors.New("invalid KYC level")
	ErrContractExecution   = errors.New("contract execution error")
	ErrStateCorruption      = errors.New("state corruption detected")
)
