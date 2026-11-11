# Plan: second pass for misspelled and unknown names

## Problem

The first pass (heuristics plus Bayes) depends on dictionaries of known
genera and epithets. A name whose genus is misspelled, usually because of
OCR errors, often does not match the dictionaries and is never found. This
is common in older literature and scanned sources such as BHL.

The goal is a second, recall-oriented pass that finds such candidates, then
accepts only those that pass several independent checks. Candidates come
from two complementary sources:

- **Approximate dictionary lookup** against known genera. This is the main
  generator, because a misspelled name is close to a name we already know.
- **A character n-gram model.** It acts as a gate and a feature for the
  lookup, and is the only generator for names not in any dictionary.

## Dependencies

This plan builds on the false-positive detection described in `PLAN.md`
(context-aware detection of ambiguous names). That work should be finished
and measured first, because the second pass is only as good as its
false-positive filtering.

## Scope

- Primary target: misspelled names, especially misspelled genera that the
  first pass misses entirely.
- Secondary: well-formed names that are missing from the dictionaries
  (new or rare genera, uninomials).
- Out of scope: detecting lowercase epithets on their own. Epithets are
  attached through binomial structure next to a candidate genus, not found
  independently. The space of ordinary lowercase words is too large.

## Pipeline

1. **First pass** (current behaviour). Names found, verified, and used to
   build a taxonomic profile of the document.
2. **Pre-filtering.** Capitalized tokens that the first pass did not tag,
   that are not common words, and that meet a minimum length.
3. **Candidate generation** (see below):
   - near a known genus → fuzzy candidate, with the n-gram score as a
     feature;
   - no dictionary match but a high n-gram score → "unknown name"
     candidate, with a strict threshold.

   Candidates are ranked and capped before remote verification, because
   verification is the expensive step.
4. **Checks** for each candidate:
   - Verification, usually fuzzy matching.
   - Taxonomic profile fit against the first-pass profile.
   - Epithet anchoring: is the next word a known epithet, and does the
     candidate plus epithet match a known binomial?
   - Bayes analysis of context words (shared with `PLAN.md`).
5. **Scoring and output.** Combine the evidence into odds and report the
   accepted names with their provenance.

```text
capitalized token, not found in first pass, not a common word
  ├─ near a known genus? ─→ fuzzy candidate (n-gram score as a feature)
  └─ no match, but high n-gram ratio ─→ "unknown name" candidate
                                        (strict threshold, reported separately)
```

## Candidate generation

### Pre-filtering

- Skip tokens already tagged by the first pass.
- Drop the most frequent words of the document's language with a stop
  list.
- Apply a minimum length of about 4–5 characters. Short tokens produce
  most of the chance fuzzy matches.

### Approximate dictionary lookup

- Build a local index over known genera and uninomials: a SymSpell-style
  deletion index or a trigram inverted index.
- Allow edit distance 1, and 2 for longer words.
- Give OCR confusions (`rn`↔`m`, `li`↔`h`, `c`↔`e`, `ii`↔`u`,
  `l`↔`I`↔`1`) a lower cost than arbitrary edits.
- The lookup runs locally, so it removes most verification traffic from
  candidate selection. Remote verification confirms the candidates and
  supplies classification data for the taxonomic profile check.
- Check the index's memory footprint and load time; it should fit the
  same embedded-data approach as the existing dictionaries.

### Character n-gram model

- Two models, one trained on names and one on ordinary words. Score each
  token by the length-normalized log-likelihood ratio:

  ```text
  score = (log P_name(w) − log P_word(w)) / len(w)
  ```

  The ratio matters: a single model mostly measures how rare a word is,
  not how name-like it is.
- Order 4 or 5, with start and end markers (`^Quercus$`). Endings such as
  `-opsis$`, `-ella$` and `-idae$` carry much of the signal.
- Interpolated Kneser–Ney or Witten–Bell smoothing. Both are easy to
  implement in Go without dependencies.
- Separate models for genera and epithets, since their morphology differs
  (`-us`, `-ia`, `-opsis` vs. `-ensis`, `-oides`, `-i`, `-ae`). A pair can
  then be scored jointly, so a weak genus score next to a strong epithet
  can still pass.

## Checks in detail

### Verification

Verification is the strongest signal for misspellings. Its outcome falls
into three classes that need different handling:

- **Exact match.** The candidate is a real name the dictionaries missed.
  Strong evidence.
- **Fuzzy match.** Probably a misspelling. Evidence depends on the quality
  of the match (see below).
- **No match.** Possibly a new name, possibly a false positive. Needs the
  strictest treatment.

### Risk: chance fuzzy matches

The GN index is very large. Many short or common Latin-looking words are
within one edit of some obscure genus. Signals that reduce chance matches:

