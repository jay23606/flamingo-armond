# CEFR word-list data

`oxford-3000.md`, `oxford-5000.md`, and `cambridge-c2.md` are the source of
truth for `Card.cefrLevel` classification. They are generated once from
published "by CEFR level" word lists and committed as markdown; the source PDFs
are **not** committed. Oxford's lists top out at C1, so the C2 tier is derived
separately from the Cambridge English Vocabulary Profile (EVP) and layered
append-only on top of Oxford (see [Methodology](#methodology)).

Sources:

- Oxford 3000 (A1–B2): `https://www.oxfordlearnersdictionaries.com/external/pdf/wordlists/oxford-3000-5000/The_Oxford_3000_by_CEFR_level.pdf`
- Oxford 5000 extension (B2–C1): `https://www.oxfordlearnersdictionaries.com/external/pdf/wordlists/oxford-3000-5000/The_Oxford_5000_by_CEFR_level.pdf`
- Cambridge English Vocabulary Profile C2: `https://cambridge.buckcenter.edu.ec/wp-content/uploads/2021/02/Level-C2-Word-List.pdf` (EVP / English Profile programme, Cambridge Learner Corpus; electronically compiled by Efthimios Mavrogeorgiadis, toe.gr).

The Oxford word lists are © Oxford University Press; the C2 data is © English
Profile / Cambridge University Press. The C2 list is additionally augmented with
a supplementary advanced-vocabulary list provided by the repository owner — no
external attribution is available for it. The repository owner has confirmed
that embedding all of this derived data is acceptable.

## Format

Each file contains one or more level-two CEFR headings followed by
bullets, one normalized key per line. `oxford-3000.md` covers A1–B2;
`oxford-5000.md` covers B2–C1; `cambridge-c2.md` covers C2. Keys are already
lowercased, with curly apostrophes folded to straight, sense disambiguators
(`bank (money)`) and homograph superscripts (`do1`) removed, and comma-separated
forms (`a, an`) split into separate keys. Multi-word entries ("ice cream", "no
one") are kept as single keys for whole-string matching.

## Methodology

The Oxford lists are extracted directly from the OUP "by CEFR level" PDFs, one
level per source heading (A1–B2 from Oxford 3000, B2–C1 from Oxford 5000).
Oxford's own level judgments are authoritative for A1..C1.

`cambridge-c2.md` is built **append-only** on top of the Oxford lists: only EVP
headwords that are **absent** from the combined Oxford 3000/5000 sets are
included and tagged C2. Headwords Oxford already classifies (A1..C1) are skipped
entirely, so Oxford's level judgments are never overridden. The same append-only
rule extends to the supplementary advanced-vocabulary list: only words that are
absent from both the Oxford sets and the existing C2 list are added and tagged
C2, so neither Oxford's A1..C1 judgments nor the existing C2 entries are altered.

After the diff, a scrutiny pass removes grammar metalanguage (`noun`, `verb`,
`adjective`, `adverb`, `preposition`, `conjunction` — these appear as uppercase
part-of-speech markers in the PDF that the headword extractor would otherwise
mistake for entries) and a few everyday words that leaked through only because
Oxford happens to omit them (e.g. `number`). The bias is toward keeping:
advanced, literary, technical, and genuine multi-word lexical items
(`artificial intelligence`, `peer pressure`, `side effect`, `immune system`,
`disposable income`, `insofar as`) are retained.

## Regeneration

All regeneration requires Python 3 with `pypdf` in a throwaway virtualenv (do
not add it to the project):

```bash
python3 -m venv /tmp/pdfvenv && /tmp/pdfvenv/bin/pip install pypdf
```

### Oxford 3000/5000

From within the repository, set the repository root, then fetch both PDFs and run the generator from a scratch directory.

```bash
REPO=$(git rev-parse --show-toplevel)
cd /tmp/pdfvenv
curl -sSL -A "Mozilla/5.0" -o oxford-3000.pdf "https://www.oxfordlearnersdictionaries.com/external/pdf/wordlists/oxford-3000-5000/The_Oxford_3000_by_CEFR_level.pdf"
curl -sSL -A "Mozilla/5.0" -o oxford-5000.pdf "https://www.oxfordlearnersdictionaries.com/external/pdf/wordlists/oxford-3000-5000/The_Oxford_5000_by_CEFR_level.pdf"
/tmp/pdfvenv/bin/python3 "$REPO/backend/internal/cefr/data/generate_wordlists.py"
```

`backend/internal/cefr/data/generate_wordlists.py` is the source of truth for the parsing rules (functions `parse`, `norm_key`, `is_pos`, and `write`). For each duplicate key within a PDF, keep the highest level.

Move the two generated `.md` files into this directory.

### Cambridge C2

Fetch the EVP PDF into a scratch directory, then extract and diff:

```bash
curl -sSL -A "Mozilla/5.0" -o /tmp/cambridge-c2.pdf "https://cambridge.buckcenter.edu.ec/wp-content/uploads/2021/02/Level-C2-Word-List.pdf"
```

The EVP PDF front matter occupies pages 1–6; the alphabetical word body starts
at page 7 (zero-based index 6). For every page from index 6 onward, each text
line is trimmed after replacing nonbreaking spaces. Capture the headword before the whitespace and slash that start the IPA transcription. Require an initial ASCII letter and allow only ASCII letters, spaces, straight or curly apostrophes and hyphens. A
match is skipped when the captured headword ends with `:`, exceeds 30
characters, or has more than four words. Each headword is normalized to the
canonical key form (NFC-normalize; lowercase; NFC-normalize again; fold curly
`‘ ’` to straight `'`; strip leading/trailing whitespace, Unicode punctuation,
and symbols, collapsing each internal whitespace run to one space) — identical
to `domain.NormalizeWord` in `backend/internal/domain/cefr_level.go` so the keys align with the Oxford keys and the
classifier.

The same normalization is applied to the key bullets parsed from
`oxford-3000.md` and `oxford-5000.md`. The diff `EVP_headwords − Oxford_keys`
yields the C2 candidate set; the scrutiny pass above removes the non-C2 leaks;
the surviving keys are written sorted ascending under a single level-two C2 heading,
one key bullet per line.
