package desk

import "testing"

func TestFindsETHMarket(t *testing.T) {
	market, ok := FindMarket("eth-usdc")
	if !ok {
		t.Fatal("expected eth-usdc market")
	}
	if market.CollateralSymbol != "ETH" || market.MaxLTVBPS != 7500 {
		t.Fatalf("unexpected market: %+v", market)
	}
}

func TestListsSampleBook(t *testing.T) {
	if len(Markets()) != 3 || len(Positions()) != 3 {
		t.Fatal("expected three markets and three positions")
	}
	if _, ok := FindPosition("missing"); ok {
		t.Fatal("unexpected position for missing id")
	}
	position, ok := FindPosition("pos-1002")
	if !ok || position.Owner != "bob" {
		t.Fatalf("unexpected position: %+v", position)
	}
}
