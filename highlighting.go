package markdown

import (
	"errors"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// ErrInvalidAnnotation identifies invalid highlight or focus ranges in a fence.
var ErrInvalidAnnotation = errors.New("invalid code line annotation")

type lineRange struct{ start, end int }

func ranges(value string) ([]lineRange, error) {
	if value == "" {
		return nil, nil
	}
	var result []lineRange
	for _, item := range strings.Split(value, ",") {
		start, end, found := strings.Cut(item, "-")
		if !found {
			end = start
		}
		a, errA := strconv.Atoi(start)
		b, errB := strconv.Atoi(end)
		if errA != nil || errB != nil || a < 1 || b < a {
			return nil, fmt.Errorf("%w: %q", ErrInvalidAnnotation, item)
		}
		result = append(result, lineRange{a, b})
	}
	return result, nil
}

func containsRange(ranges []lineRange, line int) bool {
	for _, r := range ranges {
		if line >= r.start && line <= r.end {
			return true
		}
	}
	return false
}

func renderCode(code, info string, opts Options) (string, error) {
	fields := strings.Fields(info)
	info = ""
	if len(fields) > 0 {
		info = fields[0]
	}
	language, annotation, annotated := strings.Cut(info, "{")
	var highlighted, focused []lineRange
	if annotated && opts.HighlightCode && opts.CodeAnnotations {
		var err error
		highlight, rest, closed := strings.Cut(annotation, "}")
		if !closed {
			return "", fmt.Errorf("%w: %q", ErrInvalidAnnotation, info)
		}
		highlighted, err = ranges(highlight)
		if err != nil {
			return "", err
		}
		if strings.HasPrefix(rest, "{") {
			var focus string
			focus, rest, closed = strings.Cut(rest[1:], "}")
			if !closed {
				return "", fmt.Errorf("%w: %q", ErrInvalidAnnotation, info)
			}
			focused, err = ranges(focus)
			if err != nil {
				return "", err
			}
		}
		if rest != "" {
			return "", fmt.Errorf("%w: %q", ErrInvalidAnnotation, info)
		}
	}
	if !opts.HighlightCode {
		class := ""
		if language != "" {
			class = ` class="language-` + html.EscapeString(language) + `"`
		}
		return "<pre><code" + class + ">" + html.EscapeString(code) + "</code></pre>\n", nil
	}
	lines := strings.SplitAfter(code, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	classes := make([]string, len(lines))
	for i, line := range lines {
		classes[i] = "line"
		if opts.CodeAnnotations {
			if containsRange(highlighted, i+1) {
				classes[i] += " highlight"
			}
			if containsRange(focused, i+1) {
				classes[i] += " focus"
			}
			if strings.HasPrefix(line, "+ ") {
				classes[i] += " add"
				lines[i] = line[2:]
			}
			if strings.HasPrefix(line, "- ") {
				classes[i] += " del"
				lines[i] = line[2:]
			}
		}
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, strings.Join(lines, ""))
	if err != nil {
		return "", fmt.Errorf("highlight %s: %w", language, err)
	}
	tokens := chroma.SplitTokensIntoLines(it.Tokens())
	var out strings.Builder
	class := "chroma"
	if len(focused) > 0 {
		class += " has-focus"
	}
	fmt.Fprintf(&out, `<pre class="%s" style="%s"><code class="language-%s">`, class, tokenCSS(opts.Theme.Get(chroma.Background), backgroundEntry(opts.DarkTheme), true), html.EscapeString(language))
	for i, line := range tokens {
		lineClass := "line"
		if i < len(classes) {
			lineClass = classes[i]
		}
		fmt.Fprintf(&out, `<span class="%s">`, lineClass)
		for _, token := range line {
			var dark *chroma.StyleEntry
			if opts.DarkTheme != nil {
				entry := opts.DarkTheme.Get(token.Type)
				dark = &entry
			}
			fmt.Fprintf(&out, `<span style="%s">%s</span>`, tokenCSS(opts.Theme.Get(token.Type), dark, false), html.EscapeString(token.Value))
		}
		out.WriteString("</span>")
	}
	out.WriteString("</code></pre>\n")
	return out.String(), nil
}

func backgroundEntry(style *chroma.Style) *chroma.StyleEntry {
	if style == nil {
		return nil
	}
	entry := style.Get(chroma.Background)
	return &entry
}

func tokenCSS(light chroma.StyleEntry, dark *chroma.StyleEntry, background bool) string {
	var css strings.Builder
	for _, color := range []struct {
		name  string
		light chroma.Colour
		dark  chroma.Colour
	}{
		{"color", light.Colour, 0}, {"background-color", light.Background, 0},
	} {
		if !background && color.name == "background-color" {
			continue
		}
		if dark != nil {
			if color.name == "color" {
				color.dark = dark.Colour
			} else {
				color.dark = dark.Background
			}
			if color.light.IsSet() && color.dark.IsSet() {
				fmt.Fprintf(&css, "%s:var(--markdown-%s-light);--markdown-%s-light:%s;--markdown-%s-dark:%s;", color.name, color.name, color.name, color.light.String(), color.name, color.dark.String())
				continue
			}
		}
		if color.light.IsSet() {
			fmt.Fprintf(&css, "%s:%s;", color.name, color.light.String())
		}
	}
	if light.Bold == chroma.Yes {
		css.WriteString("font-weight:bold;")
	}
	if light.Italic == chroma.Yes {
		css.WriteString("font-style:italic;")
	}
	if light.Underline == chroma.Yes {
		css.WriteString("text-decoration:underline;")
	}
	return css.String()
}
