package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IceWhaleTech/CasaOS/service/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Shares that already exist are rewritten by UpdateConfigFile, which also runs at service start.
func TestUpdateConfigFileNeedsASambaAccount(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "x.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(model.SharesDBModel{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&model.SharesDBModel{Path: "/DATA/Media", Name: "Media", Anonymous: true})

	old := sambaShareConf
	sambaShareConf = filepath.Join(t.TempDir(), "smb.casa.conf")
	defer func() { sambaShareConf = old }()
	os.WriteFile(sambaShareConf, []byte("[Media]\npublic = Yes\nguest ok = Yes\n"), 0o644)

	NewSharesService(db).UpdateConfigFile()

	got, err := os.ReadFile(sambaShareConf)
	if err != nil {
		t.Fatal(err)
	}
	want := `
[Media]
comment = CasaOS share Media
path = /DATA/Media
browseable = Yes
read only = No
guest ok = No
create mask = 0777
directory mask = 0777
force user = root

`
	if string(got) != want {
		t.Fatalf("got:\n%s", got)
	}
	// "public" is Samba's synonym for "guest ok"
	if strings.Contains(string(got), "public") {
		t.Fatal("public set")
	}
}
