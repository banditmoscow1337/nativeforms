package widgets

import (
	"errors"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CodeStyle names the foreground style of a source range. CodePlain uses the
// current theme's text color; CodeEditor.Palette can override any style.
type CodeStyle uint8

const (
	// CodePlain renders text with the default theme foreground color.
	CodePlain CodeStyle = iota
	// CodeKeyword styles language keywords and modifiers.
	CodeKeyword
	// CodeComment styles line and block comments.
	CodeComment
	// CodeString styles string and rune literals.
	CodeString
	// CodeNumber styles numeric and boolean literals.
	CodeNumber
	// CodeType styles type, interface, struct, and namespace names.
	CodeType
	// CodeFunction styles function and method identifiers.
	CodeFunction
	// CodeVariable styles variable and field identifiers.
	CodeVariable
)

// StyledRange uses absolute UTF-8 byte offsets in the editor's Document.
type StyledRange struct {
	Start, End int
	Style      CodeStyle
}

// ErrStaleCodeStyle is returned when supplied syntax styles target an older document version.
var ErrStaleCodeStyle = errors.New("nativeforms: styles refer to an older document version")

// ErrInvalidCodeStyle is returned when syntax style or semantic token ranges are invalid.
var ErrInvalidCodeStyle = errors.New("nativeforms: invalid style or semantic token range")

// LexState is a per-line carry state passed between consecutive lines by a
// SyntaxLexer. Zero (LexStateNormal) is the initial state at line 0.
type LexState uint8

const (
	// LexStateNormal is the default per-line lexer carry state.
	LexStateNormal LexState = iota
	// LexStateBlockComment indicates a multi-line block comment continues across the line boundary.
	LexStateBlockComment
	// LexStateRawString indicates a multi-line raw string or fenced block continues across the line boundary.
	LexStateRawString
)

// SyntaxLexer tokenizes source lines for CodeEditor syntax highlighting.
// State is a per-line carry state (LexStateNormal == 0 on line 0).
type SyntaxLexer interface {
	AdvanceState(line string, state LexState) LexState
	LexLine(line string, state LexState, dst []StyledRange) (spans []StyledRange, nextState LexState)
}

type goSyntaxLexer struct{}

func (goSyntaxLexer) AdvanceState(line string, state LexState) LexState {
	return advanceGoLexState(line, state)
}

func (goSyntaxLexer) LexLine(line string, state LexState, dst []StyledRange) ([]StyledRange, LexState) {
	return scanGoLineInto(line, state, true, dst)
}

type plainTextSyntaxLexer struct{}

func (plainTextSyntaxLexer) AdvanceState(_ string, _ LexState) LexState { return LexStateNormal }
func (plainTextSyntaxLexer) LexLine(_ string, _ LexState, dst []StyledRange) ([]StyledRange, LexState) {
	return dst[:0], LexStateNormal
}

type goModSyntaxLexer struct{}

func (goModSyntaxLexer) AdvanceState(_ string, _ LexState) LexState { return LexStateNormal }
func (goModSyntaxLexer) LexLine(line string, _ LexState, dst []StyledRange) ([]StyledRange, LexState) {
	spans := dst[:0]
	appendStyle := func(start, end int, style CodeStyle) {
		if start < end && style != CodePlain {
			spans = append(spans, StyledRange{Start: start, End: end, Style: style})
		}
	}
	for at := 0; at < len(line); {
		if line[at] == ' ' || line[at] == '\t' || line[at] == '\r' || line[at] == '(' || line[at] == ')' {
			at++
			continue
		}
		if at+1 < len(line) && line[at] == '/' && line[at+1] == '/' {
			appendStyle(at, len(line), CodeComment)
			break
		}
		if line[at] == '"' || line[at] == '`' {
			q := line[at]
			start := at
			at++
			for at < len(line) && line[at] != q {
				if line[at] == '\\' && q == '"' {
					at = min(len(line), at+2)
					continue
				}
				at++
			}
			if at < len(line) {
				at++
			}
			appendStyle(start, at, CodeString)
			continue
		}
		start := at
		for at < len(line) && line[at] != ' ' && line[at] != '\t' && line[at] != '\r' && line[at] != '(' && line[at] != ')' {
			if at+1 < len(line) && line[at] == '/' && line[at+1] == '/' {
				break
			}
			at++
		}
		word := line[start:at]
		switch word {
		case "module", "go", "toolchain", "require", "replace", "exclude", "retract", "use", "=>":
			appendStyle(start, at, CodeKeyword)
		default:
			if len(word) > 0 && (word[0] == 'v' || (word[0] >= '0' && word[0] <= '9')) && strings.ContainsAny(word, "0123456789.") {
				appendStyle(start, at, CodeNumber)
			} else if strings.Contains(word, "/") || strings.Contains(word, ".") {
				appendStyle(start, at, CodeType)
			}
		}
	}
	return spans, LexStateNormal
}

type configSyntaxLexer struct{}

func (configSyntaxLexer) AdvanceState(_ string, _ LexState) LexState { return LexStateNormal }
func (configSyntaxLexer) LexLine(line string, _ LexState, dst []StyledRange) ([]StyledRange, LexState) {
	spans := dst[:0]
	appendStyle := func(start, end int, style CodeStyle) {
		if start < end && style != CodePlain {
			spans = append(spans, StyledRange{Start: start, End: end, Style: style})
		}
	}
	trimmedStart := skipSpaces(line, 0)
	if trimmedStart < len(line) && line[trimmedStart] == '[' {
		closeIdx := strings.IndexByte(line[trimmedStart:], ']')
		if closeIdx > 0 {
			appendStyle(trimmedStart, trimmedStart+closeIdx+1, CodeType)
			return spans, LexStateNormal
		}
	}
	for at := 0; at < len(line); {
		b := line[at]
		if b == ' ' || b == '\t' || b == '\r' {
			at++
			continue
		}
		if b == '#' || (at+1 < len(line) && ((b == '/' && line[at+1] == '/') || (b == '-' && line[at+1] == '-'))) {
			appendStyle(at, len(line), CodeComment)
			break
		}
		if b == '"' || b == '\'' {
			start := at
			quote := b
			at++
			for at < len(line) {
				if line[at] == '\\' {
					at = min(len(line), at+2)
					continue
				}
				at++
				if line[at-1] == quote {
					break
				}
			}
			after := skipSpaces(line, at)
			if after < len(line) && line[after] == ':' {
				appendStyle(start, at, CodeVariable)
			} else {
				appendStyle(start, at, CodeString)
			}
			continue
		}
		r, sz := utf8.DecodeRuneInString(line[at:])
		if unicode.IsLetter(r) || r == '_' || r == '$' || r == '-' {
			start := at
			at += sz
			for at < len(line) {
				nr, nsz := utf8.DecodeRuneInString(line[at:])
				if !unicode.IsLetter(nr) && !unicode.IsDigit(nr) && nr != '_' && nr != '-' && nr != '.' {
					break
				}
				at += nsz
			}
			word := line[start:at]
			after := skipSpaces(line, at)
			if after < len(line) && (line[after] == ':' || line[after] == '=') {
				appendStyle(start, at, CodeVariable)
			} else if word == "true" || word == "false" || word == "null" || word == "nil" || word == "yes" || word == "no" {
				appendStyle(start, at, CodeNumber)
			} else if isAllCapsConstant(word) {
				appendStyle(start, at, CodeKeyword)
			}
			continue
		}
		if unicode.IsDigit(r) {
			start := at
			at += sz
			for at < len(line) {
				nr, nsz := utf8.DecodeRuneInString(line[at:])
				if !unicode.IsDigit(nr) && !unicode.IsLetter(nr) && nr != '.' && nr != '_' && nr != '-' {
					break
				}
				at += nsz
			}
			appendStyle(start, at, CodeNumber)
			continue
		}
		at += sz
	}
	return spans, LexStateNormal
}

type markdownSyntaxLexer struct{}

func (markdownSyntaxLexer) AdvanceState(line string, state LexState) LexState {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "```") {
		if state == LexStateRawString {
			return LexStateNormal
		}
		return LexStateRawString
	}
	return state
}

