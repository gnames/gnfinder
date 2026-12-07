# Plan: names with non-standard capitalization

## Problem

gnfinder expects names in the form `Capitalized lowercase`
(`Quercus alba`). Real texts break this in several ways:

- **All-caps names.** The whole name is uppercase for emphasis, in
  headings, tables and labels: `QUERCUS ALBA`.
- **Title-case and non-scientific text.** Authors who do not know the
  rules, or headings in title case: `Growing Acer Palmatum in Containers`.
- **Historically capitalized epithets.** Older botanical works capitalized
  epithets derived from people, former genus names and vernacular names:
  `Pinus Strobus`, `Rhododendron Smithii`, `Aster Novae-Angliae`. This is
  common in BHL-type content.

Simply accepting capitalized epithets increases false positives
significantly. Pairs of capitalized words are everywhere: people
(`Maria Rosa`), places (`Santa Rosa`, `Costa Rica`), organizations,
titles. Many genus names are also given names or place names. With
lowercase epithets, the lowercase word does much of the filtering; without
it, evidence has to come from elsewhere.

The approach is to treat each case as a separate mode with its own
evidence requirements, not to loosen the epithet rule in general.

## Status

Capitalized, all-caps and mixed-case specific epithets (Cases 1 and 3, and
most of Case 2) are implemented in `pkg/ent/token/epithet.go` with one rule,
on by default. It relies on verification after name-finding, in gnfinder or
downstream (bhlindex):

- The genus starts with a capital letter and is not abbreviated.
- Unambiguous genus: the epithet is in `InSpecies` or `InAmbigSpecies`, and
  does not look like an author (`Peters, 1861`, `Jordan &`, `Benth.`).
- Ambiguous genus: the pair is in `InAmbigGeneraSp`. Of 1,415 unlisted pairs
  on 3,000 random BHL pages only 63 verified, mostly wrong fuzzy matches.
- If gnfinder verifies names itself, an unconfirmed pair is replaced by its
  genus. Downstream verification has no such fallback.

Verified results on gold-dev, snippet window (`PLAN_FP_CORPUS.md`):

| Version | TP  | FP | FN  | TN  | Precision | Recall |
|---------|----:|---:|----:|----:|----------:|-------:|
| v1.5.0  | 331 | 16 | 520 | 726 |     95.4% |  38.9% |
| new     | 576 | 22 | 275 | 720 |     96.3% |  67.7% |

Not done: capitalized infraspecific epithets (`SYRINGA VULGARIS ALBA`),
abbreviated genera (`Q. ALBA`), cultivars, output flags. The sections below
are the original plan.

## Current behaviour

- **All-caps genus.** `normalize` (`pkg/ent/token/token.go`) lowercases
  every token and re-capitalizes the first letter. `QUERCUS` becomes
  `Quercus` and goes through the normal checks. This rarely causes false
  positives.
- **Capitalized epithet.** `SetIndices` (`pkg/ent/token/token.go`) rejects
  any species or infraspecies token with `IsCapitalized`. `QUERCUS ALBA`,
  `Acer Palmatum` and `Pinus Strobus` are at best found as uninomials.
- `IsCapitalized` is a boolean set from the first letter only. It does not
  distinguish `Alba` from `ALBA`.

## Case 1: all-caps names (low risk)

If both genus and epithet are entirely uppercase (`QUERCUS ALBA`),
normalize them to standard case and run the usual checks, as is already
done for an all-caps genus.

- The lowercased epithet must still pass the species dictionaries
  (`InSpecies`, `InAmbigSpecies`, not `NotInSpecies`).
- Ambiguity handling from `PLAN.md` applies as usual.
- All-caps text is mostly headings, tables and labels, so the
  false-positive rate should be close to that of all-caps genera.

Mixed forms (`QUERCUS Alba`, `Quercus ALBA`) do not qualify here. They go
to the stricter path of Case 3.

## Case 2: title-case lines (medium risk)

The useful signal is at the line level, not the word level. If most words
in a line or heading are capitalized, a capitalized epithet carries no
information and can be treated as lowercase.

- Compute a line-level case feature: share of capitalized and uppercase
  words among the line's words, ignoring short function words (`in`,
  `of`, `the`, …), which title case often leaves lowercase.
- In title-case lines, treat capitalized epithets as lowercase and apply
  the normal checks.
- Line splitting and line-level features are shared with `PLAN_INDEX.md`.

A capitalized epithet in ordinary prose (not in a title-case line) goes to
Case 3.

### Cultivar epithets

Under the cultivated plant code (ICNCP), cultivar epithets are correctly
capitalized and quoted: `Acer palmatum 'Bloodgood'`. Gardening texts often
drop the quotes. Cultivar epithets should be recognized as a cultivar part
of the name, not rejected as noise. This is an optional extension.

## Case 3: historically capitalized epithets (high risk)

A capitalized epithet in prose needs several kinds of evidence together.

### Required

- **Dictionaries.** The genus is in `InGenera` and not ambiguous, or the
  pair is in `InAmbigGenusSp`. The lowercased epithet is in `InSpecies`.
- **Pair verification.** The normalized name (`Pinus strobus`) verifies,
  preferably as an exact match. Random capitalized pairs almost never
  form a real binomial, so this is the main filter.

### Supporting signals

- **Epithet morphology.** Endings derived from personal names (`-ii`,
  `-iana`, `-ianus`) and geographic ones (`-ensis`) are strong signals. The
  epithet n-gram model from `PLAN_NGRAM.md` provides this score.
- **Former genus names as epithets** (`Strobus`, `Dracunculus`): the
  epithet is also in `InGenera`.