- Minimum candidate length, or stricter edit-distance limits for short
  words.
- OCR-aware edit costs. Confusions such as `rn`↔`m`, `li`↔`h`, `c`↔`e`,
  `ii`↔`u`, `l`↔`I`↔`1` are much more plausible than arbitrary edits. An
  error-aware distance helps separate real misspellings from coincidences.
- Attestation of the matched name: number of data sources, accepted vs.
  rarely recorded names. A fuzzy match to a name present in a single minor
  source is weak evidence.

### Taxonomic profile fit

The first pass gives the document's taxonomic profile (dominant kingdom,
class, family, and so on). A fuzzy match within that profile is much more
likely to be real than a match to an unrelated group. This is the main
defence against chance fuzzy matches.

The profile only makes sense when a match exists, so it is a conditional
feature, not an independent one.

### Epithet anchoring

In binomials the epithet is often spelled correctly even when the genus is
not. An exact epithet next to a fuzzy genus, especially when the corrected
binomial verifies, is very strong evidence. Abbreviated forms elsewhere in
the document (`X. epithet`) also confirm a genus, using the existing
abbreviation reconciliation.

### Bayes on context

Reuse the context-word model from `PLAN.md`:

- **Reusable:** context-word likelihoods. The words around a real name do
  not depend on its spelling (`sp. nov.`, `collected`, `family`, author
  names, years).
- **Not reusable:** the prior. The share of real names among n-gram
  candidates differs from the share among ambiguous dictionary words, so it
  needs its own estimate.
- **New features:** match type, edit type, profile fit and epithet anchor
  have no labels in the current training data.

## Combining evidence

The checks are not independent (profile fit depends on a match existing,
epithet anchoring depends on verification). Instead of feeding everything
into a single naive Bayes model, use a cascade:

1. **No verification match:** context-only Bayes with a high threshold.
   Report these separately as possible new or unknown names.
2. **Fuzzy or exact match:** score on edit type, attestation, profile fit,
   epithet anchor and context.

This keeps the "no match" case from dragging down the scoring of good
fuzzy matches. If precision levels off, consider a small logistic
regression over the same features; it stays lightweight and
dependency-free in Go and gives better-calibrated odds.

## Training data

### N-gram models

- **Name model.** Canonical genera and uninomials (and epithets for the
  epithet model) from the GN index, one copy of each. Counting by name
  frequency in text would over-weight a few common names.
- **Word model.** Word lists for many languages (English, German, French,
  Spanish, Portuguese, Russian transliterations, Latin prose), plus the
  typical sources of false positives: anatomical, medical, chemical and
  drug terms, place names, Latinized personal names. These negatives matter
  most, because they are exactly what a "Latin-looking" model confuses with
  names.
- **Noise.** Train on clean names, optionally with a small share of copies
  with OCR-style errors. Most n-grams survive a single error, so the ratio
  stays high without adding much noise.

### Scoring

- **Synthetic positives.** Take correctly found names from a corpus,
  corrupt them with realistic OCR errors in their original context, and run
  them through the pipeline.
- **Negatives.** Candidates that are not names: the same categories as the
  word model's false-positive sources, plus Latin phrases.

## Output

- The second pass is opt-in at first (a config option and CLI flag), so
  current behaviour stays stable.
- Each name reports which pass found it.
- For second-pass names, report:
  - the string as found in the text;
  - the matched canonical form ("probably *X*");
  - edit distance and error type;
  - match type (exact, fuzzy, none);
  - odds.

## Evaluation

- Build an annotated benchmark early, including OCR-heavy text (BHL-style)
  and non-English text.
- Measure candidate generation on its own, using the synthetic misspelling
  set:
  - **Candidate recall:** the share of corrupted names that become
    candidates. Target above 90%; anything missed here is lost for good.
  - **Candidates per 1,000 tokens:** this controls verification cost and
    how much the later checks have to filter out.

  Tune lookup distances and the n-gram threshold on these two numbers
  before working on downstream scoring.
- Report precision and recall separately for each pass, so it is clear
  whether the second pass adds recall without adding noise.
- Track chance fuzzy matches as a separate error class.

## Order of work

1. Finish and measure false-positive detection (`PLAN.md`).
2. Build the benchmark and the synthetic misspelling generator.
3. Build the approximate dictionary index with OCR-aware edit costs.
4. Train the genus and epithet n-gram models (name vs. word).
5. Measure candidate recall and candidates per 1,000 tokens; tune.
6. Add verification-based checks, profile fit and epithet anchoring.
7. Add the combined scoring and the opt-in output fields.
8. Tune thresholds and decide whether to enable the pass by default.
