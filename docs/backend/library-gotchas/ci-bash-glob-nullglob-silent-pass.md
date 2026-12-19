# CI bash `for f in $(ls glob)` silently passes on zero matches under `set -e` — use `shopt -s nullglob` + an array

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

GitHub Actions runs every `run:` block as `bash --noprofile --norc -eo pipefail`, so `set -e` and `pipefail` are active. A loop over a sorted `ls` result looks safe, but when the glob matches zero files the failure is swallowed: a command substitution in the word-list of a `for` compound command is one of the documented positions where a non-zero exit does NOT trigger `set -e`, and `pipefail` does not help because the failing `ls` lives inside `$()`. The `for` body never executes and the step exits 0. In a CI pipeline that then publishes generated output, this ships an empty artifact while the job stays green. A shell test with an unmatched glob confirmed that execution reached the next command and exited successfully.

**The fix is to expand the glob into an array with `shopt -s nullglob` (so a zero match becomes an empty array rather than the literal glob string), then guard on the array length before the loop.** Glob expansion is already lexically sorted, so the `| sort` pipe is unnecessary too.

If the array is empty, emit a CI error on stderr and exit with a nonzero status before applying any migrations. Iterate over the quoted array entries to preserve filenames.

**How to apply:** Any CI loop over a glob must use `nullglob` + an array + an explicit empty-array guard. Avoid looping over `ls` output. This is the glob-iteration sibling of the `rc=$?`-under-`set -e` gotcha documented in [`ci-bash-rc-capture-under-set-e.md`](ci-bash-rc-capture-under-set-e.md). Real instance: the migration-apply step in `.github/workflows/er-chart.yml`.
