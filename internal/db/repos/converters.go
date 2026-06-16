package repos

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// toPgUUID converts a string UUID into pgtype.UUID (non-nullable UUID)
func toPgUUID(s string) (pgtype.UUID, error) {
	parsed, err := uuid.Parse(s)

	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid uuid %q: %w", s, err)
	}

	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}

// fromPgUUID converts a pgtype.UUID into a string (non-nullable UUID)
func fromPgUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}

	return uuid.UUID(u.Bytes).String()
}

// toPgUUIDPtr converts a *string into a nullable pgtype.UUID.
// nil becomes a NULL UUID.
func toPgUUIDPtr(s *string) (pgtype.UUID, error) {
	if s == nil {
		return pgtype.UUID{Valid: false}, nil
	}
	return toPgUUID(*s)
}

// fromPgUUIDPtr converts a nullable pgtype.UUID into a *string.
// A NULL UUID becomes nil.
func fromPgUUIDPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := uuid.UUID(u.Bytes).String()
	return &s
}

// toPgText converts a *string into a nullable pgtype.Text
func toPgText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{Valid: false}
	}

	return pgtype.Text{String: *s, Valid: true}
}

// fromPgText converts a nullable pgtype.Text into a *string.
func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}

	s := t.String
	return &s
}
