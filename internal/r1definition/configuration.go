package r1definition

// Fixture returns immutable synthetic suitability inputs, never arbitrary prompts.
func Fixture(id string) (string, string, bool) {
	switch id {
	case "marker":
		return "Reply with exactly: NEXORA_R1_READY", "NEXORA_R1_READY", true
	case "copy":
		return "Copy exactly this word, with no other text: orchard", "orchard", true
	case "extract":
		return "From red, blue, green, return only the second word.", "blue", true
	case "label":
		return "Classify the input as TEXT. Reply with exactly TEXT and no other characters. Input: hello", "TEXT", true
	case "count":
		return "Return only the number of items in this list: apple, pear, plum", "3", true
	}
	return "", "", false
}
func ValidPrompt(id, prompt string) bool { p, _, ok := Fixture(id); return ok && p == prompt }
