# Change Log

## Version 0.2.0

-   For input text that is ASCII-only, reporting it as such rather than
    overclaim it as Unicode 1.1.

-   Added Unicode and ASCII character name reporting.

-   Added character general category reporting.

-   Added character script reporting.

-   Added normalization reporting: NFC/NFD/NFKC/NFKD.

-   Autodetect input encoding from a leading BOM; else, assume UTF-8.

    The BOM is stripped and not counted as an input character.  Detail
    mode reports the encoding per input source.  Aggregate mode reports
    a single encoding or a per-path map when sources disagree.

-   Added the `--encoding` flag to force a named encoding for BOM-less
    streams like `iconv -t utf-32le`.  If a BOM is present and disagrees
    with `--encoding`, the BOM wins, and `ucstat` issues a warning.

-   Added per-character `--details` mode, implicitly entered when a
    single character is given as input, reporting:

    -   age
    -   category
    -   name
    -   normalization
    -   script

-   Give `--json` for structured statistics instead of the default
    human-readable terminal tabular/chart form.  Combine `--details`
    with it to include similar details in that JSON output.

-   The aggregate statistics now include the number of input characters
    with assigned Unicode spots, plus a total, allowing inference of
    input that makes use of unassigned code points, by the built-in
    Unicode rules.


## Version 0.1.0

Initial release.