- **Document style.** If several capitalized-epithet pairs in a document
  verify exactly, the document probably follows the old convention, so the
  prior for the rest of it goes up. If none verify, the prior stays very
  low. Computed after a first scan of the document, like the taxonomic
  profile.
- **Taxonomic profile fit** (`PLAN_NGRAM.md`).
- **Authorship** after the name that matches during verification
  (`PLAN_AUTHORS.md`).

### Evidence from BHL: capitalized epithets that are also genera

The per-word statistics of the false-positive corpus
(`PLAN_FP_CORPUS.md`, phase 1, step 2) show a group of ambiguous genera
whose lone occurrences are mostly capitalized epithets in older texts,
not ordinary words:

| Word           | Lone occurrences | Typical name               |
|----------------|-----------------:|----------------------------|
| `Aparine`      |            8,926 | `Galium Aparine`           |
| `Sphondylium`  |            5,101 | `Heracleum Sphondylium`    |
| `Calcitrapa`   |            4,398 | `Centaurea Calcitrapa`     |
| `Pneumonanthe` |            4,312 | `Gentiana Pneumonanthe`    |
| `Cervaria`     |            3,291 | `Peucedanum Cervaria`      |
| `Visnaga`      |            1,579 | `Ammi Visnaga`             |
| `Ruyschiana`   |            1,526 | `Dracocephalum Ruyschiana` |

They are pre-Linnaean or former genus names kept as epithets, and they
are also genera, so gndict lists them as ambiguous genera. They sit in the
middle band of the lone-use prior (share of lone occurrences on pages with
a strong binomial of the same genus: 0.02–0.05), between ordinary words
(below 0.02) and real genera (0.15 and above).

Consequences:

- **They are the "former genus names as epithets" signal above, at scale.**
  An epithet that is in `InGenera` or `InAmbigGenus` and follows a genus
  is a strong Case 3 candidate.
- **Today gnfinder misreads them twice.** `SetIndices` rejects the
  capitalized epithet, and the epithet is then evaluated as a lone
  ambiguous genus. With the current constraint it is dropped, so the name
  is lost. If the constraint is lifted (step 5 of `PLAN.md`), it could be
  reported as a false genus `Aparine`. Case 3 must run before lone
  ambiguous genera are decided.
- **They give training and evaluation data without labeling by hand.** In
  the BHLnames dump, a lone occurrence of such a word that starts right
  after the end of a genus occurrence on the same page, where
  `Genus epithet` (lowercased) verifies, is a capitalized-epithet name.
  The same adjacency check on offsets finds author slots in
  `PLAN_FP_CORPUS.md`.

### Negative signals

- A third capitalized word directly after the pair
  (`Pinus Strobus Company`).
- The epithet is in `CommonWords`, or is a personal or place name.
- Preceding words such as `of the`, `in`, `at`, typical before places and
  organizations.

## Changes to the code

- **Case feature.** Replace the boolean `IsCapitalized` with a case
  feature: `lower`, `Capitalized`, `ALLCAPS`, `MiXed`. Keep it for each
  token and make it available to Bayes.
- **`SetIndices`.** Instead of rejecting capitalized epithets, send them
  to the appropriate path (Case 1, 2 or 3).
- **Line-level case feature**, shared with `PLAN_INDEX.md`.
- **Document-level style feature** for Case 3.

Step 2 of the order of work introduces the case feature without changing
behaviour, so later changes can be measured against the current baseline.

## Output

For names found through these paths, report:

- the verbatim form as found in the text;
- the normalized name;
- a flag: `allCaps`, `titleCase`, `capitalizedEpithet` or `cultivar`;
- odds.

Case 1 can be on by default once measured. Cases 2 and 3 are opt-in at
first (a config option and CLI flag).

## Training and evaluation data

Capitalized-epithet examples are scarce in current training data.

- **Older BHL literature** (19th to early 20th century botany) for Case 3.
  Pairs of a genus and a directly following capitalized epithet that is
  also a genus (`Galium Aparine`) can be mined from the BHLnames dump by
  offsets, as described in "Evidence from BHL".
- **Headings and tables** in modern literature for Cases 1 and 2.
- **Gardening and horticultural texts** for Case 2 and cultivars.
- **Synthetic data.** Convert correctly found names in real text to title
  case or all caps. Gives positives quickly, though with less realistic
  contexts.
- **Negatives.** Text with many capitalized pairs that are not names:
  people, places, organizations, titles.

Measure each case separately, with precision and recall per case, and
track false positives from capitalized pairs of people and place names as
a distinct error class.

## Relation to other plans

- `PLAN.md`: context-aware false-positive detection; applies to all
  normalized names. Lifting the constraint on ambiguous genera (step 5)
  needs Case 3 first, or capitalized epithets that are also genera
  become false lone genera.
- `PLAN_FP_CORPUS.md`: its per-word statistics found the capitalized
  epithets that are also genera; its labels must treat their lone
  occurrences after a genus as `NAME`.
- `PLAN_INDEX.md`: shares line splitting and line-level features. Index
  headings are often all caps or title case.
- `PLAN_NGRAM.md`: epithet n-gram model and taxonomic profile as features
  for Case 3.
- `PLAN_AUTHORS.md`: matched authorship as supporting evidence for
  Case 3.

## Order of work

1. All-caps names (Case 1), reusing the existing genus normalization.
2. Replace `IsCapitalized` with the case feature, without changing
   behaviour.
3. Build evaluation data for all three cases.
4. Title-case lines (Case 2), sharing line-level code with
   `PLAN_INDEX.md`.
5. Historically capitalized epithets (Case 3) with pair verification,
   morphology and document style.
6. Cultivar epithets as an optional extension.