func (markdownSyntaxLexer) LexLine(line string, state LexState, dst []StyledRange) ([]StyledRange, LexState) {
	spans := dst[:0]
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "```") {
		if len(line) > 0 {
			spans = append(spans, StyledRange{Start: 0, End: len(line), Style: CodeComment})
		}
		if state == LexStateRawString {
			return spans, LexStateNormal
		}
		return spans, LexStateRawString
	}
	if state == LexStateRawString {
		if len(line) > 0 {
			spans = append(spans, StyledRange{Start: 0, End: len(line), Style: CodeString})
		}
		return spans, LexStateRawString
	}
	first := skipSpaces(line, 0)
	if first < len(line) && line[first] == '#' {
		spans = append(spans, StyledRange{Start: first, End: len(line), Style: CodeKeyword})
		return spans, LexStateNormal
	}
	if first < len(line) && line[first] == '>' {
		spans = append(spans, StyledRange{Start: first, End: len(line), Style: CodeComment})
		return spans, LexStateNormal
	}
	for at := 0; at < len(line); {
		if line[at] == '`' {
			start := at
			at++
			for at < len(line) && line[at] != '`' {
				at++
			}
			if at < len(line) {
				at++
			}
			spans = append(spans, StyledRange{Start: start, End: at, Style: CodeString})
			continue
		}
		if line[at] == '[' {
			closeBracket := strings.IndexByte(line[at:], ']')
			if closeBracket > 0 {
				spans = append(spans, StyledRange{Start: at, End: at + closeBracket + 1, Style: CodeType})
				at += closeBracket + 1
				continue
			}
		}
		at++
	}
	return spans, LexStateNormal
}

