# PR sizing

- Plan splits before implementation. Verify call sites and split production changes over 800 lines. Keep tests with their production changes.
- Measure from the merge base with `git diff --stat origin/main...HEAD -- '*.go' ':!*_test.go'`.
