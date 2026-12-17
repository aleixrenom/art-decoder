package codec_test

import (
	"testing"

	"github.com/aleixrenom/art-decoder/codec"
)

func TestDecode(t *testing.T) {
	cases := []struct {
		name, in, want string
		wantErr        bool
	}{
		{"Standard", "[3 a]", "aaa", false},
		{"No space between", "[3a]", "", true},
		{"Spaces in the wrong places", "[ 3 a]", "", true},
		{"Not enough square brackets", "3 a]", "", true},
		{"Too many square brackets", "[[3 a]]", "", true},
		{"Code not alone", "aaa[3 a]aaa", "aaaaaaaaa", false},
		{"Multiple codes", "[3 a][3 b][3 c]", "aaabbbccc", false},
		{"Nested correct codes", "[3 a[3 a]]", "", true},
		{"Spaces are ok", "[3  ]", "   ", false},
		{"Group of characters", "[3 -*]", "-*-*-*", false},
		{"Overflow", "[99999999999999999999999999999999 manyletterswillfitinhereandifanyoneeverreadsthisiwillbesurprised]", "", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := codec.Decode(c.in)
			if (err != nil) != c.wantErr {
				t.Fatalf("Decode(%q) error = %v, wantErr %t", c.in, err, c.wantErr)
			}
			if got != c.want {
				t.Errorf("Decode(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
