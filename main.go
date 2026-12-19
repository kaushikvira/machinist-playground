package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// version is the current release version printed by --version.
const version = "0.1.0"

// usageText is printed by --help (and -h).
const usageText = `Usage: playground [flags]

  --greet string   custom greeting word (default "hello")
  --name string    name to greet (default "world")
  --shout          print the greeting in uppercase
  --version        print the version and exit
  --help           show usage and exit
`

func greeting(greet, name string, shout bool) string {
	if greet == "" {
		greet = "hello"
	}
	if name == "" {
		name = "world"
	}
	g := greet + ", " + name
	if shout {
		return strings.ToUpper(g)
	}
	return g
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("playground", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	greet := fs.String("greet", "hello", "custom greeting word")
	name := fs.String("name", "world", "name to greet")
	shout := fs.Bool("shout", false, "print the greeting in uppercase")
	upper := fs.Bool("upper", false, "print the greeting in uppercase (alias for --shout)")
	showVersion := fs.Bool("version", false, "print the version and exit")
	showHelp := fs.Bool("help", false, "show usage and exit")
	if err := fs.Parse(args); err != nil {
		// -h (and -help, if help were undefined) returns ErrHelp;
		// print usage to stdout and succeed, like --help.
		if errors.Is(err, flag.ErrHelp) {
			_, err := fmt.Fprint(stdout, usageText)
			return err
		}
		return err
	}
	if *showHelp {
		_, err := fmt.Fprint(stdout, usageText)
		return err
	}
	if *showVersion {
		_, err := fmt.Fprintf(stdout, "playground %s\n", version)
		return err
	}
	_, err := fmt.Fprintln(stdout, greeting(*greet, *name, *shout || *upper))
	return err
}
