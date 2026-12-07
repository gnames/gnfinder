# Plan: a corpus of ambiguous names used as ordinary words

This plan builds the labeled data set needed by step 1 of `PLAN.md`
(context-aware detection of ambiguous names) and by the shared
false-positive detector in `ROADMAP.md`. It mines the Biodiversity
Heritage Library (BHL) for occurrences of ambiguous genera and ambiguous
uninomials, and labels each occurrence by the sense in which it is used.

## Goal

A large corpus of text snippets where ambiguous names occur as false
positives, balanced by snippets where the same words are real names. The
context of a false positive must give a clue that it is not a name. The
corpus trains and evaluates a model that reads this context.

## Principle: label the use, not the string

The label answers the question "is this span used as a scientific name
here?". It does not answer "is this string a valid name?".

The difference matters for OCR errors. A real name garbled by OCR into an
ambiguous word stands in a nomenclatural context: an author and year
follow, other names are nearby, the epithet is real. If such a span were
labeled a false positive, the model would learn that name-like context
signals a false positive. Examples found in the data:

| Candidate              | Actual text          | Error                 |
|------------------------|----------------------|-----------------------|
| `Dana temporaria`      | `Rana temporaria`    | R → D                 |
| `Ibis spuria`          | `Iris spuria`        | r → b                 |
| `Testa cyaniventer`    | `Tesia cyaniventer`  | i → t                 |
| `Mus tela`             | `Mustela`            | word split at a break |

### Labels

- `NAME`: used as a name and spelled correctly.
- `NAME_OCR`: used as a name, but misspelled or split by OCR. A positive
  for the context model. Never part of the false-positive set. Also
  training data for `PLAN_NGRAM.md`, with the correction known.
- `NOT_NAME`: used as an ordinary word, a place, a person, an author, an
  abbreviation. Only this class forms the false-positive corpus.
- `UNSURE`: evidence conflicts. Left out of training, sent to manual or
  LLM review if the class is needed.

### No circular labels

Automatic labels must come from evidence other than the local word window
that the model learns from: frequency, verification, the epithet, the
rest of the item. Otherwise the corpus keeps only the cases the model
already gets right, and the evaluation measures the labeling rule.

Where a label can only come from local context (authors, see below), the
rule is documented in the `label_source` field, and the gold set is
labeled by hand only.

The same holds for signals that become detector features. The word
priors and the epithet list label the corpus (`genus_prior`,
`word_prior`, `freq_epithet`), and `PLAN.md` may also use them as
features: the ambiguity score, and runs of Latin descriptive terms. A
feature that decides a label predicts it perfectly on those snippets, so
the model learns the labeling rule instead of the context, and scores on
the auto-labeled dev set look better than they are. So:

- a training run never uses a feature on snippets whose `label_source`
  is the rule built from that feature: no prior feature on
  `genus_prior` and `word_prior` snippets, no descriptive-term feature on
  `freq_epithet` snippets. It drops the feature for those rows, or trains
  the feature on rows from other sources (`page`, `llm`, `human`);
- priors are computed from train and dev items only, so gold snippets
  never contribute to them;
- the effect of such features is judged only on the hand-labeled gold
  set.

## Data sources

### Ambiguous words

Produced by `gndict` in `~/.cache/gndict/dict/in-ambig/`:

- `genera.csv`: 7,397 ambiguous genera. Seeded by
  `gndict/internal/ent/data/static/genera-grey.txt` (2,515), plus every
  genus that is a common word or shorter than 4 letters.
- `uninomials.csv`: 1,383 ambiguous uninomials.
- `genera_species.csv`: 674,046 known pairs with an ambiguous genus.

### Occurrences

`~/code/tmp/names-2025-03-15.sqlite` (BHLnames dump, 30 GB):

- `names`: 23.5M names with verification (`match_type`,
  `matched_canonical`, `data_sources_number`, `curation`,
  `classification`) and `odds_log10`.
- `occurrences`: 282M occurrences with `item_id`, `page_id`, `verbatim`,
  `start`, `end`, `annotation`. Indexed by `name_id` and
  `(item_id, page_id)`.

Counts for the ambiguous genera:

| Occurrence type                             | Occurrences |
|---------------------------------------------|------------:|
| genus alone                                 |       30.6M |
| binomial, verified (`Exact`, `Fuzzy`)       |       11.2M |
| binomial, unverified (`PartialExact`, ...)  |       3.76M |

Ambiguous uninomials have 5.7M occurrences, spread over 458 of the 1,383
words.

The database only has candidates that gnfinder found at the time of the
dump. Names it missed are absent. See "Coverage gap" below.

### Text

BHL OCR export in `~/code/tmp/bhlocr/bhl/`. One file per page:

```text
bhl/<item[:3]>/<item>/<item>-<page>-<seq>.txt
```

`item` is the zero-padded 6-digit item ID, `page` the zero-padded 8-digit
page ID.

`start` and `end` are character offsets into the page text with every
`\n` that does not follow `\r` replaced by `\r\n`. Pages written before
2015 already have `\r` line ends and are used as they are; replacing
every `\n` shifts their offsets (a third of a random sample). In
`verbatim`, every `\r` and `\n` is written as `␤`. Checked on 400 random
group A occurrences, all aligned:

```python
raw = open(path, encoding="utf-8", newline="").read()  # keep \r
t = re.sub(r"(?<!\r)\n", "\r\n", raw)
assert re.sub(r"[\r\n]", "␤", t[start:end]) == verbatim
```

Python's default `open()` turns `\r\n` into `\n`, which hides the
difference.

0.48% of occurrences (1.34M) have `end <= start`: `start` is in the
trailing whitespace of the page, and the name sits at the top of the next
page, with `end` an offset there. All commands that use page offsets skip
them; see `BUGS.md` in the corpus repository. Another 0.23% of sampled
occurrences point to the wrong place on their page (shifted by 1 to over
100 characters, likely re-OCRed pages); extraction checks every snippet
against its verbatim and skips these.

## Candidate groups

### A. Binomials with an ambiguous genus, not verified

The richest source, and these are false positives that gnfinder produces
today, often with high odds:

| Name                 | Occurrences | `odds_log10` |
|----------------------|------------:|-------------:|
| `La femelle`         |      47,753 |          0.3 |
| `Folia alterna`      |      26,916 |          5.7 |
| `Folia opposita`     |      19,472 |          6.9 |
| `America boreali`    |       8,026 |          3.2 |
| `Calyx campanulatus` |       4,988 |          6.8 |

Kinds: Latin descriptive terms (`Folia`, `Calyx`, `Corolla`, `Testa`,
`Stylus`, `Thorax`), articles of Romance and Germanic languages (`La`,
`Les`, `Die`), places (`America`, `California`, `Paris`), and others.

A rare unverified pair can be a real name missing from the databases
(`Helix ascendens`, 52 occurrences). Rarity alone is not evidence.

### B. Binomials with an ambiguous genus, fuzzy-matched to another genus

These contain both senses and must be split:

- Word sense that looks like a name by chance: `Folia glabra` →
  `Holia glabra`, `Folia minora` → `Polia minor`, `America orientalis` →
  `Aserica orientalis`. Checked in the text: plant descriptions and
  geographic ranges.
- OCR errors of real names: `Dana temporaria` → `Rana temporaria`,
  `Ibis pumila` → `Iris pumila`, `Testa cyaniventer` →
  `Tesia cyaniventer`.

### C. Ambiguous genus alone

30.6M occurrences, with very different ratios per genus. `La`, `Les`,
`Die`, `Folia`, `Thorax` are nearly always words. `Iris`, `Rosa`, `Helix`,
`Primula`, `Acacia` are mostly names in BHL, because of the horticultural
and malacological literature. A label cannot come from the genus alone.

### D. Ambiguous uninomials

They fall into groups, each with its own way to detect the false sense:

- authors: `Stal`, `Loew`, `Zett`, `Reitter`, `Motsch`, `Hiibner`,
  `Selys`, `Meigen`, `Meyrick`;
- places: `Transvaal`, `Tenasserim`, `Bahama`, `Yorks`;
- common words: `Insects`, `Larvae`, `Insekten`, `Hunde`, `Addenda`,
  `Semper`;
- abbreviations: `Misc`, `Chim`, `Anth`, `Grun`;
- geology and expeditions: `Triassic`, `Challenger`;
- personal names: `Marie`, `Raymond`, `Magnus`.

Most of these are rarely, if ever, used as names in BHL. They exist as
uninomials because of noisy records in some data sources. Author names
also appear in the ambiguous genera list (`Meigen`, `Meyrick`) and get
the same treatment.

## Labeling signals

Signals that do not use the local word window:

