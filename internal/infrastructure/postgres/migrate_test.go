package postgres

import (
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"
)

func TestUpMigrationNames(t *testing.T) {
	fsys := fstest.MapFS{
		"000002_second.up.sql":    {},
		"000001_first.up.sql":     {},
		"09_13_delta.up.sql":      {},
		"legacy_without_up.sql":   {},
		"000001_first.down.sql":   {},
		"README.md":               {},
		"nested/migration.up.sql": {},
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir error: %v", err)
	}
	got := UpMigrationNames(entries)
	want := []string{"000001_first.up.sql", "000002_second.up.sql", "09_13_delta.up.sql", "legacy_without_up.sql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UpMigrationNames = %v, want %v", got, want)
	}
}

func TestPendingMigrationNames(t *testing.T) {
	all := []string{"000001_first.up.sql", "000002_second.up.sql"}
	applied := map[string]struct{}{"000001_first.up.sql": {}}
	got := PendingMigrationNames(all, applied)
	if !reflect.DeepEqual(got, []string{"000002_second.up.sql"}) {
		t.Fatalf("PendingMigrationNames = %v", got)
	}
}
