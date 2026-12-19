# Assumptions

- An explicit empty `--name ""` falls back to the default greeting "hello, world".
- An unknown flag prints the parse error to stderr and exits with status 1.
- `--help` prints nothing extra and exits with status 0.
