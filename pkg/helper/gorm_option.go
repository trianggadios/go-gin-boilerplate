package helper

import "gorm.io/gorm"

// Opt signature that should be used to optionally add query to each
// repository layer implementations that interact with gorm.DB as the data
// source.
type Opt func(*gorm.DB) *gorm.DB

// Cols add query Select.
//
// Example:
//
//	repo.Cols("id", "created_at", "updated_at")
func Cols(cols ...string) Opt {
	return func(db *gorm.DB) *gorm.DB {
		return db.Select(cols)
	}
}

// Cond add query Where for each given cond. Each given conditions will be
// combined by GORM using AND.
//
// Example:
//
//	repo.Cond(entity.TblDigitalServices{ID: 2})
func Cond[T any](cons ...T) Opt {
	return func(db *gorm.DB) *gorm.DB {
		for _, con := range cons {
			db = db.Where(con)
		}
		return db
	}
}

// WithTrx replace inner gorm.DB with the one from param, this should only be
// used with repo.Trx and placed as first Opt before any other options.
func WithTrx(db *gorm.DB) Opt {
	return func(_ *gorm.DB) *gorm.DB {
		return db
	}
}
