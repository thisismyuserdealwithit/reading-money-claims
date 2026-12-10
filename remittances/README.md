# What if remittances from the UK fell by 10%?

**Kenya update, 10 December 2026.** The exercise below uses an earlier model. Kenya’s household survey put the UK share at 2.4% of cash receipts and 3.9% including goods for June 2024 to May 2025. [Compare the sources and reproduce the calculations](../kenya/).

Pakistan and India each receive an estimated £4.2 billion a year from the UK. A 10% fall in those payments would reduce Pakistan’s total remittance inflows by about 2% and India’s by about 0.4%, assuming payments from other countries held steady. Kenya would lose a smaller sum, £81 million, but that represents about 2.7% of its inflows.

The difference comes from the denominator. India receives an estimated £95 billion from all countries combined, Pakistan £21 billion and Kenya £3 billion. The exercise uses the three destinations for which the text gives both figures. [TopMoneyCompare, *Following the Money*, 17 March 2026](https://www.topmoneycompare.co.uk/guides/following-the-money-the-biggest-uk-remittance-corridors-and-outliers?utm_source=github&utm_medium=referral&utm_campaign=tmc_dec26&utm_content=remittances)

## Reproduce the calculation

Open [the JSON data](uk-remittances.json). Each row contains the destination’s three-letter country code, estimated UK payments and total worldwide receipts, including the UK. The three remaining fields give the UK share, the hypothetical loss and that loss as a percentage of initial worldwide receipts. All monetary amounts are in millions of pounds.

For Kenya, £810 million divided by £3,000 million gives a UK share of 27%. A tenth of £810 million is £81 million. Divide £81 million by £3,000 million to get 2.7%. To test another percentage, run `python scenario.py 5` with Python 3 for a 5% fall. Running `python scenario.py` checks all nine derived values against the 10% example.

## How to read the estimates

TopMoneyCompare used World Bank and KNOMAD estimates of flows between countries. It filled gaps from reporting on central bank figures, applied regional growth rates with income-group adjustments where relevant and converted amounts to pounds at average 2025 exchange rates. The result combines several source years into 2025 equivalents. The study gives rounded figures and leaves some country-level inputs unspecified. This exercise reproduces the arithmetic from those published amounts. The 10% fall is a hypothetical scenario.

Informal transfers can escape measurement. Estimates built from migrant populations and incomes can differ substantially from balance-of-payments figures. [University of Oxford Migration Observatory, *Migrant Remittances to and from the UK*, 12 March 2025](https://migrationobservatory.ox.ac.uk/resources/briefings/migrant-remittances-to-and-from-the-uk/)
