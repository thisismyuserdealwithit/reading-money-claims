package remittance_test

import (
	"fmt"

	"github.com/thisismyuserdealwithit/reading-money-claims/remittance"
)

// Table 4.6 reports millions of Kenyan shillings to one decimal place.
// One unit here is KSh 100,000, so 20,773.7 million becomes 207,737 units.
func Example() {
	cash := remittance.Receipts{FromOrigin: 207737, Worldwide: 8483643}
	inKind := remittance.Receipts{FromOrigin: 151255, Worldwide: 834802}
	all, err := remittance.Combine(cash, inKind)
	if err != nil {
		panic(err)
	}
	// Combine has validated both rows and their sum.
	c, _ := cash.Percent()
	k, _ := inKind.Percent()
	a, _ := all.Percent()
	gap, _ := inKind.PointsFrom(cash)
	lift, _ := all.PointsFrom(cash)
	fmt.Printf("UK share of cash: %s%%\n", c.FloatString(1))
	fmt.Printf("UK share of in-kind receipts: %s%%\n", k.FloatString(1))
	fmt.Printf("UK share of both: %s%%\n", a.FloatString(1))
	fmt.Println("In-kind minus cash:", gap.FloatString(1), "percentage points")
	fmt.Println("Combined minus cash:", lift.FloatString(1), "percentage points")
	// Output:
	// UK share of cash: 2.4%
	// UK share of in-kind receipts: 18.1%
	// UK share of both: 3.9%
	// In-kind minus cash: 15.7 percentage points
	// Combined minus cash: 1.4 percentage points
}
