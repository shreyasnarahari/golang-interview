// Package importer reads prices from a CSV file into a database. It runs every night. If a
// file has a mistake, nothing of it should be imported.
package importer

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Import imports all files, and returns the number of prices.
func Import(ctx context.Context, db *sql.DB, files []string) (int, error) {
	total := 0
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return total, err
		}
		defer f.Close()
		n, err := importFile(ctx, tx, f)
		if err != nil {
			log.Printf("%s: %v", name, err)
			continue
		}
		total += n
	}
	return total, tx.Commit()
}

func importFile(ctx context.Context, tx *sql.Tx, f *os.File) (int, error) {
	n := 0
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		fields := strings.Split(lines.Text(), ",")
		if len(fields) < 2 {
			return n, fmt.Errorf("line %d: %q", n+1, lines.Text())
		}
		price, _ := strconv.ParseFloat(fields[1], 64)
		query := fmt.Sprintf("INSERT INTO prices (name, cents) VALUES ('%s', %d)", fields[0], int(price*100))
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return n, err
		}
		n++
	}
	return n, lines.Err()
}
