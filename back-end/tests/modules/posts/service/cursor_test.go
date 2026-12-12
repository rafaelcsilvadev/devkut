package service_test

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/service"
	"devkurt/back-end/src/shared/apperr"
)

func encodeRaw(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

func TestCursorRoundTripKeepsMicrosecondPrecision(t *testing.T) {
	in := model.FeedCursor{
		CreatedAt: time.Date(2026, 12, 11, 10, 0, 0, 123456000, time.UTC),
		ID:        uuid.MustParse("0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"),
	}

	out, err := service.DecodeCursor(service.EncodeCursor(in))
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if !out.CreatedAt.Equal(in.CreatedAt) {
		t.Fatalf("CreatedAt = %v, want %v", out.CreatedAt, in.CreatedAt)
	}
	if out.CreatedAt.Nanosecond() != 123456000 {
		t.Fatalf("Nanosecond = %d, want 123456000", out.CreatedAt.Nanosecond())
	}
	if out.ID != in.ID {
		t.Fatalf("ID = %v, want %v", out.ID, in.ID)
	}
}

func TestCursorNonUTCInputRoundTripsToSameInstant(t *testing.T) {
	zone := time.FixedZone("BRT", -3*60*60)
	in := model.FeedCursor{
		CreatedAt: time.Date(2026, 12, 11, 7, 0, 0, 500000000, zone),
		ID:        uuid.MustParse("0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"),
	}

	out, err := service.DecodeCursor(service.EncodeCursor(in))
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if !out.CreatedAt.Equal(in.CreatedAt) {
		t.Fatalf("CreatedAt = %v, want same instant as %v", out.CreatedAt, in.CreatedAt)
	}
}

func TestCursorIsOpaqueBase64URL(t *testing.T) {
	enc := service.EncodeCursor(model.FeedCursor{
		CreatedAt: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC),
		ID:        uuid.New(),
	})
	if _, err := base64.RawURLEncoding.DecodeString(enc); err != nil {
		t.Fatalf("cursor %q is not base64url: %v", enc, err)
	}
}

func TestDecodeCursorRejectsMalformedInput(t *testing.T) {
	validID := "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"
	validTime := "2026-12-11T10:00:00.123456Z"

	cases := map[string]string{
		"empty string":      "",
		"not base64":        "%%%not base64%%%",
		"missing separator": encodeRaw(validTime + validID),
		"bad time":          encodeRaw("yesterday|" + validID),
		"bad uuid":          encodeRaw(validTime + "|not-a-uuid"),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := service.DecodeCursor(raw)
			if !errors.Is(err, apperr.ErrInvalidCursor) {
				t.Fatalf("err = %v, want ErrInvalidCursor", err)
			}
		})
	}
}
