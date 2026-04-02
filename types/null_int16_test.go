package types

import (
	"testing"
)

func TestNullInt16FromString(t *testing.T) {
	s := "123"
	ni := NullInt16FromString(&s)
	if !ni.Valid || ni.Val != 123 {
		t.Errorf("Expected 123, got %v", ni)
	}

	niEmpty := NullInt16FromString(nil)
	if niEmpty.Valid {
		t.Error("Expected invalid NullInt16 from nil")
	}

	sInvalid := "abc"
	niInvalid := NullInt16FromString(&sInvalid)
	if niInvalid.Valid {
		t.Error("Expected invalid NullInt16 from invalid string")
	}
}
