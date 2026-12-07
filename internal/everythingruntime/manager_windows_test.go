//go:build windows

package everythingruntime

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestStartReportsMissingPortableRuntime(t *testing.T) {
	manager := New(filepath.Join(t.TempDir(), "Everything.exe"))
	err := manager.start(context.Background(), func() string { return "" })
	if !errors.Is(err, ErrRuntimeNotFound) {
		t.Fatalf("Start error = %v, want ErrRuntimeNotFound", err)
	}
}
