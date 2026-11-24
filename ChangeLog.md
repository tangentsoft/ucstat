# Change Log

## Version 0.2.0

-   For input text that is ASCII-only, reporting it as such rather than
    overclaim it as Unicode 1.1.

-   Added Unicode and ASCII character name reporting.

-   Added character general category reporting.

-   Added character script reporting.

-   Added per-character `--details` mode, implicitly entered when a
    single character is given as input, reporting:

    -   age
    -   general category
    -   name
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
