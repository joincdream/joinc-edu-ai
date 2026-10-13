package search

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joincdream/joinc-ai.io/tools/site-cli/internal/model"
)

// Indexer 포스트 데이터를 파싱하여 역색인 JSON을 생성하는 컴파일러
type Indexer struct {
	baseURL string
}

// NewIndexer 새 인덱서 인스턴스를 생성합니다.
func NewIndexer(baseURL string) *Indexer {
	if baseURL == "" {
		baseURL = "/"
	}
	return &Indexer{baseURL: baseURL}
}

// CompilePosts 한국어 및 영문 포스트 목록을 통합 분석하여 SearchIndex를 구축합니다.
func (idx *Indexer) CompilePosts(koPosts []*model.Post, enPosts []*model.Post) (*SearchIndex, error) {
	searchIdx := NewSearchIndex()
	docID := 1
	totalTokens := 0

	// 토큰별 문서 ID 맵 (중복 방지를 위해 map[string]map[int]bool 사용)
	tokenDocMap := make(map[string]map[int]bool)

	addPost := func(p *model.Post, lang string) {
		// 드래프트 제외
		if p.Frontmatter.IsDraft() {
			return
		}

		// URL 생성
		url := fmt.Sprintf("/posts/%s/", p.Slug)
		if lang == "en" {
			url = fmt.Sprintf("/en/posts/%s/", p.Slug)
		}
		if idx.baseURL != "/" {
			base := strings.TrimSuffix(idx.baseURL, "/")
			url = base + url
		}

		// 요약 추출
		summary := p.Frontmatter.Summary
		if summary == "" {
			summary = p.Excerpt()
		}

		// 마크다운 본문 정제
		plainText := SanitizeMarkdown(p.RawContent)

		// 제목, 카테고리, 태그, 본문 결합하여 토큰화
		var textBuilder strings.Builder
		textBuilder.WriteString(p.Frontmatter.Title)
		textBuilder.WriteString(" ")
		textBuilder.WriteString(p.Frontmatter.Category)
		textBuilder.WriteString(" ")
		for _, tag := range p.Frontmatter.Tags {
			textBuilder.WriteString(tag)
			textBuilder.WriteString(" ")
		}
		textBuilder.WriteString(plainText)

		allText := textBuilder.String()
		tokens := Tokenize(allText)
		docLen := len(tokens)
		totalTokens += docLen

		doc := Document{
			ID:       docID,
			Lang:     lang,
			Title:    p.Frontmatter.Title,
			URL:      url,
			Category: p.Frontmatter.Category,
			Summary:  summary,
			Date:     p.Frontmatter.CreatedDate,
			Length:   docLen,
		}
		searchIdx.Documents = append(searchIdx.Documents, doc)

		// 역색인 맵에 등록
		for _, t := range tokens {
			if _, exists := tokenDocMap[t]; !exists {
				tokenDocMap[t] = make(map[int]bool)
			}
			tokenDocMap[t][docID] = true
		}

		docID++
	}

	// 1. 한국어 포스트 등록
	for _, p := range koPosts {
		addPost(p, "ko")
	}

	// 2. 영문 포스트 등록
	for _, p := range enPosts {
		addPost(p, "en")
	}

	totalDocs := len(searchIdx.Documents)
	searchIdx.TotalDocs = totalDocs
	if totalDocs > 0 {
		searchIdx.AvgDocLength = float64(totalTokens) / float64(totalDocs)
	}

	// 3. 토큰별 문서 ID 정렬 (오름차순 슬라이스로 변환)
	for token, docSet := range tokenDocMap {
		ids := make([]int, 0, len(docSet))
		for id := range docSet {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		searchIdx.Index[token] = ids
	}

	return searchIdx, nil
}

// SaveToFile 컴파일된 SearchIndex를 JSON 파일로 디스크에 저장합니다.
func (idx *Indexer) SaveToFile(searchIdx *SearchIndex, outputPath string) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("indexer: failed to create output directory %q: %w", dir, err)
	}

	data, err := json.Marshal(searchIdx)
	if err != nil {
		return fmt.Errorf("indexer: failed to marshal search index: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("indexer: failed to write index file to %q: %w", outputPath, err)
	}

	return nil
}
