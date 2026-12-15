package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDecoding(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"Standard", "[3 a]", "aaa"},
		{"No space between", "[3a]", "Error"},
		{"Spaces in the wrong places", "[ 3 a]", "Error"},
		{"Not enough square brackets", "3 a]", "Error"},
		{"Too many square brackets", "[[3 a]]", "Error"},
		{"Code not alone", "aaa[3 a]aaa", "aaaaaaaaa"},
		{"Multiple codes", "[3 a][3 b][3 c]", "aaabbbccc"},
		{"Nested correct codes", "[3 a[3 a]]", "Error"},
		{"Spaces are ok", "[3  ]", "   "},
		{"Group of characters", "[3 -*]", "-*-*-*"},
		{"Overflow", "[99999999999999999999999999999999 manyletterswillfitinhereandifanyoneeverreadsthisiwillbesurprised]", "Error"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command("go", "run", ".", c.in)
			var myOut bytes.Buffer
			cmd.Stdout = &myOut
			err := cmd.Run()
			if err != nil {
				if c.want == "Error" && err.Error() != "exit status 1" {
					t.Errorf("Want Error, got %q (out) and %q (err)", &myOut, err.Error())
				} else if c.want != "Error" {
					t.Fatal(err.Error())
				}
			} else if c.want != myOut.String() {
				t.Errorf("want %q, got %q", c.want, myOut.String())
			}
		})
	}
}

func TestDecodeStdin(t *testing.T) {
	artFiles := []string{"cats", "kood", "lion", "plane", "alpha", "smile"}

	for _, artName := range artFiles {
		t.Run(artName, func(t *testing.T) {
			cmd := exec.Command("go", "run", ".")
			have, err := os.ReadFile("./testdata/" + artName + ".encoded.txt")
			if err != nil {
				t.Fatal(err.Error())
			}
			want, err := os.ReadFile("./testdata/" + artName + ".art.txt")
			if err != nil {
				t.Fatal(err.Error())
			}
			want = want[:len(want)-1] // removing the final newline of the decoded files
			var myIn strings.Reader = *strings.NewReader(string(have))
			cmd.Stdin = &myIn
			var myErr bytes.Buffer
			cmd.Stderr = &myErr
			var myOut bytes.Buffer
			cmd.Stdout = &myOut
			exErr := cmd.Run()
			if exErr != nil {
				t.Error(myErr.String())
			} else if string(want) != myOut.String() {
				t.Errorf("want: \n%vgot:\n%v", string(want), myOut.String())
			}
		})
	}
}

func TestEncoding(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"Standard", "aaaaaa", "[6 a]"},
		{"Optimised", "aaaaa", "aaaaa"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command("go", "run", ".", "-e", c.in)
			var myOut bytes.Buffer
			cmd.Stdout = &myOut
			err := cmd.Run()
			if err != nil {
				t.Fatal(err.Error())
			} else if c.want != myOut.String() {
				t.Errorf("want %q, got %q", c.want, myOut.String())
			}
		})
	}
}
