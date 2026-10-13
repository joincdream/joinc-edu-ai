package search

import (
	"strings"
	"unicode"
)

// isCJK 유니코드 룬이 한글, 한자, 일본어 등 CJK 영역에 속하는지 판별합니다.
func isCJK(r rune) bool {
	// 한글 완성형 및 자모
	if (r >= 0xAC00 && r <= 0xD7AF) || (r >= 0x1100 && r <= 0x11FF) || (r >= 0x3130 && r <= 0x318F) {
		return true
	}
	// CJK 통합 한자
	if r >= 0x4E00 && r <= 0x9FFF {
		return true
	}
	// 히라가나 & 가타카나
	if (r >= 0x3040 && r <= 0x309F) || (r >= 0x30A0 && r <= 0x30FF) {
		return true
	}
	return false
}

// Tokenize 텍스트를 영문/숫자 단어 및 CJK Bi-gram(2글자 슬라이딩 윈도우)으로 분절합니다.
// 중복 토큰은 허용(TF 계산을 위해 순차 반환)하거나, 호출 측에서 토큰 빈도를 계산할 수 있도록 슬라이스로 반환합니다.
func Tokenize(text string) []string {
	if text == "" {
		return nil
	}

	lower := strings.ToLower(text)
	var tokens []string

	// 구두점 및 기호 기준으로 1차 공백 분절
	words := strings.FieldsFunc(lower, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})

	for _, word := range words {
		runes := []rune(word)
		if len(runes) == 0 {
			continue
		}

		var cjkCluster []rune
		var nonCjkCluster []rune

		flushNonCjk := func() {
			if len(nonCjkCluster) > 0 {
				token := string(nonCjkCluster)
				// 영문/숫자는 1글자 초과 시 토큰화 (단, 필요 시 1글자도 포함 가능)
				if len(token) >= 2 {
					tokens = append(tokens, token)
				}
				nonCjkCluster = nil
			}
		}

		flushCJK := func() {
			n := len(cjkCluster)
			if n == 0 {
				return
			}
			if n == 1 {
				tokens = append(tokens, string(cjkCluster))
			} else {
				// CJK Bi-gram (2글자 슬라이딩 윈도우)
				for i := 0; i < n-1; i++ {
					tokens = append(tokens, string(cjkCluster[i:i+2]))
				}
			}
			cjkCluster = nil
		}

		for _, r := range runes {
			if isCJK(r) {
				flushNonCjk()
				cjkCluster = append(cjkCluster, r)
			} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
				flushCJK()
				nonCjkCluster = append(nonCjkCluster, r)
			} else {
				flushNonCjk()
				flushCJK()
			}
		}

		flushNonCjk()
		flushCJK()
	}

	return tokens
}
