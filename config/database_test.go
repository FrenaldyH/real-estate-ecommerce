package config

import (
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestQueryLogHidesValues(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	var out strings.Builder
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: queryLogger(&out)})
	if err != nil {
		t.Fatal(err)
	}
	db.Exec("SELECT * FROM no_such_table WHERE nik = ?", "3578999988887777")
	if !strings.Contains(out.String(), "no_such_table") {
		t.Fatal("failing queries must still be logged")
	}
	if strings.Contains(out.String(), "3578999988887777") {
		t.Error("the log contains a NIK:", out.String())
	}
}
