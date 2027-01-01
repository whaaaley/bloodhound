package list

import "strings"

// Kind is the one of bloodhound's kinds that a text of the list or a topic of the suite belongs to, by the word it starts with.
func Kind(name string) string {
	first, _, _ := strings.Cut(name, "-")
	return map[string]string{
		"readme": "docs", "docs": "docs",
		"answer": "posts", "question": "posts",
		"news":     "articles",
		"abstract": "papers",
		"story":    "stories",
	}[first]
}
