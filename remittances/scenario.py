"""Check the published scenario or model another percentage fall in UK payments."""

import argparse
import json
from pathlib import Path


def main():
    data = json.loads(Path(__file__).with_name("uk-remittances.json").read_text(encoding="utf-8"))
    reference = data["scenario"]["uk_flow_fall_pct"]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("fall", nargs="?", type=float, default=reference, help="Percentage fall, 0 to 100")
    args = parser.parse_args()
    if not 0 <= args.fall <= 100:
        parser.error("Choose a fall between 0 and 100 per cent.")

    print(f"UK payments fall by {args.fall:g}%. All other payments stay constant.")
    for row in data["destinations"]:
        uk = row["uk_gbp_m"]
        world = row["worldwide_gbp_m"]
        share = 100 * uk / world
        loss = uk * args.fall / 100
        percentage = 100 * loss / world
        if args.fall == reference:
            expected = {
                "uk_share_pct": round(share, 1),
                "scenario_fall_gbp_m": loss,
                "scenario_fall_pct_of_worldwide": round(percentage, 2),
            }
            for name, value in expected.items():
                if row[name] != value:
                    raise ValueError(f"{row['destination']} has an inconsistent {name}")
        print(f"{row['destination']} loses GBP {loss:g} million ({percentage:.2f}% of total inflows).")


if __name__ == "__main__":
    main()
