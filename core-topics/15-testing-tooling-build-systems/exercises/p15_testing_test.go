package exercises

import (
	"testing"
)

func TestIsPalindromeTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"simple palindrome", "racecar", true},
		{"even length", "abba", true},
		{"unicode palindrome", "\u00e9t\u00e9", true}, // été, whose bytes are not a palindrome
		{"unicode non-palindrome", "\u00e9t\u00e8", false},
		{"differs only in the middle", "abca", false},
		{"non-palindrome", "golang", false},
		{"empty string", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if res := IsPalindrome(tt.input); res != tt.expected {
				t.Errorf("IsPalindrome(%q) = %v; want %v", tt.input, res, tt.expected)
			}
		})
	}
}
