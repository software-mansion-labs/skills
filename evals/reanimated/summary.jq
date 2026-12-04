def number_or_dash: if . == null then "—" else (. * 100 | round / 100 | tostring) end;

def all_checks_passed: if . == null then "—" else "\(map(select(.score == 1)) | length) of \(length)" end;

def opened_the_skill:
  "\(map(select(any(.graders[]; .name == "opened-the-animation-skill" and .passed))) | length) of \(length)";

"| Case | Score with plugin | Score with no plugin | Delta | Runs with all checks passed, with plugin | Runs with all checks passed, no plugin | Runs that opened the skill |",
"|---|---|---|---|---|---|---|",
(.cases[] |
  "| \(.name) | \(.aggregates.score | number_or_dash) | \(.aggregates.scoreWithout | number_or_dash) | \(.aggregates.delta | number_or_dash) | \(.arms.with | all_checks_passed) | \(.arms.without | all_checks_passed) | \(.arms.with | opened_the_skill) |"),
"",
"Plugin: \(.suite.plugins | map(.name) | join(", ")). Model: \(.suite.modelOverride). Claude Code \(.claudeVersion).",
"Mean delta: \(.aggregates.meanDelta | number_or_dash). Cost: \(.costUsd | number_or_dash) USD at list price. Time: \(.durationSeconds) seconds. Partial result: \(.partial)."
