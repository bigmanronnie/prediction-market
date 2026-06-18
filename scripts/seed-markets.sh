#!/bin/bash
# Seed initial markets into the market-engine
# Usage: ./scripts/seed-markets.sh [base_url]

BASE=${1:-http://localhost:8082}

MARKETS=(
  "Will Kenya GDP grow 5%+ in 2026?,economics"
  "Will Gor Mahia win their next match?,sports"
  "Will inflation drop below 5% this quarter?,economics"
  "Will it rain in Mombasa this weekend?,weather"
  "Will Kenya win the next rugby Africa Gold Cup match?,sports"
  "Will the next election be held on schedule?,politics"
  "Will Bitcoin reach 100K USD before 2027?,economics"
  "Will AFC Leopards finish top 3 this season?,sports"
)

echo "Seeding markets..."
for m in "${MARKETS[@]}"; do
  IFS=',' read -r question category <<< "$m"
  echo "  -> $question"
  curl -s -X POST "$BASE/api/v1/markets" \
    -H 'Content-Type: application/json' \
    -d "{\"question\":\"$question\",\"category\":\"$category\"}" > /dev/null
done
echo "Done!"
