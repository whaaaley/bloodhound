// Package clean gives every text one look, the one of the texts that the modules learned from: straight quotes, plain Markdown, and no badges, tags or link targets.
package clean

import (
	"regexp"
	"strings"
)

var (
	signs = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u00a0", " ", "\u200b", "", "\ufeff", "", "\t", "    ",
		"‘", "'", "’", "'", "“", `"`, "”", `"`, "…", "...")
	comment = regexp.MustCompile(`(?s)<!--.*?-->`)
	fence   = regexp.MustCompile("^\\s*(```|~~~)[^`]*$")
	point   = regexp.MustCompile(`^\s*([-*+]|\d+[.)]) `)
	under   = regexp.MustCompile(`^(=|-){3,}\s*$`)
	target  = regexp.MustCompile(`^\s*\[[^\]]+\]:\s*\S+`)
	apart   = regexp.MustCompile(`^\s*([-#|>]|\d+[.)] )`) // stands on a line of its own
	closed  = regexp.MustCompile(`^\s*(#|\|)`)            // takes no line behind it
	indent  = regexp.MustCompile(`^\s*[-\d]`)
	many    = regexp.MustCompile(`\n{3,}`)
)

// steps are made on each line outside code, in this order.
var steps = []struct {
	find *regexp.Regexp
	put  string
}{
	{regexp.MustCompile(`\[?!\[[^\]]*\](\([^)]*\)|\[[^\]]*\])(\](\([^)]*\)|\[[^\]]*\]))?`), ""},
	{regexp.MustCompile(`\[([^\]]+)\](\([^)]*\)|\[[^\]]*\])`), "$1"},
	{regexp.MustCompile(`</?[a-zA-Z][^>]*>`), ""},
	{regexp.MustCompile(`^(#+)\s*(.*?)\s*#*$`), "$1 $2"},
	{regexp.MustCompile(`^(\s*)[*+•] +`), "$1- "},
	{regexp.MustCompile(`^ {1,3}(-|\d+[.)]) `), "$1 "},
	{regexp.MustCompile(`([\w,."'?!)]) ?-{2,3} ?([\w"'(])`), "$1—$2"},
	{regexp.MustCompile(` ?— ?`), "—"},
	{regexp.MustCompile(`(\S) {2,}`), "$1 "},
	{regexp.MustCompile(`(\w) ([,.;:!?])(\s|$)`), "$1$2$3"},
}

// Text gives the text in that look. A cleaned text stays as it is.
func Text(text string) string {
	lines := strings.Split(comment.ReplaceAllString(signs.Replace(text), ""), "\n")
	return strings.TrimSpace(many.ReplaceAllString(strings.Join(join(plain(lines)), "\n"), "\n\n")) + "\n"
}

// plain makes each line outside code plain, and sets all code between fences.
func plain(lines []string) []string {
	var out []string
	code := false
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " ")
		switch {
		case fence.MatchString(line):
			code = !code
			out = append(out, "```")
		case code:
			out = append(out, line)
		case set(line, out):
			block := inset(lines[i:])
			i += len(block) - 1
			body := strings.TrimRight(strings.ReplaceAll("\n"+strings.Join(block, "\n"), "\n    ", "\n"), " \n")
			out = append(out, "```"+body, "```", "")
		case i+1 < len(lines) && strings.TrimSpace(line) != "" && under.MatchString(lines[i+1]):
			i++
			mark := "## "
			if lines[i][0] == '=' {
				mark = "# "
			}
			out = append(out, mark+strings.TrimSpace(line))
		case !target.MatchString(line):
			for _, step := range steps {
				line = step.find.ReplaceAllString(line, step.put)
			}
			out = append(out, strings.TrimRight(line, " "))
		}
	}
	if code {
		out = append(out, "```")
	}
	return out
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
		if point.MatchString(near) {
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
		if text != "" && n > 0 && !apart.MatchString(line) && strings.TrimSpace(out[n-1]) != "" && out[n-1] != "```" && !closed.MatchString(out[n-1]) {
			out[n-1] += " " + text
		} else if indent.MatchString(line) {
			out = append(out, line)
		} else {
			out = append(out, text)
		}
	}
	return out
}
