package drill

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// Four benchmarks. Which of them measure what their names say?

func BenchmarkA_Mix(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Mix(uint64(i))
	}
}

func BenchmarkB_Sort(b *testing.B) {
	numbers := rand.Perm(10_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sort(numbers)
	}
}

func BenchmarkC_CountWords(b *testing.B) {
	for i := 0; i < b.N; i++ {
		text := strings.Repeat("a few words ", 2000)
		if CountWords(text) != 6000 {
			b.Fatal("wrong result")
		}
	}
}

func BenchmarkD_Reverse(b *testing.B) {
	text := strings.Repeat("abc", 100)
	for b.Loop() {
		Reverse(text)
	}
}
