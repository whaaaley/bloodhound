package list

import (
	"fmt"
	"testing"
)

func TestParseReadsTheList(t *testing.T) {
	head := "file\tpart\tside\tsource\ttopic\tkind\tmodel\tyear\tlicense\twords\tsha256\n"
	got, err := Parse(head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\t12\tabc\n")
	want := Text{"a.txt", "build", "people", "Kim", "boats", "news", "-", 2019, "MIT", 12, "abc"}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	for name, list := range map[string]string{
		"another head":                  "file\tpart\n",
		"a short line":                  head + "a.txt\tbuild\n",
		"a wrong year":                  head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\tsoon\tMIT\t12\tabc\n",
		"a wrong count":                 head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\tfew\tabc\n",
		"a path that leaves its folder": head + "../a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\t12\tabc\n",
	} {
		if _, err := Parse(list); err == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

func TestHalfOfTheSourcesSetTheLimit(t *testing.T) {
	n := 0
	for i := range 1000 {
		if Learns(fmt.Sprintf("author-%d", i)) {
			n++
		}
	}
	if n < 450 || n > 550 {
		t.Fatalf("modules learn from %d of 1000 sources", n)
	}
}
