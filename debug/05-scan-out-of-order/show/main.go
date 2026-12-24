// Command show scans the measurements of one sensor in the order of the store.
package main

import (
	"bytes"
	"fmt"
	"slices"
	"time"

	keys "golang-interview/debug/05-scan-out-of-order"
)

func main() {
	var store [][]byte
	for _, year := range []int{2026, 1950, 1999, 1969, 1970} {
		t := time.Date(year, 6, 1, 0, 0, 0, 0, time.UTC)
		store = append(store, keys.Append(nil, keys.Key{Tenant: 1, Sensor: 7, Time: t.Unix()}))
	}
	slices.SortFunc(store, bytes.Compare)
	for _, b := range store {
		fmt.Println(time.Unix(keys.Decode(b).Time, 0).UTC().Format(time.DateOnly))
	}
}
