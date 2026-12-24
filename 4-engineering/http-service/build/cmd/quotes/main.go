// Command quotes runs the service. See the README of the unit.
package main

import (
	"os"

	quotes "golang-interview/4-engineering/http-service/build"
)

func main() { os.Exit(quotes.Main(os.Args[1:], os.Stdout, os.Stderr)) }
