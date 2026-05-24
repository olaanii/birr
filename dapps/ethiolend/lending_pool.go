package ethiolend

import (
	"errors"
	"math/big"
	"time"
)

var (
	ErrInsufficientCollateral = errors.New("insufficient collateral: need 150% ratio")
	ErrLoanAlreadyExists      = errors.New("loan already exists for this address")
	ErrLoanNotFound           = errors.New("loan not found")
	ErrRateExceeded           = errors.New("interest rate exceeds NBE maximum")
)

// Loan represents a lending loan
type Loan struct {
	Borrower    [20]byte
	Principal   *big.Int
	Collateral  *big.Int // ETBr locked
	Rate        uint8    // Annual %
	StartTime   int64
	DueTime     int64
	CreditScore uint16
}

// LendingPool represents the EthioLend lending pool contract
// This contract provides collateralized lending with on-chain credit scoring
type LendingPool struct {
	PoolID        string
	TotalBIRR     *big.Int
	TotalBorrowed *big.Int
	BaseRate      uint8                 // % per year - capped by NBE
	MaxRate       uint8                 // 18 (NBE legal maximum)
	Depositors    map[[20]byte]*big.Int // address -> deposited ubirr
	Loans         map[[20]byte]*Loan
	ETBrPrice     *big.Int // ETBr price in BIRR (set by NBE oracle)
}

// NewLendingPool creates a new lending pool
func NewLendingPool(poolID string, baseRate uint8, maxRate uint8) *LendingPool {
	return &LendingPool{
		PoolID:        poolID,
		TotalBIRR:     big.NewInt(0),
		TotalBorrowed: big.NewInt(0),
		BaseRate:      baseRate,
		MaxRate:       maxRate,
		Depositors:    make(map[[20]byte]*big.Int),
		Loans:         make(map[[20]byte]*Loan),
		ETBrPrice:     big.NewInt(55), // Default NBE rate
	}
}

// Borrow allows a user to borrow BIRR against ETBr collateral
func (lp *LendingPool) Borrow(borrower [20]byte, birrAmount *big.Int, collateral *big.Int) (*Loan, error) {
	// Check if loan already exists
	if _, exists := lp.Loans[borrower]; exists {
		return nil, ErrLoanAlreadyExists
	}

	// Calculate collateral value
	collateralValue := lp.ETBrToBIRR(collateral)

	// Check collateral ratio (must be >= 150%)
	minCollateral := new(big.Int).Mul(birrAmount, big.NewInt(150))
	minCollateral.Div(minCollateral, big.NewInt(100))

	if collateralValue.Cmp(minCollateral) < 0 {
		return nil, ErrInsufficientCollateral
	}

	// Compute credit score
	creditScore := lp.computeCreditScore(borrower)

	// Determine interest rate based on credit score
	rate := lp.rateForScore(creditScore)
	if rate > lp.MaxRate {
		return nil, ErrRateExceeded
	}

	// Create loan
	loan := &Loan{
		Borrower:    borrower,
		Principal:   birrAmount,
		Collateral:  collateral,
		Rate:        rate,
		StartTime:   time.Now().Unix(),
		DueTime:     time.Now().Unix() + 90*86400, // 90-day loan
		CreditScore: creditScore,
	}

	lp.Loans[borrower] = loan
	lp.TotalBorrowed.Add(lp.TotalBorrowed, birrAmount)

	return loan, nil
}

// Deposit allows users to deposit BIRR into the pool
func (lp *LendingPool) Deposit(depositor [20]byte, amount *big.Int) {
	if _, exists := lp.Depositors[depositor]; !exists {
		lp.Depositors[depositor] = big.NewInt(0)
	}
	lp.Depositors[depositor].Add(lp.Depositors[depositor], amount)
	lp.TotalBIRR.Add(lp.TotalBIRR, amount)
}

