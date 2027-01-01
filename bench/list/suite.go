package list

import (
	"hash/fnv"
	"strings"
)

// Written is one text of the suite, where each model wrote on the same topics.
type Written struct{ Model, Topic, Body string }

// Model is the name without how hard the model was told to think.
func Model(folder string) string { return strings.TrimSuffix(folder, "-low") }

// Measures says whether a topic of the suite is kept from all learning, so that the models can be measured on it.
func Measures(topic string) bool { return fifth(topic) == 0 }

// Sharpens says whether a topic tells how sure an answer may be.
func Sharpens(topic string) bool { return fifth(topic) == 1 }

func fifth(topic string) uint32 {
	h := fnv.New32a()
	h.Write([]byte("suite " + topic))
	return h.Sum32() % 5
}
