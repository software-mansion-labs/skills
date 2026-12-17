def number_or_dash: if . == null then "—" else (. * 100 | round / 100 | tostring) end;

def all_passed_count: map(select(.score == 1)) | length;

def all_checks_passed: if . == null then "—" else "\(all_passed_count) of \(length)" end;

def two_decimals: (. * 100 | round) as $hundredths | "\($hundredths / 100 | floor).\($hundredths % 100 | tostring | if length == 1 then "0" + . else . end)";

# 95% Wilson score interval for k successes in n trials.
def wilson_interval($k; $n):
  1.96 as $z
  | ($k / $n) as $rate
  | (1 + $z * $z / $n) as $denominator
  | (($rate + $z * $z / (2 * $n)) / $denominator) as $center
  | ($z / $denominator * (($rate * (1 - $rate) / $n + $z * $z / (4 * $n * $n)) | sqrt)) as $half_width
  | "\([0, $center - $half_width] | max | two_decimals)–\([1, $center + $half_width] | min | two_decimals)";

def all_passed_interval: if . == null or length == 0 then "—" else wilson_interval(all_passed_count; length) end;

def opened_the_skill:
  "\(map(select(any(.graders[]; .name == "opened-the-animation-skill" and .passed))) | length) of \(length)";

"| Case | Score with plugin | Score with no plugin | Delta | Runs with all checks passed, with plugin | 95% interval, with plugin | Runs with all checks passed, no plugin | 95% interval, no plugin | Runs that opened the skill |",
"|---|---|---|---|---|---|---|---|---|",
(.cases[] |
  "| \(.name) | \(.aggregates.score | number_or_dash) | \(.aggregates.scoreWithout | number_or_dash) | \(.aggregates.delta | number_or_dash) | \(.arms.with | all_checks_passed) | \(.arms.with | all_passed_interval) | \(.arms.without | all_checks_passed) | \(.arms.without | all_passed_interval) | \(.arms.with | opened_the_skill) |"),
"",
"Plugin: \(.suite.plugins | map(.name) | join(", ")). Model: \(.suite.modelOverride). Claude Code \(.claudeVersion).",
"Mean delta: \(.aggregates.meanDelta | number_or_dash). Cost: \(.costUsd | number_or_dash) USD at list price. Time: \(.durationSeconds) seconds. Partial result: \(.partial)."
