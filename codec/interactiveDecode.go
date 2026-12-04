package codec

import (
	"bufio"
	"fmt"
	"os"
)

// Initiates the interactive decoding program. Decodes as the line is sent. Prints an error message if the code is malformed, but execution continues. All extra lines are erased so the art is undisturbed.
func InteractiveDecode() {
	// ToDo: erasing breaks when lines end up being too long.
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

		decoded, deErr := Decode(message)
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

func eraseLastLine(wasError bool) {
	fmt.Print("\033[1A\r\033[2K")
	if wasError {
		fmt.Print("\033[1A\r\033[2K")
	}
}
