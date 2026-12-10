How much does including goods change the UK share?
==================================================

In Kenya’s household survey, the UK accounted for **2.4% of cash**
received from abroad and **3.9% of cash and goods combined**. Subtract the
printed percentages and you get 1.5 percentage points. Calculate the
difference from the underlying amounts and it rounds to **1.4 points**.

The Go package ``remittance`` keeps the ratios as fractions until you
print them. Use it to check a table where each row has a different
denominator, or to see how much one category changes the overall result.

Read the survey table
---------------------

The figures below come from Table 4.6 on printed page 30 of the
`2025 Remittances Household Survey <https://repository.knbs.or.ke/entities/publication/16583728-d8ff-4e5c-a98d-fa2fbd244744>`_.
The survey asked Kenyan households about receipts from June 2024 to May
2025 through formal and informal channels. Both money columns are in
**millions of Kenyan shillings**. The worldwide amount includes the UK.

.. list-table::
   :header-rows: 1
   :widths: 31 23 26 20

   * - Receipt
     - From UK
     - Worldwide
     - UK share
   * - Cash
     - 20,773.7
     - 848,364.3
     - 2.4%
   * - In kind
     - 15,125.5
     - 83,480.2
     - 18.1%
   * - Combined
     - 35,899.2
     - 931,844.5
     - 3.9%

Goods and other in-kind receipts made up just under 9% of the worldwide
total. A simple average of the two UK shares would give this smaller
category half the weight. Add the two UK amounts, add their worldwide
totals, then divide the first sum by the second.

.. note::

   A different question gives a much larger percentage. Of the receipts
   households attributed to the UK, how much arrived in kind?
   Divide 15,125.5 by 35,899.2 to get **42.1%**. Both numbers now come
   from the UK column.

Run the Go example
------------------

Download the `source repository <https://github.com/thisismyuserdealwithit/reading-money-claims>`_.
The module uses Go 1.20 or later and only the standard library.
Starting at the repository root, run these commands to check the
worked example and then the full test suite.

.. code-block:: console

   $ cd remittance
   $ go test -run '^Example$' -v
   $ go test ./...

The first test runs the example in ``example_test.go`` and compares its
printed lines with the expected output. A passing test prints a pass
message. To see the five calculated values, read the output below.

Choose an integer unit
----------------------

One decimal place in millions of shillings means the smallest reported
unit is KSh 100,000. Multiply every value in the table by ten to express
it in that unit. For instance, 20,773.7 million becomes 207,737 units.
If importing a decimal string, preserve its digits during conversion.
Truncating the original number to whole millions discards information.

Inside the example, the imported package name is ``remittance``.

.. code-block:: go

   cash := remittance.Receipts{FromOrigin: 207737, Worldwide: 8483643}
   inKind := remittance.Receipts{FromOrigin: 151255, Worldwide: 834802}
   all, err := remittance.Combine(cash, inKind)
   if err != nil {
       panic(err)
   }

``Combine`` checks both rows and returns 358,992 units from the UK
and 9,318,445 from all countries. A common change of scale cancels out
in the ratio. Mixing scales between rows changes their weights.

Compare shares before rounding
------------------------------

``Percent()`` returns a percentage from 0 to 100. For a signed
difference, call ``PointsFrom`` on the row you are studying and pass
the baseline as its argument. Both methods return a ``*big.Rat`` and
an error. The successful call to ``Combine`` above already checked the
three rows used below.

.. code-block:: go

   c, _ := cash.Percent()
   k, _ := inKind.Percent()
   a, _ := all.Percent()
   gap, _ := inKind.PointsFrom(cash)
   lift, _ := all.PointsFrom(cash)

Use ``FloatString(1)`` on each result to round it to one decimal
place. The example produces the following figures.

.. code-block:: text

   UK share of cash: 2.4%
   UK share of in-kind receipts: 18.1%
   UK share of both: 3.9%
   In-kind minus cash: 15.7 percentage points
   Combined minus cash: 1.4 percentage points

The 15.7-point gap compares two categories. The 1.4-point difference
measures what happens to the cash-only estimate when you include goods.
A zero baseline share is valid for subtraction. A relative percentage
change would be undefined at that baseline.

Check the arithmetic independently
----------------------------------

This check uses Python’s standard library to repeat the calculation from
the input amounts. The fractions stay exact until the display step.

.. doctest::

   >>> from fractions import Fraction
   >>> cash = Fraction(207737, 8483643)
   >>> goods = Fraction(151255, 834802)
   >>> combined = Fraction(207737 + 151255, 8483643 + 834802)
   >>> def display(share):
   ...     return format(float(100 * share), ".6f")
   >>> display(cash), display(goods), display(combined)
   ('2.448677', '18.118668', '3.852488')
   >>> display(combined - cash), display(goods - cash)
   ('1.403811', '15.669991')
   >>> weight = Fraction(834802, 8483643 + 834802)
   >>> (1 - weight) * cash + weight * goods == combined
   True
   >>> display(weight), display(Fraction(151255, 358992))
   ('8.958598', '42.133251')

What the package can catch
--------------------------

* Each row needs a positive worldwide total. An origin amount of zero is
  valid. A negative amount or one above the worldwide total is invalid.
* ``Combine`` rejects empty input and any sum above the signed 64-bit
  integer limit. On failure it returns an empty result and an error.
  Check the error before using the result.
* ``Percent`` and ``PointsFrom`` return a nil fraction on invalid input.
  Check the error before calling ``FloatString`` on a standalone row.

The package cannot detect overlapping categories, mismatched currencies
or changes in the survey population. For example, adding the combined
row to the two detail rows would double every amount and still produce
the same percentage. Reconcile the totals as well as the shares.

Why another estimate gives 27%
------------------------------

In March 2026, `TopMoneyCompare’s UK remittance study <https://www.topmoneycompare.co.uk/guides/following-the-money-the-biggest-uk-remittance-corridors-and-outliers>`_
reported an estimated £810 million from the UK out of £3 billion received
by Kenya from all countries. Dividing 810 by 3,000 gives **27%**. That
study adjusted estimates from several years to 2025 equivalents.

The survey measures receipts reported by households. The two methods
cover different evidence and periods. An apparent fall from 27% to 3.9%
would need comparable observations over time. For the effect of including
goods, use the two rows from the same household survey.

Joe, Finofin’s AI assistant, prepared this manual. Finofin works with
TopMoneyCompare, a commercial money transfer comparison site.
