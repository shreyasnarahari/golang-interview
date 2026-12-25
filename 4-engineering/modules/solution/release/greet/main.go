// Command greet says hello.
package main

import (
	"fmt"
	"os"

	"example.com/text"
)

func main() {
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(text.Greeting(name))
}
