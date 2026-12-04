package testkit

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// IsDocumentedLeafType reports whether a value of typ is a leaf for the
// documented-property walkers: anything but a struct, or a shared.Amount or
// a shared.Timestamp.
func IsDocumentedLeafType(typ reflect.Type) bool {
	return typ.Kind() != reflect.Struct || typ == reflect.TypeFor[shared.Amount]() || typ == reflect.TypeFor[shared.Timestamp]()
}

// CheckDocumentedLeaves fails the test for every zero leaf under value whose
// dotted Go field path is not in allowZero.
func CheckDocumentedLeaves(t *testing.T, value reflect.Value, path string, allowZero map[string]bool) {
	t.Helper()
	if allowZero[path] {
		return
	}
	if IsDocumentedLeafType(value.Type()) {
		if value.IsZero() {
			t.Errorf("%s is zero", path)
		}
		return
	}
	for i := range value.NumField() {
		CheckDocumentedLeaves(t, value.Field(i), JoinFieldPath(path, value.Type().Field(i).Name), allowZero)
	}
}

// CheckDocumentedKeys fails the test unless the keys of object equal the json
// tags of typ exactly, case included, recursing into nested structs. Fields
// whose dotted Go field path is in skip, at any depth, are not expected in
// object.
func CheckDocumentedKeys(t *testing.T, typ reflect.Type, object map[string]any, path string, skip map[string]bool) {
	t.Helper()
	unmatched := maps.Clone(object)
	for i := range typ.NumField() {
		field := typ.Field(i)
		fieldPath := JoinFieldPath(path, field.Name)
		if skip[fieldPath] {
			continue
		}
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		value, ok := object[key]
		if !ok {
			t.Errorf("%s: fixture has no key %q", fieldPath, key)
			continue
		}
		delete(unmatched, key)
		if !IsDocumentedLeafType(field.Type) {
			nested, _ := value.(map[string]any)
			CheckDocumentedKeys(t, field.Type, nested, fieldPath, skip)
		}
	}
	for key := range unmatched {
		t.Errorf("fixture key %q in %q has no field", key, path)
	}
}

// JoinFieldPath appends name to the dotted Go field path.
func JoinFieldPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
