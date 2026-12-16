package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aleixrenom/art-decoder/codec"
)

func main() {
	flagEncode := flag.Bool("e", false, "Encode the given text instead of decoding it.")

	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . [FLAG]... [STRING]\nDecodes patterns of [<count> <string>] in STRING.\nIf no STRING is passed, read standard input.\n\nFlags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() == 0 {
		toDecode := strings.Builder{}
		io.Copy(&toDecode, os.Stdin)

		var coded string
		var err error
		if *flagEncode {
			coded, err = codec.Encode(toDecode.String())
		} else {
			coded, err = codec.Decode(toDecode.String())
		}

		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Print(coded)
		return
	}

	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(1)
	}

	var coded string
	var err error
	if *flagEncode {
		coded, err = codec.Encode(flag.Arg(0))
	} else {
		coded, err = codec.Decode(flag.Arg(0))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Print(coded)
}
