package desk

var marketBook = []Market{
	{ID: "eth-usdc", CollateralSymbol: "ETH", DebtSymbol: "USDC", MaxLTVBPS: 7500},
	{ID: "wbtc-usdc", CollateralSymbol: "WBTC", DebtSymbol: "USDC", MaxLTVBPS: 7000},
	{ID: "steth-usdc", CollateralSymbol: "stETH", DebtSymbol: "USDC", MaxLTVBPS: 6500},
}

var positionBook = []Position{
	{ID: "pos-1001", MarketID: "eth-usdc", Owner: "alice", CollateralValue: 10000, Debt: 5200},
	{ID: "pos-1002", MarketID: "wbtc-usdc", Owner: "bob", CollateralValue: 1000, Debt: 500},
	{ID: "pos-1003", MarketID: "steth-usdc", Owner: "carol", CollateralValue: 2500, Debt: 0},
}

func Markets() []Market {
	result := make([]Market, len(marketBook))
	copy(result, marketBook)
	return result
}

func FindMarket(id string) (Market, bool) {
	for _, market := range marketBook {
		if market.ID == id {
			return market, true
		}
	}
	return Market{}, false
}

func Positions() []Position {
	result := make([]Position, len(positionBook))
	copy(result, positionBook)
	return result
}

func FindPosition(id string) (Position, bool) {
	for _, position := range positionBook {
		if position.ID == id {
			return position, true
		}
	}
	return Position{}, false
}
