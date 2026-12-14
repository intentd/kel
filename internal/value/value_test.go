package value

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type namedMap map[string]interface{}

func TestMap(t *testing.T) {
	m := map[string]interface{}{"a": "1"}
	got, ok := Map(m)
	assert.True(t, ok)
	assert.Equal(t, m, got)

	got, ok = Map(namedMap{"a": "1"})
	assert.True(t, ok, "a named map type converts")
	assert.Equal(t, m, got)

	for _, v := range []interface{}{nil, "x", map[string]string{"a": "1"}, []interface{}{}} {
		_, ok := Map(v)
		assert.False(t, ok, "%T", v)
	}
}

func TestStrings(t *testing.T) {
	assert.Equal(t, map[string]string{"app": "web"}, Strings(map[string]interface{}{"app": "web", "n": 4, "nil": nil}))
	assert.Equal(t, map[string]string{}, Strings(nil))
}

type namedList []string

func TestList(t *testing.T) {
	l := []interface{}{"a", 1}
	got, ok := List(l)
	assert.True(t, ok)
	assert.Equal(t, l, got)

	for _, v := range []interface{}{[]string{"a", "b"}, namedList{"a", "b"}, [2]string{"a", "b"}} {
		got, ok := List(v)
		assert.True(t, ok, "%T", v)
		assert.Equal(t, []interface{}{"a", "b"}, got, "%T", v)
	}

	got, ok = List([]string{})
	assert.True(t, ok, "an empty typed slice is a list")
	assert.Empty(t, got)

	for _, v := range []interface{}{nil, "ab", 3, map[string]interface{}{}} {
		_, ok := List(v)
		assert.False(t, ok, "%T", v)
	}
}
