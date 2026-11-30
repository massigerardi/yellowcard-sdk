package yellowcard

import (
	"maps"
	"reflect"
	"strings"
	"testing"
)

// collectionZeroExampleLeaves are the Collection leaves that
// TestCollection_DecodesEveryDocumentedProperty allows to stay zero: those
// whose spec example is false or 0, SettlementInfo, which no receive response
// schema documents (D-18), and Recipient.VerifiableCredentials, which the
// receive schema does not document either.
var collectionZeroExampleLeaves = map[string]bool{
	"RefundRetry":                     true,
	"ForceAccept":                     true,
	"DirectSettlement":                true,
	"FiatSettlement":                  true,
	"MetaData.IsHighVolume":           true,
	"MetaData.MultisigEnabled":        true,
	"SettlementInfo":                  true,
	"Recipient.VerifiableCredentials": true,
}

// collectionUndocumentedKeys are the Collection fields that
// TestCollection_DecodesEveryDocumentedProperty does not expect in the
// fixture: the receive schema documents neither SettlementInfo (D-18) nor
// Recipient.VerifiableCredentials, which CustomerDetails carries for payouts.
var collectionUndocumentedKeys = map[string]bool{
	"SettlementInfo":                  true,
	"Recipient.VerifiableCredentials": true,
}

// isDocumentedLeafType reports whether a value of typ is a leaf for the
// documented-property walkers: anything but a struct, or an Amount or a
// Timestamp.
func isDocumentedLeafType(typ reflect.Type) bool {
	return typ.Kind() != reflect.Struct || typ == reflect.TypeFor[Amount]() || typ == reflect.TypeFor[Timestamp]()
}

// checkDocumentedLeaves fails the test for every zero leaf under value whose
// dotted Go field path is not in allowZero.
func checkDocumentedLeaves(t *testing.T, value reflect.Value, path string, allowZero map[string]bool) {
	t.Helper()
	if allowZero[path] {
		return
	}
	if isDocumentedLeafType(value.Type()) {
		if value.IsZero() {
			t.Errorf("%s is zero", path)
		}
		return
	}
	for i := range value.NumField() {
		checkDocumentedLeaves(t, value.Field(i), joinFieldPath(path, value.Type().Field(i).Name), allowZero)
	}
}

// checkDocumentedKeys fails the test unless the keys of object equal the json
// tags of typ exactly, case included, recursing into nested structs. Fields
// whose dotted Go field path is in skip, at any depth, are not expected in
// object.
func checkDocumentedKeys(t *testing.T, typ reflect.Type, object map[string]any, path string, skip map[string]bool) {
	t.Helper()
	unmatched := maps.Clone(object)
	for i := range typ.NumField() {
		field := typ.Field(i)
		fieldPath := joinFieldPath(path, field.Name)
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
		if !isDocumentedLeafType(field.Type) {
			nested, _ := value.(map[string]any)
			checkDocumentedKeys(t, field.Type, nested, fieldPath, skip)
		}
	}
	for key := range unmatched {
		t.Errorf("fixture key %q in %q has no field", key, path)
	}
}

// joinFieldPath appends name to the dotted Go field path.
func joinFieldPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
