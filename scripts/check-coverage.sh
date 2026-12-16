#!/usr/bin/env bash
set -euo pipefail

profile="${1:-coverage.out}"
minimum="${COVERAGE_MIN:-60}"

if [[ ! "$minimum" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
    echo "COVERAGE_MIN must be a non-negative number, got: $minimum" >&2
    exit 2
fi

total="$(go tool cover -func="$profile" | awk '$1 == "total:" { value = $NF } END { print value }')"
total="${total%\%}"

if [[ ! "$total" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
    echo "Could not read total coverage from $profile" >&2
    exit 2
fi

awk -v total="$total" -v minimum="$minimum" 'BEGIN {
    printf "Total coverage: %.1f%% (minimum: %.1f%%)\n", total, minimum
    if (total < minimum) {
        exit 1
    }
}'
