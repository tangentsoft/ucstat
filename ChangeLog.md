# Change Log

## Version 0.2.0 — 2026-11-24 (yes, later that same day)

-   Added block, category, emoji, normalization, and script reporting,
    plus more.  If UCD defines a way to classify a character, we report it.

-   For input text that is ASCII-only, reporting it as such rather than
    overclaim it as Unicode 1.1.

-   Autodetect input encoding from a leading BOM; else, assume UTF-8.

-   Added the `--encoding` flag to force a named encoding for BOM-less
    streams like `iconv -t utf-32le`.  If a BOM is present and disagrees
    with `--encoding`, the BOM wins, and `ucstat` issues a warning.

-   Added per-character `--details` mode, implicitly entered when a
    single character is given as input, reporting:

    -   age
    -   bidi class
    -   block
    -   category
    -   width (East_Asian_Width)
    -   emoji binaries (when any)
    -   name (ASCII or ISO when UCD does not give one)
    -   normalization
    -   numeric type
    -   curated binary properties (when any)
    -   script

-   Give `--json` for structured statistics instead of the default
    human-readable terminal tabular/chart form.  Combine `--details`
    with it to include similar details in that JSON output.

-   The aggregate statistics now include the number of input characters
    with assigned Unicode spots, plus a total, allowing inference of
    input that makes use of unassigned code points, by the built-in
    Unicode rules.

-   Added normalization info to JSON reports.

-   JSON reports always have an explicit `unassigned` count.

    (The default tabular form showed this when the value was nonzero,
    but the prior release left it out of the JSON form entirely.)

-   Detail-mode names cover ISO C1 controls (U+0080–U+009F) as well now.


## Version 0.1.0 — 2026-11-24

Initial release, reporting on character “age” only.
