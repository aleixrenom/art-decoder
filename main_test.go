package main

import (
	"bytes"
	"os/exec"
	"testing"
)

func TestDecoding(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"Standard", "[3 a]", "aaa"},
		{"No space between", "[3a]", "Error"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command("go", "run", ".", c.in)
			var myOut bytes.Buffer
			var myErr bytes.Buffer
			cmd.Stdout = &myOut
			cmd.Stderr = &myErr
			err := cmd.Run()
			if err != nil {
				t.Error(err.Error())
			}
			if (c.want == "Error" && myErr.String() != "") ||
				(c.want != myOut.String()) {
				t.Errorf("want %q, got %q", c.want, myOut.String())
			}
		})
	}
}
