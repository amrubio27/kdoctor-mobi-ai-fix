package rules

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// stripComments replaces Kotlin line and block comments with spaces while
// preserving line breaks, byte offsets, and string literals.
func stripComments(content string) string {
	return stripKotlin(content, false)
}

// stripCommentsAndStrings replaces comments, string literals, and char literals
// with spaces while preserving line breaks and byte offsets.
func stripCommentsAndStrings(content string) string {
	return stripKotlin(content, true)
}

// stripKotlin scans Kotlin source once and blanks comments (and optionally
// strings/char literals) with spaces so indices stay aligned with the original.
func stripKotlin(content string, stripStrings bool) string {
	src := []byte(content)
	n := len(src)
	out := make([]byte, n)
	copy(out, src)

	blank := func(i int) {
		if src[i] != '\n' && src[i] != '\r' {
			out[i] = ' '
		}
	}

	i := 0
	for i < n {
		// Block comment /* ... */
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			for i < n {
				if i+1 < n && src[i] == '*' && src[i+1] == '/' {
					out[i], out[i+1] = ' ', ' '
					i += 2
					break
				}
				blank(i)
				i++
			}
			continue
		}

		// Line comment // ...
		if i+1 < n && src[i] == '/' && src[i+1] == '/' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			for i < n && src[i] != '\n' && src[i] != '\r' {
				out[i] = ' '
				i++
			}
			continue
		}

		// Triple-quoted raw string """ ... """
		if i+2 < n && src[i] == '"' && src[i+1] == '"' && src[i+2] == '"' {
			if stripStrings {
				out[i], out[i+1], out[i+2] = ' ', ' ', ' '
			}
			i += 3
			for i < n {
				if i+2 < n && src[i] == '"' && src[i+1] == '"' && src[i+2] == '"' {
					if stripStrings {
						out[i], out[i+1], out[i+2] = ' ', ' ', ' '
					}
					i += 3
					break
				}
				if stripStrings {
					blank(i)
				}
				i++
			}
			continue
		}

		// Regular string "..."
		if src[i] == '"' {
			if stripStrings {
				out[i] = ' '
			}
			i++
			for i < n {
				if src[i] == '\\' && i+1 < n {
					if stripStrings {
						blank(i)
						blank(i + 1)
					}
					i += 2
					continue
				}
				if src[i] == '"' {
					if stripStrings {
						out[i] = ' '
					}
					i++
					break
				}
				if stripStrings {
					blank(i)
				}
				i++
			}
			continue
		}

		// Char literal '...'
		if stripStrings && src[i] == '\'' {
			out[i] = ' '
			i++
			for i < n {
				if src[i] == '\\' && i+1 < n {
					blank(i)
					blank(i + 1)
					i += 2
					continue
				}
				if src[i] == '\'' {
					out[i] = ' '
					i++
					break
				}
				blank(i)
				i++
			}
			continue
		}

		i++
	}
	return string(out)
}

// extractArguments returns the text inside the balanced (...) immediately
// following startIdx (allowing spaces/tabs), and the index of the closing ')'.
func extractArguments(content string, startIdx int) (string, int) {
	n := len(content)
	if startIdx >= n {
		return "", -1
	}

	openParenIdx := -1
	for i := startIdx; i < n; i++ {
		if content[i] == '(' {
			openParenIdx = i
			break
		}
		if content[i] != ' ' && content[i] != '\t' {
			return "", -1
		}
	}
	if openParenIdx == -1 {
		return "", -1
	}

	parenCount, braceCount, bracketCount := 0, 0, 0
	inString, inTripleString := false, false

	for i := openParenIdx; i < n; i++ {
		r := content[i]
		if inTripleString {
			if r == '"' && i+2 < n && content[i+1] == '"' && content[i+2] == '"' {
				inTripleString = false
				i += 2
			}
			continue
		}
		if inString {
			if r == '\\' && i+1 < n {
				i++
				continue
			}
			if r == '"' {
				inString = false
			}
			continue
		}
		if r == '"' {
			if i+2 < n && content[i+1] == '"' && content[i+2] == '"' {
				inTripleString = true
				i += 2
			} else {
				inString = true
			}
			continue
		}

		switch r {
		case '(':
			parenCount++
		case ')':
			parenCount--
			if parenCount == 0 && braceCount == 0 && bracketCount == 0 {
				return content[openParenIdx+1 : i], i
			}
		case '{':
			braceCount++
		case '}':
			braceCount--
		case '[':
			bracketCount++
		case ']':
			bracketCount--
		}
	}
	return "", -1
}

// extractBlockBody returns the text inside the balanced {...} starting at
// or after startIdx, along with the index of the closing '}'.
func extractBlockBody(content string, startIdx int) (string, int) {
	openIdx := strings.IndexByte(content[startIdx:], '{')
	if openIdx == -1 {
		return "", -1
	}
	startBrace := startIdx + openIdx
	depth := 0
	for i := startBrace; i < len(content); i++ {
		switch content[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return content[startBrace+1 : i], i
			}
		}
	}
	return "", -1
}

// lineIndex provides O(log L) byte-offset-to-(line, col) lookups.
type lineIndex struct {
	content string
	offsets []int // byte offset where each 1-based line begins
}

func newLineIndex(content string) *lineIndex {
	offsets := make([]int, 1, 64)
	offsets[0] = 0
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return &lineIndex{content: content, offsets: offsets}
}

func (li *lineIndex) pos(byteIndex int) (int, int) {
	if byteIndex < 0 {
		byteIndex = 0
	}
	if byteIndex > len(li.content) {
		byteIndex = len(li.content)
	}
	// Largest index k with offsets[k] <= byteIndex.
	lineIdx := sort.Search(len(li.offsets), func(i int) bool {
		return li.offsets[i] > byteIndex
	}) - 1
	if lineIdx < 0 {
		lineIdx = 0
	}
	lineStart := li.offsets[lineIdx]
	col := 1
	for i := lineStart; i < byteIndex; {
		r, size := utf8.DecodeRuneInString(li.content[i:])
		if r != '\r' {
			col++
		}
		i += size
	}
	return lineIdx + 1, col
}

// getLineAndCol returns 1-based line and column of byteIndex.
func getLineAndCol(content string, byteIndex int) (int, int) {
	return newLineIndex(content).pos(byteIndex)
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// containsWord checks whether word appears in content delimited by non-word runes,
// without compiling a regex per call.
func containsWord(content, word string) bool {
	if word == "" {
		return false
	}
	offset := 0
	for {
		idx := strings.Index(content[offset:], word)
		if idx == -1 {
			return false
		}
		abs := offset + idx
		end := abs + len(word)
		leftOK := true
		if abs > 0 {
			r, _ := utf8.DecodeLastRuneInString(content[:abs])
			leftOK = !isWordRune(r)
		}
		rightOK := true
		if end < len(content) {
			r, _ := utf8.DecodeRuneInString(content[end:])
			rightOK = !isWordRune(r)
		}
		if leftOK && rightOK {
			return true
		}
		offset = abs + 1
	}
}
