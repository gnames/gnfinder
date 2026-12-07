# Changelog

## Unreleased

- Add: find names with capitalized (`Galium Aparine`), all-caps
  (`QUERCUS ALBA`) and mixed-case (`Quercus AlBA`) specific epithets. The
  genus has to start with a capital letter and be in the dictionaries; an
  ambiguous genus has to make a known name with the epithet.
- Add: during verification, a name with a capitalized epithet that has no
  match is replaced by its genus (`Nepeta Bentham` -> `Nepeta`).
- Add: keep a lone ambiguous genus (`Iris`) if a name with the same
  abbreviated genus (`I. germanica`) is within 100 words, and the full name
  (`Iris germanica`) is in the dictionaries.
- Change: a lone ambiguous genus is kept because of a name with the same
  genus only if that name is in the dictionaries or has a rank, and is within
  100 words, or there is at least one such name per 10 lone occurrences of
  the genus. Before, one phrase like `Die plicae peritonei` kept every `Die`
  of a book.
- Change: `output.FilterNames` takes only names.

## [v1.5.0] - 2026-11-10 Tue

- Change: all CSV dictionaries are combined into one embedded `dict.bin`
  file. The new `hashdict` package stores each word as a 64-bit FNV-1a hash
  in a sorted array with flags that tell which dictionaries contain the
  word. One lookup returns all dictionaries of a word. Dictionary loading
  drops from about 380 ms to under 10 ms, the binary from 84 MB to about
  70 MB. A word outside the dictionary can match only if its 64-bit hash
  equals the hash of a dictionary word.
- Change: `Dictionary` fields are `Set` views over the flags, callers use
  `Has` instead of map lookups.
- Fix: log file is closed when the logger is re-initialized, add
  `iologger.Close`.
- Fix: github CI code (actions/checkout, actions/setup-go,
  golangci-lint-action).
- Change: update dependencies (gnlib v0.72.0, gnverifier v1.3.9,
  pflag v1.1.0).
- Docs: add PLAN.md with the plan for context-aware detection of ambiguous
  names.

## [v1.4.0] - 2026-11-02 Mon

- Add: verification reconciles names with abbreviated genera
  (`C. nigra` -> `Carex nigra`) with gnabbr. An expansion is kept only if
  it has an exact or fuzzy match. Expanded names have `abbrName` in JSON
  and an `AbbrName` column at the end of CSV/TSV verification output;
  metadata has `abbrNamesNum` and `abbrExpandedNum`.
- Change: `Find` verifies names when `WithVerification` is set; callers
  no longer verify the output themselves.
- Change: unique names and offsets in bytes are applied after
  verification.
- Fix: offsets in bytes are given for all names, also those without odds
  details. `withPositionInBytes` is set in metadata.
- Change: CLI and web API no longer run verification themselves, they rely
  on `Find`.
- Change: update dependencies (gnabbr v0.0.1 added, gnverifier v1.3.8,
  gnlib v0.71.0, gnstats v0.2.3, echo v4.16.3), Go v1.27.3.
- Docs: README describes verification of abbreviated genera.

## [v1.3.0] - 2026-10-15 Thu

- Add: gndoc v0.4.0 converts files to text locally (plain texts in
  various encodings, HTML, XML, PDF, MS Office, OpenDocument), Apache Tika
  is used only for formats that cannot be converted locally.
- Add: `with_tika` setting (`--no-tika` flag, `GNF_WITH_TIKA`) to convert
  files only locally, without Apache Tika.
- Add: `with_tika_first` setting (`--tika-first` flag,
  `GNF_WITH_TIKA_FIRST`) to use Apache Tika first, and local conversion as
  a fallback.
- Add: cache of compiled PDFium module in `~/.cache/gndoc` for faster
  start of PDF conversion.

## [v1.2.0] - 2026-10-15 Thu

