package file

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadEnvFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "os-release")
	if err := os.WriteFile(p, []byte("# c\n\nID=debian\nPRETTY_NAME=\"Debian \\\"x\\\"\"\nbad\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readEnvFile(p)
	if err != nil || len(got) != 2 || got["ID"] != "debian" || got["PRETTY_NAME"] != `Debian "x"` {
		t.Fatalf("%q, err %v", got, err)
	}
}