1. **Frequency of the string.** OCR errors are rare and scattered (1–13
   occurrences). Word senses repeat thousands of times.
2. **The epithet.** In `orientalis`, `glabra`, `alterna`, `femelle` the
   epithet is a common word or a Latin descriptive term. In `temporaria`
   and `cyaniventer` it is not. Check the epithet against
   `common-eu-words.txt` and a list of Latin descriptive terms built from
   the group A pairs.
3. **Strength of the verified match.** `data_sources_number`, `curation`.
   `Rana temporaria` has 32 sources, `Holia glabra` 7, `Ildica nana` 10.
   `Exact` alone is not enough: `La spatule` and `La systematique` are
   junk records.
4. **Same item.** The correctly spelled genus elsewhere in the item, or
   NAME_OCR pairs for the same genus in the item.
5. **Word priors in BHL.** Two priors per ambiguous word, because lone
   use and binomial use differ: lone `Paris` is the city, while its
   binomials (`Paris quadrifolia`) are real. Computed in step 2 from train
   and dev items only, so gold does not leak into priors that may become
   detector features. See "Word priors" below.
6. **Page profile.** The `classification` of verified names on the page
   or item, compared with the classification of the candidate or its
   fuzzy correction. Closest to context, so used only as a tiebreaker,
   never as the sole evidence.

### Word priors

Names of an ambiguous word W in the BHLnames dump fall into classes:

- `uni`: W alone;
- `strong`: Exact or Fuzzy match with genus W and at least 3 data
  sources;
- `weak`: the same with fewer sources (junk records such as
  `La systematique`);
- `other_genus`: match to another genus (group B);
- `unverified`: `PartialExact`, `PartialFuzzy`, `NoMatch`.

Curation is not used: nearly all records are "Curated".

From occurrences in train and dev items:

- `uni_support`: share of lone occurrences on pages with a `strong`
  binomial of W;
- `bi_share`: `strong` / (`strong` + `other_genus` + `unverified`).

Prior classes, from the bimodal distribution of `uni_support` (2,891
words below 0.005, 1,433 at 0.15 or above):

| Prior     | Measure       | `word`  | `mixed`   | `name` |
|-----------|---------------|---------|-----------|--------|
| lone use  | `uni_support` | < 0.02  | 0.02–0.15 | ≥ 0.15 |
| binomials | `bi_share`    | < 0.1   | 0.1–0.8   | ≥ 0.8  |

A prior is `rare` with fewer than 20 occurrences of its kind. Real genera
reach well below 1 for lone use (`Helix` 0.41, `Iris` 0.23), because
they often appear alone on pages whose binomials are abbreviated or on
another page.

Results for the 8,780 ambiguous words:

| Lone use | Binomials | Words | Lone occurrences |
|----------|-----------|------:|-----------------:|
| word     | word      | 2,107 |            15.9M |
| name     | name      | 1,298 |             7.2M |
| rare     | rare      | 1,916 |               5k |
| word     | mixed     |   800 |             2.9M |
| word     | rare      |   933 |             1.0M |
| mixed    | mixed     |   287 |             416k |
| mixed    | name      |    93 |             972k |
| other    |           | 1,346 |             0.8M |

Examples: `La`, `Folia`, `Dana`, `Insects`, `Stal` are word/word;
`Helix`, `Iris` name/name; `Paris` word/name; `Mus`, `Ibis`, `Medusa`,
`Asparagus` mixed/name; `Aparine`, `Argentina` mixed/mixed.

The mixed band of lone use (about 500 words, 1.5M occurrences) holds
genera that are also places, people or myths (`Medusa`, `Bahia`,
`Argentina`), and capitalized epithets that are also genera
(`Galium Aparine`, see `PLAN_CASE.md`).

Statistics are in the `word_stats` table of the working database. The
thresholds are recorded in the code with these measurements, and the
rule audit checks them.

### Epithet list

Epithets of group A pairs (binomials with an ambiguous genus that do not
verify), counted in train and dev items. Each epithet gets a class:

- `common`: in `common-eu-words.txt` of gndict (5,020 epithets, 222k
  occurrences). The list holds function words of European languages
  (`mit`, `della`, `les`) and some Latin (`floribus`, `caulibus`), but no
  Latin descriptive terms.
- `descriptive`: at least 20 occurrences, after at least 2 ambiguous
  genera, and at least 80% of occurrences after genera with binomial
  prior `word`. 4,776 epithets, 1.30M occurrences: Latin descriptive terms
  (`alterna`, `opposita`, `ovata`, `filiformis`), their OCR variants
  (`borcalis`), anatomy (`Sulcus intermedius`), ordinary words missing
  from the common list (`femelle`, `gleiche`, `ebenfalls`).
- `none`: the rest, 719k occurrences (440k with at least 20).

The share of genera with prior `word` is skewed, not bimodal. Below 0.8,
real epithets appear (`melanocephalus`, `fulvicollis` at 0.6–0.7);
epithets after a single genus include unlisted species (`ladogensis`).
Colors and other common epithets (`rubra`, `lutea`, `nigra`, `nana`,
0.68–0.79) stay in `none`: they are real epithets as often as
descriptions, so their pairs are left to other signals.

A real epithet can be `descriptive` when its pairs are false positives:
`Guatemala nigricollis` is a place before an epithet. The class describes
the epithet's use after ambiguous genera, so it is a signal for group A
only, not a general word list.

`common` epithets after genera with binomial prior `name` (`capitulis`,
`dahlia`, `tussis`) need the genus prior in the labeling rule (step 4).

The table is `epithets` in the working database; descriptive terms are in
`lists/descriptive-epithets.txt` of the corpus repository.

## Labeling rules

### Group A

- `NOT_NAME` (`freq_epithet`): the genus has binomial prior `word`, the
  epithet is `common` or `descriptive` (see "Epithet list"), and no OCR
  check below applies. Frequency alone is not needed: pairs with 1–4
  occurrences of such genera and epithets are as clean as frequent ones
  (`Thorax rufescente`, `Sina dans`).
- Genera with binomial prior `name` or `mixed` are not labeled by this
  rule: many of their unverified pairs are real names missing from the
  databases (`Colchicum album`, `Campanula maxima`, `Bilharzia japonica`).
  Genera with prior `rare` are left out too (2.6k occurrences).
- OCR check. An alternative of `W e` is a verified binomial `X e`, with
  `X` spelled correctly in the text and within one edit of `W` (two for
  genera longer than 5 letters):
  - `UNSURE` (`ocr_item`): the occurrence is in an item that contains an
    alternative;
  - `UNSURE` (`ocr_pair`), all occurrences of the pair: at least 2.5% of
    them are in items with an alternative. `Primus serotina` (54%),
    `Ama calva` (66%), `Madura tinctoria` (2.8%) are OCR errors of
    `Prunus`, `Amia` and `Maclura` also where the item has no correct
    spelling. Chance likeness stays below: `Folia caulina` 0.2%,
    `Arabia petrea` (the place) 2.0%, `Lamina glabra` 2.3%;
  - `UNSURE` (`ocr_suspect`), all occurrences: a pair with fewer than 20
    occurrences and an alternative with at least 3 data sources
    (`Uva umbilicalis` → `Ulva umbilicalis`). Frequent pairs are word
    senses that look like a name by chance (`Folia glabra`,
    `Holia glabra`).
- `NAME` (`verified`, step 6): the binomial is an `Exact` match with
  genus W, the record has at least 3 data sources, and W has binomial
  prior `name`. These balance the corpus. Hybrid formulas and names with
  more than one epithet are skipped.
- Genera with binomial prior `word` get no `NAME` labels here. Their
  strong exact pairs are mostly word senses that match a record:
  descriptions (`Radix simplex`, `Corolla ovata`, `Pappus pilosus`),
  idioms (`Cornu copiae`), junk (`La spatule`), mixed with real snails and
  mussels (`Radix peregra`, `Musculus discors`). Neither the epithet
  class nor the number of sources separates them.
- Genera with prior `mixed` are left out too. Many are morphological terms
  whose exact pairs include descriptions: `Discus magnus, orbicularis, in
  fundo floris` (the floral disc), `Siliqua oblonga ... valvis carinatis`
  (the pod). Their epithets are often missing from the descriptive list.
  Samples: 2 of 35 `mixed` occurrences were descriptions, `name` samples
  were all names.
- So phase 1 has no genus with both `NAME` and `NOT_NAME` binomials:
  `NOT_NAME` pairs belong to `word` genera, `NAME` pairs to `name` genera.
  Matched sampling takes `NAME` snippets of other genera from the same
  items (see "Matched sampling"). Real names of `word` and `mixed` genera,
  the contrast inside one genus, come in phase 2.

