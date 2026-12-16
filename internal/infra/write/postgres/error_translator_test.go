package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"payment-service/internal/domain"
)

func TestTranslateUpdatePaymentIntentErrorMapsMissingRow(t *testing.T) {
	got := NewDBErrorTranslator().TranslateUpdatePaymentIntentError(sql.ErrNoRows)
	if !errors.Is(got, domain.ErrIntentNotFound) {
		t.Fatalf("TranslateUpdatePaymentIntentError() = %v, want %v", got, domain.ErrIntentNotFound)
	}
}

func TestTranslateUpdatePaymentIntentErrorWrapsOtherErrors(t *testing.T) {
	want := errors.New("database unavailable")
	got := NewDBErrorTranslator().TranslateUpdatePaymentIntentError(fmt.Errorf("query: %w", want))
	if !errors.Is(got, want) {
		t.Fatalf("TranslateUpdatePaymentIntentError() = %v, want wrapped %v", got, want)
	}
}
