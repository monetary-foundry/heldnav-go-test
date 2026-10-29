package desk

type Market struct {
	ID               string `json:"id"`
	CollateralSymbol string `json:"collateral_symbol"`
	DebtSymbol       string `json:"debt_symbol"`
	MaxLTVBPS        int64  `json:"max_ltv_bps"`
}

type Position struct {
	ID              string `json:"id"`
	MarketID        string `json:"market_id"`
	Owner           string `json:"owner"`
	CollateralValue int64  `json:"collateral_value"`
	Debt            int64  `json:"debt"`
}
