package sqlite

import (
	"os"
	"testing"
)

func TestGetDbIsPrivate(t *testing.T) {
	gdb = nil
	dir := t.TempDir() + "/db"
	os.Mkdir(dir, 0o700)
	os.Chmod(dir, 0o777)
	os.WriteFile(dir+"/casaOS.db", nil, 0o600)
	os.Chmod(dir+"/casaOS.db", 0o644)

	GetDb(dir)

	for path, want := range map[string]os.FileMode{dir: 0o700, dir + "/casaOS.db": 0o600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, want %o (%v)", path, info.Mode(), want, err)
		}
	}
}
