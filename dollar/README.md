# Does forceful wording go with weaker evidence?

In a sample of reports about the US dollar, 26 of the 51 ratings with the most emphatic wording also scored low on empirical evidence (51%). Among the other 139 ratings, 30 scored low on evidence (22%). The same review process scored both features, so a reader's impression of the language could have influenced the evidence rating.

This is a fresh calculation from the worksheet behind Matt Lewis's 7 August 2025 [TopMoneyCompare study of de-dollarisation coverage](https://www.topmoneycompare.co.uk/guides/de-dollarization?utm_source=github&utm_medium=referral&utm_campaign=tmc_dec26&utm_content=dollar). Its published summary and text disagree on several averages. This exercise uses the individual ratings and makes its own cut-offs explicit.

## Reproduce the result

Download [ratings.json](ratings.json) and [check.py](check.py) together. Run `python check.py` with Python 3. The code uses only the standard library. We defined emphatic wording as an absolutism rating of at least 4 and weak empirical support as an evidence rating of 2 or less. Try wording thresholds of 3 and 5. At which threshold is the smaller group too small for you to trust a comparison?

The 218 worksheet rows include 10 group summaries and 18 supporting citations. Removing those leaves 190 ratings for 189 distinct URL strings. One URL has two ratings. The shuffled file assigns each URL a numeric identifier, so you can repeat the calculation retaining either row. The file omits names, dates, source text, URLs and notes. Readers can reproduce the counts. Independent review of the coding would require the articles and the original coding protocol.

## Read the scores

All six scales run from 1 to 5, with some half-points. Higher values mean more categorical language (`absolutism`), a faster predicted dollar decline (`speed`), more neutral wording (`neutrality`), a more favourable view of the US (`us_tone`), stronger empirical support (`evidence`) or stronger references (`citations`). Only `source_id` identifies repeated observations.

The original index averages neutrality, empirical support and citation quality. Its lower scores indicate higher assessed risk. The row-level means agree with the worksheet to two decimals. Using a strict threshold below 2.5 puts 56 of 190 ratings in that band (29.5%). Retaining either observation for the repeated URL gives 56 of 189 (29.6%). The sample and subjective rubric cannot establish the proportion of all reporting that is biased or the intent of any writer.
