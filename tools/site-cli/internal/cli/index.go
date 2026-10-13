package cli

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/joincdream/joinc-ai.io/tools/site-cli/internal/parser"
	"github.com/joincdream/joinc-ai.io/tools/site-cli/internal/search"
	"github.com/spf13/cobra"
)

var (
	indexOutputFile    string
	indexIncludeDrafts bool
	indexBaseURL       string
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Compile Markdown posts into static full-text search index JSON",
	Long:  "Scans posts directory and compiles CJK Bi-gram & English inverted index into dist/search/search-index.json.",
	RunE: func(cmd *cobra.Command, args []string) error {
		startTime := time.Now()

		if !cmd.Flags().Changed("base-url") && loadedConfig.BaseURL != "" {
			indexBaseURL = loadedConfig.BaseURL
		}

		// 1. 한국어 및 영문 포스트 스캔
		koPosts, err := parser.ScanPostsByLang(sourceDir, indexIncludeDrafts, "ko")
		if err != nil {
			return fmt.Errorf("failed to scan Korean posts from %q: %w", sourceDir, err)
		}
		enPosts, err := parser.ScanPostsByLang(sourceDir, indexIncludeDrafts, "en")
		if err != nil {
			return fmt.Errorf("failed to scan English posts from %q: %w", sourceDir, err)
		}

		// 2. 검색 역색인 컴파일
		indexer := search.NewIndexer(indexBaseURL)
		searchIdx, err := indexer.CompilePosts(koPosts, enPosts)
		if err != nil {
			return fmt.Errorf("failed to compile search index: %w", err)
		}

		// 3. 파일 저장
		if err := indexer.SaveToFile(searchIdx, indexOutputFile); err != nil {
			return fmt.Errorf("failed to save search index to %q: %w", indexOutputFile, err)
		}

		duration := time.Since(startTime)
		absPath, _ := filepath.Abs(indexOutputFile)

		fmt.Printf("\n[SUCCESS] Search index compiled successfully in %v\n", duration)
		fmt.Printf("├── Source:       %s\n", sourceDir)
		fmt.Printf("├── Total Docs:   %d (KO: %d, EN: %d)\n", searchIdx.TotalDocs, len(koPosts), len(enPosts))
		fmt.Printf("├── Avg Doc Len:  %.1f tokens\n", searchIdx.AvgDocLength)
		fmt.Printf("├── Total Tokens: %d\n", len(searchIdx.Index))
		fmt.Printf("└── Output File:  %s\n\n", absPath)

		return nil
	},
}

func init() {
	indexCmd.Flags().StringVarP(&indexOutputFile, "output", "o", "dist/search/search-index.json", "Output search index JSON path")
	indexCmd.Flags().BoolVar(&indexIncludeDrafts, "drafts", false, "Include draft posts in search index")
	indexCmd.Flags().StringVar(&indexBaseURL, "base-url", "/", "Base URL for post permalinks")
}
