package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("playground", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	name := fs.String("name", "world", "name to greet")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *name == "" {
		*name = "world"
	}
	_, err := fmt.Fprintf(stdout, "hello, %s\n", *name)
	return err
}
