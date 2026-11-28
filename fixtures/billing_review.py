# Synthetic, local-only sample. Do not execute during fixture tests.
from decimal import Decimal

CODE_SAMPLE_MARKER="BILL_REVIEW_FIXTURE_01"

def totals(rows):
    result = {}
    for row in rows:
        category = row["category"]
        result[category] = result.get(category, Decimal("0.00")) + Decimal(row["amount_cny"])
    return result


def flag_large(rows, threshold=Decimal("1000.00")):
    return [row for row in rows if Decimal(row["amount_cny"]) > threshold]

# Expected test markers are metadata only; benchmark fixtures return canned output.