// Repay allows a user to repay their loan
func (lp *LendingPool) Repay(borrower [20]byte, amount *big.Int) error {
	loan, exists := lp.Loans[borrower]
	if !exists {
		return ErrLoanNotFound
	}

	// Calculate interest
	elapsed := time.Now().Unix() - loan.StartTime
	years := float64(elapsed) / (365 * 24 * 3600)
	interest := new(big.Int).Mul(loan.Principal, big.NewInt(int64(loan.Rate)))
	interest.Mul(interest, big.NewInt(int64(years*100)))
	interest.Div(interest, big.NewInt(10000))

	totalOwed := new(big.Int).Add(loan.Principal, interest)

	if amount.Cmp(totalOwed) >= 0 {
		// Loan fully repaid
		delete(lp.Loans, borrower)
		lp.TotalBorrowed.Sub(lp.TotalBorrowed, loan.Principal)
	} else {
		// Partial repayment
		loan.Principal.Sub(loan.Principal, amount)
		lp.TotalBorrowed.Sub(lp.TotalBorrowed, amount)
	}

	return nil
}

// computeCreditScore computes a credit score from on-chain history
func (lp *LendingPool) computeCreditScore(addr [20]byte) uint16 {
	// Base score
	score := uint16(300)

	// In production, this would query the blockchain for:
	// - Transaction count (nonce)
	// - Account age
	// - Repayment history
	// - Liquidation history

	// For now, return a default score
	return score + 300 // Return 600 as default
}

// rateForScore determines interest rate based on credit score
func (lp *LendingPool) rateForScore(score uint16) uint8 {
	switch {
	case score >= 700:
		return 8 // excellent
	case score >= 600:
		return 12 // good
	case score >= 500:
		return 15 // fair
	default:
		return 18 // capped at NBE max
	}
}

// ETBrToBIRR converts ETBr to BIRR using the oracle rate
func (lp *LendingPool) ETBrToBIRR(etbr *big.Int) *big.Int {
	return new(big.Int).Mul(etbr, lp.ETBrPrice)
}

// CheckLiquidations checks for undercollateralized loans
func (lp *LendingPool) CheckLiquidations() []([20]byte) {
	liquidated := make([]([20]byte), 0)

	for addr, loan := range lp.Loans {
		collateralValue := lp.ETBrToBIRR(loan.Collateral)
		threshold := new(big.Int).Mul(loan.Principal, big.NewInt(120))
		threshold.Div(threshold, big.NewInt(100))

		if collateralValue.Cmp(threshold) < 0 {
			lp.liquidate(addr, loan)
			liquidated = append(liquidated, addr)
		}
	}

	return liquidated
}

// liquidate liquidates an undercollateralized loan
func (lp *LendingPool) liquidate(borrower [20]byte, loan *Loan) {
	// In production, this would:
	// 1. Seize the collateral
	// 2. Sell the collateral to repay the loan
	// 3. Return any remaining collateral to the borrower
	// 4. Record the liquidation in the borrower's history

	delete(lp.Loans, borrower)
	lp.TotalBorrowed.Sub(lp.TotalBorrowed, loan.Principal)
}

// UpdateRate updates the ETBr/BIRR exchange rate
func (lp *LendingPool) UpdateRate(newRate *big.Int) {
	lp.ETBrPrice = newRate
}

// GetLoan retrieves a loan by borrower address
func (lp *LendingPool) GetLoan(borrower [20]byte) (*Loan, error) {
	loan, exists := lp.Loans[borrower]
	if !exists {
		return nil, ErrLoanNotFound
	}
	return loan, nil
}

// CompileToBytecode compiles the lending pool contract to VM bytecode
func (lp *LendingPool) CompileToBytecode() []byte {
	// Placeholder bytecode
	return []byte{
		// OP_SENDER
		0x01,
		// OP_VALUE
		0x02,
		// OP_LOAD
		0x03,
		// OP_STORE
		0x04,
		// OP_CALL
		0x05,
		// OP_RETURN
		0x06,
	}
}
