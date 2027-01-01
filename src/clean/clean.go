// Package clean gives every text one look, the one of the texts that the modules learned from: straight quotes, plain Markdown, and no badges, tags or link targets.
package clean

import (
	"regexp"
	"slices"
	"strings"
	"sync"
)

var signs = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u00a0", " ", "\u200b", "", "\ufeff", "", "\t", "    ",
	"‘", "'", "’", "'", "“", `"`, "”", `"`, "…", "...")

// Each pattern is made only once a text needs it, since making them all takes longer than reading a short text.
var (
	comment = lazy(`(?s)<!--.*?-->`)
	fence   = lazy("^\\s*(```|~~~)[^`]*$")
	point   = lazy(`^\s*([-*+]|\d+[.)]) `)
	under   = lazy(`^(=|-){3,}\s*$`)
	target  = lazy(`^\s*\[[^\]]+\]:\s*\S+`)
	many    = lazy(`\n{3,}`)
)

func lazy(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

// steps are made on each line outside code, in this order. May says at a glance whether a line can hold what a step looks for.
var steps = []struct {
	may  func(line string) bool
	find func() *regexp.Regexp
	put  string
}{
	{holds("!["), lazy(`\[?!\[[^\]]*\](\([^)]*\)|\[[^\]]*\])(\](\([^)]*\)|\[[^\]]*\]))?`), ""},
	{holds("](", "]["), lazy(`\[([^\]]+)\](\([^)]*\)|\[[^\]]*\])`), "$1"},
	{holds("<"), lazy(`</?[a-zA-Z][^>]*>`), ""},
	{func(line string) bool { return strings.HasPrefix(line, "#") }, lazy(`^(#+)\s*(.*?)\s*#*$`), "$1 $2"},
	{begins("*", "+", "•"), lazy(`^(\s*)[*+•] +`), "$1- "},
	{func(line string) bool { return strings.HasPrefix(line, " ") }, lazy(`^ {1,3}(-|\d+[.)]) `), "$1 "},
	{holds("--"), lazy(`([\w,."'?!)]) ?-{2,3} ?([\w"'(])`), "$1—$2"},
	{holds(" —", "— "), lazy(` ?— ?`), "—"},
	{holds("  "), lazy(`(\S) {2,}`), "$1 "},
	{holds(" ,", " .", " ;", " :", " !", " ?"), lazy(`(\w) ([,.;:!?])(\s|$)`), "$1$2$3"},
}

func holds(any ...string) func(string) bool {
	return func(line string) bool {
		return slices.ContainsFunc(any, func(part string) bool { return strings.Contains(line, part) })
	}
}

func begins(any ...string) func(string) bool {
	return func(line string) bool {
		line = bare(line)
		return slices.ContainsFunc(any, func(part string) bool { return strings.HasPrefix(line, part) })
	}
}

// bare is the line without the gap before it, as the patterns know a gap.
func bare(line string) string { return strings.TrimLeft(line, " \t\n\f\r") }

// Text gives the text in that look. A cleaned text stays as it is.
func Text(text string) string {
	text = signs.Replace(text)
	if strings.Contains(text, "<!--") {
		text = comment().ReplaceAllString(text, "")
	}
	text = strings.Join(join(plain(strings.Split(text, "\n"))), "\n")
	if strings.Contains(text, "\n\n\n") {
		text = many().ReplaceAllString(text, "\n\n")
	}
	return strings.TrimSpace(text) + "\n"
}

// plain makes each line outside code plain, and sets all code between fences.
func plain(lines []string) []string {
	out := make([]string, 0, len(lines))
	code := false
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " ")
		switch {
		case begins("```", "~~~")(line) && fence().MatchString(line):
			code = !code
			out = append(out, "```")
		case code:
			out = append(out, line)
		case set(line, out):
			block := inset(lines[i:])
			i += len(block) - 1
			body := strings.TrimRight(strings.ReplaceAll("\n"+strings.Join(block, "\n"), "\n    ", "\n"), " \n")
			out = append(out, "```"+body, "```", "")
		case i+1 < len(lines) && strings.TrimSpace(line) != "" && underlines(lines[i+1]):
			i++
			mark := "## "
			if lines[i][0] == '=' {
				mark = "# "
			}
			out = append(out, mark+strings.TrimSpace(line))
		case !strings.HasPrefix(bare(line), "[") || !target().MatchString(line):
			for _, step := range steps {
				if step.may(line) {
					line = step.find().ReplaceAllString(line, step.put)
				}
			}
			out = append(out, strings.TrimRight(line, " "))
		}
	}
	if code {
		out = append(out, "```")
	}
	return out
}

// underlines says whether a line makes the one above it a heading.
func underlines(line string) bool {
	return len(line) > 2 && strings.Trim(line[:3], "=-") == "" && under().MatchString(line)
}

// set says whether a line begins code that is set in by four spaces, and not the rest of a list.
func set(line string, before []string) bool {
	if !strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "     ") {
		return false
	}
	if n := len(before); n > 0 && strings.TrimSpace(before[n-1]) != "" {
		return false
	}
	for _, near := range before[max(0, len(before)-6):] {
		if point().MatchString(near) {
			return false
		}
	}
	return true
}

// inset gives the lines of such code, empty ones included.
func inset(lines []string) []string {
	for i, line := range lines {
		if !strings.HasPrefix(line, "    ") && strings.TrimSpace(line) != "" {
			return lines[:i]
		}
	}
	return lines
}

// join makes one line of each paragraph.
func join(lines []string) []string {
	var out []string
	code := false
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			code = code != (line == "```")
			out = append(out, line)
			continue
		}
		if code {
			out = append(out, line)
			continue
		}
		text, n := strings.TrimSpace(line), len(out)
		if text != "" && n > 0 && !apart(line) && strings.TrimSpace(out[n-1]) != "" && out[n-1] != "```" && !closed(out[n-1]) {
			out[n-1] += " " + text
		} else if indent(line) {
			out = append(out, line)
		} else {
			out = append(out, text)
		}
	}
	return out
}

// apart says whether a line stands on its own: a point, a heading, a row, a quote or a number in a list.
func apart(line string) bool {
	line = bare(line)
	if line == "" {
		return false
	}
	if strings.IndexByte("-#|>", line[0]) >= 0 {
		return true
	}
	rest := strings.TrimLeft(line, "0123456789")
	return len(rest) < len(line) && len(rest) > 1 && (rest[0] == '.' || rest[0] == ')') && rest[1] == ' '
}

// closed says whether a line takes none behind it.
func closed(line string) bool {
	line = bare(line)
	return line != "" && (line[0] == '#' || line[0] == '|')
}

func indent(line string) bool {
	line = bare(line)
	return line != "" && (line[0] == '-' || line[0] >= '0' && line[0] <= '9')
}
