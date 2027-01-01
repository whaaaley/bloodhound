package list

import (
	"hash/fnv"
	"strings"
)

// Role is what a text of limits/ is for: to learn from, to set the limits, or to measure.
type Role uint32

const (
	Teaches Role = iota
	Sets
	Checks
)

// RoleOf gives all pages of one project and all reports of one writer the same role, since they are alike.
func RoleOf(topic string) Role {
	if strings.HasPrefix(topic, "docs-") || strings.HasPrefix(topic, "news-") {
		topic = topic[:strings.LastIndex(topic, "-")]
	}
	h := fnv.New32a()
	h.Write([]byte("limits " + topic))
	return Role(h.Sum32() % 3)
}
