# Change Log

## Version 0.2.0

-   For input text that is ASCII-only, reporting it as such rather than
    overclaim it as Unicode 1.1.

-   Added per-character `--details` mode, implicitly entered when a
    single character is given as input, reporting:

    -   age
    -   name

-   Give `--json` for structured statistics instead of the default
    tabular form.

-   Detail mode reports each character’s Unicode Name property (from
    DerivedName.txt), with formal control aliases for the ASCII control
    codes U+0000–U+001F (ISO/IEC 2022 “C0”) and U+007F DELETE.
    Aggregate output is unchanged.

-   The aggregate statistics now include the number of input characters
    with assigned Unicode spots, plus a total, allowing inference of
    input that makes use of unassigned code points, by the built-in
    Unicode rules.


## Version 0.1.0

Initial release.
