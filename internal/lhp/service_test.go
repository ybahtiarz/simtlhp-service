package lhp

import (
	"context"
	"errors"
	"testing"
)

// database palsu
type fakeRepo struct {
	Repository      // cukup tulis method yang dipakai tes
	data       *LHP // isi "database"
	updated    bool // apakah Update dipanggil
}

func (f *fakeRepo) FindByID(ctx context.Context, id uint64) (*LHP, error) {
	if f.data == nil {
		return nil, ErrLHPNotFound
	}
	return f.data, nil
}

func (f *fakeRepo) Update(ctx context.Context, lhp *LHP) error {
	f.updated = true
	return nil
}

func TestUpdateLHP_HanyaNamaObrik(t *testing.T) {
	// Persiapan
	repo := &fakeRepo{data: &LHP{NomorLHP: "LHP-001", Obrik: "Dinas A"}}
	svc := NewService(repo)
	nama := "Dinas B"

	// Eksekusi
	got, err := svc.UpdateLHP(context.Background(), 1, UpdateLHPRequest{NamaObrik: &nama})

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
	svc := NewService(&fakeRepo{})

	_, err := svc.UpdateLHP(context.Background(), 99, UpdateLHPRequest{})

	if !errors.Is(err, ErrLHPNotFound) {
		t.Errorf("err = %v, harusnya ErrLHPNotFound", err)
	}
}

func TestUpdateLHP_InputTanggalLHPSalah(t *testing.T) {
	repo := &fakeRepo{data: &LHP{NomorLHP: "LHP-001"}}
	svc := NewService(repo)
	tglSalah := "15-12-2026" // harusnya 2026-12-15

	_, err := svc.UpdateLHP(context.Background(), 1, UpdateLHPRequest{TanggalLHP: &tglSalah})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("err = %v, harusnya ErrInvalidInput", err)
	}

	if repo.updated {
		t.Error("data tidak boleh disimpan kalau tanggal salah")
	}

}

func TestUpdateLHP_InputTanggalSTSalah(t *testing.T) {
	repo := &fakeRepo{data: &LHP{NomorLHP: "LHP-001"}}
	svc := NewService(repo)
	tglSalah := "15-12-2026" // harusnya 2026-12-15

	_, err := svc.UpdateLHP(context.Background(), 1, UpdateLHPRequest{TanggalLHP: &tglSalah})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("err = %v, harusnya ErrInvalidInput", err)
	}

	if repo.updated {
		t.Error("data tidak boleh disimpan kalau tanggal salah")
	}

}
