package codec

import (
	"errors"
	"strconv"
	"strings"
)

// Encode takes a string, and returns a string with sets of individual characters turned into a code with the pattern [<count> <string>]. It is optimised to not change sets of characters that would make the encoded length bigger than its non-encoded version.
func Encode(s string) (string, error) {
	if strings.ContainsAny(s, "[]") {
		return "", errors.New("square brackets cannot be encoded")
	}

	toEncode := []rune(s)
	var result strings.Builder
	count := 1

	for i := 0; i < len(toEncode); i++ {
		if (i != len(toEncode)-1) &&
			(toEncode[i] == toEncode[i+1]) {
			count++
			continue
		}

		run := toEncode[i-(count-1) : i+1]
		if len(run) > (5) {
			toAdd := "[" + strconv.Itoa(count) + " " + string(run[0]) + "]"
			result.Write([]byte(toAdd))
		} else {
			result.Write([]byte(string(run)))
		}
		count = 1
	}

	return result.String(), nil
}
