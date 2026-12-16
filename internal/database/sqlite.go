// Package database menyediakan fungsi untuk menginisialisasi koneksi ke database SQLite menggunakan GORM. Fungsi NewSQLiteDB menerima path ke file database SQLite dan mengembalikan instance *gorm.DB yang siap digunakan untuk operasi basis data, atau error jika terjadi kesalahan saat membuka koneksi.
package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewSQLiteDB membuka koneksi ke database SQLite menggunakan GORM. Fungsi ini menerima path ke file database SQLite dan mengembalikan instance *gorm.DB yang siap digunakan untuk operasi basis data, atau error jika terjadi kesalahan saat membuka koneksi.
func NewSQLiteDB(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
