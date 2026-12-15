package search

import (
	"regexp"
	"strings"
)

var correctable = regexp.MustCompile(`^[a-z]{5,32}$`)

// Generate one edit at a time instead of scanning the vocabulary. A second
// distinct candidate makes the correction ambiguous, even if one is popular.
func (x *Index) correction(text string) string {
	word := strings.ToLower(text)
	if !correctable.MatchString(word) || x.vocabulary[word] {
		return ""
	}
	var match string
	ambiguous := func(candidate string) bool {
		if candidate != word && x.vocabulary[candidate] {
			if match != "" && match != candidate {
				return true
			}
			match = candidate
		}
		return false
	}
	for i := 0; i <= len(word); i++ {
		if i+1 < len(word) && ambiguous(word[:i]+word[i+1:i+2]+word[i:i+1]+word[i+2:]) {
			return ""
		}
		if i < len(word) && ambiguous(word[:i]+word[i+1:]) {
			return ""
		}
		for ch := 'a'; ch <= 'z'; ch++ {
			if ambiguous(word[:i] + string(ch) + word[i:]) {
				return ""
			}
			if i < len(word) && ambiguous(word[:i]+string(ch)+word[i+1:]) {
				return ""
			}
		}
	}
	return match
}
