# Sub-agent dispatch

- Match tools to the task. Give reviewers read-only work and verify findings against primary sources. Check generated diffs before reporting bugs.
- Ask the user before applying any review finding that would reverse a deliberate user decision.
- Assign disjoint files to parallel writers. Give one owner both sides of a symbol move. Serialize changes with overlapping or unpredictable file sets.
- Supply absolute worktree paths. Forbid Git operations in implementation agents.
- Run `git status` and `git diff` after every sub-agent, including read-only agents. Verify that the main checkout was not modified.
- Serialize authorized commits after writers finish. Verify the file list and stage only owned paths or reviewed hunks, never shared directories.
- Protect verified work before dispatching another writer. Never grant permission beyond the user-approved scope.
- Run Biome check with writes enabled for import organization. Independently rerun lint, type checks and tests after all writers finish.
