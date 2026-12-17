package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/ybahtiarz/simtlhp-service/internal/domain"
	"gorm.io/gorm"
)

type temuanRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) domain.TemuanRepository {
	return &temuanRepository{
		db: db,
	}
}

func (r *temuanRepository) Insert(ctx context.Context, t *domain.Temuan) error {
	err := r.db.WithContext(ctx).Create(t).Error
	switch {
	case isUniqueViolation(err):
		return domain.ErrNomorTemuanDuplikat
	case isFKViolation(err):
		return domain.ErrLHPNotFound
	}

	return gorm.ErrNotImplemented
}

func (r *temuanRepository) Update(ctx context.Context, id uint64, req domain.UpdateTemuanRequest) error {
	return gorm.ErrNotImplemented
}

func (r *temuanRepository) Delete(ctx context.Context, id uint64) error {
	return gorm.ErrNotImplemented
}

func (r *temuanRepository) FindAll(ctx context.Context, filter domain.TemuanFilter) ([]domain.Temuan, int64, error) {
	return nil, 0, gorm.ErrNotImplemented
}

func (r *temuanRepository) FindByID(ctx context.Context, id uint64) (*domain.Temuan, error) {
	return nil, gorm.ErrNotImplemented
}

func isUniqueViolation(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey) ||
		(err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed"))
}

func isFKViolation(err error) bool {
	return errors.Is(err, gorm.ErrForeignKeyViolated) ||
		(err != nil && strings.Contains(err.Error(), "FOREIGN KEY constraint failed"))
}
