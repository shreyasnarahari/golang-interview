package traffic

import (
	"strings"
	"testing"
)

func BenchmarkSum(b *testing.B) {
	log := strings.Repeat("GET /index.html 200 5120\nGET /img/logo.png 200 20480\nPOST /login 302 0\n", 3333)
	b.ReportAllocs()
	b.SetBytes(int64(len(log)))
	for b.Loop() {
		if _, err := Sum(strings.NewReader(log)); err != nil {
			b.Fatal(err)
		}
	}
}
