#!/usr/bin/env bash
# Run from the repository with the local fixture server described in demo.md.
set -euo pipefail
cd "$(dirname "$0")/../.agents/skills/a11y-sift"

base=http://127.0.0.1:8765
accent='' removed='' added='' reset=''
if [[ -t 1 && -z ${NO_COLOR:-} ]]; then
  accent=$'\033[1;36m'
  removed=$'\033[31m'
  added=$'\033[32m'
  reset=$'\033[0m'
fi

# Use elapsed time so Go startup time comes out of the reading pauses.
hold_until() {
  local remaining=$(( $1 - SECONDS ))
  if (( remaining > 0 )); then
    sleep "$remaining"
  fi
}

scan() {
  local url="$base/checkout-$1.html"
  printf '\n%s$%s go run -mod=readonly ./scripts --url %s\n' "$accent" "$reset" "$url"
  hold_until "$2"
  go run -mod=readonly ./scripts --url "$url"
}

# Show the actual button lines from the two files served over loopback.
before=$(sed -n 's/^[[:space:]]*\(<input .*>\)$/\1/p' tests/testdata/checkout-before.html)
after=$(sed -n 's/^[[:space:]]*\(<input .*>\)$/\1/p' tests/testdata/checkout-after.html)
if [[ -z $before || -z $after || $before == "$after" ]]; then
  echo "The two checkout fixtures must contain different image buttons." >&2
  exit 1
fi

if [[ -t 1 ]]; then printf '\033[2J\033[H'; fi
SECONDS=0
printf '%sA11y Sift%s   |   Can you spot the missing button label?\n' "$accent" "$reset"
hold_until 2
scan before 3
hold_until 9
printf '\n%sCheckout button%s   |   “Bayar sekarang” means “Pay now”\n' "$accent" "$reset"
printf '%s- %s%s\n' "$removed" "$before" "$reset"
hold_until 11
printf '%s+ %s%s\n' "$added" "$after" "$reset"
hold_until 15
scan after 16
hold_until 20
printf '\n%sFour initial HTML checks.%s   Review keyboard access and contrast separately.\n' "$accent" "$reset"
hold_until 25
