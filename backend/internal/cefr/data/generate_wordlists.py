from pypdf import PdfReader
import re

POS = {"n.", "v.", "adj.", "adv.", "prep.", "pron.", "det.", "conj.", "exclam.",
       "number", "article", "modal", "auxiliary", "indefinite", "definite",
       "ordinal", "infinitive", "symbol", "marker"}
LEVELS = ["A1", "A2", "B1", "B2", "C1"]
ORDER = {l: i for i, l in enumerate(LEVELS, 1)}


def is_pos(tok):
    tok = tok.strip().rstrip(",")
    return bool(tok) and all(p in POS for p in re.split(r"/", tok) if p)


def norm_key(form):
    form = re.sub(r"\s*\([^)]*\)", "", form)            # drop (sense)
    form = form.replace("’", "'").replace("‘", "'")  # curly -> straight
    form = form.strip().lower()
    toks = form.split()
    while len(toks) > 1 and is_pos(toks[-1]):           # drop trailing POS remnants
        toks.pop()
    return " ".join(toks)


def parse(path):
    reader = PdfReader(path)
    current = None
    out = []
    for page in reader.pages:
        for line in page.extract_text().splitlines():
            line = line.replace("\xa0", " ").strip()
            if not line:
                continue
            if line in LEVELS:
                current = line
                continue
            if line.startswith(("©", "The Oxford")) or "important words" in line \
                    or "useful words" in line or "in English" in line:
                continue
            if current is None:
                continue
            line = re.sub(r"(?<=[A-Za-z])[\d¹²³]+", "", line)  # homograph digits
            line = re.sub(r",(?=[A-Za-z])", ", ", line)                       # missing space
            toks = line.split()
            i = len(toks)
            while i > 1 and is_pos(toks[i - 1]):
                i -= 1
            for form in " ".join(toks[:i]).split(","):
                key = norm_key(form)
                if key and not is_pos(key):
                    out.append((current, key))
    return out


def write(path, rows):
    best = {}
    for level, key in rows:
        if key not in best or ORDER[level] > ORDER[best[key]]:
            best[key] = level
    buckets = {l: sorted(k for k, lv in best.items() if lv == l) for l in LEVELS}
    with open(path, "w") as f:
        for level in LEVELS:
            if not buckets[level]:
                continue
            f.write(f"## {level}\n")
            for key in buckets[level]:
                f.write(f"- {key}\n")
            f.write("\n")
    return len(best)


n3 = write("oxford-3000.md", parse("oxford-3000.pdf"))
n5 = write("oxford-5000.md", parse("oxford-5000.pdf"))
print("oxford-3000.md keys:", n3)
print("oxford-5000.md keys:", n5)
