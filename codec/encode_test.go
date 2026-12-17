package codec_test

import (
	"testing"

	"github.com/aleixrenom/art-decoder/codec"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"Empty", "", ""},
		{"Single character", "x", "x"},
		{"No repeated characters", "abcdef", "abcdef"},
		{"Short run", "aaaa", "aaaa"},
		{"Standard", "aaaaaa", "[6 a]"},
		{"Optimised", "aaaaa", "aaaaa"},
		{"Multi-digit count", "aaaaaaaaaa", "[10 a]"},
		{"Adjacent runs and remainder", "aaaaaabbbbbbcc", "[6 a][6 b]cc"},
		{"Unicode run", "éééééé", "[6 é]"},
		{"Repeated spaces", "      ", "[6  ]"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := codec.Encode(c.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("Encode(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
