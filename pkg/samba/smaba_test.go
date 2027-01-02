package samba

import (
	"reflect"
	"testing"
)

// share names come from the remote server and are appended to /mnt/<host>/
func TestSafeShareNames(t *testing.T) {
	got := safeShareNames([]string{"media", "", ".", "..", "../x", "a/b", `a\b`, "/etc", "..hidden", "C$", "My Files"})
	want := []string{"media", "..hidden", "C$", "My Files"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
