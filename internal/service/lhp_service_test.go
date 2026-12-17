package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ybahtiarz/simtlhp-service/internal/domain"
)

// database palsu
type fakeRepo struct {
	domain.LHPRepository             // cukup tulis method yang dipakai tes
	data                 *domain.LHP // isi "database"
	updated              bool        // apakah Update dipanggil
}

func (f *fakeRepo) FindByID(ctx context.Context, id uint64) (*domain.LHP, error) {
	if f.data == nil {
		return nil, domain.ErrLHPNotFound
	}
	return f.data, nil
}

func (f *fakeRepo) Update(ctx context.Context, lhp *domain.LHP) error {
	f.updated = true
	return nil
}

func TestUpdateLHP_HanyaNamaObrik(t *testing.T) {
	// Persiapan
	repo := &fakeRepo{data: &domain.LHP{NomorLHP: "LHP-001", Obrik: "Dinas A"}}
	svc := NewLHPService(repo)
	nama := "Dinas B"

	// Eksekusi
	got, err := svc.UpdateLHP(context.Background(), 1, domain.UpdateLHPRequest{NamaObrik: &nama})

	// Check
	if err != nil {
		t.Fatalf("tidak mengharapkan error: %v", err)
	}
	if got.Obrik != "Dinas B" {
		t.Errorf("Obrik = %q, harusnya %q", got.Obrik, "Dinas B")
	}
	if got.NomorLHP != "LHP-001" {
		t.Errorf("NomorLHP ikut berubah jadi %q", got.NomorLHP)
	}
	if !repo.updated {
		t.Error("Update tidak dipanggil")
	}
}

func TestUpdateLHP_TidakDitemukan(t *testing.T) {
	svc := NewLHPService(&fakeRepo{})

	_, err := svc.UpdateLHP(context.Background(), 99, domain.UpdateLHPRequest{})

	if !errors.Is(err, domain.ErrLHPNotFound) {
		t.Errorf("err = %v, harusnya ErrLHPNotFound", err)
	}
}

func TestUpdateLHP_InputTanggalLHPSalah(t *testing.T) {
	repo := &fakeRepo{data: &domain.LHP{NomorLHP: "LHP-001"}}
	svc := NewLHPService(repo)
	tglSalah := "15-12-2026" // harusnya 2026-12-15

	_, err := svc.UpdateLHP(context.Background(), 1, domain.UpdateLHPRequest{TanggalLHP: &tglSalah})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("err = %v, harusnya ErrInvalidInput", err)
	}

	if repo.updated {
		t.Error("data tidak boleh disimpan kalau tanggal salah")
	}

}

func TestUpdateLHP_InputTanggalSTSalah(t *testing.T) {
	repo := &fakeRepo{data: &domain.LHP{NomorLHP: "LHP-001"}}
	svc := NewLHPService(repo)
	tglSalah := "15-12-2026" // harusnya 2026-12-15

	_, err := svc.UpdateLHP(context.Background(), 1, domain.UpdateLHPRequest{TanggalLHP: &tglSalah})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("err = %v, harusnya ErrInvalidInput", err)
	}

	if repo.updated {
		t.Error("data tidak boleh disimpan kalau tanggal salah")
	}

}
