package search

import (
	"reflect"
	"testing"
)

func TestSanitizeMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "HTML tags and code blocks removal",
			input:    "# Hello World\n```go\nfunc main() {}\n```\n<p>Some paragraph</p>",
			expected: "Hello World Some paragraph",
		},
		{
			name:     "KaTeX math equations removal",
			input:    "Formula: $E = mc^2$ and block:\n$$\n\\sum_{i=1}^n x_i\n$$\nDone.",
			expected: "Formula: and block: Done.",
		},
		{
			name:     "Markdown links and images formatting",
			input:    "Check [this link](https://example.com) and ![diagram](https://example.com/img.png).",
			expected: "Check this link and diagram.",
		},
		{
			name:     "Bold and list markers",
			input:    "- Item 1: **Important** text\n* Item 2: *italics*",
			expected: "Item 1: Important text Item 2: italics",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := SanitizeMarkdown(tc.input)
			if actual != tc.expected {
				t.Errorf("SanitizeMarkdown() = %q, want %q", actual, tc.expected)
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "English lowercase tokens",
			input:    "Full-Text Search Engine",
			expected: []string{"full", "text", "search", "engine"},
		},
		{
			name:     "Korean bi-gram tokenization",
			input:    "에이전트 자율성",
			expected: []string{"에이", "이전", "전트", "자율", "율성"},
		},
		{
			name:     "Mixed Korean and English",
			input:    "Go 언어로 작성된 WASM",
			expected: []string{"go", "언어", "어로", "작성", "성된", "wasm"},
		},
		{
			name:     "Single CJK character",
			input:    "글 작성",
			expected: []string{"글", "작성"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := Tokenize(tc.input)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Tokenize(%q) = %v, want %v", tc.input, actual, tc.expected)
			}
		})
	}
}
