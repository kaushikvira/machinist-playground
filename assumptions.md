# Assumptions

- An explicit empty `--name ""` falls back to the default greeting "hello, world".
- An explicit empty `--greet ""` falls back to the default greeting word "hello", mirroring the `--name ""` fallback.
- An unknown flag prints the parse error to stderr and exits with status 1.
- `--help` (and `-h`) prints usage listing `--name`, `--shout`, `--version`, and `--help` to stdout and exits with status 0 without greeting; help takes precedence over `--version` and the greeting.
- `--version` prints `playground 0.1.0` and exits with status 0, taking precedence over the greeting when combined with other flags.
- Merge resolution: kept the base branch's testable `run(args, stdout)` design and added `--shout` via the `greeting(name, shout)` helper, so both the unknown-flag behaviour and the uppercase greeting are preserved.
