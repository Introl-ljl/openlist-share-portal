package db

import (
	"path/filepath"
	"testing"

	"github.com/introl/openlist-ext-web/internal/model"
)

func TestInitMigratesSchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "ext-web.db")

	if err := Init(dbPath); err != nil {
		t.Fatal(err)
	}

	for _, table := range []interface{}{&model.ShareLink{}, &model.CollectionLink{}, &model.Submission{}} {
		if !DB.Migrator().HasTable(table) {
			t.Fatalf("expected table for %T", table)
		}
	}
}
