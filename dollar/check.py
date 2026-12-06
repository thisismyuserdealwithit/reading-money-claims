"""Reproduce the descriptive counts in the teaching note with Python 3."""
import json
from pathlib import Path


def index(row):
    return (row["neutrality"] + row["evidence"] + row["citations"]) / 3


def describe(rows):
    high = sum(index(row) < 2.5 for row in rows)
    print(f"Index below 2.5: {high}/{len(rows)} ({high / len(rows):.1%})")
    for threshold in (3, 4, 5):
        for above in (True, False):
            group = [r for r in rows if (r["absolutism"] >= threshold) == above]
            low = sum(r["evidence"] <= 2 for r in group)
            op = ">=" if above else "<"
            print(f"Absolutism {op} {threshold}, evidence <= 2: {low}/{len(group)} ({low / len(group):.1%})")


if __name__ == "__main__":
    ratings = json.loads(Path(__file__).with_name("ratings.json").read_text(encoding="utf-8"))
    print("All ratings")
    describe(ratings)
    for label, sequence in [("last", ratings), ("first", reversed(ratings))]:
        print(f"Keep the {label} rating per source in file order")
        describe(list({row["source_id"]: row for row in sequence}.values()))
