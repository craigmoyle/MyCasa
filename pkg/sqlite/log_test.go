package sqlite

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	model2 "github.com/IceWhaleTech/CasaOS/service/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// gorm logs failed and slow statements; their values include the SMB password.
func TestSQLLogHasNoValues(t *testing.T) {
	out := &bytes.Buffer{}
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/t.db"), gormConfig(out))
	if err != nil {
		t.Fatal(err)
	}
	// no table: the insert fails and is logged
	db.Create(&model2.ConnectionsDBModel{Username: "u", Password: "S3CR3T"})
	if !strings.Contains(out.String(), "INSERT INTO") || strings.Contains(out.String(), "S3CR3T") {
		t.Fatalf("log: %s", out.String())
	}
}

// a connection that ends up in a structured log must not carry its password.
func TestConnectionJSONHasNoPassword(t *testing.T) {
	b, err := json.Marshal(model2.ConnectionsDBModel{Password: "S3CR3T"})
	if err != nil || strings.Contains(string(b), "S3CR3T") {
		t.Fatalf("%v: %s", err, b)
	}
}
