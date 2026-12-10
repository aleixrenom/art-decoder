package main

import (
	"art/codec"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . [FLAG]... [STRING]\nDecodes patterns of [<count> <string>] in STRING.\nIf no STRING is passed, read standard input.\n\nFlags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() == 0 {
		toDecode := strings.Builder{}
		io.Copy(&toDecode, os.Stdin)

		decoded, err := codec.Decode(toDecode.String())
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Println(decoded)
		return
	}

	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(1)
	}

	decoded, deErr := codec.Decode(flag.Arg(0))
	if deErr != nil {
		fmt.Fprintln(os.Stderr, deErr.Error())
		os.Exit(1)
	}

	fmt.Println(decoded)
}
