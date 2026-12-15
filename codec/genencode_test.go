package codec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenEncode(t *testing.T) {
	cases := []struct {
		name, input, want string
	}{
		{"empty", "", ""},
		{"profitable ASCII run", "aaaaaa", "[6 a]"},
		{"unprofitable ASCII run", "aaaaa", "aaaaa"},
		{"digit count affects size", "aaaaaaaaaa", "[10 a]"},
		{"spaces at break-even", "     ", "     "},
		{"multibyte run", "éééé", "[4 é]"},
		{"repeated sequence", "abababab", "[4 ab]"},
		{"sequence at break-even", "ababab", "ababab"},
		{"repeated word", "xyzxyzxyzxyz", "[4 xyz]"},
		{"newlines", "\n\n\n\n\n\n\n", "[7 \n]"},
		{"mixed art", "######..  #######", "[6 #]..  [7 #]"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := GenEncode(test.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("GenEncode(%q) = %q, want %q", test.input, got, test.want)
			}
			decoded, err := Decode(got)
			if err != nil {
				t.Fatal(err)
			}
			if decoded != test.input {
				t.Errorf("Decode(GenEncode(%q)) = %q", test.input, decoded)
			}
		})
	}
}

func TestGenEncodeRejectsUnrepresentableInput(t *testing.T) {
	for _, input := range []string{"[", "]", string([]byte{0xff})} {
		if _, err := GenEncode(input); err == nil {
			t.Errorf("GenEncode(%q) succeeded, want an error", input)
		}
	}
}

func TestGenEncodeArtFixtures(t *testing.T) {
	files, err := filepath.Glob("../testdata/*.art.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		art, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := GenEncode(string(art))
		if err != nil {
			t.Fatalf("GenEncode(%s): %v", filepath.Base(file), err)
		}
		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatalf("Decode(GenEncode(%s)): %v", filepath.Base(file), err)
		}
		if string(art) != decoded {
			t.Errorf("round trip failed for %s", filepath.Base(file))
		}
	}
}
