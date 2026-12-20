package parser

import (
	"bytes"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
)

// precedingDocComment extracts a doc comment immediately preceding decl.
// Comments must be adjacent (no blank line between the comment and the
// declaration) to count as documentation rather than floating commentary.
// accept reports whether a comment's text is doc material for the language
// (Go accepts // and /* */, Rust only /// and /**); clean strips the
// comment markers. Sibling kinds listed in skipKinds are transparent for
// the walk (e.g. Rust outer attributes between docs and the function).
// standaloneOnly requires comments to start their own line, which excludes
// trailing comments after code (Go's lead-comment rule). Returns cleaned
// text or "".
func precedingDocComment(decl *sitter.Node, src []byte, accept func(string) bool, clean func(string) string, skipKinds ...string) string {
	skip := make(map[string]bool, len(skipKinds))
	for _, kind := range skipKinds {
		skip[kind] = true
	}
	standaloneOnly := false
	if _, ok := skip["standalone_only"]; ok {
		standaloneOnly = true
		delete(skip, "standalone_only")
	}
	// transparentRejected makes ordinary (non-doc) comments act as
	// whitespace: they are skipped without contributing text, matching
	// Rust, where comments are not tokens.
	transparentRejected := false
	if _, ok := skip["transparent_rejected"]; ok {
		transparentRejected = true
		delete(skip, "transparent_rejected")
	}
	var parts []string
	cur := decl
	for {
		prev := cur.PrevSibling()
		if prev == nil {
			break
		}
		kind := prev.Type()
		isComment := kind == "comment" || kind == "line_comment" || kind == "block_comment"
		if !isComment && !skip[kind] {
			break
		}
		// Adjacency: grammars differ on whether a comment token includes
		// its trailing newline. A token that ends with a newline ends on
		// the next node's start row; one that does not ends one row
		// above it. Block comments may also share the declaration's row
		// ("/* doc */ pub fn" on one line); line comments on the same
		// row are trailing code and never docs. Any larger gap ends the
		// doc run. Skipped siblings (attributes) may share the row.
		content := prev.Content(src)
		endRow := int(prev.EndPoint().Row)
		startRow := int(cur.StartPoint().Row)
		if isComment {
			isBlock := strings.HasPrefix(strings.TrimSpace(content), "/*")
			if strings.HasSuffix(content, "\n") {
				if endRow != startRow {
					break
				}
			} else if isBlock {
				if endRow != startRow && endRow+1 != startRow {
					break
				}
			} else if endRow+1 != startRow {
				break
			}
			if standaloneOnly {
				startByte := int(prev.StartByte())
				lineStart := 0
				if idx := bytes.LastIndexByte(src[:startByte], '\n'); idx >= 0 {
					lineStart = idx + 1
				}
				if len(bytes.TrimSpace(src[lineStart:startByte])) > 0 {
					break
				}
			}
			text := strings.TrimSpace(content)
			if !accept(text) {
				if transparentRejected {
					cur = prev
					continue
				}
				break
			}
			parts = append(parts, clean(text))
		} else {
			if endRow != startRow && endRow+1 != startRow {
				break
			}
		}
		cur = prev
	}
	// The walk goes backward through siblings, so parts are in reverse
	// source order; reverse once instead of prepending per part.
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	joined := strings.Join(parts, "\n")
	// Drop boundary blank lines only; content-line indentation is part
	// of the documentation and must survive.
	lines := strings.Split(joined, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// cleanLineComment strips exactly the given number of leading slashes and
// a single separating space. Extra slashes are comment text ("///api" in
// Go keeps "/api"; Rust's "/// doc" strips all three markers).
func cleanLineComment(text string, markerLen int) string {
	if len(text) >= markerLen && strings.HasPrefix(text, strings.Repeat("/", markerLen)) {
		text = text[markerLen:]
	}
	if strings.HasPrefix(text, " ") {
		text = text[1:]
	}
	return strings.TrimRight(text, "\n")
}

// cleanDocBlockComment normalizes a doc block comment whose opening
// marker is the full "/**" (Rust, C Doxygen, JSDoc). Rewriting
// "/**x*/" to "/*x*/" lets the shared cleaner strip exactly one marker
// while "/**Summary*/" yields "Summary" rather than "*Summary".
func cleanDocBlockComment(text string) string {
	if text == "/**/" {
		// Empty block comment: nothing to document.
		return ""
	}
	if strings.HasPrefix(text, "/**") {
		return cleanGoBlockComment("/*" + text[3:])
	}
	return cleanGoBlockComment(text)
}

// cleanGoBlockComment strips /* */ markers and per-line decoration
// (leading whitespace, "*", and one separating space). Undecorated lines
// keep their relative indentation: the common indentation of undecorated
// non-blank lines is removed so code blocks survive, and interior blank
// lines are preserved.
func cleanGoBlockComment(text string) string {
	text = strings.TrimPrefix(text, "/*")
	text = strings.TrimSuffix(text, "*/")
	rawLines := strings.Split(text, "\n")
	type parsedLine struct {
		decorated bool
		content   string
	}
	lines := make([]parsedLine, len(rawLines))
	minIndent := -1
	for i, line := range rawLines {
		trimmed := strings.TrimLeft(line, " \t")
		switch {
		case trimmed == "*":
			// Standalone decoration asterisk.
			lines[i] = parsedLine{decorated: true}
		case strings.HasPrefix(trimmed, "* "):
			// Decoration token: asterisk followed by a space.
			lines[i] = parsedLine{decorated: true, content: strings.TrimRight(trimmed[2:], " \t")}
		default:
			// Text like "**Warning:**" keeps its leading asterisks.
			if strings.TrimSpace(line) != "" {
				indent := len(line) - len(strings.TrimLeft(line, " \t"))
				if minIndent < 0 || indent < minIndent {
					minIndent = indent
				}
			}
			lines[i] = parsedLine{content: line}
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}
	out := make([]string, len(lines))
	for i, pl := range lines {
		if pl.decorated {
			out[i] = pl.content
			continue
		}
		if len(pl.content) >= minIndent {
			out[i] = strings.TrimRight(pl.content[minIndent:], " \t")
		} else {
			out[i] = strings.TrimSpace(pl.content)
		}
	}
	for len(out) > 0 && strings.TrimSpace(out[0]) == "" {
		out = out[1:]
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

// goDocComment extracts an adjacent Go doc comment (// or /* */ style).
// Go lead comments must start their own line, so trailing comments after
// code ("func A() {} // note") never document the next declaration.
func goDocComment(decl *sitter.Node, src []byte) string {
	return precedingDocComment(decl, src,
		func(text string) bool {
			return strings.HasPrefix(text, "//") || strings.HasPrefix(text, "/*")
		},
		func(text string) string {
			if strings.HasPrefix(text, "//") {
				return cleanLineComment(text, 2)
			}
			return cleanGoBlockComment(text)
		},
		"standalone_only",
	)
}

// rustDocComment extracts an adjacent Rust doc comment (/// or /** */);
// plain // comments are commentary, not documentation. Per the Rust
// reference, //// (four or more slashes) and /*** are ordinary comments,
// ordinary comments act as whitespace between docs and the item, and
// outer attributes between the docs and the function are transparent.
func rustDocComment(decl *sitter.Node, src []byte) string {
	return precedingDocComment(decl, src,
		func(text string) bool {
			if text == "/**/" || strings.HasPrefix(text, "////") || strings.HasPrefix(text, "/***") {
				return false
			}
			return strings.HasPrefix(text, "///") || strings.HasPrefix(text, "/**")
		},
		func(text string) string {
			if strings.HasPrefix(text, "///") {
				return cleanLineComment(text, 3)
			}
			return cleanDocBlockComment(text)
		},
		"attribute_item", "transparent_rejected",
	)
}

// cDocComment extracts an adjacent Doxygen-style C doc comment (/// or
// /** */); plain comments are not documentation.
func cDocComment(decl *sitter.Node, src []byte) string {
	return precedingDocComment(decl, src,
		func(text string) bool {
			if strings.HasPrefix(text, "////") || strings.HasPrefix(text, "/***") {
				return false
			}
			// Doxygen trailing-member markers document the PRECEDING
			// entity; they must not attach to the next declaration.
			if strings.HasPrefix(text, "///<") || strings.HasPrefix(text, "/**<") {
				return false
			}
			return strings.HasPrefix(text, "///") || strings.HasPrefix(text, "/**")
		},
		func(text string) string {
			if strings.HasPrefix(text, "///") {
				return cleanLineComment(text, 3)
			}
			return cleanDocBlockComment(text)
		},
	)
}

// jsDocComment extracts an adjacent JSDoc block comment (/** */).
// Comments starting with /*** or more stars are explicitly not JSDoc.
func jsDocComment(decl *sitter.Node, src []byte) string {
	return precedingDocComment(decl, src,
		func(text string) bool {
			return strings.HasPrefix(text, "/**") && !strings.HasPrefix(text, "/***")
		},
		cleanDocBlockComment,
	)
}

// pythonDocstring extracts a function docstring: the body's first
// statement must be a bare string literal. F-strings and bytes literals
// parse as string nodes but are not docstrings per PEP 257.
func pythonDocstring(body *sitter.Node, src []byte) string {
	if body == nil {
		return ""
	}
	for i := 0; i < int(body.ChildCount()); i++ {
		child := body.Child(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "comment", "line_comment", "block_comment", "newline":
			continue
		case "expression_statement":
			// A docstring is a single string expression; a tuple
			// ("doc", 1) or any other multi-child statement is not.
			var significant []*sitter.Node
			for j := 0; j < int(child.ChildCount()); j++ {
				sc := child.Child(j)
				if sc == nil {
					continue
				}
				switch sc.Type() {
				case "comment", "line_comment", "block_comment", "newline":
					continue
				}
				significant = append(significant, sc)
			}
			if len(significant) != 1 {
				return ""
			}
			switch significant[0].Type() {
			case "string", "concatenated_string", "parenthesized_expression":
				if doc, ok := pythonDocStringExpr(significant[0], src); ok {
					return cleanPythonString(doc)
				}
			}
		}
		return ""
	}
	return ""
}

// hasPythonDocPrefix reports whether a string literal's prefix makes it
// ineligible as a docstring: f/F (formatted) and bytes (b/B) literals.
// Raw (r), unicode (u), and unprefixed strings are valid docstrings.
func hasPythonDocPrefix(text string) bool {
	prefix := ""
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '"' || c == '\'' {
			break
		}
		prefix += string(c)
	}
	return strings.ContainsAny(prefix, "fFbB")
}

// pythonDocStringExpr extracts a docstring from an expression node: a bare
// string, an adjacent-literal concatenation, or either wrapped in
// parentheses. ok is false when the expression is not a plain string
// expression (calls, identifiers, arithmetic, and prefixed literals that
// are not docstrings).
func pythonDocStringExpr(node *sitter.Node, src []byte) (string, bool) {
	if node == nil {
		return "", false
	}
	switch node.Type() {
	case "string":
		if hasPythonDocPrefix(node.Content(src)) {
			return "", false
		}
		return stripPythonQuotes(node.Content(src)), true
	case "concatenated_string":
		var parts []string
		for k := 0; k < int(node.ChildCount()); k++ {
			part := node.Child(k)
			if part == nil || part.Type() != "string" {
				continue
			}
			if hasPythonDocPrefix(part.Content(src)) {
				return "", false
			}
			parts = append(parts, stripPythonQuotes(part.Content(src)))
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, ""), true
	case "parenthesized_expression":
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "(", ")", "comment", "line_comment", "block_comment":
				continue
			case "string", "concatenated_string", "parenthesized_expression":
				return pythonDocStringExpr(child, src)
			default:
				return "", false
			}
		}
		return "", false
	default:
		return "", false
	}
}

// stripPythonQuotes strips string prefixes (r, u, rb, fr, ...) and
// surrounding quotes (single, double, or triple), returning the interior.
// Non-raw literals have their escape sequences decoded (backslash-n,
// backslash-t, ...); raw string backslashes are left untouched.
func stripPythonQuotes(text string) string {
	text = strings.TrimSpace(text)
	// Normalize physical line endings before anything else: Python source
	// lines end with LF, CRLF, or CR, and a backslash before a physical
	// line ending is a continuation. Normalizing before decode keeps
	// explicit \r escapes (two characters) intact.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	raw := false
	// Strip the prefix letters before the opening quote.
	if quote := strings.IndexAny(text, `"'`); quote > 0 {
		prefix := text[:quote]
		if prefix != "" && strings.Trim(prefix, "rRbBuUfF") == "" {
			raw = strings.ContainsAny(prefix, "rR")
			text = text[quote:]
		}
	}
	for _, delim := range []string{`"""`, `'''`, `"`, `'`} {
		if len(text) >= 2*len(delim) && strings.HasPrefix(text, delim) && strings.HasSuffix(text, delim) {
			text = text[len(delim) : len(text)-len(delim)]
			break
		}
	}
	if !raw {
		text = decodePythonEscapes(text)
	}
	return text
}

// decodePythonEscapes decodes the escape sequences a non-raw Python
// string literal represents.
func decodePythonEscapes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != 92 || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte(10)
		case 't':
			b.WriteByte(9)
		case 'r':
			b.WriteByte(13)
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		case '0', '1', '2', '3', '4', '5', '6', '7':
			// Octal escape: up to three digits total.
			val := int(s[i] - '0')
			for k := 0; k < 2 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '7'; k++ {
				i++
				val = val*8 + int(s[i]-'0')
			}
			b.WriteRune(rune(val))
		case 'x':
			// Hex escape: exactly two hex digits (Python spec).
			val := 0
			digits := 0
			for digits < 2 && i+1 < len(s) && isHexDigit(s[i+1]) {
				i++
				val = val*16 + hexVal(s[i])
				digits++
			}
			if digits > 0 {
				b.WriteRune(rune(val))
			} else {
				b.WriteByte(92)
				b.WriteByte('x')
			}
		case 'u', 'U':
			// Unicode escape: exactly 4 (u) or 8 (U) hex digits.
			width := 4
			if s[i] == 'U' {
				width = 8
			}
			ok := i+width < len(s)
			val := 0
			if ok {
				for k := 1; k <= width; k++ {
					if !isHexDigit(s[i+k]) {
						ok = false
						break
					}
					val = val*16 + hexVal(s[i+k])
				}
			}
			if ok {
				b.WriteRune(rune(val))
				i += width
			} else {
				b.WriteByte(92)
				b.WriteByte(s[i])
			}
		case 'N':
			// Named Unicode escape: \N{NAME}. A small structural lookup
			// covers the common programmable names; unknown names keep
			// the escape as literal text.
			if i+1 < len(s) && s[i+1] == '{' {
				if end := strings.IndexByte(s[i+2:], '}'); end >= 0 {
					name := s[i+2 : i+2+end]
					if r, ok := unicodeNameRune(name); ok {
						b.WriteRune(r)
						// Land on the closing brace; the loop's i++ then
						// moves past it.
						i += 2 + end
						break
					}
				}
			}
			b.WriteByte(92)
			b.WriteByte(s[i])
		case 92:
			b.WriteByte(92)
		case 39:
			b.WriteByte(39)
		case '"':
			b.WriteByte('"')
		case 10:
			// Line continuation: swallow.
		default:
			b.WriteByte(92)
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// unicodeLstrip removes leading Unicode whitespace, matching Python's
// str.lstrip() semantics used by inspect.cleandoc for indentation
// measurement.
func unicodeLstrip(s string) string {
	for len(s) > 0 {
		r, size := decodeFirstRune(s)
		if !isUnicodeSpace(r) {
			return s
		}
		s = s[size:]
	}
	return s
}

func decodeFirstRune(s string) (rune, int) {
	for i, r := range s {
		_ = i
		return r, len(string(r))
	}
	return 0, 0
}

func isUnicodeSpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x85, 0xA0:
		return true
	}
	return false
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// unicodeNameRune resolves Unicode character names accepted by Python's
// \N{...} escapes. Latin letters and digits are derived structurally;
// the ASCII punctuation names are tabulated. Unlisted names keep the
// escape as literal text.
func unicodeNameRune(name string) (rune, bool) {
	upper := strings.ToUpper(name)
	if strings.HasPrefix(upper, "LATIN CAPITAL LETTER ") {
		tail := upper[len("LATIN CAPITAL LETTER "):]
		if len(tail) == 1 && tail[0] >= 'A' && tail[0] <= 'Z' {
			return rune(tail[0]), true
		}
	}
	if strings.HasPrefix(upper, "LATIN SMALL LETTER ") {
		tail := upper[len("LATIN SMALL LETTER "):]
		if len(tail) == 1 && tail[0] >= 'A' && tail[0] <= 'Z' {
			return rune(tail[0] - 'A' + 'a'), true
		}
	}
	if strings.HasPrefix(upper, "DIGIT ") {
		tail := upper[len("DIGIT "):]
		digits := map[string]rune{
			"ZERO": '0', "ONE": '1', "TWO": '2', "THREE": '3', "FOUR": '4',
			"FIVE": '5', "SIX": '6', "SEVEN": '7', "EIGHT": '8', "NINE": '9',
		}
		if r, ok := digits[tail]; ok {
			return r, true
		}
	}
	punct := map[string]rune{
		"SPACE": ' ', "EXCLAMATION MARK": '!', "QUOTATION MARK": '"',
		"NUMBER SIGN": '#', "DOLLAR SIGN": '$', "PERCENT SIGN": '%',
		"AMPERSAND": '&', "APOSTROPHE": '\'', "LEFT PARENTHESIS": '(',
		"RIGHT PARENTHESIS": ')', "ASTERISK": '*', "PLUS SIGN": '+',
		"COMMA": ',', "HYPHEN-MINUS": '-', "FULL STOP": '.',
		"SOLIDUS": '/', "COLON": ':', "SEMICOLON": ';',
		"LESS-THAN SIGN": '<', "EQUALS SIGN": '=', "GREATER-THAN SIGN": '>',
		"QUESTION MARK": '?', "COMMERCIAL AT": '@',
		"LEFT SQUARE BRACKET": '[', "REVERSE SOLIDUS": '\\',
		"RIGHT SQUARE BRACKET": ']', "CIRCUMFLEX ACCENT": '^',
		"LOW LINE": '_', "GRAVE ACCENT": '`',
		"LEFT CURLY BRACKET": '{', "VERTICAL LINE": '|',
		"RIGHT CURLY BRACKET": '}', "TILDE": '~',
	}
	if r, ok := punct[upper]; ok {
		return r, true
	}
	if r, ok := unicodeLatinNames[upper]; ok {
		return r, true
	}
	return 0, false
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return int(c-'A') + 10
	}
}

