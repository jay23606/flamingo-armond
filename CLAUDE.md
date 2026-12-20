# Repository rules

- Follow the [backend](backend/CLAUDE.md), [frontend](frontend/CLAUDE.md), [schema](schema/CLAUDE.md) and [docs](docs/CLAUDE.md) rules for each affected area.
- Follow applicable files in `.claude/rules/`. Use English for committed text and Japanese for chat.
- Obtain explicit confirmation in the current turn for each database write or destructive action. See [safety rules](.claude/rules/destructive-actions.md).
- Treat code as the source of truth. Keep operational procedures in runbooks and this file within 35 lines.
- Use a temporary file and `gh pr edit --body-file` for PR updates. Split production changes over 800 lines.
