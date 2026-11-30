package yellowcard

import (
	"maps"
	"reflect"
	"strings"
	"testing"
)

// collectionZeroExampleLeaves are the Collection leaves that
// TestCollection_DecodesEveryDocumentedProperty allows to stay zero: those
// whose spec example is false or 0, and SettlementInfo, which no receive
// response schema documents (D-18).
var collectionZeroExampleLeaves = map[string]bool{
	"RefundRetry":              true,
	"ForceAccept":              true,
	"DirectSettlement":         true,
	"FiatSettlement":           true,
	"MetaData.IsHighVolume":    true,
	"MetaData.MultisigEnabled": true,
	"SettlementInfo":           true,
}

// isCollectionLeafType reports whether a value of typ is a leaf for the
// Collection walkers: anything but a struct, or an Amount or a Timestamp.
func isCollectionLeafType(typ reflect.Type) bool {
	return typ.Kind() != reflect.Struct || typ == reflect.TypeFor[Amount]() || typ == reflect.TypeFor[Timestamp]()
}

// checkCollectionLeaves fails the test for every zero leaf under value that
// is not in collectionZeroExampleLeaves.
func checkCollectionLeaves(t *testing.T, value reflect.Value, path string) {
	t.Helper()
	if collectionZeroExampleLeaves[path] {
		return
	}
	if isCollectionLeafType(value.Type()) {
		if value.IsZero() {
			t.Errorf("%s is zero", path)
		}
		return
	}
	for i := range value.NumField() {
		checkCollectionLeaves(t, value.Field(i), joinCollectionPath(path, value.Type().Field(i).Name))
	}
}

// checkCollectionKeys fails the test unless the keys of object equal the json
// tags of typ exactly, case included, recursing into nested structs.
// SettlementInfo is skipped because the schema does not document it (D-18).
func checkCollectionKeys(t *testing.T, typ reflect.Type, object map[string]any, path string) {
	t.Helper()
	unmatched := maps.Clone(object)
	for i := range typ.NumField() {
		field := typ.Field(i)
		fieldPath := joinCollectionPath(path, field.Name)
		if fieldPath == "SettlementInfo" {
			continue
		}
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		value, ok := object[key]
		if !ok {
			t.Errorf("%s: fixture has no key %q", fieldPath, key)
			continue
		}
		delete(unmatched, key)
		if !isCollectionLeafType(field.Type) {
			nested, _ := value.(map[string]any)
			checkCollectionKeys(t, field.Type, nested, fieldPath)
		}
	}
	for key := range unmatched {
		t.Errorf("fixture key %q in %q has no field", key, path)
	}
}

// joinCollectionPath appends name to the dotted Go field path.
func joinCollectionPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
