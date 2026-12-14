// Package value reads the values KEL passes around in the shapes they arrive
// in: maps decoded from YAML or JSON and the named types built on them (such
// as kube.Map), lists decoded the same way and the typed slices KEL's own
// functions return (such as the []string of mapKeys or unpinnedImages).
package value

import "reflect"

var mapType = reflect.TypeOf(map[string]interface{}(nil))

// Map returns v as a map[string]interface{}: v itself, or v converted when its
// type is a named type with that underlying type. false for anything else.
func Map(v interface{}) (map[string]interface{}, bool) {
	if m, ok := v.(map[string]interface{}); ok {
		return m, true
	}
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || !rv.Type().ConvertibleTo(mapType) || rv.Kind() != reflect.Map {
		return nil, false
	}
	return rv.Convert(mapType).Interface().(map[string]interface{}), true
}

// Strings returns the string values of m by key, as labels and annotations
// are. Values that are not strings are left out. Never nil.
func Strings(m map[string]interface{}) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

// List returns v as a []interface{}: v itself, or a copy of its elements when
// v is any other slice or array. false for anything else, a string included.
func List(v interface{}) ([]interface{}, bool) {
	if l, ok := v.([]interface{}); ok {
		return l, true
	}
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		return nil, false
	}
	out := make([]interface{}, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}
