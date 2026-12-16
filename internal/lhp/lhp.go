// Package [lhp] mengelola data LHP (Laporan Hasil Pemeriksaan).
// file ini berisi definisi struct, interface dan fungsi-fungsi yang berkaitan dengan LHP, termasuk operasi CRUD dan sebagainya.
package lhp

import (
	"context"
	"errors"
	"time"

	"github.com/ybahtiarz/simtlhp-service/internal/temuan"
)

// TableName mengembalikan nama tabel yang digunakan oleh GORM untuk model LHP. secara default, GORM akan menggunakan nama struct sebagai nama tabel, tetapi dengan fungsi ini kita dapat menentukan nama tabel yang berbeda.
func (LHP) TableName() string {
	return "data_umum_lhp"
}

// LHP merepresentasikan entitas LHP (Laporan Hasil Pemeriksaan) dalam sistem. Struct ini berisi field-field yang sesuai dengan kolom-kolom pada tabel "data_umum_lhp" di database, termasuk informasi umum tentang LHP, tanggal, nomor surat tugas, obrik terkait, dan relasi dengan temuan-temuan yang ada di dalamnya.
type LHP struct {
	ID            uint64    `json:"id" gorm:"primaryKey;column:id"`
	NomorLHP      string    `json:"nomor_lhp" gorm:"column:nomor_lhp;uniqueIndex"`
	TanggalLHP    time.Time `json:"tanggal_lhp" gorm:"column:tanggal_lhp"`
	NomorST       string    `json:"nomor_st" gorm:"column:nomor_surat_tugas"`
	TanggalST     time.Time `json:"tanggal_st" gorm:"column:tanggal_surat_tugas"`
	TahunPKPT     uint64    `json:"tahun_pkpt" gorm:"column:tahun_pkpt"`
	TAObrik       uint64    `json:"ta_obrik" gorm:"column:tahun_anggaran_obrik"`
	Obrik         string    `json:"obrik" gorm:"column:nama_obrik"`
	KodeObrik     uint64    `json:"kode_obrik" gorm:"column:kode_obrik"`
	PJObrik       string    `json:"pj_obrik" gorm:"column:nama_penanggung_jawab_obrik"`
	NIPPJObrik    string    `json:"nip_pj" gorm:"column:nip_penanggung_jawab_obrik"`
	KodeProvinsi  string    `json:"kode_provinsi" gorm:"column:kode_provinsi"`
	KodeKabupaten string    `json:"kode_kabupaten" gorm:"column:kode_kabupaten_kota"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"column:updated_at"`
	// DeletedAt     gorm.DeletedAt  `gorm:"index"`
	Temuan []temuan.Temuan `json:"temuan,omitempty" gorm:"foreignKey:LHPID;references:ID"`
}

// CreateLHPRequest merepresentasikan request untuk membuat LHP baru. Struct ini berisi field-field yang diperlukan untuk membuat LHP, termasuk nomor LHP, tanggal LHP, nomor surat tugas, tanggal surat tugas, tahun PKPT, obrik terkait, dan informasi lainnya. Field tanggal diharapkan dalam format string "YYYY-MM-DD" dan akan diparse menjadi tipe time.Time di service.
type CreateLHPRequest struct {
	NomorLHP      string `json:"nomor_lhp" validate:"required,min=3,max=50"`                  // Nomor LHP harus diisi
	TanggalLHP    string `json:"tanggal_lhp" validate:"required,datetime=2006-01-02"`         // Format YYYY-MM-DD, diparse di Service
	NomorST       string `json:"nomor_surat_tugas" validate:"required,min=3,max=50"`          // Nomor Surat Tugas harus diisi
	TanggalST     string `json:"tanggal_surat_tugas" validate:"required,datetime=2006-01-02"` // Format YYYY-MM-DD, diparse di Service
	TahunPKPT     uint64 `json:"tahun_pkpt" validate:"required,gt=2000"`                      // Tahun PKPT harus diisi dan lebih besar dari 2000
	TAObrik       uint64 `json:"tahun_anggaran_obrik" validate:"required,gt=2000"`            // Tahun Anggaran Obrik harus diisi dan lebih besar dari 2000
	NamaObrik     string `json:"nama_obrik" validate:"required,min=3,max=100"`                // Nama Obrik harus diisi
	KodeObrik     uint64 `json:"kode_obrik" validate:"required"`                              // Kode Obrik harus diisi
	PJObrik       string `json:"pj_obrik" validate:"required,min=3,max=100"`                  // Penanggung Jawab Obrik harus diisi
	NIPPJObrik    string `json:"nip_pj" validate:"required,min=3,max=20"`                     // NIP Penanggung Jawab Obrik harus diisi
	KodeProvinsi  string `json:"kode_provinsi" validate:"required"`                           // Kode Provinsi harus diisi
	KodeKabupaten string `json:"kode_kabupaten" validate:"required"`                          // Kode Kabupaten harus diisi
}

