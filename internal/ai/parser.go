package ai

import "regexp"

// ExtractJSONArray strictly plucks out the JSON array bracket content from a larger text.
func ExtractJSONArray(input string) string {
	re := regexp.MustCompile(`(?s)\[.*\]`)
	match := re.FindString(input)
	if match == "" {
		return input
	}
	return match
}
