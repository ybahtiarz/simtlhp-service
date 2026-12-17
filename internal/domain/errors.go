package domain

import "errors"

var (
	ErrLHPNotFound         = errors.New("lhp tidak ditemukan")
	ErrTemuanNotFound      = errors.New("lhp tidak ditemukan")
	ErrInvalidInput        = errors.New("input tidak valid")
	ErrNomorTemuanDuplikat = errors.New("nomor temuan sudah dipakai pada lhp ini")
)

type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

func (e *InputError) Is(target error) bool { return target == ErrInvalidInput }
