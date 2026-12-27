package gonaturalduration

import (
	"regexp"
	"strings"
	"time"

	"github.com/CubicrootXYZ/gonaturalduration/converter"
)

var numericPhrase = regexp.MustCompile(`([+-]?\b[0-9]+(?:\.[0-9]+)?)\s+([a-zA-Z]+)\b`)

// ParseWithRemainder returns a duration and the text left after removing the
// first integer phrase for each unit. Written numbers are left untouched.
// If nothing matches, it returns zero and the original text.
func ParseWithRemainder(text string) (time.Duration, string) {
	var duration time.Duration
	var remainder strings.Builder
	seen := make(map[time.Duration]bool)
	last := 0

	appendText := func(part string) {
		part = strings.TrimSpace(part)
		if part == "" {
			return
		}
		if remainder.Len() > 0 && !strings.Contains(",.;:!?)]", part[:1]) {
			remainder.WriteByte(' ')
		}
		remainder.WriteString(part)
	}

	for _, match := range numericPhrase.FindAllStringSubmatchIndex(text, -1) {
		unit := converter.StringToUnit(strings.ToLower(text[match[4]:match[5]]))
		if unit == 0 || seen[unit] {
			continue
		}
		n, err := converter.StringToInt(text[match[2]:match[3]])
		if err != nil {
			continue
		}
		seen[unit] = true
		duration += time.Duration(n) * unit

		// Drop list separators only between two consumed phrases.
		gap := text[last:match[0]]
		separator := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(gap), ","))
		if last == 0 || (separator != "" && !strings.EqualFold(separator, "and")) {
			appendText(gap)
		}
		last = match[1]
	}
	if last == 0 {
		return 0, text
	}
	appendText(text[last:])
	return duration, remainder.String()
}
