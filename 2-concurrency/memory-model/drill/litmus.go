// Package litmus holds 14 small concurrent programs. For each one, decide whether
// it has a data race, and if it has none, which rule of the memory model makes it
// safe. Do not run anything before you have written down all of your answers.
//
// Each program is a function that uses its own variables. Assume that main calls
// it once and that nothing else runs.
package litmus

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Config is a value that some of the programs publish.
type Config struct{ Name string }

// Programs lists the programs by number.
var Programs = []func(){
	P01, P02, P03, P04, P05, P06, P07, P08, P09, P10, P11, P12, P13, P14,
}

// P01 loads a configuration in the background.
func P01() {
	var config *Config
	go func() {
		config = &Config{Name: "production"}
	}()
	for range 100 {
		if config != nil {
			fmt.Println(config.Name)
			return
		}
		time.Sleep(time.Millisecond)
	}
}

// P02 prepares a value before it starts the goroutine that needs it.
func P02() {
	done := make(chan struct{})
	config := new(Config)
	config.Name = "production"
	go func() {
		fmt.Println(config.Name)
		close(done)
	}()
	<-done
}

// P03 initialises a value when it is first needed, with as little locking as
// possible.
func P03() {
	var mu sync.Mutex
	var ready bool
	var config Config
	get := func() string {
		if !ready {
			mu.Lock()
			defer mu.Unlock()
			if !ready {
				config.Name = "production"
				ready = true
			}
		}
		return config.Name
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { fmt.Println(get()) })
	}
	wg.Wait()
}

// P04 stops a worker with a flag.
func P04() {
	stop := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		for !stop {
			time.Sleep(time.Millisecond)
		}
	}()
	time.Sleep(5 * time.Millisecond)
	stop = true
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

// P05 lets one goroutine at a time use the counter.
func P05() {
	sem := make(chan struct{}, 1)
	total := 0
	done := make(chan struct{}, 4)
	for range 4 {
		go func() {
			sem <- struct{}{}
			total++
			<-sem
			done <- struct{}{}
		}()
	}
	for range 4 {
		<-done
	}
}

// P06 waits until the other goroutine is certainly finished.
func P06() {
	sum := 0
	go func() {
		for i := range 10 {
			sum += i
		}
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Println(sum)
}

// P07 collects results in a slice.
func P07() {
	results := make([]int, 4)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = i * i })
	}
	wg.Wait()
	fmt.Println(results)
}

// P08 marks the data as complete with an atomic flag.
func P08() {
	var data []int
	var ready atomic.Bool
	go func() {
		data = append(data, 1, 2, 3)
		ready.Store(true)
	}()
	for !ready.Load() {
		time.Sleep(time.Millisecond)
	}
	fmt.Println(data)
}

// P09 counts requests for a statistic. A few lost ones do not matter.
func P09() {
	hits := 0
	done := make(chan struct{})
	for range 2 {
		go func() {
			for range 1000 {
				hits++
			}
			done <- struct{}{}
		}()
	}
	<-done
	<-done
	fmt.Println("about", hits)
}

// P10 reads after its send has completed.
func P10() {
	c := make(chan struct{})
	message := ""
	go func() {
		message = "hello"
		<-c
	}()
	c <- struct{}{}
	fmt.Println(message)
}

// P11 is P10 with a little more room.
func P11() {
	c := make(chan struct{}, 1)
	finished := make(chan struct{})
	message := ""
	go func() {
		message = "hello"
		<-c
		close(finished)
	}()
	c <- struct{}{}
	fmt.Println(message)
	<-finished
}

// P12 tells several readers that the data is complete.
func P12() {
	config := new(Config)
	ready := make(chan struct{})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			<-ready
			fmt.Println(config.Name)
		})
	}
	config.Name = "production"
	close(ready)
	wg.Wait()
}

// P13 updates a number under a lock that allows several readers.
func P13() {
	var mu sync.RWMutex
	visits := map[string]int{"home": 0}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			mu.RLock()
			defer mu.RUnlock()
			visits["home"]++ // the key exists, so the map does not grow
		})
	}
	wg.Wait()
}

// P14 initialises a value when it is first needed.
func P14() {
	var once sync.Once
	var config Config
	get := func() string {
		once.Do(func() { config.Name = "production" })
		return config.Name
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { fmt.Println(get()) })
	}
	wg.Wait()
}
