package search

import "time"

// Document 검색 결과 카드 렌더링 및 랭킹 산출에 필요한 문서 메타데이터
type Document struct {
	ID       int    `json:"id"`
	Lang     string `json:"lang"` // "ko" 또는 "en"
	Title    string `json:"title"`
	URL      string `json:"url"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
	Date     string `json:"date"`
	Length   int    `json:"length"` // 정제된 텍스트의 총 토큰 수
}

// SearchIndex dist/search/search-index.json 으로 직렬화되는 정적 역색인 스키마
type SearchIndex struct {
	Version      string           `json:"version"`
	GeneratedAt  string           `json:"generated_at"`
	TotalDocs    int              `json:"total_docs"`
	AvgDocLength float64          `json:"avg_doc_length"`
	Documents    []Document       `json:"documents"`
	Index        map[string][]int `json:"index"` // Token -> Document IDs (오름차순)
}

// NewSearchIndex 빈 검색 인덱스 구조체를 초기화합니다.
func NewSearchIndex() *SearchIndex {
	return &SearchIndex{
		Version:     "1.0.0",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Documents:   make([]Document, 0),
		Index:       make(map[string][]int),
	}
}