`NAME` results (2025 dump, all splits): 9.67M occurrences of 222k pairs,
3,084 genera and 160k items (train 6.73M, dev 1.05M, gold-dev 933k,
gold-test 953k). The largest genera are `Helix` (1.7%), `Poa`, `Viola`,
`Rosa`, `Rana` (1% each). 3% of the occurrences do not contain the genus
as written: it is split at a line end (`So- lanum torvum`) or in
capitals (`IRIS germanica`); no abbreviated genera. A random sample of 25
checked in the text: all names.

`NOT_NAME` results (2025 dump, all splits): 1.68M occurrences of 102k
pairs, 2,384 genera and 104k items; 14k `UNSURE` (8.8k `ocr_suspect`,
5.6k `ocr_pair`, 52 `ocr_item`). `Folia` is the largest genus with 13%
(`La` 9%, `Les` 4%); sampling caps per word. Two random samples of 25
checked in the text: all `NOT_NAME`, one grey case (`the Uva ursi`, a
pharmacy name).

`UNSURE` OCR pairs, with their `correction`, are candidates for
`NAME_OCR` in phase 2.

### Group B

- `NAME_OCR`: rare, the corrected name is strong (signal 3), the epithet
  is not a common word, and signal 4 or 6 supports the correction.
- `NOT_NAME`: frequent, common-word epithet, the corrected genus is absent
  from the item.
- Otherwise `UNSURE`.

### Group C

- Start from the lone-use prior (signal 5). Genera with lone-use prior
  `word` (`La`, `Les`, `Die`, about 20M occurrences) are labeled
  `NOT_NAME`, those with `name` (`Helix`, `Iris`, about 7.4M) `NAME`, by
  `label_source = genus_prior`, then sampled for a hand check.
- Capitalized epithets that are also genera: a lone occurrence that starts
  right after the end of a genus occurrence on the same page, where
  `Genus epithet` (lowercased) verifies, is part of a name
  (`Galium Aparine`). Label it `NAME`, with `label_source = cap_epithet`,
  whatever the prior. It is found by offsets, like author slots. These
  snippets also serve `PLAN_CASE.md`.
- For genera with lone-use prior `mixed`, label occurrences by page:
  - `NAME`: the same genus appears on the page in a verified binomial, or
    the occurrence is an abbreviated genus line in a list of species.
  - `NOT_NAME`: the page has group A `NOT_NAME` pairs of this genus, or no
    verified names at all and the item is not taxonomic (low share of
    verified names per page).
- If an item has `NAME_OCR` binomials for a genus, uninomial occurrences
  of the misread form in that item are not labeled `NOT_NAME`. A lone
  `Ibis` in an item full of `Iris` names is likely `Iris`.

Phase 1 rules as built (`fpcorpus groupc`, step 7), in order:

- cap: the occurrence starts one space after a lone genus G on the same
  page. If `G w` (w lowercased) verifies with genus G, it is `NAME`
  (`cap_epithet`), whatever the prior. If it does not verify, it is not
  labeled: a capitalized word after a genus is often a cultivar or an
  unrecorded epithet (`Viburnum Opulus Nana`, `Imperialis (Imperial
  Canterbury Bells)`), and the prior says nothing about it. G must not be
  a `word` genus or a group D word-sense word, so `La Plata` stays
  `NOT_NAME`. Group D words of class `epithet` get this rule too.
- ocr: a `word` genus in an item where group A has `UNSURE` OCR pairs of
  the same genus is `UNSURE` (`ocr_item`), with the corrected genus.
  Phase 1 has no confirmed `NAME_OCR` pairs yet, so the rule uses the
  suspected ones and is broad: lone `Corolla` in items with a suspected
  `Coronilla` pair, `Mexico` with `Medica`. It costs 0.6% of the `word`
  side; phase 2 narrows it to confirmed `NAME_OCR` pairs.
- prior: lone-use prior `word` gives `NOT_NAME`, `name` gives `NAME`
  (`genus_prior`). `mixed` and `rare` genera are labeled only by the cap
  rule.

Accuracy of the prior, from samples weighted by occurrences:

- `name`: 37 of 40 are names. Errors: a myth (`the heads of the Hydra`),
  a journal (`THE NAUTILUS publishes`), an author (`Ritzema Bos`). Many
  correct ones are binomials with a capitalized epithet that gnfinder
  split (`Cypripedium Spicerianum`, `Pecten Crestensis`).
- `word`: 26 of 30 are words: people, places, journals (`Linnaea`,
  `Rhodora`, `Hedwigia` alone are mostly journal titles), `Trias`. Errors:
  an organism (`Bathybius`), a species referred to by its epithet (`le
  Carinatus`), and two capitalized epithets after a genus (`Euphorbia
  Ipecacuanha`, `Crataegus Azarolus`), which the cap rule now takes.

About 10% noise in `genus_prior` labels. The rule audit (step 9) measures
it on 200 snippets per prior; training may weight these labels lower.

Results (2025 dump, all splits): 17.7M `NOT_NAME` (`La` 2.1M, `Les`
1.3M, `Die` 0.7M, `Flora`, `Paris`, `Folia`), 9.08M `NAME` by prior
(`Iris` 226k, `Helix` 154k), 1.08M `NAME` by `cap_epithet` (`Indica`,
`Chinensis`, `Cyanus`, `Forsteriana`, `Carota`, `Strobus`), 111k
`UNSURE`. A random sample of 22 `cap_epithet` occurrences: all names,
many in capitals (`STRIX FLAMMEA`, `BUFO MARINUS`). One had the right
label for the wrong reason: in `Buccinum, Cassis,` the previous span
includes the comma, so a genus in a list looked like an epithet; the cap
rule should also check that the previous verbatim does not end in
punctuation.

Group C has priority among the hard cases. Lone ambiguous genera are what
the current hard constraint blocks (step 5 of `PLAN.md`), and their gold
numbers decide whether the constraint can be lifted.

The page rule "a verified binomial with this genus is on the page" is the
same rule `output.FilterNames` applies today, and `PLAN.md` turns it into
a detector feature. Labels from it alone would leave out lone genera on
pages without such a binomial, which are the cases the change is meant to
rescue. So:

- `label_source = page` marks these labels, and training can weight or
  limit them;
- lone genera on pages without a binomial of the same genus form their
  own stratum, labeled by LLM and hand only, in training and in gold.

### Group D

The lone-use prior does not work for these words: they have no
binomials, so `uni_support` is about 0 by construction, and all 458
group D words that occur alone get prior `word`. They are classified
instead by hand, in `config/groupd-classes.tsv` of the corpus
repository, and the classes are checked against the position of each
occurrence on its page (from offsets in the `occurrences` table):

- slot: starts at most 3 characters after the end of a name that is not
  a group D word (`Chrysops relictus Meigen`, `Nebrissa (Stal)`,
  `Pyrausta Hübner`);
- cap: starts 1 character after the end of a lone genus
  (`Rumex Patientia`).

| Class   | Words | Occurrences | slot  | cap   | Label                   |
|---------|------:|------------:|------:|------:|-------------------------|
| author  |   121 |       2.55M | 0.230 | 0.068 | `NOT_NAME`              |
| word    |    45 |       1.34M | 0.013 | 0.007 | `NOT_NAME`              |
| person  |    24 |        535k | 0.020 | 0.009 | `NOT_NAME`              |
| place   |    20 |        426k | 0.013 | 0.006 | `NOT_NAME`              |
| geology |     4 |        285k | 0.012 | 0.005 | `NOT_NAME`              |
| abbrev  |     2 |        207k | 0.008 | 0.006 | `NOT_NAME`              |
| epithet |   115 |        238k | 0.352 | 0.326 | none (`cap_epithet`, 7) |
| taxon   |   127 |        100k | 0.076 | 0.040 | none (phase 2)          |

Shares are of occurrences. Authors sit in the slot ten to twenty times
more often than word-sense classes; capitalized epithets sit in the cap
position (which is also a slot) fifty times more often.

- `epithet`: capitalized epithets (`Patientia`, `Strumarium`,
  `Edwardsii`, `Brasiliensis`), a third of them right after a genus.
  After a genus they are `NAME` by the `cap_epithet` rule (step 7);
  alone they are mixed (`Wangi`, `Corvi`, `Rossiae` are mostly a person,
  a place or a title word, but appear as epithets in indexes), so they
  are not labeled.
- `taxon`: real higher taxa and old group names (`Schizopoda`,
  `Scyphomedusae`, `Inarticulata`, `Anatidoe`), misspelled genera, and
  abbreviations of genera (`Tach.` for *Tachina*, `Anth. cardamines`,
  `Cecid.`). Not labeled; phase 2, step 5.
