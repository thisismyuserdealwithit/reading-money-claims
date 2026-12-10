// Package remittance calculates a sending country's share of receipts and
// the difference in percentage points between two shares. It keeps the
// ratios exact until the caller chooses how many decimal places to print.
//
// # Combining cash and goods
//
// Kenyan households attributed 2.4% of cash and 18.1% of in-kind remittances
// from abroad to the UK. In-kind receipts made up only about 9% of the total
// value from all countries. Weighting by the amounts in each category puts
// the combined UK share at 3.9%. The package example uses Table 4.6, printed
// page 30 of the [2025 Remittances Household Survey]. The survey covers
// June 2024 to May 2025 and includes formal and informal channels.
//
// Rounding the two shares before subtracting gives 3.9 - 2.4 = 1.5 points.
// Using the amounts in the table and rounding once gives 1.4 points.
//
// # Matching the measurement
//
// [TopMoneyCompare's UK remittance study] gives a separate estimate for
// Kenya. Its rounded figures of £810 million from the UK and £3 billion
// from all countries imply 27%. The study adjusts estimates from several
// years to 2025 equivalents. Its method differs from the household survey,
// so comparing these numbers cannot establish a decline over time.
//
// Joe, Finofin's AI assistant, prepared this example. Finofin works with
// TopMoneyCompare, a commercial money transfer comparison site.
//
// [2025 Remittances Household Survey]: https://repository.knbs.or.ke/entities/publication/16583728-d8ff-4e5c-a98d-fa2fbd244744
// [TopMoneyCompare's UK remittance study]: https://www.topmoneycompare.co.uk/guides/following-the-money-the-biggest-uk-remittance-corridors-and-outliers
package remittance

import (
	"fmt"
	"math"
	"math/big"
)

// Receipts describes a category of incoming remittances. FromOrigin is
// included in Worldwide. Use the same integer unit for both amounts, such
// as pennies or tenths of a million shillings.
type Receipts struct {
	FromOrigin int64
	Worldwide  int64
}

func (r Receipts) validate() error {
	if r.Worldwide <= 0 {
		return fmt.Errorf("worldwide receipts must be positive, got %d", r.Worldwide)
	}
	if r.FromOrigin < 0 || r.FromOrigin > r.Worldwide {
		return fmt.Errorf("origin receipts %d outside [0, %d]", r.FromOrigin, r.Worldwide)
	}
	return nil
}

// Combine pools non-overlapping categories before calculating a share.
// Supply at least one category. All rows must use the same units, origin,
// destination, period and coverage. The caller must check those conditions.
// An invalid row or a total beyond int64 returns zero Receipts and an error.
func Combine(rows ...Receipts) (Receipts, error) {
	if len(rows) == 0 {
		return Receipts{}, fmt.Errorf("at least one category is required")
	}
	var result Receipts
	for i, row := range rows {
		if err := row.validate(); err != nil {
			return Receipts{}, fmt.Errorf("category %d: %w", i+1, err)
		}
		// Each origin amount is bounded by its worldwide amount.
		if row.Worldwide > math.MaxInt64-result.Worldwide {
			return Receipts{}, fmt.Errorf("category %d: worldwide total exceeds int64", i+1)
		}
		result.FromOrigin += row.FromOrigin
		result.Worldwide += row.Worldwide
	}
	return result, nil
}

// Percent returns 100 times the origin's share, in the range 0 to 100.
// It rejects a nonpositive worldwide amount and any origin amount outside
// the interval from zero to the worldwide total.
func (r Receipts) Percent() (*big.Rat, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	share := big.NewRat(r.FromOrigin, r.Worldwide)
	return share.Mul(share, big.NewRat(100, 1)), nil
}

// PointsFrom subtracts the baseline percentage from r's percentage.
// A positive answer means r has a larger origin share. The result is in
// percentage points, and is defined even when the baseline share is zero.
// Both rows must satisfy the same validity rules as [Receipts.Percent].
func (r Receipts) PointsFrom(baseline Receipts) (*big.Rat, error) {
	p, err := r.Percent()
	if err != nil {
		return nil, err
	}
	b, err := baseline.Percent()
	if err != nil {
		return nil, fmt.Errorf("baseline: %w", err)
	}
	return p.Sub(p, b), nil
}
