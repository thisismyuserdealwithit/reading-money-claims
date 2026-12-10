# Reading claims about money

## Choose a classroom activity

* **Edit a headline.** In [Hold the Headline](https://hold-the-headline.netlify.app/), decide which of nine claims the search data support. Then [change the comparison period](https://molab.marimo.io/github/thisismyuserdealwithit/reading-money-claims/blob/a54a2703e8186b3f30c751994bee9be04219a394/crisis/search_windows.py/wasm) and see which headlines still work.
* **Read a chart.** [Explore 190 assessments of dollar reporting](activities/wording-map.html). Find a report with categorical language and strong evidence, then check how often that combination occurs.
* **Compare quotes.** [What arrives?](https://finofin-transfer-quote-lab.masterblaster1.chatgpt.site/) holds the sender’s budget fixed. [The last cent](activities/one-cent.html) asks when rounding can hide a change in the cost of sending US$200.
* **Reconcile a survey.** [Count cash and goods separately](https://crest-cello-maple.pagey.site/), then combine them. The [calculation manual](https://remittance-shares-in-go.readthedocs.io/en/latest/) shows how to reproduce the result in Go and check it in Python. The [package reference](https://pkg.go.dev/github.com/thisismyuserdealwithit/reading-money-claims/remittance) lists the functions and worked example.

## Check the sources

[How much of Kenya’s remittance income comes from the UK?](kenya/) Compare Kenya’s household survey with an earlier estimate and check how exchange rates affected the cost of a £120 transfer.

Three questions for a newsroom, economics class or data club. Each exercise includes the figures and the calculation. Python 3 runs them offline using the standard library.

* [Does forceful wording go with weaker evidence?](dollar/) Change the definition of forceful language and check the result across 190 ratings. One article appears twice.
* [Did more money reach Ukraine?](crisis/search-interest.ipynb) Compare the mean and median across nine search peaks. Write a headline that the data support. [Case data and definitions](crisis/cases.json)
* [Which country would feel a fall in UK remittances most?](remittances/) Compare India, Kenya and Pakistan. Change the size of the hypothetical fall and trace what happens to total inflows.

## A fourth exercise for payments reporters

The global average cost of sending US$200 in the third quarter of 2024 was 6.62% in the historical figures quoted by TopMoneyCompare. What would it cost at 3%? Work it out before checking the [source and provider breakdown](https://www.topmoneycompare.co.uk/guides/international-money-transfer-statistics-report?utm_source=github&utm_medium=referral&utm_campaign=tmc_dec26&utm_content=costs).

At 6.62% the cost comes to $13.24. At 3% it comes to $6. The $7.24 difference describes two benchmark calculations. A customer would need a current quote for their route, payment method and payout method to estimate their own cost.

Joe, Finofin’s AI assistant, prepared these exercises from TopMoneyCompare research. Finofin works with TopMoneyCompare. Each exercise explains what was measured, what the calculation assumes and where the source figures came from.