var (
	defaultGoSyntaxLexer    SyntaxLexer = goSyntaxLexer{}
	defaultGoModSyntaxLexer SyntaxLexer = goModSyntaxLexer{}
	defaultConfigLexer      SyntaxLexer = configSyntaxLexer{}
	defaultMarkdownLexer    SyntaxLexer = markdownSyntaxLexer{}
	defaultPlainTextLexer   SyntaxLexer = plainTextSyntaxLexer{}
)

// GoSyntaxLexer returns the built-in Go syntax lexer.
func GoSyntaxLexer() SyntaxLexer { return defaultGoSyntaxLexer }

// GoModSyntaxLexer returns a syntax lexer for go.mod, go.sum, and go.work files.
func GoModSyntaxLexer() SyntaxLexer { return defaultGoModSyntaxLexer }

// ConfigSyntaxLexer returns a syntax lexer for JSON, YAML, TOML, shell, SQL, and config files.
func ConfigSyntaxLexer() SyntaxLexer { return defaultConfigLexer }

// MarkdownSyntaxLexer returns a syntax lexer for Markdown (.md) documents.
func MarkdownSyntaxLexer() SyntaxLexer { return defaultMarkdownLexer }

// PlainTextSyntaxLexer returns a no-op lexer that renders plain text without keyword coloring.
func PlainTextSyntaxLexer() SyntaxLexer { return defaultPlainTextLexer }

// LexerForFilename selects an appropriate built-in SyntaxLexer for filename.
func LexerForFilename(filename string) SyntaxLexer {
	base := filepath.Base(filename)
	if strings.HasSuffix(base, ".go") {
		return defaultGoSyntaxLexer
	}
	switch base {
	case "go.mod", "go.sum", "go.work":
		return defaultGoModSyntaxLexer
	case "Makefile", "Dockerfile", ".gitignore":
		return defaultConfigLexer
	}
	switch strings.ToLower(filepath.Ext(base)) {
	case ".md", ".markdown":
		return defaultMarkdownLexer
	case ".json", ".yaml", ".yml", ".toml", ".sh", ".sql", ".proto", ".ini", ".env":
		return defaultConfigLexer
	case ".txt", ".log":
		return defaultPlainTextLexer
	default:
		return defaultGoSyntaxLexer
	}
}
