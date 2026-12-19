# Language policy

- Use English for all committed prose, identifiers, comments, documentation, commits and PR text. Reply in Japanese in chat. Preserve technical identifiers in translation.
- Allow translated UI copy and native language names only in `frontend/messages/*.json`. Use translation keys in source.
- Allow complete bilingual legal documents only in the two content modules listed below. List any new exemption in the same change.
- Allow CJK test data only for explicit locale-rendering assertions. Keep incidental fixtures ASCII.
- Never cite PR numbers, merge order, self-referential change history, plan documents or plan section numbers in committed text. Issue links are allowed.
- Verify symbols against source and check relative links and heading anchors.

## Verification

Run before committing and check CJK before adding UI literals. Expect no PR-order matches.

```bash
# No CJK characters in tracked source/docs (GNU grep).
grep -rlP "[\x{3040}-\x{30ff}\x{4e00}-\x{9fff}]" \
  --include="*.go" --include="*.ts" --include="*.tsx" \
  --include="*.graphql" --include="*.sql" --include="*.md" \
  docs backend/internal backend/cmd backend/graph frontend/src

# No PR-order references.
grep -rnE "PR[0-9]+" docs backend/internal backend/cmd backend/graph frontend/src
```

On macOS use UTF-8 Perl instead of BSD grep.

```bash
find docs backend/internal backend/cmd backend/graph frontend/src -type f \
  \( -name '*.go' -o -name '*.ts' -o -name '*.tsx' -o -name '*.graphql' -o -name '*.sql' -o -name '*.md' \) \
  -exec perl -CSD -ne 'print "$ARGV\n" if /[\x{3040}-\x{30ff}\x{4e00}-\x{9fff}]/' {} + | sort -u
```

### Expected CJK hits

- `frontend/src/app/privacy/content.ts` for `PRIVACY_EN` and `PRIVACY_JA`.
- `frontend/src/app/terms/content.ts` for `TERMS_EN` and `TERMS_JA`.
- `frontend/src/app/privacy/page.test.tsx` for Japanese privacy rendering.
- `frontend/src/app/terms/page.test.tsx` for Japanese terms rendering.

- Investigate every other hit. Extend this list only for allowed exceptions.
