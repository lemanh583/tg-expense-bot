package ai

import "regexp"

// ExtractJSON strictly plucks out the JSON bracket content from a larger text.
func ExtractJSON(input string) string {
	re := regexp.MustCompile(`(?s)\{.*\}`)
	match := re.FindString(input)
	if match == "" {
		return input
	}
	return match
}
