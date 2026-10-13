package search

import (
	"regexp"
	"strings"
)

var (
	// KaTeX 디스플레이 수식 ($$...$$) 및 인라인 수식 ($...$)
	reMathBlock  = regexp.MustCompile(`(?s)\$\$.*?\$\$`)
	reMathInline = regexp.MustCompile(`\$[^\$\n]+\$`)

	// 코드 블록 (```...```) 및 인라인 코드 (`...`)
	reCodeBlock  = regexp.MustCompile("(?s)```.*?```")
	reInlineCode = regexp.MustCompile("`[^`\n]+`")

	// HTML 태그 (<tag> ... </tag> or <tag/>)
	reHTMLTag = regexp.MustCompile(`<[^>]+>`)

	// 마크다운 이미지 ![alt](url) -> alt 텍스트 보존 또는 제거 (검색 편의를 위해 alt 유지)
	reMarkdownImage = regexp.MustCompile(`!\[([^\]]*)\]\([^\)]+\)`)

	// 마크다운 링크 [text](url) -> text 보존
	reMarkdownLink = regexp.MustCompile(`\[([^\]]+)\]\([^\)]+\)`)

	// 마크다운 헤딩 기호 (#, ##, 등)
	reMarkdownHeading = regexp.MustCompile(`(?m)^#{1,6}\s+`)

	// 마크다운 블록쿼트 (>), 목록 기호 (*, -, +, 1.)
	reMarkdownListOrQuote = regexp.MustCompile(`(?m)^(\s*[-*+]\s+|\s*\d+\.\s+|\s*>\s*)`)

	// 볼드/이탤릭 기호 (**text**, *text*, __text__, _text_)
	reBoldItalic = regexp.MustCompile(`[*_]{1,3}([^*_]+)[*_]{1,3}`)

	// 연속된 공백 및 줄바꿈 정규화
	reWhitespace = regexp.MustCompile(`\s+`)
)

// SanitizeMarkdown 마크다운 원문에서 문법 기호, 코드 블록, HTML, 수식 등을 제거하고
// 검색 역색인에 적합한 순수 평문 텍스트만 추출합니다.
func SanitizeMarkdown(content string) string {
	if content == "" {
		return ""
	}

	// 1. 수식 블록 및 인라인 수식 제거
	text := reMathBlock.ReplaceAllString(content, " ")
	text = reMathInline.ReplaceAllString(text, " ")

	// 2. 코드 블록 제거 (코드 내 키워드 오염 방지) 및 인라인 코드 기호 정제
	text = reCodeBlock.ReplaceAllString(text, " ")
	text = reInlineCode.ReplaceAllString(text, " ")

	// 3. HTML 태그 제거
	text = reHTMLTag.ReplaceAllString(text, " ")

	// 4. 이미지 태그는 alt 텍스트로 치환
	text = reMarkdownImage.ReplaceAllString(text, "$1")

	// 5. 링크는 링크 텍스트로 치환
	text = reMarkdownLink.ReplaceAllString(text, "$1")

	// 6. 헤딩, 리스트, 블록인용 기호 제거
	text = reMarkdownHeading.ReplaceAllString(text, " ")
	text = reMarkdownListOrQuote.ReplaceAllString(text, " ")

	// 7. 볼드/이탤릭 서식 제거
	text = reBoldItalic.ReplaceAllString(text, "$1")

	// 8. 공백 정규화
	text = reWhitespace.ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}
