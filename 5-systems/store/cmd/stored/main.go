// Command stored is the key-value store as a server. See daemon.Main.
package main

import (
	"os"

	"golang-interview/5-systems/store/daemon"
)

func main() { os.Exit(daemon.Main(os.Args[1:], os.Stdout, os.Stderr)) }
