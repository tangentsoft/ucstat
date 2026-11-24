# Change Log

## Version 0.2.0

-   For input text that is ASCII-only, reporting it as such rather than
    overclaim it as Unicode 1.1.

-   When given a single input character, reporting more detailed info
    about it (plus the aggregate summary). Give the new `--details`
    flag to do this for every char.

-   Give `--json` for structured statistics instead of the default
    tabular form.

-   The aggregate statistics now include the number of input characters
    with assigned Unicode spots, plus a total, allowing inference of
    input that makes use of unassigned code points, by the built-in
    Unicode rules.


## Version 0.1.0

Initial release.
