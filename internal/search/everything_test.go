package search

import (
	"fmt"
	"os"
	"testing"
)

func requireEverythingIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("NEWWIND_TEST_EVERYTHING") != "1" {
		t.Skip("requires a running Everything instance; set NEWWIND_TEST_EVERYTHING=1 to enable")
	}
}

func TestEverythingSearch(t *testing.T) {
	requireEverythingIntegration(t)
	client := NewEverythingService(10)

	// 测试搜索一个常见的关键字，例如 ".go" 或某个文件夹名
	results, err := client.Search(".go")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	fmt.Printf("Found %d results:\n", len(results))
	for idx, result := range results {
		itemType := "File"
		if result.IsFolder {
			itemType = "Folder"
		}
		fmt.Printf("[%d] [%s] %s (Size: %d bytes, Modified: %v)\n",
			idx, itemType, result.FullPath, result.Size, result.ModifiedTime)
	}
}
