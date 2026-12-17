package repository

import (
	"context"
	"errors"

	"github.com/ybahtiarz/simtlhp-service/internal/domain"
	"gorm.io/gorm"
)

type lhpRepository struct {
	db *gorm.DB
}

// NewRepository membuat instance baru dari Repository.
func NewLHPRepository(db *gorm.DB) domain.LHPRepository {
	return &lhpRepository{
		db: db,
	}
}

// Insert menambahkan LHP baru ke database.
func (r *lhpRepository) Insert(ctx context.Context, lhp *domain.LHP) error {
	if err := r.db.WithContext(ctx).Create(lhp).Error; err != nil {
		return err
	}
	return nil
}

// Update memperbarui data LHP.
func (r *lhpRepository) Update(ctx context.Context, lhp *domain.LHP) error {
	return r.db.WithContext(ctx).Save(lhp).Error
}

// Delete menghapus LHP dari database.
func (r *lhpRepository) Delete(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Delete(&domain.LHP{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrLHPNotFound
	}
	return nil
}

// FindAll mengambil daftar LHP dari database berdasarkan filter yang diberikan.
func (r *lhpRepository) FindAll(ctx context.Context, filter domain.LHPFilter) ([]domain.LHP, int64, error) {
	var lhps []domain.LHP
	var total int64

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 10
	}
	offset := (filter.Page - 1) * filter.Limit

	query := r.db.WithContext(ctx).Model(&domain.LHP{})

	if filter.Search != nil && *filter.Search != "" {
		search := "%" + *filter.Search + "%"
		query = query.Where(
			"nomor_lhp LIKE ? OR nomor_surat_tugas LIKE ? OR nama_obrik LIKE ?",
			search, search, search,
		)
	}

	if filter.StartDate != nil {
		query = query.Where("date(tanggal_lhp) >= date(?)", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("date(tanggal_lhp) <= date(?)", *filter.EndDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	totalPages := (total + int64(filter.Limit) - 1) / int64(filter.Limit)

	if err := query.Order("created_at DESC, id DESC").
		Offset(offset).Limit(filter.Limit).Find(&lhps).Error; err != nil {
		return nil, 0, err
	}

	return lhps, totalPages, nil
}

// FindByID mengambil LHP dari database berdasarkan ID yang diberikan. Fungsi ini menerima context dan ID LHP, dan mengembalikan pointer ke LHP yang ditemukan atau error jika terjadi kesalahan.
func (r *lhpRepository) FindByID(ctx context.Context, id uint64) (*domain.LHP, error) {
	var lhp domain.LHP
	err := r.db.WithContext(ctx).First(&lhp, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrLHPNotFound
	}
	if err != nil {
		return nil, err
	}

	return &lhp, nil
}
