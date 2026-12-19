# machinist-playground

A tiny Go CLI used to try out [Machinist](https://github.com/owainlewis/machinist) jobs.

```sh
go run .                  # hello, world
go run . --name Ada       # hello, Ada
go run . --name Ada --shout  # HELLO, ADA
go run . --version           # playground 0.1.0
```

`--shout` prints the greeting in all uppercase; without it the greeting stays as-is.
`--version` prints the program name and version and exits without greeting.