- Context samples changed the draft: `Gradientia` (Batrachia
  Gradientia), `Spatangi`, `Tach`, `Cecid`, `Anth`, `Helico` to `taxon`;
  `Ortho` (a pesticide brand) to `word`; `Kowalevski`, `Serus`, `Schal`
  to `author`; `Bassini` (the surgeon) to `person`.
- Labels: `NOT_NAME` for the six word-sense classes, with
  `label_source = author_slot` for authors in a slot and `word_prior`
  otherwise. The author slot uses local context, so it is not used for
  the gold set. Author names away from a name (`Loew described`,
  `dispar Stal` in a list of epithets) are `word_prior`.

Results: 5.30M `NOT_NAME` occurrences (586k `author_slot`, 4.71M
`word_prior`), after occurrences crossing a page boundary were dropped
(5.34M before). A random sample of 25 checked in the text: all correct.

`word_stats` first counted unparsed names (cardinality 0, `Ame acaule`,
`Afghanistan almorae`) as lone use. Fixed in step 7: 431 words had no
real lone occurrences and became `rare`; no word moved between `word`,
`mixed` and `name`.

## Sampling

- Cap snippets per word (200–500) so that `La`, `Insects` and `Folia` do
  not dominate.
- Spread snippets over items. Cap per item, so one book does not set the
  style of a word.
- Balance `NAME` and `NOT_NAME` per genus where both exist, so the model
  learns context, not the genus.
- Stratify by language and by period where BHL metadata allows. Latin
  descriptions behave differently (see "Latin texts" in `PLAN.md`).
- Keep the hard negatives: `Folia alterna` sits inside the description of
  a real plant, on a page full of names. The clue is local: a sentence
  break before it and a run of Latin adjectives after it. This is why the
  model's window stays local, and the page or document profile is a
  separate prior. Otherwise "botanical page" would read as "name
  context".

### Phase 1 sampling as built

`fpcorpus sample` (table `snippets`) and `fpcorpus extract` (the JSON
Lines files):

- **Cells.** Labels are capped per cell: word, group, label and label
  source (`Folia`/A/`NOT_NAME`/`freq_epithet`). The word is the genus of
  a binomial, or the lone word. A cap per word alone would let one rule
  crowd out another for the same word.
- **Caps.** At most 50 snippets per cell, and at most 3 per cell from one
  item. Within a cell, one occurrence is taken from every item first, then
  a second, and so on, so the sample spreads over items. A cap of 200
  gave 1.9M snippets (about 2.3 GB of JSON Lines) for 12,416 cells, far
  more than training needs; 50 keeps about 240 snippets per rule for the
  smallest rules, enough for the rule audit.
- **Order.** Occurrences are ordered by a hash of the page location with
  a fixed salt (`sample:` plus the split salt), so reruns draw the same
  snippets, and new labels do not move old ones.
- **Language and period.** Not stratified in sampling. Each snippet
  carries the item's language and year from BHL metadata, and balance by
  language or period is a setting of a training run. Snippet-level
  language detection is still open: `whatlanggo` has no Latin, the
  language that matters most here.
- **`UNSURE`.** Sampled with the same caps, never matched. Training drops
  them; they serve the rule audit and phase 2 review.

Results, all splits:

| Group | Label      | Source         | Words | Sampled | Matches only |
|-------|------------|----------------|------:|--------:|-------------:|
| A     | `NOT_NAME` | `freq_epithet` | 2,382 |  85,934 |              |
| A     | `NAME`     | `verified`     | 1,468 |  70,741 |       64,631 |
| A     | `UNSURE`   | OCR rules      |   658 |   6,845 |              |
| C     | `NOT_NAME` | `genus_prior`  | 3,055 | 139,633 |              |
| C     | `NAME`     | `genus_prior`  | 1,750 |  80,433 |      118,173 |
| C     | `NAME`     | `cap_epithet`  | 2,432 |  71,556 |              |
| C     | `UNSURE`   | `ocr_item`     |   334 |   3,985 |              |
| D     | `NOT_NAME` | `word_prior`   |   216 |  10,707 |              |
| D     | `NOT_NAME` | `author_slot`  |   121 |   5,359 |              |

658k snippets were sampled and 656k extracted (1,544 failed the verbatim
check). The files hold 456k train, 74k dev, 63k gold-dev and 63k
gold-test snippets, about 870 MB in all; text windows average 870
characters.

## Output

One record per snippet, JSON Lines (Parquet for publishing, see
"Preserving the data"):

- `id`: stable snippet ID, `hash(item_id, page_id, start, end)` with
  offsets in the page (first 8 bytes of SHA-256 of `item:page:start:end`,
  as hex);
- `title_group`, `item_id`, `page_id`: BHL identifiers. Titles that
  share items form a title group, and the split is computed per group,
  so the record carries the group, not a single title;
- `page_start`, `page_end`: offsets of the candidate in the page, as in
  the dump (`\n` counted as `\r\n`);
- `split`: `train`, `dev`, `gold-dev`, `gold-test`, from the title hash;
- `license`, `cc_code`: license class of the BHL item (`public`,
  `cc-restricted`, `in-copyright`, `unknown`) and its Creative Commons
  code;
- `item_lang`, `year`: language and year of the item, from BHL metadata;
- `start`, `end`: offsets of the candidate in the snippet text, in
  characters (Unicode code points);
- `verbatim`: candidate as in the text;
- `candidate`: normalized candidate;
- `word`: genus of a binomial, or the lone word;
- `group`: A, B, C, D;
- `kind`: `binomial`, `lone` (a lone genus or uninomial), `cap_epithet`;
- `label`: `NAME`, `NAME_OCR`, `NOT_NAME`, `UNSURE`; gold also uses
  `UNRESOLVABLE`;
- `correction`: corrected name for `NAME_OCR`;
- `label_source`: `freq_epithet`, `verified`, `fuzzy_ocr`, `genus_prior`,
  `page`, `word_prior`, `author_slot`, `cap_epithet`, `llm`, `human`;
  for `UNSURE`: `ocr_item`, `ocr_pair`, `ocr_suspect`;
- `sampled`: true if drawn by the cell cap, false if added only as the
  match of an anchor;
- `match_group`: ID linking `NOT_NAME` snippets to their matched `NAME`
  snippets (see "Matched sampling"); the ID of the `NOT_NAME` snippet;
