// Command pgo is a small program for an experiment with profile-guided optimisation.
// It evaluates expression trees through an interface, over and over.
//
//	go run ./4-engineering/profiling/pgo -cpuprofile cpu.pprof
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"slices"
	"time"
)

// Expr is a node of an expression.
type Expr interface{ Eval(x int) int }

type (
	constant int
	variable struct{}
	sum      struct{ left, right Expr }
	product  struct{ left, right Expr }
)

// Eval returns the value of the constant.
func (c constant) Eval(int) int { return int(c) }

// Eval returns x.
func (variable) Eval(x int) int { return x }

// Eval returns the sum of both sides.
func (s *sum) Eval(x int) int { return s.left.Eval(x) + s.right.Eval(x) }

// Eval returns the product of both sides.
func (p *product) Eval(x int) int { return p.left.Eval(x) * p.right.Eval(x) }

func main() {
	profile := flag.String("cpuprofile", "", "write a CPU profile to this `file`")
	flag.Parse()
	if *profile != "" {
		f, err := os.Create(*profile)
		if err == nil {
			err = pprof.StartCPUProfile(f)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer pprof.StopCPUProfile()
	}

	var e Expr = variable{}
	for i := range 40 { // mostly sums, so one type dominates
		if i%10 == 9 {
			e = &product{e, constant(3)}
		} else {
			e = &sum{e, constant(i)}
		}
	}
	total := 0
	var rounds []time.Duration
	for range 15 {
		start := time.Now()
		for x := range 1_000_000 {
			total += e.Eval(x)
		}
		rounds = append(rounds, time.Since(start))
	}
	slices.Sort(rounds)
	fmt.Printf("median %v, fastest %v (%d)\n", rounds[len(rounds)/2].Round(time.Microsecond), rounds[0].Round(time.Microsecond), total&1)
}
