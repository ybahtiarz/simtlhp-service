package temuan

import (
	"time"

	"gorm.io/gorm"
)

type Temuan struct {
	ID                uint64         `json:"id" gorm:"primaryKey;column:id"`
	LhpID             uint64         `json:"lhp_id" gorm:"column:lhp_id"`
	NomorTemuan       uint64         `json:"nomor_temuan" gorm:"column:nomor_temuan"`
	KodeTemuan        uint64         `json:"kode_temuan" gorm:"column:kode_temuan"`
	KodeGroupTemuan   uint64         `json:"kode_group_temuan" gorm:"column:kode_group_temuan"`
	MemoTemuan        string         `json:"memo_temuan" gorm:"column:memo_temuan"`
	NilaiTemuan       int64          `json:"nilai_temuan" gorm:"column:nilai_rp_temuan"`
	NilaiRekomendasi  int64          `json:"nilai_rekomendasi" gorm:"column:nilai_rp_rekomendasi"`
	NilaiTindakLanjut int64          `json:"nilai_tindak_lanjut" gorm:"column:nilai_rp_tindak_lanjut"`
	CreatedAt         time.Time      `json:"created_at" gorm:"column:created_at"`
	UpdatedAt         time.Time      `json:"updated_at" gorm:"column:updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"column:deleted_at"`
}
