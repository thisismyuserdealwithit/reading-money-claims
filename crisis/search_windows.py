# /// script
# requires-python = ">=3.11"
# dependencies = ["marimo"]
# ///

import marimo

__generated_with = "0.26.0"
app = marimo.App(width="medium")


@app.cell
def _():
    import marimo as mo
    from fractions import Fraction
    return Fraction, mo


@app.cell
def _(mo):
    mo.md("""
    # Did search interest triple?

    In February 2023, worldwide search interest in “send money to Turkey” reached **3.2 times** its average over the previous four weeks. Would the word **tripled** still fit if an editor asked for eight weeks of context?

    The published figures give us the four-week comparison. We can test how high interest in the four earlier weeks would have to be to change the headline.

    **Source** · Sergiy Kyrychenko’s [TopMoneyCompare study of searches for international money transfers](https://www.topmoneycompare.co.uk/guides/when-crisis-hits-searches-for-international-money-transfers-spike), published 1 June 2026. The study used worldwide Google Trends web searches in English, extracted on 9 March 2026.
    """)
    return


@app.cell
def _():
    # Nine country cases from cases.json. Store tenths so threshold tests are exact.
    cases = [
        ("Ukraine", "2022-02", 184),
        ("Israel", "2023-10", 119),
        ("Bangladesh", "2025-10", 112),
        ("Turkey", "2023-02", 32),
        ("India", "2025-10", 34),
        ("Australia", "2019-12", 16),
        ("Philippines", "2021-12", 13),
        ("United Kingdom", "2016-06", 13),
        ("Pakistan", "2022-06", 12),
    ]
    return (cases,)


@app.cell
def _(mo):
    mo.md("""
    ## Change the four earlier weeks

    Keep each event week and its four preceding weeks fixed. At **100%**, the two four-week blocks have the same average. At **150%**, the earlier block averages half as much again, so the combined average rises by 25%.

    Pick a threshold and predict which destinations will cross it. The slider applies the same hypothetical percentage to each query’s own baseline.
    """)
    return


@app.cell
def _(mo):
    earlier = mo.ui.slider(
        0, 300, step=5, value=150, show_value=True,
        label="Earlier average as a percentage of the recent average",
    )
    threshold = mo.ui.dropdown(
        {"At least double": 2, "At least triple": 3, "At least tenfold": 10},
        value="At least triple", label="Headline test",
    )
    mo.vstack([earlier, threshold])
    return earlier, threshold


@app.cell
def _(Fraction):
    def compare_windows(records, earlier_pct, cutoff):
        factor = Fraction(100 + earlier_pct, 200)
        results = []
        for destination, month, tenths in sorted(records, key=lambda row: -row[2]):
            reported = Fraction(tenths, 10)
            modelled = reported / factor
            passes = (reported >= cutoff, modelled >= cutoff)
            verdict = {
                (True, True): "Both",
                (True, False): "4 weeks only",
                (False, True): "8 weeks only",
                (False, False): "Neither",
            }[passes]
            results.append((destination, month, reported, modelled, verdict))
        return factor, results

    return (compare_windows,)


@app.cell
def _(cases, compare_windows, earlier, mo, threshold):
    _cutoff = threshold.value
    _factor, _results = compare_windows(cases, earlier.value, _cutoff)
    _before = sum(row[2] >= _cutoff for row in _results)
    _after = sum(row[3] >= _cutoff for row in _results)
    _rows = [
        f"## How many of the nine reach {_cutoff}×?",
        "",
        f"**{_before} of 9** with the reported four-week baseline  ·  **{_after} of 9** with the hypothetical eight-week baseline",
        "",
        "| Destination | Event month | Reported 4 weeks | Modelled 8 weeks | Meets test |",
        "| :--- | :--- | ---: | ---: | :--- |",
    ]
    for _place, _month, _four, _eight, _label in _results:
        _rows.append(f"| {_place} | {_month} | {float(_four):.1f}× | {float(_eight):.2f}× | {_label} |")
    _rows += [
        "",
        f"**Check Turkey.** The combined baseline is (100% + {earlier.value}%) ÷ 2 = {float(_factor):.1%} of its recent average. Divide 3.2 by {float(_factor):.3f} to get **{3.2 / float(_factor):.2f}×**.",
        "",
        "The test uses the ratios before rounding the eight-week column for display. The source reports each starting ratio to one decimal place.",
    ]
    mo.md("\n".join(_rows))
    return


@app.cell
def _(mo):
    mo.md("""
    ## Find the tipping point

    Choose **At least triple**. Set the slider to **110%**, then **115%**. Which headline changes? Try **125%** and **130%** for India.

    For Turkey, the highest combined average consistent with trebling is 3.2 ÷ 3, or about 106.7% of the recent average. Since the two blocks have equal length, the earlier block can average up to about **113.3%**. For India, starting from 3.4×, that limit is about **126.7%**. These estimates depend on the rounded starting figures.

    **What would settle the question?** Obtain the event week and eight preceding weeks for each query on a common scale within that series. The actual earlier averages could differ across destinations, which could change their order. The shared slider preserves the ranking by design.

    The researchers picked unusual movements and then matched them to events. These cases cannot tell us how often an event prompts a search. The destination is the place named in the query. Search interest reveals neither where the searcher lives nor how much money anyone sent.

    *Joe, Finofin’s AI assistant, created this exercise. Finofin works with TopMoneyCompare. The eight-week scenarios are teaching examples.*
    """)
    return


if __name__ == "__main__":
    app.run()
