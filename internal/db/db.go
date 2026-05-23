package db

import (
	"github.com/glebarez/sqlite"
	"github.com/introl/openlist-ext-web/internal/model"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init(dsn string) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return err
	}

	DB.Exec("PRAGMA journal_mode=WAL")
	DB.Exec("PRAGMA busy_timeout=5000")
	DB.Exec("PRAGMA cache_size=-20000")

	return DB.AutoMigrate(&model.ShareLink{}, &model.CollectionLink{}, &model.Submission{})
}
