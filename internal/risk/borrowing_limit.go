package risk

import "errors"

const basisPoints int64 = 10_000

type BorrowResult struct {
	Allowed   bool  `json:"allowed"`
	MaxDebt   int64 `json:"max_debt"`
	TotalDebt int64 `json:"total_debt"`
}

// EvaluateBorrow checks whether a proposed borrow remains within the collateral limit.
// Money values use the same unit and are assumed to be non-negative.
func EvaluateBorrow(collateralValue, existingDebt, additionalBorrow, maxLTVBPS int64) (BorrowResult, error) {
	// TODO: reject invalid LTV, calculate max debt and total debt, and return the result.
	return BorrowResult{}, errors.New("Implement EvaluateBorrow")
}
