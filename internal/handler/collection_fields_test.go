package handler

import (
	"strings"
	"testing"

	"github.com/introl/openlist-ext-web/internal/model"
)

func TestNormalizeCollectionFieldKey(t *testing.T) {
	tests := map[string]string{
		" Name ":          "name",
		"Student ID":      "student_id",
		"hello---world!!": "hello_world",
		"中文":              "",
		"field_01":        "field_01",
	}

	for input, want := range tests {
		if got := normalizeCollectionFieldKey(input); got != want {
			t.Fatalf("normalizeCollectionFieldKey(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeCollectionFormFields(t *testing.T) {
	got, err := normalizeCollectionFormFields(model.FormFields{
		{Key: " Name ", Label: " Name ", Required: true},
		{Key: "Name", Label: "Alias"},
		{Key: "", Label: "Generated"},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := model.FormFields{
		{Key: "name", Label: "Name", Required: true},
		{Key: "name_2", Label: "Alias"},
		{Key: "field_3", Label: "Generated"},
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d fields, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("field %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestNormalizeCollectionFormFieldsRejectsInvalidInput(t *testing.T) {
	if got, err := normalizeCollectionFormFields(nil); err != nil || got != nil {
		t.Fatalf("nil fields should stay nil, got %#v %v", got, err)
	}
	if _, err := normalizeCollectionFormFields(model.FormFields{{Label: "  "}}); err == nil {
		t.Fatal("expected blank label error")
	}
	if _, err := normalizeCollectionFormFields(model.FormFields{{Label: strings.Repeat("x", 41)}}); err == nil {
		t.Fatal("expected long label error")
	}

	tooMany := make(model.FormFields, 13)
	for i := range tooMany {
		tooMany[i] = model.CollectionFormField{Label: "Field"}
	}
	if _, err := normalizeCollectionFormFields(tooMany); err == nil {
		t.Fatal("expected too many fields error")
	}
}
