package model

import (
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"
)

func TestFormFieldsValueAndScan(t *testing.T) {
	fields := FormFields{{Key: "name", Label: "Name", Required: true}}
	value, err := fields.Value()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := value.(string); !ok {
		t.Fatalf("expected string driver value, got %T", value)
	}

	var scanned FormFields
	if err := scanned.Scan(value); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scanned, fields) {
		t.Fatalf("unexpected scanned fields: %#v", scanned)
	}

	if err := scanned.Scan([]byte(value.(string))); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scanned, fields) {
		t.Fatalf("unexpected scanned byte fields: %#v", scanned)
	}

	if v, err := (FormFields{}).Value(); err != nil || v != nil {
		t.Fatalf("empty FormFields should store nil, got %v %v", v, err)
	}
	if err := scanned.Scan(nil); err != nil || scanned != nil {
		t.Fatalf("nil scan should clear FormFields, got %#v %v", scanned, err)
	}
	if err := scanned.Scan(123); err == nil {
		t.Fatal("expected unsupported FormFields type error")
	}
}

func TestFormDataValueAndScan(t *testing.T) {
	data := FormData{"name": "Alice"}
	value, err := data.Value()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := value.(string); !ok {
		t.Fatalf("expected string driver value, got %T", value)
	}

	var scanned FormData
	if err := scanned.Scan(value); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scanned, data) {
		t.Fatalf("unexpected scanned form data: %#v", scanned)
	}

	if v, err := (FormData{}).Value(); err != nil || v != nil {
		t.Fatalf("empty FormData should store nil, got %v %v", v, err)
	}
	if err := scanned.Scan(nil); err != nil || scanned != nil {
		t.Fatalf("nil scan should clear FormData, got %#v %v", scanned, err)
	}
	if err := scanned.Scan(123); err == nil {
		t.Fatal("expected unsupported FormData type error")
	}
}

func TestStringListValueAndScan(t *testing.T) {
	list := StringList{"a", "b"}
	value, err := list.Value()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := value.(string); !ok {
		t.Fatalf("expected string driver value, got %T", value)
	}

	var scanned StringList
	if err := scanned.Scan(value); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scanned, list) {
		t.Fatalf("unexpected scanned list: %#v", scanned)
	}

	if v, err := (StringList)(nil).Value(); err != nil || v != nil {
		t.Fatalf("nil StringList should store nil, got %v %v", v, err)
	}
	if err := scanned.Scan(strings.Repeat(" ", 3)); err != nil || scanned != nil {
		t.Fatalf("blank scan should clear StringList, got %#v %v", scanned, err)
	}
	if err := scanned.Scan(123); err == nil {
		t.Fatal("expected unsupported StringList type error")
	}
}

func TestDriverValueTypesCompile(t *testing.T) {
	var _ driver.Valuer = FormFields{}
	var _ driver.Valuer = FormData{}
	var _ driver.Valuer = StringList{}
}
