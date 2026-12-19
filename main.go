package main

import (
	"flag"
	"fmt"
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
	name := flag.String("name", "", "name to greet (default \"world\")")
	shout := flag.Bool("shout", false, "print the greeting in uppercase")
	flag.Parse()

	fmt.Println(greeting(*name, *shout))
}