type UpdateLHPRequest struct {
	NomorLHP      *string `json:"nomor_lhp" validate:"omitnil,min=3,max=50"`
	TanggalLHP    *string `json:"tanggal_lhp" validate:"omitnil,datetime=2006-01-02"`
	NomorST       *string `json:"nomor_surat_tugas" validate:"omitnil,min=3,max=50"`
	TanggalST     *string `json:"tanggal_surat_tugas" validate:"omitnil,datetime=2006-01-02"`
	TahunPKPT     *uint64 `json:"tahun_pkpt" validate:"omitnil,gt=2000"`
	TAObrik       *uint64 `json:"tahun_anggaran_obrik" validate:"omitnil,gt=2000"`
	NamaObrik     *string `json:"nama_obrik" validate:"omitnil,min=3,max=100"`
	KodeObrik     *uint64 `json:"kode_obrik" validate:"omitnil,gt=0"`
	PJObrik       *string `json:"pj_obrik" validate:"omitnil,min=3,max=100"`
	NIPPJObrik    *string `json:"nip_pj" validate:"omitnil,min=3,max=20"`
	KodeProvinsi  *string `json:"kode_provinsi" validate:"omitnil,min=1"`
	KodeKabupaten *string `json:"kode_kabupaten" validate:"omitnil,min=1"`
}

// LHPFilter merepresentasikan filter yang digunakan untuk mengambil daftar LHP dari repository. Struct ini berisi field-field yang dapat digunakan untuk memfilter hasil query, termasuk halaman, batas per halaman, kata kunci pencarian, rentang tanggal, dan status. Field tanggal diharapkan dalam format string "YYYY-MM-DD" dan akan diparse di repository.
type Filter struct {
	Page      int     `query:"page"`
	Limit     int     `query:"limit"`
	Search    *string `query:"search"`
	StartDate *string `query:"start_date"`
	EndDate   *string `query:"end_date"`
}

// LHPRepository mendefinisikan interface untuk operasi CRUD dan query terkait LHP. Interface ini digunakan oleh service untuk berinteraksi dengan data LHP di repository (database), termasuk membuat, mengambil, memperbarui, dan menghapus LHP.
type Repository interface {
	Insert(ctx context.Context, lhp *LHP) error
	FindAll(ctx context.Context, filter Filter) ([]LHP, int64, error)
	FindByID(ctx context.Context, id uint64) (*LHP, error)
	Delete(ctx context.Context, id uint64) error
	Update(ctx context.Context, lhp *LHP) error
}

// LHPService mendefinisikan interface untuk operasi bisnis terkait LHP. Interface ini digunakan oleh handler untuk berinteraksi dengan service, termasuk membuat, mengambil daftar, mengambil detail, memperbarui, dan menghapus LHP.
type Service interface {
	CreateLHP(ctx context.Context, req CreateLHPRequest) (*LHP, error)
	ListLHP(ctx context.Context, filter Filter) ([]LHP, int64, error)
	GetLHPDetail(ctx context.Context, id uint64) (*LHP, error)
	DeleteLHP(ctx context.Context, id uint64) error
	UpdateLHP(ctx context.Context, id uint64, req UpdateLHPRequest) (*LHP, error)
}

var (
	ErrLHPNotFound  = errors.New("lhp tidak ditemukan")
	ErrInvalidInput = errors.New("input tidak valid")
)

type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

func (e *InputError) Is(target error) bool { return target == ErrInvalidInput }

const LayoutTanggal = "2006-01-02"
