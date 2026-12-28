package database

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSeedScriptNamesUsesNumericOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"002_second.sql", "001_first.sql", "README.md", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "003_directory.sql"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := seedScriptNames(dir)
	if err != nil {
		t.Fatalf("seedScriptNames() error = %v", err)
	}
	want := []string{"001_first.sql", "002_second.sql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("seedScriptNames() = %v, want %v", got, want)
	}
}

func TestSeedScriptNamesRejectsUnnumberedSQL(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seed.sql"), []byte("SELECT 1;"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := seedScriptNames(dir); err == nil {
		t.Fatal("seedScriptNames() accepted an unnumbered SQL file")
	}
}

func TestRepositoryBootstrapScriptsAreNumbered(t *testing.T) {
	scripts, err := seedScriptNames(filepath.Join("..", "..", "sql"))
	if err != nil {
		t.Fatalf("seedScriptNames(repo sql) error = %v", err)
	}
	if len(scripts) != 13 {
		t.Fatalf("repository SQL scripts = %d, want 13", len(scripts))
	}
	if scripts[0] != "001_day4_dev_seed.sql" || scripts[len(scripts)-1] != "013_user_reset_pwd_menu.sql" {
		t.Fatalf("unexpected bootstrap range: first=%s last=%s", scripts[0], scripts[len(scripts)-1])
	}
}
