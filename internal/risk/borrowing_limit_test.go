package risk

import "testing"

func TestAllowsBorrowBelowLimit(t *testing.T) {
	result, err := EvaluateBorrow(1000, 500, 200, 7500)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Allowed || result.MaxDebt != 750 || result.TotalDebt != 700 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestRejectsBorrowAboveLimit(t *testing.T) {
	result, err := EvaluateBorrow(1000, 500, 300, 7500)
	if err != nil {
		t.Fatal(err)
	}
	if result.Allowed || result.TotalDebt != 800 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestAllowsBorrowExactlyAtLimit(t *testing.T) {
	result, err := EvaluateBorrow(1000, 500, 250, 7500)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Allowed || result.TotalDebt != 750 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestRejectsLTVAboveTenThousandBasisPoints(t *testing.T) {
	_, err := EvaluateBorrow(1000, 0, 100, 10001)
	if err == nil {
		t.Fatal("expected invalid LTV error")
	}
}