// cleanPythonString normalizes a docstring following the PEP 257
// algorithm (mirroring inspect.cleandoc): tabs are expanded, the margin
// is the minimum indentation of non-blank lines AFTER the first line
// (measured before any blank-line removal, so an indented summary under
// a leading newline participates), lines[1:] are dedented by that
// margin, the first line is left-stripped, and leading/trailing blank
// lines are dropped. Relative indentation is preserved for code
// examples.
func cleanPythonString(text string) string {
	text = expandTabs(text)
	lines := strings.Split(text, "\n")
	minIndent := -1
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(unicodeLstrip(line))
		if minIndent < 0 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}
	for i := range lines {
		if i == 0 {
			if strings.TrimSpace(lines[i]) != "" {
				lines[i] = strings.TrimLeft(lines[i], " \t")
			}
			continue
		}
		if strings.TrimSpace(lines[i]) == "" {
			lines[i] = ""
			continue
		}
		if len(lines[i]) >= minIndent {
			lines[i] = lines[i][minIndent:]
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// expandTabs replaces tabs with spaces at eight-column stops, per the
// PEP 257 docstring algorithm.
func expandTabs(s string) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			n := 8 - col%8
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		if r == '\n' || r == '\r' {
			col = 0
		} else {
			col++
		}
	}
	return b.String()
}
