package main

import (
	"art/codec"
	"flag"
	"fmt"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . <quoted-string>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	decoded, deErr := codec.Decode(flag.Arg(0))
	if deErr != nil {
		fmt.Println(deErr.Error())
		os.Exit(1)
	}

	fmt.Println(decoded)
}