- Add [#160]: `VerifCurrentName` and `VerifCurrentCanonical` columns to CSV/TSV
  output with the currently accepted name and its canonical form from
  verification.

- Add: architecture of the gotemplate project: XDG directories,
  `~/.config/gnfinder/config.yaml` with snake_case keys, JSON logs in
  `~/.local/share/gnfinder/logs`, user-facing messages and errors on STDERR.
- Add: automatic migration of settings from the old `gnfinder.yml` on the
  first run.
- Add: `log.format`, `log.level`, `log.destination` settings
  (`GNF_LOG_FORMAT`, `GNF_LOG_LEVEL`, `GNF_LOG_DESTINATION`).
- Add: `GNF_WITH_BAYES` environment variable (`GNF_WITHOUT_BAYES` still
  works).
- Add: `Update` and `ToOptions` methods for `config.Config`; options
  reject invalid values with a warning.
- Add: justfile replaces Makefile, Go v1.26.
- Fix: language from the config file was ignored, because `-l` flag reset it
  to English even when the flag was not given.
- Fix: invalid `-f` value set an empty output format.
- Fix: invalid values in the config file or environment are reported
  instead of being silently ignored.

## [v1.1.13] - 2026-05-19 Tue

- Fix: Too short timeout for http requests.

## [v1.1.12] - 2026-05-19 Tue

- Fix [#163]: make sure that the last selected tab is used when a request
  is sent form Web UI.

## [v1.1.11] - 2026-05-19 Tue

- Fix [#162]: URL ingestion. It stopped working because sites like
  Wikipedia became less permissive to empty user agents and requests that
  do not specify text/http in the header.
- Fix: prevent crashes caused by "perfect" odds edge case.

## [v1.1.10] - 2025-04-17 Thu

- Add: slog as as a logging engine.
- Fix: error handling through the project.

## [v1.1.9] - 2025-04-15 Tue

- Add: update modules.

## [v1.1.8] - 2025-02-06 Thu

- Add: update modules and dictionaries.

## [v1.1.7] - 2025-01-06 Mon

- Fix: GNF_VERIFIER_URL now works for web GUI.

## [v1.1.6] - 2024-06-11 Tue

- Add: GitHub icon for the web GUI
- Fix: discrepancy between shown version and real version.

## [v1.1.5] - 2024-05-23 Thu

- Add: update dictionaries
- Add: update modules

## [v1.1.4] - 2023-02-02 Fri

- Add: use `slices` package for sorting.
- Add [#140]: support nomenclatural annotations without space, like `sp.nov.`.
- Fix [#152]: fix timeout for verification of large list of names.

## [v1.1.3] - 2023-07-01 Sat

- Add [#139]: `nom. nov.` as nomenclatural annotation.
- Fix [#138]: ignore last dash in a token, if it is not after a letter.

## [v1.1.2] - 2023-03-24 Fri

- Add: update dictionaries according to gnverifier data from 2023-03.

## [v1.1.1] - 2023-03-06 Mon

- Add: move everything from internal to pkg to make gnfinder useful as a
  library.

## [v1.1.0] - 2023-02-22 Wed

- Add [#107]: GET version for `find` in API.
- Add [#136]: refactor code to more standard file layout.
- Add [#135]: emphasize API/Web interfaces in README.

## [v1.0.4] - 2022-11-03 Thu

- Fix [#132]: return words surronding a name without preprocessing.

## [v1.0.3] - 2022-10-13 Thu

- Fix [#131]: recognize no-break and wide spaces as spaces during tokenization.

## [v1.0.2] - 2022-10-13 Thu

- Fix: update gndoc to `v0.3.2` to increasae threshold to access remote
  URLs

## [v1.0.1] - 2022-09-30 Fri

- Add: all modules update.
- Add: bayes module output for OddsDetails.
- Fix: verifier test, update gnverifier dependency to v1.0.0.

## [v1.0.0] - 2022-08-24 Wed

- Add [#127]: prepare v1.0.0.
- Add: Nix build and shell files.
- Add: rename dictionaries.

## [v0.19.5] - 2022-05-10 Tue

- Add: update gnverifier to v1.0.0-RC1
- Add: MCSbase to web UI.

## [v0.19.4] - 2022-05-03 Tue

- Add: species group, cardinality score for verification.

## [v0.19.3] - 2022-04-10 Sun

- Add: update output to use MainTaxon, templates.

## [v0.19.2] - 2022-04-09 Sat

- Add: update gnlib to v0.13.0.

## [v0.19.1] - 2022-04-09 Sat

- Fix: output field misspelling in JSON.

## [v0.19.0] - 2022-04-09 Sat

- Add: add IRMNG to web UI
- Add: update to gnlib v0.12.0, use its stats module.

## [v0.18.3] - 2022-03-22 Tue

- Add: update Go to v1.18, modules.
- Fix [#119]: `Taxon`, `Morphological` should not be recognized as uninomials.

## [v0.18.2] - 2022-03-03 Thu

- Add: fix typo in home.html

## [v0.18.1] - 2022-03-01 Tue

- Add [#114]: add an option to show ambiguous uninomials.
- Add [#113]: show ambiguous genera, if there are species names with them.

## [v0.18.0] - 2022-02-28 Mon

- Add [#117]: bring verificaton in sync with gnames v0.8.0
- Add [#116]: add --all-matches flag to show all verification results.
- Add: update input and output objects and REST API
  Introducing some backward incompatibility.
  See `https://apidoc.globalnames.org/gnfinder-beta`

## [v0.17.0] - 2022-01-06

- Add [#111]: update bayes calculations.
- Add [#110]: update verification process using most recent code.
  Stats for kingdoms distribution and the main clade that
  contains most of the names in the text.
  Verification JSON is not fully backward compatible.
- Add [#109]: add classification path to CSV and TSV outputs.

## [v0.16.3] - 2021-10-31

- Add: update dictionaries with Algaebase and fixes

## [v0.16.2] - 2021-10-28

- Fix [#108]: remove confuxing red 'x' from web-UI results.

## [v0.16.1] - 2021-10-17

- Add [#106]: Add API documentation.

## [v0.16.0] - 2021-06-23

- Add [#94]: Add web-based user interface.

## [v0.15.5]

- Add [#105]: Support for URL name-finding in REST API.

## [v0.15.4]

- Add [#104]: merge petectLanguage to language. It allows to simplify logic for
  language settings. It also changes API signature for parameters.
  Now parameter "language" recognizes

            * "": empty string that goes to default "eng" setting for language
            * "detect": finds language by an algorithm
            * "eng": sets language to English
            * "deu": sets language to German

            All other settings default to "eng" (English)

## [v0.15.3]

- Fix [#103]: remove conflict between language and detectlanguage parameters.

## [v0.15.2]

- Add: update Echo web framework to v4.5.0
- Fix [#102]: 'language' parameter for REST API.

## [v0.15.1]

- Fix [#101]: BOM interferes with offsets when -U flag is used.

## [v0.15.0]

- Add [#99]: add TSV format and make ouput format an option for REST API.
- Add: update modules
- Add: update Go to 1.17
- Add [#98]: an option to return names positions in bytes from the text start
  instead of UTF-8 characters.

- Fix [#100]: fix csv/tsv fields number for verification

## [v0.14.2]

- Add [#96]: Zenodo DOI for citing GNfinder.

## [v0.14.1]

- Add [#92]: return UTF8-encoded text only.

## [v0.14.0]

- Add [#91]: convert/extract plain texts locally.
- Add [#89]: configuration file and environment variables.
- Add [#87]: support PDFs, MS Word, Excel, RTF, HTML, UTF16 etc via Apache Tika.
- Add [#86]: an option to return unique found names.

## [v0.13.1]

- Add [#85]: originalInput field with UTF8 text used for name-finding.

## [v0.13.0]

- Add [#84]: metadata about file and name-finding duration.

## [v0.12.1]

- Add: gnf.Find now takes string instead of []byte.
- Fix: veification for REST interface

## [v.0.12.0]

- Add [#81]: represent new lines in verbatim output as "\n".
- Add [#80]: use CSV, JSON, JSON pretty for output.
- Add [#79]: adjust prior odds using the density of found names in a text.
- Add [#78]: fix Odds value for names with 'grey' genus and species.
- Add [#77]: add RESTful interface.
- Add [#76]: remove subcommands from CLI.
- Add [#75]: update tests, remove ginkgo depencency for tests.
- Add [#73]: benchmark and optimize tokenizer.
- Add [#71]: use `embed` introduced in Go v1.16.
- Add [#70]: migrate code to use gner tokenizer.
- Add [#69]: Output Odds as a log10.
- Add [#68]: Refactor the code with interfaces to be consistent with
  other projects.
- Add [#64]: Remove common words from species.
- Add [#63]: Remove geo-names as uninomials.
- Add [#62]: Remove human names as uninomials.

## [v0.11.1]

- Add: Update dictionaries.
- Fix [#51]: Remove 'Piper' from black list, add new words to dictionaries.

## [v0.11.0]

- Add [#49]: Cleanup protobuf and JSON outputs. Introducing backward
  incompatible changes in the output. Standardising CLI JSON
  to camelcase, introducing cardinality instead of string for
  a name type, adding canonical simple and full canonical foms
  for matched and current names. Removing current name unless
  it is a synonym.

## [v0.10.1]

- Add [#46]: gRPC serves nomenclatural annotation and words surrounding
  name-strings.

## [v0.10.0]

- Add [#44]: save nomenclatural annotation for new species, combinations,
  subscpecies etc.
- Add [#45]: return desired number of words before and after a name-candidate.

## [v0.9.1]

- Add [#39]: Export to C shared library.
- Add better Handling of the version.
- Fix [#42]: No null pointers in verifier results.
- Fix [#41]: More words in black list.

## [v0.9.0]

- Add [#37]: add to git protob and version files.
- Add [#36]: Refactor GNfinder options.
- Add [#35]: Add version info to gRPC server.
- Add [#34]: Better language detection.
- Add [#33]: Make it possible to force Bayes not only "on" but also "off".
- Add [#32]: Add benchmarks to `gnfinder_test.go`.

## [v0.8.10]

- Add [#31]: Speedup name-finding for large numbers of small texts. Solving
  only partialy by preloading Bayes training data. We are going to
  do other optimizations later.

## [v0.8.9]

- Fix [#30]: Tokenizer breaks if a text ends on a dash followed by space.

## [v0.8.8]

- Add [#29]: Enhance verification results. Now preferred data sources
  have the same fields as the best result. Classification
  has IDs and ranks.

## [v0.8.7]

- Add: Update dictionaries setting latin common names to grey
  dictionary.

## [v0.8.6]

- Add: Dictionaries update.

## [v0.8.5]

- Add [#28]: Generic names from ICN (botanical) code might have authors
  in parentheses that look the same as subgenus part of ICZN
  names. As a result parsing such names creates fake
  uninomials. We removed such fake uninomials from uninomial
  white dictionary.

## [v0.8.4]

- Add [#27]: Refactor code to make it more maintainable
- Add [#26]: Command line app tests
- Fix [#25]: Make CLI app work again (cobra-based cli does not allow
  root command with input without flags so
  `gndinfer text.txt` was broken).

## [v0.8.3]

- Fix [#24]: Canonical form for matched names

## [v0.8.2]

- Fix [#23]: ExactMatch results have editDistance > 0 somtimes

## [v0.8.1]

- Add more tests for gnindex.

## [v0.8.0]

- Add [#21]: support updated gnindex API

## [v0.7.0]

- Add [#22]: Go module support for more stable builds
- Add [#19]: bring gRPC output close to cli output. Breaks backward
  compatibility of gRPC.
- Add [#20]: update API interaction with gnindex.
- Add [#17]: return offsets for the start and the end of name-strings.
- Fix [#18]: gRPC works with diacritics in text input.

## [v0.6.0]

- Add [#16]: docker support. Command `make docker` creates docker image.
- Add [#15]: enable gRPC to set data-source IDs for verification.
- Add [#14]: setting for name verification data-sources as well as command
  line flag. Currently tests for gRPC are located in [Ruby gem gndinder]
  project.
- Add [#12]: gRPC-based HTTP API to access gnfinder from other languages.
- Add StemEditDistance for fuzzy matching by stem.

## [v0.5.2]

- Add [#11]: Quality Summary and Preferred data sources in verification.
- Add [#9]: Additional information how to install in README.md.
- Add [#8]: Retry verification if any error happens in the process.
- Add [#7]: Add EditDistance field to verification output.
- Add [#6]: Add 'NoMatch' value to verification 'MatchType'.
- Fix [#5]: Hide verification "data" if it is empty.
- Remove [#6]: Remove Verified field, as it repeats 'NoMatch' information.

## [v0.5.1]

- Add [#4]: Name resolution attempts several times in case of timeout

- Fix [#3]: Name verification breaks on large documents with thousands of words

## [v0.5.0]

- Add: Tokenizer for breaking a text into tokens.
- Add: Heuristic rules for scientific name finding.
- Add: Bayes rules for scientific name finding.
- Add: `White`, `Black`, and `Grey` dictionaries, `common european words`
  dictionary.
- Add: Bayes training script to create reference data for Bayes algorithms.
- Add: Command line application `gnfinder` is created using `cobra`
  framework.
- Add: Name-verification via [gnindex].
- Add: Makefile to simplify compilation of the command line tool.

## Footnotes

This document follows [changelog guidelines]

[v1.5.0]: https://github.com/gnames/gnfinder/compare/v1.4.0...v1.5.0
[v1.4.0]: https://github.com/gnames/gnfinder/compare/v1.3.0...v1.4.0
[v1.3.0]: https://github.com/gnames/gnfinder/compare/v1.2.0...v1.3.0
[v1.2.0]: https://github.com/gnames/gnfinder/compare/v1.1.13...v1.2.0
[v1.1.13]: https://github.com/gnames/gnfinder/compare/v1.1.12...v1.1.13
[v1.1.12]: https://github.com/gnames/gnfinder/compare/v1.1.11...v1.1.12
[v1.1.11]: https://github.com/gnames/gnfinder/compare/v1.1.10...v1.1.11
[v1.1.10]: https://github.com/gnames/gnfinder/compare/v1.1.9...v1.1.10
[v1.1.9]: https://github.com/gnames/gnfinder/compare/v1.1.8...v1.1.9
[v1.1.8]: https://github.com/gnames/gnfinder/compare/v1.1.7...v1.1.8
[v1.1.7]: https://github.com/gnames/gnfinder/compare/v1.1.6...v1.1.7
[v1.1.6]: https://github.com/gnames/gnfinder/compare/v1.1.5...v1.1.6
[v1.1.5]: https://github.com/gnames/gnfinder/compare/v1.1.4...v1.1.5
[v1.1.4]: https://github.com/gnames/gnfinder/compare/v1.1.3...v1.1.4
[v1.1.3]: https://github.com/gnames/gnfinder/compare/v1.1.2...v1.1.3
[v1.1.2]: https://github.com/gnames/gnfinder/compare/v1.1.1...v1.1.2
[v1.1.1]: https://github.com/gnames/gnfinder/compare/v1.1.0...v1.1.1
[v1.1.0]: https://github.com/gnames/gnfinder/compare/v1.0.4...v1.1.0
[v1.0.4]: https://github.com/gnames/gnfinder/compare/v1.0.3...v1.0.4
[v1.0.3]: https://github.com/gnames/gnfinder/compare/v1.0.2...v1.0.3
[v1.0.2]: https://github.com/gnames/gnfinder/compare/v1.0.1...v1.0.2
[v1.0.1]: https://github.com/gnames/gnfinder/compare/v1.0.0...v1.0.1
[v1.0.0]: https://github.com/gnames/gnfinder/compare/v0.19.5...v1.0.0
[v0.19.5]: https://github.com/gnames/gnfinder/compare/v0.19.4...v0.19.5
[v0.19.4]: https://github.com/gnames/gnfinder/compare/v0.19.3...v0.19.4
[v0.19.3]: https://github.com/gnames/gnfinder/compare/v0.19.2...v0.19.3
[v0.19.2]: https://github.com/gnames/gnfinder/compare/v0.19.1...v0.19.2
[v0.19.1]: https://github.com/gnames/gnfinder/compare/v0.19.0...v0.19.1
[v0.19.0]: https://github.com/gnames/gnfinder/compare/v0.18.1...v0.19.0
[v0.18.1]: https://github.com/gnames/gnfinder/compare/v0.18.0...v0.18.1
[v0.18.0]: https://github.com/gnames/gnfinder/compare/v0.17.0...v0.18.0
[v0.17.0]: https://github.com/gnames/gnfinder/compare/v0.16.3...v0.17.0
[v0.16.3]: https://github.com/gnames/gnfinder/compare/v0.16.2...v0.16.3
[v0.16.2]: https://github.com/gnames/gnfinder/compare/v0.16.1...v0.16.2
[v0.16.1]: https://github.com/gnames/gnfinder/compare/v0.16.0...v0.16.1
[v0.16.0]: https://github.com/gnames/gnfinder/compare/v0.15.5...v0.16.0
[v0.15.5]: https://github.com/gnames/gnfinder/compare/v0.15.4...v0.15.5
[v0.15.4]: https://github.com/gnames/gnfinder/compare/v0.15.3...v0.15.4
[v0.15.3]: https://github.com/gnames/gnfinder/compare/v0.15.2...v0.15.3
[v0.15.2]: https://github.com/gnames/gnfinder/compare/v0.15.1...v0.15.2
[v0.15.1]: https://github.com/gnames/gnfinder/compare/v0.15.0...v0.15.1
[v0.15.0]: https://github.com/gnames/gnfinder/compare/v0.14.2...v0.15.0
[v0.14.2]: https://github.com/gnames/gnfinder/compare/v0.14.1...v0.14.2
[v0.14.1]: https://github.com/gnames/gnfinder/compare/v0.14.0...v0.14.1
[v0.14.0]: https://github.com/gnames/gnfinder/compare/v0.13.1...v0.14.0
[v0.13.1]: https://github.com/gnames/gnfinder/compare/v0.13.0...v0.13.1
[v0.13.0]: https://github.com/gnames/gnfinder/compare/v0.12.1...v0.13.0
[v0.12.1]: https://github.com/gnames/gnfinder/compare/v0.12.0...v0.12.1
[v0.12.0]: https://github.com/gnames/gnfinder/compare/v0.11.1...v0.12.0
[v0.11.1]: https://github.com/gnames/gnfinder/compare/v0.11.0...v0.11.1
[v0.11.0]: https://github.com/gnames/gnfinder/compare/v0.10.1...v0.11.0
[v0.10.1]: https://github.com/gnames/gnfinder/compare/v0.10.0...v0.10.1
[v0.10.0]: https://github.com/gnames/gnfinder/compare/v0.9.1...v0.10.0
[v0.9.1]: https://github.com/gnames/gnfinder/compare/v0.9.0...v0.9.1
[v0.9.0]: https://github.com/gnames/gnfinder/compare/v0.8.10...v0.9.0
[v0.8.10]: https://github.com/gnames/gnfinder/compare/v0.8.9...v0.8.10
[v0.8.9]: https://github.com/gnames/gnfinder/compare/v0.8.8...v0.8.9
[v0.8.8]: https://github.com/gnames/gnfinder/compare/v0.8.7...v0.8.8
[v0.8.7]: https://github.com/gnames/gnfinder/compare/v0.8.6...v0.8.7
[v0.8.6]: https://github.com/gnames/gnfinder/compare/v0.8.5...v0.8.6
[v0.8.5]: https://github.com/gnames/gnfinder/compare/v0.8.4...v0.8.5
[v0.8.4]: https://github.com/gnames/gnfinder/compare/v0.8.3...v0.8.4
[v0.8.3]: https://github.com/gnames/gnfinder/compare/v0.8.2...v0.8.3
[v0.8.2]: https://github.com/gnames/gnfinder/compare/v0.8.1...v0.8.2
[v0.8.1]: https://github.com/gnames/gnfinder/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/gnames/gnfinder/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/gnames/gnfinder/compare/v0.6.0...v0.7.0
[v0.6.0]: https://github.com/gnames/gnfinder/compare/v0.5.2...v0.6.0
[v0.5.2]: https://github.com/gnames/gnfinder/compare/v0.5.1...v0.5.2
[v0.5.1]: https://github.com/gnames/gnfinder/compare/v0.5.0...v0.5.1
[v0.5.0]: https://github.com/gnames/gnfinder/tree/v0.5.0
[#160]: https://github.com/gnames/gnfinder/issues/160
[#159]: https://github.com/gnames/gnfinder/issues/159
[#158]: https://github.com/gnames/gnfinder/issues/158
[#157]: https://github.com/gnames/gnfinder/issues/157
[#156]: https://github.com/gnames/gnfinder/issues/156
[#155]: https://github.com/gnames/gnfinder/issues/155
[#154]: https://github.com/gnames/gnfinder/issues/154
[#153]: https://github.com/gnames/gnfinder/issues/153
[#152]: https://github.com/gnames/gnfinder/issues/152
[#151]: https://github.com/gnames/gnfinder/issues/151
[#150]: https://github.com/gnames/gnfinder/issues/150
[#149]: https://github.com/gnames/gnfinder/issues/149
[#148]: https://github.com/gnames/gnfinder/issues/148
[#147]: https://github.com/gnames/gnfinder/issues/147
[#146]: https://github.com/gnames/gnfinder/issues/146
[#145]: https://github.com/gnames/gnfinder/issues/145
[#144]: https://github.com/gnames/gnfinder/issues/144
[#143]: https://github.com/gnames/gnfinder/issues/143
[#142]: https://github.com/gnames/gnfinder/issues/142
[#141]: https://github.com/gnames/gnfinder/issues/141
[#140]: https://github.com/gnames/gnfinder/issues/140
[#139]: https://github.com/gnames/gnfinder/issues/139
[#138]: https://github.com/gnames/gnfinder/issues/138
[#137]: https://github.com/gnames/gnfinder/issues/137
[#136]: https://github.com/gnames/gnfinder/issues/136
[#135]: https://github.com/gnames/gnfinder/issues/135
[#134]: https://github.com/gnames/gnfinder/issues/134
[#133]: https://github.com/gnames/gnfinder/issues/133
[#132]: https://github.com/gnames/gnfinder/issues/132
[#131]: https://github.com/gnames/gnfinder/issues/131
[#130]: https://github.com/gnames/gnfinder/issues/130
[#129]: https://github.com/gnames/gnfinder/issues/129
[#128]: https://github.com/gnames/gnfinder/issues/128
[#127]: https://github.com/gnames/gnfinder/issues/127
[#126]: https://github.com/gnames/gnfinder/issues/126
[#125]: https://github.com/gnames/gnfinder/issues/125
[#124]: https://github.com/gnames/gnfinder/issues/124
[#123]: https://github.com/gnames/gnfinder/issues/123
[#122]: https://github.com/gnames/gnfinder/issues/122
[#121]: https://github.com/gnames/gnfinder/issues/121
[#120]: https://github.com/gnames/gnfinder/issues/120
[#119]: https://github.com/gnames/gnfinder/issues/119
[#118]: https://github.com/gnames/gnfinder/issues/118
[#117]: https://github.com/gnames/gnfinder/issues/117
[#116]: https://github.com/gnames/gnfinder/issues/116
[#115]: https://github.com/gnames/gnfinder/issues/115
[#114]: https://github.com/gnames/gnfinder/issues/114
[#113]: https://github.com/gnames/gnfinder/issues/113
[#112]: https://github.com/gnames/gnfinder/issues/112
[#111]: https://github.com/gnames/gnfinder/issues/111
[#110]: https://github.com/gnames/gnfinder/issues/110
[#109]: https://github.com/gnames/gnfinder/issues/109
[#108]: https://github.com/gnames/gnfinder/issues/108
[#107]: https://github.com/gnames/gnfinder/issues/107
[#106]: https://github.com/gnames/gnfinder/issues/106
[#105]: https://github.com/gnames/gnfinder/issues/105
[#104]: https://github.com/gnames/gnfinder/issues/104
[#103]: https://github.com/gnames/gnfinder/issues/103
[#102]: https://github.com/gnames/gnfinder/issues/102
[#101]: https://github.com/gnames/gnfinder/issues/101
[#100]: https://github.com/gnames/gnfinder/issues/100
[#99]: https://github.com/gnames/gnfinder/issues/99
[#98]: https://github.com/gnames/gnfinder/issues/98
[#97]: https://github.com/gnames/gnfinder/issues/97
[#96]: https://github.com/gnames/gnfinder/issues/96
[#95]: https://github.com/gnames/gnfinder/issues/95
[#94]: https://github.com/gnames/gnfinder/issues/94
[#93]: https://github.com/gnames/gnfinder/issues/93
[#92]: https://github.com/gnames/gnfinder/issues/92
[#91]: https://github.com/gnames/gnfinder/issues/91
[#90]: https://github.com/gnames/gnfinder/issues/90
[#89]: https://github.com/gnames/gnfinder/issues/89
[#88]: https://github.com/gnames/gnfinder/issues/88
[#87]: https://github.com/gnames/gnfinder/issues/87
[#86]: https://github.com/gnames/gnfinder/issues/86
[#85]: https://github.com/gnames/gnfinder/issues/85
[#84]: https://github.com/gnames/gnfinder/issues/84
[#83]: https://github.com/gnames/gnfinder/issues/83
[#82]: https://github.com/gnames/gnfinder/issues/82
[#81]: https://github.com/gnames/gnfinder/issues/81
[#80]: https://github.com/gnames/gnfinder/issues/80
[#79]: https://github.com/gnames/gnfinder/issues/79
[#78]: https://github.com/gnames/gnfinder/issues/78
[#77]: https://github.com/gnames/gnfinder/issues/77
[#76]: https://github.com/gnames/gnfinder/issues/76
[#75]: https://github.com/gnames/gnfinder/issues/75
[#74]: https://github.com/gnames/gnfinder/issues/74
[#73]: https://github.com/gnames/gnfinder/issues/73
[#72]: https://github.com/gnames/gnfinder/issues/72
[#71]: https://github.com/gnames/gnfinder/issues/71
[#70]: https://github.com/gnames/gnfinder/issues/70
[#69]: https://github.com/gnames/gnfinder/issues/69
[#68]: https://github.com/gnames/gnfinder/issues/68
[#67]: https://github.com/gnames/gnfinder/issues/67
[#66]: https://github.com/gnames/gnfinder/issues/66
[#65]: https://github.com/gnames/gnfinder/issues/65
[#64]: https://github.com/gnames/gnfinder/issues/64
[#63]: https://github.com/gnames/gnfinder/issues/63
[#62]: https://github.com/gnames/gnfinder/issues/62
[#61]: https://github.com/gnames/gnfinder/issues/61
[#60]: https://github.com/gnames/gnfinder/issues/60
[#59]: https://github.com/gnames/gnfinder/issues/59
[#58]: https://github.com/gnames/gnfinder/issues/58
[#57]: https://github.com/gnames/gnfinder/issues/57
[#56]: https://github.com/gnames/gnfinder/issues/56
[#55]: https://github.com/gnames/gnfinder/issues/55
[#54]: https://github.com/gnames/gnfinder/issues/54
[#53]: https://github.com/gnames/gnfinder/issues/53
[#52]: https://github.com/gnames/gnfinder/issues/52
[#51]: https://github.com/gnames/gnfinder/issues/51
[#50]: https://github.com/gnames/gnfinder/issues/50
[#49]: https://github.com/gnames/gnfinder/issues/49
[#48]: https://github.com/gnames/gnfinder/issues/48
[#47]: https://github.com/gnames/gnfinder/issues/47
[#46]: https://github.com/gnames/gnfinder/issues/46
[#45]: https://github.com/gnames/gnfinder/issues/45
[#44]: https://github.com/gnames/gnfinder/issues/44
[#43]: https://github.com/gnames/gnfinder/issues/43
[#41]: https://github.com/gnames/gnfinder/issues/41
[#40]: https://github.com/gnames/gnfinder/issues/40
[#39]: https://github.com/gnames/gnfinder/issues/39
[#38]: https://github.com/gnames/gnfinder/issues/38
[#37]: https://github.com/gnames/gnfinder/issues/37
[#36]: https://github.com/gnames/gnfinder/issues/36
[#35]: https://github.com/gnames/gnfinder/issues/35
[#34]: https://github.com/gnames/gnfinder/issues/34
[#33]: https://github.com/gnames/gnfinder/issues/33
[#32]: https://github.com/gnames/gnfinder/issues/32
[#31]: https://github.com/gnames/gnfinder/issues/31
[#30]: https://github.com/gnames/gnfinder/issues/30
[#29]: https://github.com/gnames/gnfinder/issues/29
[#28]: https://github.com/gnames/gnfinder/issues/28
[#27]: https://github.com/gnames/gnfinder/issues/27
[#26]: https://github.com/gnames/gnfinder/issues/26
[#25]: https://github.com/gnames/gnfinder/issues/25
[#24]: https://github.com/gnames/gnfinder/issues/24
[#23]: https://github.com/gnames/gnfinder/issues/23
[#22]: https://github.com/gnames/gnfinder/issues/22
[#21]: https://github.com/gnames/gnfinder/issues/21
[#20]: https://github.com/gnames/gnfinder/issues/20
[#19]: https://github.com/gnames/gnfinder/issues/19
[#18]: https://github.com/gnames/gnfinder/issues/18
[#17]: https://github.com/gnames/gnfinder/issues/17
[#16]: https://github.com/gnames/gnfinder/issues/16
[#15]: https://github.com/gnames/gnfinder/issues/15
[#14]: https://github.com/gnames/gnfinder/issues/14
[#12]: https://github.com/gnames/gnfinder/issues/12
[#11]: https://github.com/gnames/gnfinder/issues/11
[#9]: https://github.com/gnames/gnfinder/issues/9
[#8]: https://github.com/gnames/gnfinder/issues/8
[#7]: https://github.com/gnames/gnfinder/issues/7
[#6]: https://github.com/gnames/gnfinder/issues/6
[#5]: https://github.com/gnames/gnfinder/issues/5
[#4]: https://github.com/gnames/gnfinder/issues/4
[#3]: https://github.com/gnames/gnfinder/issues/3
[changelog guidelines]: https://github.com/olivierlacan/keep-a-changelog
[gnindex]: https://index.globalnames.org
[ruby gem gndinder]: https://github.com/GlobalNamesArchitecture/gnfinder
