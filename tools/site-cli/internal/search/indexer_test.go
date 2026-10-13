package search

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/joincdream/joinc-ai.io/tools/site-cli/internal/model"
)

func TestIndexer_CompilePosts(t *testing.T) {
	koPosts := []*model.Post{
		{
			Slug: "ai-coding-agents",
			Frontmatter: model.Frontmatter{
				Title:       "코딩 에이전트의 자율성",
				Category:    "AI",
				CreatedDate: "2026-09-26",
				Summary:     "에이전트 자율성에 대한 분석",
			},
			RawContent: "에이전트 하네스와 평가 프레임워크를 다룹니다.",
		},
		{
			Slug: "draft-post",
			Frontmatter: model.Frontmatter{
				Title:       "드래프트 글",
				Category:    "Draft",
				CreatedDate: "2026-09-27",
				Status:      "draft",
			},
			RawContent: "이 글은 색인되지 않아야 합니다.",
		},
	}

	enPosts := []*model.Post{
		{
			Slug: "ai-coding-agents",
			Frontmatter: model.Frontmatter{
				Title:       "Autonomy of Coding Agents",
				Category:    "AI",
				CreatedDate: "2026-09-26",
				Summary:     "Analysis of agent autonomy",
			},
			RawContent: "Covers agent harnesses and evaluation benchmarks.",
		},
	}

	indexer := NewIndexer("/")
	idx, err := indexer.CompilePosts(koPosts, enPosts)
	if err != nil {
		t.Fatalf("CompilePosts failed: %v", err)
	}

	// 1. 드래프트 제외 후 총 문서 수 2개 검증
	if idx.TotalDocs != 2 {
		t.Errorf("expected TotalDocs = 2, got %d", idx.TotalDocs)
	}

	// 2. 문서 메타데이터 및 lang 검증
	if len(idx.Documents) != 2 {
		t.Fatalf("expected 2 documents, got %d", len(idx.Documents))
	}
	if idx.Documents[0].Lang != "ko" || idx.Documents[0].URL != "/posts/ai-coding-agents/" {
		t.Errorf("invalid doc[0]: %+v", idx.Documents[0])
	}
	if idx.Documents[1].Lang != "en" || idx.Documents[1].URL != "/en/posts/ai-coding-agents/" {
		t.Errorf("invalid doc[1]: %+v", idx.Documents[1])
	}

	// 3. 한글 Bi-gram 토큰 역색인 확인 ("자율" -> doc ID 1)
	if docIDs, ok := idx.Index["자율"]; !ok || len(docIDs) == 0 || docIDs[0] != 1 {
		t.Errorf("expected token '자율' to map to [1], got %v", docIDs)
	}

	// 4. 영문 토큰 역색인 확인 ("autonomy" -> doc ID 2)
	if docIDs, ok := idx.Index["autonomy"]; !ok || len(docIDs) == 0 || docIDs[0] != 2 {
		t.Errorf("expected token 'autonomy' to map to [2], got %v", docIDs)
	}

	// 5. SaveToFile 검증
	tmpDir, err := os.MkdirTemp("", "search_index_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	outPath := filepath.Join(tmpDir, "search-index.json")
	if err := indexer.SaveToFile(idx, outPath); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}

	var loaded SearchIndex
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("failed to unmarshal saved file: %v", err)
	}

	if loaded.TotalDocs != 2 || len(loaded.Documents) != 2 {
		t.Errorf("loaded index mismatch: totalDocs=%d", loaded.TotalDocs)
	}
}
