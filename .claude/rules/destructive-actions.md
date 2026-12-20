# Destructive actions

- Obtain explicit user confirmation in the same turn for each database write, local or hosted, including migrations, resets, seeds and tests on persistent databases.
- Database writes include Supabase MCP `execute_sql` (anything other than `SELECT`), `apply_migration`, and write commands via `psql` or `supabase db`.
- Read-only queries and introspection are allowed. If unsure, show the exact command and wait for approval.
- Require separate same-turn approval for each destructive action, hard reset, force push, branch deletion, `rm -rf`, process kill or pipeline change.
- Require separate same-turn approval for each external message, including Slack, email and GitHub comments.
- Never carry approval over to another action or turn.
- Never commit secrets or expose the Supabase service-role key to client code or logs.
- Obtain operator approval before removing an environment variable from deployed infrastructure configuration (`render.yaml`, `cloudbuild.yaml`, Terraform).
