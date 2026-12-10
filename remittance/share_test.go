package remittance

import (
	"math"
	"math/big"
	"testing"
)

func TestSurvey(t *testing.T) {
	cash, goods := Receipts{207737, 8483643}, Receipts{151255, 834802}
	total, err := Combine(cash, goods)
	if err != nil || total != (Receipts{358992, 9318445}) {
		t.Fatalf("survey sum = %+v, %v", total, err)
	}
	for _, tc := range []struct {
		row  Receipts
		want string
	}{
		{cash, "2.448677"}, {goods, "18.118668"}, {total, "3.852488"},
		{Receipts{810, 3000}, "27.000000"},
	} {
		p, err := tc.row.Percent()
		if err != nil || p.FloatString(6) != tc.want {
			t.Errorf("%+v: got %v, %v, want %s", tc.row, p, err, tc.want)
		}
	}
	gap, err := total.PointsFrom(cash)
	if err != nil || gap.FloatString(6) != "1.403811" {
		t.Errorf("combined minus cash = %v, %v", gap, err)
	}
}

func TestCombineWeights(t *testing.T) {
	// Equal-weighting the two shares would give 50%, ignoring row size.
	a, b := Receipts{1, 1}, Receipts{0, 99}
	for _, rows := range [][]Receipts{{a, b}, {b, a}, {a, {0, 9}, {0, 90}}} {
		sum, err := Combine(rows...)
		if err != nil || sum != (Receipts{1, 100}) {
			t.Fatalf("Combine(%v) = %+v, %v", rows, sum, err)
		}
		p, err := sum.Percent()
		if err != nil || p.Cmp(big.NewRat(1, 1)) != 0 {
			t.Errorf("percentage = %v, %v", p, err)
		}
	}
}

func TestPointsFrom(t *testing.T) {
	zero, third, full := Receipts{0, 3}, Receipts{1, 3}, Receipts{1, 1}
	for _, tc := range []struct {
		row, base Receipts
		want      *big.Rat
	}{
		{third, zero, big.NewRat(100, 3)},
		{zero, third, big.NewRat(-100, 3)},
		{third, Receipts{7, 21}, big.NewRat(0, 1)},
		{full, zero, big.NewRat(100, 1)},
		{zero, full, big.NewRat(-100, 1)},
	} {
		got, err := tc.row.PointsFrom(tc.base)
		if err != nil || got.Cmp(tc.want) != 0 {
			t.Errorf("%+v minus %+v = %v, %v, want %v", tc.row, tc.base, got, err, tc.want)
		}
	}
}

func TestInvalid(t *testing.T) {
	if sum, err := Combine(); err == nil || sum != (Receipts{}) {
		t.Fatal("accepted empty input")
	}
	good := Receipts{1, 3}
	for _, bad := range []Receipts{{0, 0}, {0, -1}, {-1, 3}, {4, 3}} {
		if sum, err := Combine(good, bad); err == nil || sum != (Receipts{}) {
			t.Errorf("accepted or returned partial sum for %+v", bad)
		}
		if p, err := bad.Percent(); p != nil || err == nil {
			t.Errorf("accepted invalid share %+v", bad)
		}
		if d, err := good.PointsFrom(bad); d != nil || err == nil {
			t.Errorf("accepted invalid baseline %+v", bad)
		}
		if d, err := bad.PointsFrom(good); d != nil || err == nil {
			t.Errorf("accepted invalid comparison %+v", bad)
		}
	}
}

func TestLargeTotals(t *testing.T) {
	max := Receipts{math.MaxInt64, math.MaxInt64}
	total, err := Combine(Receipts{math.MaxInt64 - 1, math.MaxInt64 - 1}, Receipts{1, 1})
	if err != nil || total != max {
		t.Fatalf("exact maximum = %v, %v", total, err)
	}
	almost := Receipts{math.MaxInt64 - 1, math.MaxInt64}
	gap, err := max.PointsFrom(almost)
	if err != nil || gap.Cmp(big.NewRat(100, math.MaxInt64)) != 0 {
		t.Errorf("one-unit difference near maximum = %v, %v", gap, err)
	}
	if sum, err := Combine(max, Receipts{0, 1}); err == nil || sum != (Receipts{}) {
		t.Fatal("expected an overflow error without a partial total")
	}
}
