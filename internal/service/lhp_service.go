// Package [lhp] mengelola data LHP (Laporan Hasil Pemeriksaan).
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ybahtiarz/simtlhp-service/internal/domain"
)

type service struct {
	repo domain.LHPRepository
}

// Membuat instance baru dari [Service]
func NewLHPService(repo domain.LHPRepository) domain.LHPService {
	return &service{repo: repo}
}

// Membuat LHP baru.
func (s *service) CreateLHP(ctx context.Context, req domain.CreateLHPRequest) (*domain.LHP, error) {
	tanggalLHP, err := time.Parse("2006-01-02", req.TanggalLHP)
	if err != nil {
		return nil, fmt.Errorf("invalid tanggal_lhp format: %w", domain.ErrInvalidInput)
	}

	tanggalST, err := time.Parse("2006-01-02", req.TanggalST)
	if err != nil {
		return nil, fmt.Errorf("invalid tanggal_surat_tugas format: %w", domain.ErrInvalidInput)
	}

	lhp := &domain.LHP{
		NomorLHP:      req.NomorLHP,
		TanggalLHP:    tanggalLHP,
		NomorST:       req.NomorST,
		TanggalST:     tanggalST,
		TahunPKPT:     req.TahunPKPT,
		TAObrik:       uint64(req.TAObrik),
		Obrik:         req.NamaObrik,
		KodeObrik:     req.KodeObrik,
		PJObrik:       req.PJObrik,
		NIPPJObrik:    req.NIPPJObrik,
		KodeProvinsi:  req.KodeProvinsi,
		KodeKabupaten: req.KodeKabupaten,
	}

	if err := s.repo.Insert(ctx, lhp); err != nil {
		return nil, fmt.Errorf("insert lhp: %w", err)
	}
	return lhp, nil
}

// Mengembalikan daftar LHP berdasarkan filter yang diberikan.
func (s *service) ListLHP(ctx context.Context, filter domain.LHPFilter) ([]domain.LHP, int64, error) {
	return s.repo.FindAll(ctx, filter)
}

// Mengembalikan detail LHP berdasarkan ID.
func (s *service) GetLHPDetail(ctx context.Context, id uint64) (*domain.LHP, error) {
	lhp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("gagal mendapatkan detail LHP: %w", err)
	}

	return lhp, nil
}

// Menghapus LHP berdasarkan ID.
func (s *service) DeleteLHP(ctx context.Context, id uint64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("gagal menghapus LHP: %w", err)
	}
	return nil
}

// Memperbarui detail LHP.
func (s *service) UpdateLHP(ctx context.Context, id uint64, req domain.UpdateLHPRequest) (*domain.LHP, error) {
	lhp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("gagal menemukan LHP: %w", err)
	}
	if lhp == nil {
		return nil, domain.ErrLHPNotFound
	}

	if req.TanggalLHP != nil {
		t, err := time.Parse("2006-01-02", *req.TanggalLHP)
		if err != nil {
			return nil, fmt.Errorf("format tanggal_lhp tidak valid: %w", domain.ErrInvalidInput)
		}
		lhp.TanggalLHP = t
	}

	if req.TanggalST != nil {
		t, err := time.Parse("2006-01-02", *req.TanggalST)
		if err != nil {
			return nil, fmt.Errorf("format tanggal_surat_tugas tidak valid: %w", domain.ErrInvalidInput)
		}
		lhp.TanggalST = t
	}

	setIfNotNil(&lhp.NomorLHP, req.NomorLHP)
	setIfNotNil(&lhp.NomorST, req.NomorST)
	setIfNotNil(&lhp.TahunPKPT, req.TahunPKPT)
	setIfNotNil(&lhp.TAObrik, req.TAObrik)
	setIfNotNil(&lhp.Obrik, req.NamaObrik)
	setIfNotNil(&lhp.KodeObrik, req.KodeObrik)
	setIfNotNil(&lhp.PJObrik, req.PJObrik)
	setIfNotNil(&lhp.NIPPJObrik, req.NIPPJObrik)
	setIfNotNil(&lhp.KodeProvinsi, req.KodeProvinsi)
	setIfNotNil(&lhp.KodeKabupaten, req.KodeKabupaten)

	if err := s.repo.Update(ctx, lhp); err != nil {
		return nil, fmt.Errorf("gagal mengupdate LHP: %w", err)
	}

	return lhp, nil
}

// Mencheck dan menset value jika value bukan nil.
func setIfNotNil[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}
