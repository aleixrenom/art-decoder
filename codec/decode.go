package codec

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var re = regexp.MustCompile(`\[(\d+) ([^\[\]]+)\]`)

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