- `match_level`: how the match was found (see "Matched sampling");
- `lang`: detected language of the snippet (not yet; see "Phase 1
  sampling as built");
- `text`: window around the candidate, 500 characters on each side,
  trimmed to whole words and to the page. Every line break is `\n`.

Train, dev and gold-dev go to one directory, gold-test to another, kept
apart (see "Sealing gold-test").

## Rule audit, phase 1

`fpcorpus audit` draws 200 snippets for each rule that gives `NAME` or
`NOT_NAME` (UNSURE rules are left out), from train and dev, from
snippets drawn by the cell caps. The sample therefore measures noise in
the corpus as a training run sees it: per-word caps give rare words more
weight than they have in BHL, and rare words have weaker priors. Claude
labeled all 1,400 snippets without seeing the rule's label; labels and
reasons are in `audit/rule-audit-claude.tsv` of the corpus repository.

| Rule                       | Agree | Opposite | Unsure | Error (95% CI)   |
|----------------------------|------:|---------:|-------:|------------------|
| `verified` NAME            |   199 |        0 |      1 | 0.0% (0–1.9)     |
| `freq_epithet` NOT_NAME    |   159 |       22 |     19 | 12.2% (8–18)     |
| `genus_prior` NAME         |   182 |       15 |      3 | 7.6% (5–12)      |
| `genus_prior` NOT_NAME     |   141 |       50 |      9 | 26.2% (21–33)    |
| `cap_epithet` NAME         |   197 |        3 |      0 | 1.5% (0.5–4)     |
| `word_prior` NOT_NAME      |   197 |        3 |      0 | 1.5% (0.5–4)     |
| `author_slot` NOT_NAME     |   192 |        8 |      0 | 4.0% (2–8)       |

Error is opposite labels over decided snippets (Claude's `NAME_OCR`
counts as an error of a `NAME` rule only when the rule said
`NOT_NAME`).

An expert then reviewed 259 of these on a review page that links each
snippet to its BHL page scan: every one of the 133 disagreements, and
126 agreements (12 to 24 per rule). Verdicts are in the `user_verdict`
and `user_note` columns of the same file. A disagreement counts as a rule
error when the expert sided with Claude, or chose "neither" with a note
saying the rule label is wrong (an epithet of a genus elsewhere on the
page, or an OCR misreading of a name). It counts as undecided when Claude
said `UNSURE`, or when "neither" came without such a note (Unsure
below). Errors found among the checked agreements are scaled up to all
agreements of the rule. Claude is the error from Claude's labels alone.

| Rule                    | Errors | Unsure | Error (95% CI) | Claude |
|-------------------------|-------:|-------:|----------------|-------:|
| `verified` NAME         |      0 |      0 | 0.0% (0–2)     |   0.0% |
| `freq_epithet` NOT_NAME | 20 + 1 |     16 | 15.4% (11–21)  |  12.2% |
| `genus_prior` NAME      |     12 |      2 | 6.1% (4–10)    |   7.6% |
| `genus_prior` NOT_NAME  |     47 |      5 | 24.1% (19–31)  |  26.2% |
| `cap_epithet` NAME      |      2 |      0 | 1.0% (0–4)     |   1.5% |
| `word_prior` NOT_NAME   |      3 |      0 | 1.5% (1–4)     |   1.5% |
| `author_slot` NOT_NAME  |      8 |      0 | 4.0% (2–8)     |   4.0% |

The expert mostly confirmed Claude's labels: 18 of the 133
disagreements went to the rule. The `freq_epithet` figure rests on one
error among 19 checked agreements (`Pompilius` alone, the epithet of
`Nautilus pompilius`). Scaling it to all 159 agreements adds about 8
errors. Without it, the
rate is 10.9%. The expert's notes add two error sources: epithets cited
alone, far from their genus (`Glandulosa vera` for `Aquilegia glandulosa`,
`Imperialis` for `Centaurea imperialis`), and OCR misreadings of a genus
that turn a name into a word pair (`Ava obscura` for `Ena obscura`, `Ares
physodes`). Both are hard for a text check; the context model has to
learn them.

Where the errors come from:

- **Capitalized epithets the cap rule misses** (most of the 50
  `genus_prior` NOT_NAME errors, and 7 of 8 `author_slot` errors):
  - after an abbreviated genus: `S. Otites`, `M. TRIFIDA`, `Agr.
    Occulta`;
  - after a genus the 2025 gnfinder did not find, so the cap rule never
    saw it: `Pinus Taeda`, `Pteris AQUILINA`, `Pyrus Aucuparia`;
  - in lists of epithets with the genus given once: `Recurva, Repens,
    Rubra`;
  - `author_slot` never applies the cap check: `Balanoglossus
    Kowalevski`, `Gelechia Vilella`, `Pecten Aldrovandi` look like
    authors.
- **Real genera with a `word` lone prior**, in indexes and synonymies:
  `Lucilla`, `Carnifex`, `Acajou`, `Apex` (subgenus).
- **`genus_prior` NAME on vernacular uses**: `Houbara Bustard`, `Axis
  Deer`, `Bell's Vireo`, `Jalapa Trogon`, plus persons (`Anna`) and
  places (`Palmyra`). These are real false positives that the context
  model should learn; the prior cannot see them.
- **`freq_epithet` borderline cases**: pre-Linnaean plant names
  (`Melopepo teres`, `Irio altera`), nursery catalog headings that give
  only the epithet and variety (`Majalis rosea`, `Spicata rosea`), and a
  few real binomials whose genus is a word genus (`Zoe robusta`,
  `Polymorpha patens` of Stackhouse).

Proposed fix, not yet decided: a text check before `genus_prior`
NOT_NAME and `author_slot`. If the token before the candidate on the
page is a capitalized word or a genus abbreviation (`S.`, `Agr.`), and
the pair verifies (for an abbreviation, the epithet is known for a genus
with that initial), the candidate is a capitalized epithet: `NAME`
(`cap_epithet`) or left unlabeled.

## Gold core, phase 1

`fpcorpus gold` draws the balanced core from the gold-dev and gold-test
corpus files: 1,600 snippets from gold-dev and 800 from gold-test, half
labeled `NAME` and half `NOT_NAME` by the rules, in equal fifths of
English, German, French, Latin and other languages (480 each). Within a
side, `NAME` is split evenly between `verified`, `genus_prior` and
`cap_epithet`; `NOT_NAME` is 3:3:2:2 between `freq_epithet`,
`genus_prior`, `word_prior` and `author_slot`. A rule that runs short
passes its share to the others of its side. At most 3 snippets per word
and 4 per title group in each split. The rule labels only balance the
draw: gold labels come from the protocol.

Group D is thin outside English (gold-dev has 18 Latin and 33 French
`author_slot` snippets over 10 and 25 titles), so the core holds 340
group D snippets instead of 480.

About 10% of snippets (250) are blind, chosen by a hash of the ID: the
review page shows them without model labels.

Pre-labels follow `gold/LABELING.md` (`guide-1`) of the corpus
repository. Claude (Opus) and Sonnet labeled all 2,400 independently,
without rule labels:

| Label    | Claude | Sonnet |
|----------|-------:|-------:|
| NAME     |  1,209 |  1,252 |
| NOT_NAME |  1,033 |  1,047 |
| UNSURE   |    148 |     93 |
| NAME_OCR |     10 |      8 |

They agree on 2,301 (95.9%); 13 are opposite labels, the rest involve
`UNSURE`. Most `UNSURE` are pre-Linnaean polynomials, nursery catalog
names and an epithet followed by an ordinary word.

Every name either model labeled `NAME` or `NAME_OCR` went to GN
verifier, with the genus in sentence case and epithets in lower case.
Agreed names that did not verify exactly (10 fuzzy, 5 genus only) moved
to full review. Outside the blind set, 178 snippets had full review and
1,972 a quick confirmation.

One person reviewed all 2,400 snippets (2026-11-17 to 2026-12-07):

| Split     | NAME | NAME_OCR | NOT_NAME | UNRESOLVABLE |
|-----------|-----:|---------:|---------:|-------------:|
| gold-dev  |  809 |       42 |      742 |            7 |
| gold-test |  409 |       21 |      363 |            7 |

The person labeled pre-Linnaean names and polynomials `NAME` when used
as a name of a taxon: many point to the same species as later Linnaean
names, and finding them matters for research on old literature. This is
where the models said `UNSURE` most often; the next labeling guide
should say `NAME`.

Three snippets were saved with a note but no label, and one `NAME_OCR`
without a correction; their labels come from the notes.

- **Quick confirmation.** The person changed 49 of 1,972 agreed labels:
  42 `NAME` to `NAME_OCR` (the name is right, the text has OCR damage
  nearby), 7 between `NAME`, `NOT_NAME` and `UNRESOLVABLE` (0.4%). Of
  the 15 agreed names sent to full review by GN verifier, 13 stayed
  `NAME`.
- **Full review.** On 170 resolved snippets, Claude matched the person on
  30 and was `UNSURE` on 133; Sonnet matched on 74 and was `UNSURE` on
  78.
- **Blind check.** On 236 blind snippets where both models gave the same
  sure label, the person first disagreed on 10 (4.2%), against 0.6% when
  the labels were shown (one-sided Fisher p = 3e-5). Claude listed 12
  person labels (blind and shown) that differed from both models where
  the text favored the models; on a second look the person changed all
  12 (2026-12-07). After that, blind disagreement is 3 of 236 (1.3%)
  against 0.4% shown (p = 0.08). Most of the gap was slips in blind
  labeling, not anchoring, but only disagreements were rechecked, so
  shown labels the person accepted wrongly would not have been found.

Rule labels against the person after the recheck (`NAME_OCR` counts as
`NAME`, 14 `UNRESOLVABLE` left out):

| Rule label             | Snippets | Wrong | Error |
|------------------------|---------:|------:|------:|
| NAME, verified         |      405 |     9 |  2.2% |
| NAME, cap_epithet      |      394 |    15 |  3.8% |
| NAME, genus_prior      |      397 |    43 | 10.8% |
| NOT_NAME, author_slot  |      136 |     3 |  2.2% |
| NOT_NAME, word_prior   |      203 |     8 |  3.9% |
| NOT_NAME, freq_epithet |      426 |    36 |  8.5% |
| NOT_NAME, genus_prior  |      425 |   105 | 24.7% |

Overall the rules are wrong on 5.6% of `NAME` and 12.8% of `NOT_NAME` in
the core. The core is balanced by rule, so these are not corpus-wide
rates. The lone-genus prior remains the weak rule, as in the audit.

The label history is append-only JSON Lines, one record per label:
snippet ID, label, correction, labeler (model and guide version, or
`person`), date, reason (the reviewer's note), and for the person the
review mode (`confirm`, `full`, `blind`). Each snippet has two model
records and one or more person records; a later record for a snippet
supersedes an earlier one by the same labeler. Gold-dev labels are in
`gold/labels.jsonl` next to the corpus, gold-test labels in the sealed
store.

## gnfinder baseline, phase 1

`fpcorpus baseline` runs gnfinder v1.5.0 (`7f8baa6`, linked as a Go
library) with CLI defaults (English, Bayes on, ambiguous uninomials
dropped) on the gold core, then scores the result against the person
labels. A candidate counts as found when a name gnfinder reports overlaps
it. `NAME_OCR` counts as `NAME`; 14 `UNRESOLVABLE` snippets are not
scored. Each snippet is run on its whole BHL page and on its stored
window; the page run is the baseline. Every page was still there and
aligned.

Production keeps only names that GN verifier matches. `fpcorpus baseline
-verify` sends the reported names to GN verifier the way gnfinder does
(`pkg/ent/verifier`) and filters the saved page run, without running
gnfinder again. A name is kept on a full match (`Exact` or `Fuzzy`, also
within a species group); a partial match (genus only) is not enough.

gold-test was run once (2026-12-07), after the scoring was fixed on
gold-dev, and filtered by verification the same day; its reports and
predictions are in the sealed store, the gold-dev ones in
`fpcorpus-out/baseline/`.

| Split     | Verif. | TP  | FP  | FN  | TN  | Prec. | Recall | NOT_NAME found |
|-----------|--------|----:|----:|----:|----:|------:|-------:|---------------:|
| gold-dev  | yes    | 358 |  20 | 493 | 722 | 94.7% |  42.1% |           2.7% |
| gold-test | yes    | 172 |  13 | 258 | 350 | 93.0% |  40.0% |           3.6% |
| gold-dev  | no     | 368 | 174 | 483 | 568 | 67.9% |  43.2% |          23.5% |
| gold-test | no     | 178 |  77 | 252 | 286 | 69.8% |  41.4% |          21.2% |

By candidate kind, gold-dev and gold-test together, verified (not
verified in parentheses):

| Kind        | Precision     | Recall        | NOT_NAME found |
|-------------|---------------|---------------|----------------|
| binomial    | 97.8% (64.5%) | 91.9% (95.6%) | 2.3% (56.9%)   |
| cap_epithet | 95.2% (95.2%) | 5.3% (5.3%)   | 6.7% (6.7%)    |
| lone        | 83.1% (83.1%) | 24.0% (24.0%) | 3.3% (3.3%)    |

- **Binomials (group A).** Without verification gnfinder reports 57% of
  `NOT_NAME` pairs, nearly all Latin descriptive phrases (`Folia
  glabra`). Verification removes 218 of 227 of them, at a cost of 16 true
  names: mostly OCR-split names (`Mac rina`, `Clave lina`) and old names
  missing from the databases (`Gambetta calidris`), which match only at
  the genus. The 9 left are verified names the person labeled `NOT_NAME` in
  context (`Calamus aromaticus`, `Syringa alba`, `Rana marina`).
- **Lone genera (group C).** Verification changes nothing: every genus
  gnfinder keeps exists. gnfinder drops ambiguous uninomials unless the
  page gives a reason to keep them, so false positives stay low (3%) and
  recall is 24%. The 23 false positives are words, persons and places
  that are also genera (`Magnus`, `Takara`, `Salva`, `Agricola`, `Mater`,
  `Carolina`). Page context helps a little: the page run finds 44 more
  candidates than the window run (38 of them names) and none fewer.
- **Capitalized epithets** are almost never found (5%): gnfinder does not
  join a capitalized epithet to its genus (`PLAN_CASE.md`).
- **Group D** (author slots, ambiguous uninomials): 12 false positives
  among 328 `NOT_NAME` before verification; none of the 11 true names
  found.

So with verification the remaining false positives are lone words, and
the loss is recall: lone genera (24%) and capitalized epithets (5%). The
context model of `PLAN.md` has to raise recall there without bringing
back the false positives verification already removes. The core is
balanced by rule, so these are not BHL-wide rates; the natural sample of
phase 2 gives those. gnfinder logged "infinite prior odds" Bayes errors
on 166 (gold-dev) and 114 (gold-test) tokens; the affected tokens get no
Bayes odds. Worth a look in gnfinder.

### After the recall rules

The same command with gnfinder `726b625`: capitalized epithets
(`PLAN_CASE.md`), the abbreviation rule and the stricter binomial rule
(`PLAN.md`). The rules were tuned on gold-dev and train books; gold-test was
run once (2026-12-07), after they were fixed. Whole page:

| Split     | Verif. | TP  | FP  | FN  | TN  | Prec. | Recall | NOT_NAME found |
|-----------|--------|----:|----:|----:|----:|------:|-------:|---------------:|
| gold-dev  | yes    | 604 |  21 | 247 | 721 | 96.6% |  71.0% |           2.8% |
| gold-test | yes    | 303 |  14 | 127 | 349 | 95.6% |  70.5% |           3.9% |
| gold-dev  | no     | 619 | 180 | 232 | 562 | 77.5% |  72.7% |          24.3% |
| gold-test | no     | 310 |  78 | 120 | 285 | 79.9% |  72.1% |          21.5% |

On gold-test, verified, 131 names are newly found and none are lost. Recall
of capitalized epithets grows from 4.8% to 92.9%, of lone genera from 21.7%
to 34.2%. Lone genera are 106 of the 127 names still missed.

## Classifier-agnostic data

The corpus, the evaluation sets and the labeling rules do not assume a
classifier. Bayes, logistic regression, boosted trees and a small
transformer (see step 3 of `PLAN.md`) are all trained and compared on the
same data. To keep it so:

- **Raw text, not features.** Snippets store text, candidate offsets and
  the page ID. No word classes, token windows or other encodings. Each
  model extracts its own features.
- **Tokenization by gnfinder.** Training runs gnfinder's own tokenizer on
  the raw text, in Go, so features in training match features in
  detection for any model.
- **Wide windows.** About ±500 characters, wider than any model is
  expected to use. A model that needs 2 tokens cuts the window; extending
  a narrow one later is not possible. The page ID allows pulling whole
  pages for document-level features.
- **Metadata in separate fields.** Language, year, item and group are
  fields, never part of the text. Models choose whether to use them.
- **All snippets, sampling at training time.** The corpus keeps every
  labeled snippet with its `match_group`. Balance, caps and weights are
  settings of a training run, not of the corpus.
- **Calibration is shared.** Whatever the model, its output is
  calibrated on the natural sample of the gold set and reported as
  `oddsLog10`.

Keep page IDs for every snippet, so whole pages can be pulled later for
the document-level prior.

## Corpus size

- Training: about 50k `NOT_NAME` and 50k matched `NAME` snippets. The
  phase 1 corpus has more (168k `NOT_NAME` and 282k `NAME` in train); a
  training run draws from it. The
  context model has a few hundred features at most and stops improving
  after tens of thousands of examples. Past that point, breadth (genera,
  languages, periods, items) matters more than count. Extraction is
  cheap, so a larger corpus is fine, but not a goal.
- The training corpus is balanced, the real ratio of names to words is
  not. Bayes takes its prior from the training balance, so odds are
  recalibrated on the natural sample of the gold set.

## Evaluation sets

All sets are split by BHL title, so that no title is in more than one of
training, dev, gold-dev and gold-test. The split is fixed by a hash (see
"Preserving the data").

- **Rule audit.** About 200 snippets per automatic labeling rule, checked
  by hand during phase 1. Measures label noise and sets thresholds. May
  go into training afterwards, never into gold.
- **Dev set.** A held-out slice of the auto-labeled corpus, for tuning.
- **Gold set.** Hand-checked, about 6,000 snippets, in two parts:
  - **gold-dev, ~4,000:** model selection, classifier comparison
    (step 3 of `PLAN.md`), thresholds and calibration. Used as often as
    needed.
  - **gold-test, ~2,000:** sealed. Opened once for the final decision,
    and again only for a major change, so repeated comparisons do not
    overfit it. Results on it are reported, never tuned on.

### Gold set size

95% confidence margins for precision or recall:

| Snippets per class | Margin at 50% | Margin at 90% |
|-------------------:|--------------:|--------------:|
|                200 |           ±7% |           ±4% |
|                600 |           ±4% |           ±2% |
|              1,000 |           ±3% |           ±2% |
|              2,000 |           ±2% |           ±1% |

Doubling a stratum narrows its margin only by about 1.4×. For comparing
two models on the same snippets, a paired test (McNemar) counts only the
snippets where they disagree and is more sensitive than the margins
suggest. So the extra snippets go where strata are small or where the
gold set has to serve two purposes, not evenly:

| Part           | Snippets | Purpose                           |
|----------------|---------:|-----------------------------------|
| Balanced core  |    2,400 | overall precision and recall      |
| Hard cases     |    1,800 | effect of models where it shows   |
| Natural sample |    1,200 | real-world precision, calibration |
| Blind relabel  |      400 | label noise floor                 |
| Spare          |      200 | weak languages or periods         |

- **Balanced core, ~2,400:** 1,200 `NOT_NAME` and 1,200 `NAME` across
  groups A–D, with at least 300 per major language (Latin, English,
  French, German) so results can be reported per language.
- **Hard cases, ~1,800:** about 600 each of group B, group C mixed
  genera, and `NAME_OCR`. At 200 per stratum the margin would be about
  ±7%, too wide to see the change a better model brings.
- **Natural sample, ~1,200:** ambiguous candidates drawn at random as
  they occur in BHL, not balanced. The only source of real-world
  precision and of the ratio for recalibrating odds. With 500, a 20%
  share of names would leave only 100 positives.
- **Blind relabel, ~400:** gold snippets labeled again about a week later,
  without seeing the first label or the LLM label. Self-agreement is the
  noise floor: differences between models smaller than that are not
  measurable.
- **Spare, ~200:** added after the first results, where a language,
  period or group turns out too thin.

Every part is split about 2:1 between gold-dev and gold-test, by title.

The balanced core is built in phase 1; the hard cases, the natural sample
and the blind relabel in phase 2. The current gnfinder is measured on
gold-dev before any change, and on gold-test once, as the baseline.

### Gold labeling protocol

Uncertain snippets are not dropped. They are mostly the hard cases, and a
gold set without them overstates precision and recall. LLM labels are not
accepted unchecked either: LLM confidence is poorly calibrated, and its
confident errors fall on the same hard cases (`Ibis pumila` read as a
bird, `Testa candida` read as Latin for "white shell").

1. **LLM pre-labels every snippet** with a label and a short reason.
2. **Uncertainty comes from agreement.** Two different models, or one
   model with two prompts. A snippet is uncertain if they disagree or
   either says `UNSURE`. Self-reported confidence is not used.
3. **A person reviews every snippet, at two speeds:**
   - models agree: quick confirm or correct (about 3 seconds);
   - disagreement or `UNSURE`: full review.

   For 6,000 snippets with about 15% uncertain, this is 9–10 hours of
   labeling, plus slower full reviews of the hard cases: 2–3 days in
   all. Sessions of at most 1.5–2 hours, since errors grow with fatigue;
   the blind relabel shows if they did.
4. **Anchoring check.** About 10% of snippets, mixed in with the rest,
   are labeled blind, without the LLM label. Agreement between blind and
   confirmed labels shows whether quick confirmations are real checks.
5. **`UNRESOLVABLE` label** for snippets a person cannot decide: garbled
   OCR, cut context. Excluded from precision and recall, reported as a
   count. This is a judgment after looking, not a filter before it.

If human time is short:

- review all uncertain snippets fully;
- spot-check a random sample of about 300 agreed snippets to estimate the
  LLM error rate on them;
- if that rate is under 1%, accept the agreed labels, publish the
  measured noise with the gold set, and treat score differences smaller
  than the noise as no difference.

### Abbreviation evaluation

Measures what lifting the constraint on ambiguous genera does to
abbreviated names (step 5 of `PLAN.md`), and sets the hint threshold.

- **Cases.** Abbreviated names (`I. pallida`, stored unexpanded in the
  names database, 1,963 occurrences) in items where an ambiguous genus
  with the same initial occurs only alone or with unlisted epithets, so
  the current gnfinder gets no hint for it.
- **Size.** About 500 abbreviated occurrences, from gold-dev and gold-test
  titles only, split the same way. Labeled with the full name the
  abbreviation stands for, or "not expandable" when the text does not
  say. Same labeling protocol as the gold set.
- **Measures.** Expansions gained (correct expansion that was missing),
  expansions lost, and wrong expansions (for example `P. alba` expanded
  with a false `Paris` or `Pink`), with and without the constraint, for
  several hint thresholds.
- **Controls.** About 200 abbreviated names whose genus is not ambiguous,
  to check that the change does not hurt them.

### LLM labels in training data

The same LLM pass labels phase 2 hard cases for the training corpus.
There, labels are LLM-only, and snippets where the models disagree are
dropped. Noise costs more than coverage in training data, while gold must
keep the hard cases.

## Preserving the data

The training corpus and the gold set must outlive their sources and stay
comparable across releases. Holdout sets leak in three ways: the split
moves when data is regenerated, the same text appears in several items,
or the sealed set is used for tuning. Each has its own safeguard.

### Split by title hash

The split is computed, not stored as lists:

```text
bucket = hash(salt + title_id) mod 100
   0–69  train       70–79  dev
  80–89  gold-dev    90–99  gold-test
```

- The salt is set once, recorded in the manifest, and never changed.
  Regeneration, a new BHL dump, or new items cannot move anything between
  splits.
- The hash uses the BHL title, not the item. Volumes of one journal and
  repeated scans of one book are different items of the same title.
  Splitting by item would put the same text in training and gold. The
  `item_id` → `title_id` mapping comes from the BHL data export, since
  the names database has only `item_id`.
- Gold snippets are drawn only from gold buckets, training snippets only
  from training buckets.
- Reprints under different titles: before each release, check that no
  training snippet matches a gold snippet exactly on normalized text of
  about ±200 characters around the candidate.

### Text stored, not only offsets

The BHL dump is replaced from time to time (the rsync in
`bhlocr/README.md` uses `--delete`), and new OCR shifts offsets. Each
snippet stores its text window and the candidate offsets inside it, with
`title_id`, `item_id`, `page_id` and the page offsets. Snippet IDs come
from the page location, so regenerating from the same sources gives the
same IDs, and existing labels attach to the same snippets.

### Manifest

Every release of the corpus or the gold set has a `manifest.json`:

- names database file and checksum, BHL OCR dump date;
- gndict version and checksums of `in-ambig/*.csv`;
- gnfinder version, rules version, split salt;
- counts per split, group and label;
- format version.

### Gold label history

- Labels are kept in an append-only file, separate from snippets: snippet
  ID, label, labeler (person, or LLM model and prompt version), date,
  reason for a correction.
- LLM pre-labels, human labels, the blind relabel and corrections are all
  kept. The current label is the latest human entry.
- The gold set has versions. Results are reported with the gold version.

### Sealing gold-test

- Gold-test is stored apart from everything else (see "Where to store").
- The training loader refuses any snippet whose title hashes into a gold
  bucket. It checks the hash itself, so a mixed-up file cannot leak.
- A single evaluation command reports only aggregate metrics on
  gold-test, never single snippets. Each run appends date, model,
  gnfinder commit and results to `gold-test-log.md`, which shows how often
  the test was opened.

### Where to store

GitHub and Hugging Face serve different needs; both are used.

- **GitHub repository** (for example `gnames/gnfinder-corpus`), the
  source of truth:
  - generation scripts, rules, epithet lists, manifests;
  - the gold set and its label history as JSON Lines. It is small (about
    10 MB), and corrections are reviewed as diffs or pull requests;
  - `gold-test-log.md`;
  - the training corpus is not stored in git; it is rebuilt from sources
    and rules, or taken from a release.
- **Hugging Face dataset**, for publishing:
  - `train`, `dev` and `gold-dev` splits as Parquet, which the dataset
    viewer and `datasets` library read directly;
  - a dataset card: labels and their meaning, label sources and measured
    noise, split rule, sources, licenses, intended use;
  - one tagged revision per release, matching the GitHub manifest;
  - a DOI from Hugging Face, or a Zenodo archive of the GitHub release.
- **Gold-test is not public at first.** Two reasons:
  - published test data ends up in the training data of future LLMs, and
    this plan uses LLMs as labelers and teachers, so a public gold-test
    would contaminate its own evaluation;
  - others tuning on it would overfit it as well.

  It stays in a private repository (GitHub or Hugging Face). When it is
  retired and replaced by a new gold-test, it is published as an extra
  split. Every file carries a canary string, so LLM trainers can find
  and exclude it.

Sizes: the training corpus is about 150 MB as JSON Lines, about 40 MB as
compressed Parquet. Both platforms handle this easily.

### Storage, phase 1

Decided 2026-12-07:

- The data is about name use in BHL rather than about gnfinder, so the
  repositories are named after bhlindex:
  - `gnames/bhlindex-test-data`: gold-dev core, its label history, the
    labeling guide, gold-dev baseline reports, manifest. Private for now;
    it can go public as it is, after a license decision for items in
    copyright or of unknown license.
  - `gnames/bhlindex-test-data-sealed`: gold-test core and label
    history, aggregate gold-test reports, `gold-test-log.md`, manifest.
    Kept apart from the start, so that publishing the first repository
    never needs a history rewrite. Every file carries a canary string;
    every JSON Lines record has it in a `canary` field, which appended
    records must keep.
- The code stays in the local `gnfinder-corpus` repository for now.
- Hugging Face is postponed, and with it the license decision for a
  public release.
- `fpcorpus manifest` writes `manifest.json`: names dump checksum, BHL
  metadata dump, OCR export date and directory layout, checksums of
  gndict `in-ambig/*.csv`, gnfinder, gndict and gnfinder-corpus
  versions, split salt, and per file checksum and counts (snippets by
  split, group and rule label; labels by labeler and latest label).
- Later BHL OCR exports use a different directory layout, so page
  reading (`fpcorpus extract`, the whole-page baseline) works only with
  the 2025-02 export. Stored snippet text keeps the gold set usable
  without it; regenerating the corpus from a new export needs a new page
  reader, and new OCR will shift offsets.
- The working copies stay in `fpcorpus-out` and `fpcorpus-sealed`; the
  repositories hold release copies, checked by the manifest.

### Licenses

Most BHL items are in the public domain, but some are in copyright and
shared with permission (CC BY-NC and others). The license of each item
comes from BHL metadata and is stored with each snippet. Items whose
license does not allow redistribution stay out of the public release.
The dataset license must be compatible with the most restrictive
license included, or the corpus is published in parts by license.

## Coverage gap

The database holds only what the gnfinder of 2025 found. Two additions:

- Run the current `gnfinder -A --words-around 3` over the sampled pages.
  Candidates it finds that are absent from the database get labels by the
  same rules.
- General prose (Wikipedia, news, legal texts, Spanish and French prose)
  for negatives outside the biodiversity literature, as listed in
  `PLAN.md`.

## Phases

False positives and real names are collected together, in the same
sampling run. Most of the labeling effort goes to false positives first,
and the hard positive cases come later.

Reasons to collect both at once:

- The model learns what separates the two senses. If a genus appears only
  as `NOT_NAME` in training, the cheapest rule to learn is "this genus is
  a false positive", and real uses such as `America bicolor` are lost.
- Positives and negatives must come from the same kind of text. If false
  positives come from 19th-century Latin descriptions and positives from
  modern catalogues collected later, the model learns the style of the
  text instead of the sense of the word.
- Evaluation needs both. `PLAN.md` keeps a change only if false negatives
  do not grow, and odds cannot be calibrated without positives.
- Easy positives are almost free: 11.2M verified binomial occurrences
  with ambiguous genera, and the same extraction code serves both labels.

### Matched sampling

- For each `NOT_NAME` snippet, draw `NAME` snippets of the same genus from
  the same items, or from items of the same language and period.
- Where a genus has almost no real uses (`La`, `Les`, `Die`), take
  `NAME` snippets of other genera from the same items. Context features
  use word classes, not the genus, so they still learn the contrast.
- Record the matching in a `match_group` field, so balance can be checked
  and changed later.

As built in phase 1, each sampled `NOT_NAME` snippet (the anchor) gets
one `NAME` snippet of the same kind: a binomial for a binomial, a lone
genus for a lone genus or uninomial. Otherwise the model could learn that
binomials are names and lone words are not. The `NAME` snippet comes from
the first level that has one, and serves one anchor only:

| Level           | Source of the `NAME` snippet                   | Pairs   |
|-----------------|------------------------------------------------|--------:|
| `genus_item`    | same word, same item                           |       0 |
| `genus_stratum` | same word, same split, language and period     |       0 |
| `item`          | another word, same item                        | 195,783 |
| `stratum`       | another word, same split, language and period  |  42,010 |

3,840 anchors (1.6%) have no match. The genus levels are empty in phase
1: a genus has lone `NAME` or lone `NOT_NAME` labels by its prior, never
both, and `verified` binomials come only from genera with no
`freq_epithet` pairs. They fill in phase 2, with mixed genera and real
binomials of word genera. Strata include the split, so a match never
crosses splits.

Sample pairs show the label noise the rule audit has to measure: `Idea`
(a butterfly genus, lone prior `name`) in an Italian text on philosophy,
and `Serus` in a table, labeled an author slot.

### Phase 1: false positives and easy positives

1. Load `in-ambig/genera.csv` and `in-ambig/uninomials.csv` into a
   working SQLite database next to the BHLnames dump (attached, not
   modified).
   Load the BHL `item_id` → `title_id` mapping and item licenses; set the
   split salt and assign every title to its bucket.
2. Compute per-word statistics: uninomial occurrences, verified and
   unverified binomial occurrences, and the lone-use and binomial-use
   priors (see "Word priors"). Done: `fpcorpus stats`.
3. Build the epithet word list: common words plus Latin descriptive terms
   mined from frequent group A pairs (see "Epithet list"). Done:
   `fpcorpus epithets`.
4. Label group A `NOT_NAME` by genus prior and epithet, with an OCR
   check (see "Group A"). Done: `fpcorpus groupa`, table `labels`.
5. Classify group D words and check each word's prior on a sample. Detect
   author slots from adjacent occurrences. Done: `fpcorpus groupd`,
   classes in `config/groupd-classes.tsv` (see "Group D").
6. Label easy `NAME` occurrences: `Exact` binomials of genera with
   binomial prior `name` and at least 3 data sources (see "Group A").
   Done: `fpcorpus verified`.
7. Label group C genera with a clear prior (near 0 like `La`, near 1 like
   `Helix`), and capitalized epithets after a genus. Done: `fpcorpus
   groupc` (see "Group C"). Also fixed: unparsed names counted as lone
   use, and occurrences that cross a page boundary (see "Text").
8. Sample with matching, extract snippets from the OCR files, write the
   first corpus. Done: `fpcorpus sample` and `fpcorpus extract` (see
   "Phase 1 sampling as built").
9. Rule audit: hand-check about 200 snippets per rule. Done:
   `fpcorpus audit` drew 200 snippets per labeling rule from train and
   dev; Claude labeled them blind; an expert reviewed all 133
   disagreements and 126 agreements (see "Rule audit, phase 1"). The fix
   for missed capitalized epithets is not decided.
10. Build the balanced core of the gold set (see "Gold labeling
    protocol"). Done: `fpcorpus gold` drew 2,400 snippets (see "Gold
    core, phase 1"); Claude and Sonnet pre-labeled them blind; a person
    reviewed all of them.
11. Run the current gnfinder on gold-dev and once on gold-test to get a
    baseline. Done: `fpcorpus baseline` (see "gnfinder baseline, phase
    1").
12. Create the GitHub repository and the private gold-test store; write
    the first manifest. Publish the phase 1 `train`, `dev` and `gold-dev`
    splits on Hugging Face if licenses allow. In progress (see "Storage,
    phase 1"): both repositories are prepared locally; Hugging Face is
    postponed.

The output of phase 1 is enough to start steps 2 and 3 of `PLAN.md`.

### Phase 2: hard cases

1. Label group C mixed genera by prior and page signals, including the
   rule for misread uninomials in items with `NAME_OCR` pairs. LLM- and
   hand-label the stratum of lone genera on pages without a binomial of
   the same genus.
2. Build the abbreviation evaluation set (see "Abbreviation
   evaluation").
3. Split group B into `NAME_OCR` and `NOT_NAME`.
4. Label real binomials of genera with binomial prior `word` and
   `mixed` (`Radix peregra` against `Radix simplex`, `Discus rotundatus`
   against `Discus magnus`), by page signals and LLM review. Phase 1
   leaves them out (see "Group A").
5. Find uninomials used as real names (lone genera in species lists,
   group D words that turn out to be taxa in some literature).
6. Add `gnfinder -A` candidates missing from the database, and general
   prose negatives (see "Coverage gap").
7. Add the hard cases, the natural sample and the blind relabel to the
   gold set; use the spare where results show thin strata.
8. LLM-label hard cases for the training corpus, dropping disagreements.

## Open questions

- Which LLMs for gold pre-labeling, and the prompt: the context window
  shown and whether item metadata (title, year) is included.
- Thresholds for frequency and data sources: tune on the hand-checked
  samples.
- Should `NAME_OCR` with a split genus (`Mus tela`) be in this corpus, or
  only in the `PLAN_NGRAM.md` data?
- Does BHL metadata give reliable language and date per item, for
  stratification?
- Language detection for snippets: per page, or per snippet window?
- Repository names, and which organization owns the Hugging Face
  dataset.
- Dataset license, given the mix of BHL item licenses: one release with
  the most restrictive compatible license, or separate parts?
- When to retire and publish a gold-test: after a fixed time, or when the
  chosen model ships?
