package emoji

import (
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed data/emoji-test.txt
var data string

type emoji struct {
	codepoints []rune
	char       string
	name       string
}

type catalog struct {
	emojis     []emoji
	components map[string][]emoji
}

func NewCatalog() (catalog, error) {
	c := catalog{
		components: make(map[string][]emoji),
	}

	err := c.Load(data)
	if err != nil {
		return c, err
	}

	fmt.Println(c)

	return c, nil
}

func (c catalog) containsComponents(codepoints []rune) (components []string, found bool) {
	found = false
outer:
	for k, v := range c.components {
		for _, component := range v {
			codepoint := component.codepoints[0]
			if slices.Contains(codepoints, codepoint) {
				found = true
				components = append(components, k)
				continue outer
			}
		}
	}
	return
}

func (c *catalog) getComponents(data string) {
	lines := strings.Lines(data)

	// find line with group: Components
	for line := range lines {
		line = strings.TrimSpace(line)
		if line == "# group: Component" {
			break
		}
	}

	currSubgroup := ""
	for line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "# group:") {
			break
		}
		if strings.Contains(line, "# subgroup:") {
			currSubgroup = strings.Fields(line)[2]
		}
		codepoints, status, char, name, ok := parseLine(line)
		if !ok || status != "component" {
			continue
		}
		c.components[currSubgroup] = append(c.components[currSubgroup], emoji{codepoints, char, name})
	}
}

func (c *catalog) Load(data string) error {
	return c.parse(data)
}

func (c *catalog) parse(data string) error {
	c.getComponents(data)

	for line := range strings.Lines(data) {
		line = strings.TrimSpace(line)
		codepoints, status, char, name, ok := parseLine(line)
		if !ok || status != "fully-qualified" {
			continue
		}
		comps, found := c.containsComponents(codepoints)
		_ = comps
		if found {
			continue
		}
		c.emojis = append(c.emojis, emoji{codepoints, char, name})
	}

	return nil
}

func parseLine(line string) (codepoints []rune, status string, char string, name string, ok bool) {
	codepoints_str, line, ok1 := cut(line, ";")
	codepoints, err := parseCodepoints(codepoints_str)
	if err != nil {
		ok = false
		return
	}
	status, line, ok2 := cut(line, "#")
	char, line, ok3 := cut(line, " ")
	_, name, ok4 := cut(line, " ")

	ok = ok1 && ok2 && ok3 && ok4
	return
}

func parseCodepoints(codepoint_str string) ([]rune, error) {
	var codepoints []rune
	for hex := range strings.FieldsSeq(codepoint_str) {
		n, err := strconv.ParseUint(hex, 16, 32)
		if err != nil || !utf8.ValidRune(rune(n)) {
			return codepoints, errors.New("Invalid codepoints")
		}
		codepoints = append(codepoints, rune(n))
	}
	return codepoints, nil
}

func cut(line string, sep string) (before string, after string, found bool) {
	before, after, found = strings.Cut(line, sep)
	if found {
		before, after = strings.TrimSpace(before), strings.TrimSpace(after)
	}
	return
}
