package config

import (
	_ "embed"
	"strings"
)

//go:embed topics.txt
var guidance string

type Group struct {
	Name string
	Tags []string
}

func Topics() []Group {
	var groups []Group
	for line := range strings.SplitSeq(guidance, "\n") {
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		title, tags, ok := strings.Cut(line[2:], ": ")
		if ok {
			groups = append(groups, Group{title, strings.Split(tags, ", ")})
		}
	}
	return groups
}

var curated = func() map[string]bool {
	tags := make(map[string]bool)
	for _, group := range Topics() {
		for _, tag := range group.Tags {
			tags[tag] = true
		}
	}
	return tags
}()

func IsTopic(slug string) bool { return curated[slug] }
