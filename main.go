package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func greeting(name string, shout bool) string {
	if name == "" {
		name = "world"
	}
	g := "hello, " + name
	if shout {
		return strings.ToUpper(g)
	}
	return g
}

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
	shout := fs.Bool("shout", false, "print the greeting in uppercase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, err := fmt.Fprintln(stdout, greeting(*name, *shout))
	return err
}
