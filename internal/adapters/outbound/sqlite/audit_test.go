package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAudit_SaveCall(t *testing.T) {
	dsn := "file:" + filepath.Join(t.TempDir(), "audit.db")
	audit, err := New(dsn)
	if err != nil {
		t.Fatalf("new audit: %v", err)
	}
	defer audit.Close()

	if err := audit.SaveCall(context.Background(), "PatternLabService", "RunBuilder", map[string]string{"input": "x"}, map[string]string{"ok": "1"}); err != nil {
		t.Fatalf("save call: %v", err)
	}
}
