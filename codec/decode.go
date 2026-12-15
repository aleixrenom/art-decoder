// Package codec offers functions to encode and decode sets of continuous characters with the pattern [<count> <string>]
package codec

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var re = regexp.MustCompile(`\[(\d+) ([^\[\]]+)\]`)

// Decode takes a string, checks all instances of codes with the pattern [<count> <string>], and decodes them my replacing the whole code with the <string> repeated <count> times. Does not accept nested codes nor square brackets that are not forming a code.
func Decode(s string) (string, error) {
	result := re.ReplaceAllStringFunc(s, replaceCodes)
	for _, e := range result {
		if e == '[' || e == ']' {
			return "", errors.New("Error")
		}
	}
	return result, nil
}

func replaceCodes(match string) string {
	groups := re.FindStringSubmatch(match)
	amt, err := strconv.Atoi(groups[1])
	if err != nil {
		return match
	}

	// Overflow check
	if (len(groups[2])*amt)/len(groups[2]) != amt {
		return match
	}

	return strings.Repeat(groups[2], amt)
}
