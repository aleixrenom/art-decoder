package main

import (
	"art/codec"
	"bufio"
	"flag"
	"fmt"
	"os"
)

func main() {
	flagInteractive := flag.Bool("i", false, "Make the program interactive, processing the text line by line until you write 'exit'.")

	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . <quoted-string>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *flagInteractive {
		inputReader := bufio.NewReader(os.Stdin)
		wasError := false
		for {
			message, rErr := inputReader.ReadString('\n')
			if rErr != nil {
				fmt.Println("Error reading the input:", rErr)
				os.Exit(1)
			}

			if message == "exit\n" {
				eraseLastLine(wasError)
				os.Exit(0)
			}

			decoded, deErr := codec.Decode(message)
			if deErr != nil {
				eraseLastLine(wasError)
				wasError = true
				fmt.Print("Error, check syntax: ")
				fmt.Print(message)
				continue
			}

			eraseLastLine(wasError)
			wasError = false
			fmt.Print(decoded)
		}
	}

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

func eraseLastLine(wasError bool) {
	fmt.Print("\033[1A\r\033[2K")
	if wasError {
		fmt.Print("\033[1A\r\033[2K")
	}
}
