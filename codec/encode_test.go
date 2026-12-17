package codec_test

import (
	"testing"

	"github.com/aleixrenom/art-decoder/codec"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		name, in, want string
		wantErr        bool
	}{
		{"Empty", "", "", false},
		{"Single character", "x", "x", false},
		{"No repeated characters", "abcdef", "abcdef", false},
		{"Short run", "aaaa", "aaaa", false},
		{"Standard", "aaaaaa", "[6 a]", false},
		{"Optimised", "aaaaa", "aaaaa", false},
		{"Multi-digit count", "aaaaaaaaaa", "[10 a]", false},
		{"Adjacent runs and remainder", "aaaaaabbbbbbcc", "[6 a][6 b]cc", false},
		{"Unicode run", "éééééé", "[6 é]", false},
		{"Repeated spaces", "      ", "[6  ]", false},
		{"Opening bracket", "[", "", true},
		{"Closing bracket", "]", "", true},
		{"Brackets in text", "before[after]", "", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := codec.Encode(c.in)
			if (err != nil) != c.wantErr {
				t.Fatalf("Encode(%q) error = %v, wantErr %t", c.in, err, c.wantErr)
			}
			if got != c.want {
				t.Errorf("Encode(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
