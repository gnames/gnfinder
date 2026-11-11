# Plan: author detection

## Problem

gnfinder finds scientific names but not the authors that often follow
them, or authors mentioned elsewhere in the text. Authorship matters for
several reasons:

- It separates homonyms: the same name published under different codes,
  or later homonyms within one code. This improves verification and the
  taxonomic profile used in `PLAN_NGRAM.md` and `PLAN_INDEX.md`.
- It shows which taxonomic concept a document uses.
- Author and collector mentions are useful in their own right, for
  example for linking people to specimens and publications.

This covers two problems of different difficulty:

1. **Authorship attached to found names** (`Quercus alba L.`,
   `Bombus terrestris (Linnaeus, 1758)`). Most value, least risk. Done
   first.
2. **Standalone author mentions** anywhere in the text, and linking them
   to real people. Much harder; partly outside gnfinder.

## Current behaviour

- `getTokensAround` (`pkg/ent/output/process.go`) collects raw words
  before and after a name (`WordsBefore`, `WordsAfter`). After-words are
  capped at 5 tokens.
- After-words are used for nomenclatural annotations (`sp. nov.`,
  `comb. nov.`, …) but not for authorship.
- Verification sends bare names to gnverifier. gnparser is an indirect
  dependency through gnverifier.

## Part 1: authorship attached to names

### Candidate text

Do not use `WordsAfter`: 5 tokens are too few for strings such as
`(Linnaeus, 1758) Smith & Jones in Brown, 1900`. Take the raw substring
of the original text that starts at the name's `OffsetEnd`:

- up to about 100 characters;
- stop early at a sentence end, the next found name, or a blank line;
- allow single line breaks and re-join hyphenated words, because OCR often
  splits authorship across lines.

### Finding the authorship span with gnparser

Parse `name + following text`. gnparser reports the part it cannot parse
as the tail, so the authorship span is the parsed part minus the name.
This handles:

- parenthetical authors (`(L.) Mill.`);
- `ex`, `in`, `emend.`, `&`, `et`, `et al.`;
- years, with or without commas (`Linnaeus, 1758`, `Smith 1900`);
- abbreviated authors (`L.`, `DC.`, `Mill.`, `Hook. f.`).

Extensions to consider later: `sensu`, `auct.`, `non`, and page references
after the year (`Smith, 1900: 45`), which gnparser may or may not
handle as the tail.

### Main risk: gnparser accepts too much

gnparser is designed for strings that are known to be names, so it will
often read the start of the next sentence as an author
(`Quercus alba The trees…` → author `The`). Filters:

- **Common words.** Reject author words in `CommonWords` (hash
  dictionary in `pkg/io/dict`) unless they look like abbreviations (`L.`).
- **Author gazetteer.** Build a list of known author words and
  abbreviations from the authorships in the GN verifier database, with
  frequencies. Ship it in the same embedded hash dictionary, as a new
  flag, so it works offline and costs one extra lookup. A word in the
  gazetteer is good evidence before any verification.
- **Parse quality.** Use gnparser's quality score and warnings.
- **Years.** A year without an author name is accepted only as a weak
  signal, mostly for zoological text.
- **Sentence structure.** Lowercase continuation after a capitalized
  "author" (`The trees are`) suggests a sentence, not authorship.

### Verification

Send the name with authorship to gnverifier, which already scores
authorship matches and handles abbreviated authors. Report one of:

- **authorship matched**;
- **authorship found but not matched**: possible misidentification,
  different usage, or a wrong span;
- **no authorship found**.

If authorship was found but did not match, also verify the bare name, so a
wrongly detected span never causes the name itself to fail verification.

A matched authorship is strong evidence for both the name and the span.
Unmatched spans that pass the gazetteer and common-word filters are still
reported, with lower confidence.

### Interaction with other plans

- **`PLAN_INDEX.md`.** In index and checklist regions, authorship usually
  follows on the same line, often before page numbers. Author-like tokens
  are also a feature for region detection. Inverted entries
  (`rapa L., Brassica`) are a case for the inverted-pair grammar.
- **`PLAN_NGRAM.md`.** A fuzzy-matched name followed by an authorship that
  matches the corrected name is strong evidence that the correction is
  right.
- **Abbreviated names.** Authorship can help confirm the reconciliation of
  abbreviated genera (`B. rapa L.`).

### Output

For each name:

- `authorship` (verbatim text) and its offsets;
- normalized authorship from gnparser;
- authorship verification outcome (matched / not matched / not found);
- confidence.

Opt-in at first (a config option and CLI flag), since it adds parsing and
changes verification input.

## Part 2: standalone author mentions

### Detection

Finding author and collector mentions anywhere in the text
("collected by Smith", "as described by Linnaeus"). Approach consistent
with the rest of gnfinder:

- candidates from the author gazetteer, plus capitalized tokens in typical
  patterns;
- context features for a Bayes classifier: nearby names, parentheses,
  years, and words such as `leg.`, `det.`, `coll.`, `sensu`, `described
  by`, `collected by`.

Without a nearby name as an anchor, false positives from ordinary personal
names will be high. Detection is an optional output, reported separately
from name authorship.

### Linking to real people

Deciding *which* Smith a mention refers to (IPNI author ID, Wikidata,
ORCID, Bionomia) is entity linking, a separate problem. Useful evidence:

- the taxonomic profile of the document;
- the publication year compared with the author's active years;
- co-authors;
- the form of the abbreviation (IPNI standard forms are unique).

Bionomia has solved a version of this for collectors; its approach is
worth studying.

### Where it belongs

gnfinder is fast and works offline. Live calls to IPNI or Bionomia per
document would add latency, rate limits and availability problems.

- Keep **detection** in gnfinder, as an optional output.
- Do **linking** in gnverifier or a separate service.
- If any linking data comes closer to gnfinder, use offline snapshots
  (the IPNI author list, Bionomia data dumps on Zenodo, Wikidata extracts)
  loaded into the gazetteer, not live calls.

## Training and evaluation data

- Text with names followed by authorship, across codes (botanical,
  zoological, bacterial), including OCR text where authorship crosses line
  breaks.
- Text where names are followed by ordinary sentences, to measure false
  authorship spans.
- Index and checklist pages (shared with `PLAN_INDEX.md`).
- Annotated author spans, and for Part 2, annotated person mentions.

Measure separately:

- span precision and recall (exact and overlapping);
- share of detected authorships that verify;
- change in verification precision for names with authorship vs. without;
- for Part 2, mention-level precision and recall.

## Order of work

1. Build the evaluation set for attached authorship.
2. Extract candidate text after names from the original text.
3. Parse with gnparser and derive authorship spans.
4. Add the common-word filter.
5. Build the author gazetteer from GN data and add it to the hash
   dictionary.
6. Verify names with authorship; add the three-way outcome and fallback to
   bare names.
7. Add output fields and the opt-in flag.
8. Support authorship in index regions (after `PLAN_INDEX.md`).
9. Standalone author detection with the gazetteer and a context
   classifier.
10. Author linking as a separate step or service, using offline
    snapshots.
