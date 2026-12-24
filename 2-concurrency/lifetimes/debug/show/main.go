// Command show uploads bad files and prints what is left behind.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"time"

	pipeline "golang-interview/2-concurrency/lifetimes/debug"
)

func main() {
	good := strings.Fields(strings.Repeat("7 ", 50))
	bad := slices.Clone(good)
	bad[1] = "seven"
	upload := func(lines []string) {
		_, err := pipeline.Sum(context.Background(), lines, 4, strconv.Atoi)
		if (err == nil) != slices.Equal(lines, good) {
			fmt.Println("unexpected:", err)
		}
	}
	report := func(what string) {
		time.Sleep(50 * time.Millisecond) // let everything end that is going to end
		fmt.Printf("%-24s %4d goroutines\n", what, runtime.NumGoroutine())
	}
	report("at the start:")
	for range 100 {
		upload(good)
	}
	report("after 100 good uploads:")
	for range 100 {
		upload(bad)
	}
	report("after 100 bad uploads:")
	if len(os.Args) > 1 { // name of a profile
		if err := pprof.Lookup(os.Args[1]).WriteTo(os.Stdout, 1); err != nil {
			fmt.Println(err)
		}
	}
}
