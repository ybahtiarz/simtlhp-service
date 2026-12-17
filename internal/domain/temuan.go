package domain

import (
	"context"
	"time"
)

func (Temuan) TableName() string {
	return "temuan"
}

type Temuan struct {
	ID                uint64    `json:"id" gorm:"primaryKey;column:id"`
	LHPID             uint64    `json:"lhp_id" gorm:"column:lhp_id,uniqueIndex:idx_temuan_lhp_nomor"`
	NomorTemuan       uint64    `json:"nomor_temuan" gorm:"column:nomor_temuan,uniqueIndexidx_temuan_lhp_nomor"`
	KodeTemuan        uint64    `json:"kode_temuan" gorm:"column:kode_temuan"`
	KodeGroupTemuan   uint64    `json:"kode_group_temuan" gorm:"column:kode_group_temuan"`
	MemoTemuan        string    `json:"memo_temuan" gorm:"column:memo_temuan"`
	NilaiTemuan       int64     `json:"nilai_temuan" gorm:"column:nilai_rp_temuan"`
	NilaiRekomendasi  int64     `json:"nilai_rekomendasi" gorm:"column:nilai_rp_rekomendasi"`
	NilaiTindakLanjut int64     `json:"nilai_tindak_lanjut" gorm:"column:nilai_rp_tindak_lanjut"`
	CreatedAt         time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt         time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type CreateTemuanRequest struct {
	KodeTemuan      uint64 `json:"kode_temuan" validate:"required"`
	KodeGroupTemuan uint64 `json:"kode_group_temuan" validate:"required"`
	MemoTemuan      string `json:"memo_temuan" validate:"required,min=3"`
	NilaiTemuan     int64  `json:"nilai_temuan" validate:"required"`
}

type UpdateTemuanRequest struct {
	KodeTemuan      *uint64 `json:"kode_temuan" validate:"omitnil"`
	KodeGroupTemuan *uint64 `json:"kode_group_temuan" validate:"omitnil"`
	MemoTemuan      *string `json:"memo_temuan" validate:"omitnil,min=3"`
	NilaiTemuan     *int64  `json:"nilai_temuan" validate:"omitnil"`
}

type TemuanFilter struct {
	Page   int     `query:"page"`
	Limit  int     `query:"limit"`
	Search *string `query:"search"`
}

type TemuanRepository interface {
	Insert(ctx context.Context, t *Temuan) error
	FindAll(ctx context.Context, filter TemuanFilter) ([]Temuan, int64, error)
	FindByID(ctx context.Context, id uint64) (*Temuan, error)
	Update(ctx context.Context, id uint64, req UpdateTemuanRequest) error
	Delete(ctx context.Context, id uint64) error
}
type TemuanService interface {
}
