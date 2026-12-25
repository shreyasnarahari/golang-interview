// Command publish is the function proxy.Publish as a program.
//
//	go run ./4-engineering/modules/build/cmd/publish DIRECTORY VERSION PROXY
package main

import (
	"fmt"
	"os"

	proxy "golang-interview/4-engineering/modules/build"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: publish DIRECTORY VERSION PROXY")
		os.Exit(2)
	}
	if err := proxy.Publish(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "publish:", err)
		os.Exit(1)
	}
}
