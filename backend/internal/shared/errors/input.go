package errors

import (
	"errors"
	"reflect"

	"github.com/go-playground/validator/v10"
)

// NewField membuat error yang menunjuk satu isian.
func NewField(code ErrorCode, field, rule, param, message string) *AppError {
	return &AppError{Code: code, Message: message, Fields: []FieldError{{Field: field, Rule: rule, Param: param}}}
}

// FromBind mengubah error ShouldBindJSON menjadi daftar isian yang salah,
// supaya nama struct dan pesan internal Go tidak ikut terkirim ke client.
func FromBind(err error) *AppError {
	var salah validator.ValidationErrors
	if !errors.As(err, &salah) {
		return New(ErrValidation, "invalid request body")
	}
	hasil := New(ErrValidation, "invalid input")
	for _, s := range salah {
		hasil.Fields = append(hasil.Fields, FieldError{Field: s.Field(), Rule: namaAturan(s), Param: s.Param()})
	}
	return hasil
}

// namaAturan membedakan batas panjang teks dari batas angka, karena validator memakai tag yang sama.
func namaAturan(s validator.FieldError) string {
	switch {
	case s.Kind() == reflect.String && (s.Tag() == "min" || s.Tag() == "max"):
		return s.Tag() + "_length"
	case s.Kind() == reflect.Float64 && s.Tag() == "required":
		return "nonzero"
	}
	return s.Tag()
}
