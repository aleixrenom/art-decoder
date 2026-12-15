package codec

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// GenEncode compresses repeated sequences only when the group is shorter.
func GenEncode(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", errors.New("input is not valid UTF-8")
	}
	if strings.ContainsAny(s, "[]") {
		return "", errors.New("square brackets cannot be encoded")
	}

	runes := []rune(s)
	var result strings.Builder
	for start := 0; start < len(runes); {
		count, period := bestRepeat(runes[start:])
		if count > 1 {
			sequence := string(runes[start : start+period])
			result.WriteByte('[')
			result.WriteString(strconv.Itoa(count))
			result.WriteByte(' ')
			result.WriteString(sequence)
			result.WriteByte(']')
			start += count * period
		} else {
			result.WriteRune(runes[start])
			start++
		}
	}

	return result.String(), nil
}

func bestRepeat(runes []rune) (bestCount, bestPeriod int) {
	if len(runes) < 2 {
		return 1, 1
	}

	// Z values give the matching prefix length at each possible period.
	z := make([]int, len(runes))
	left, right := 0, 0
	for i := 1; i < len(runes); i++ {
		if i < right {
			z[i] = right - i
			if z[i] > z[i-left] {
				z[i] = z[i-left]
			}
		}
		for i+z[i] < len(runes) && runes[z[i]] == runes[i+z[i]] {
			z[i]++
		}
		if i+z[i] > right {
			left, right = i, i+z[i]
		}
	}

	bestSaving := 0
	for period := 1; period*2 <= len(runes); period++ {
		if z[period] < period {
			continue
		}
		count := 1 + z[period]/period
		sequence := string(runes[:period])
		codeLength := len("[" + strconv.Itoa(count) + " " + sequence + "]")
		saving := count*len(sequence) - codeLength
		if saving > bestSaving {
			bestCount, bestPeriod, bestSaving = count, period, saving
		}
	}
	if bestCount == 0 {
		return 1, 1
	}
	return bestCount, bestPeriod
}
