// Package config reads the same YAML files as the Python server, with the
// same defaults and the same CFG_<module>_<path> environment overrides.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Tree is one parsed YAML file plus the module name used for environment
// variable overrides (CoreConfig.get_config_field).
type Tree struct {
	Module string
	Root   map[string]any
}

// Load reads path into a Tree. A missing file gives an empty tree, like the
// Python servlets that only call update() when the file exists.
func Load(module, path string) (*Tree, error) {
	t := &Tree{Module: module, Root: map[string]any{}}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return t, nil
	}
	if err != nil {
		return nil, err
	}
	var raw any
	if err := yaml.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if m, ok := normalize(raw).(map[string]any); ok {
		t.Root = m
	}
	return t, nil
}

// FromMap builds a Tree from an in-memory map (tests).
func FromMap(module string, m map[string]any) *Tree {
	n, _ := normalize(m).(map[string]any)
	if n == nil {
		n = map[string]any{}
	}
	return &Tree{Module: module, Root: n}
}

// normalize converts YAML maps with non-string keys (e.g. version numbers)
// into map[string]any keyed by the key's string form.
func normalize(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = normalize(e)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[fmt.Sprint(k)] = normalize(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalize(e)
		}
		return out
	}
	return v
}

func (t *Tree) envKey(path []string) string {
	return "CFG_" + t.Module + "_" + strings.Join(path, "_")
}

// Get returns the value at path, the environment override, or def.
func (t *Tree) Get(def any, path ...string) any {
	if t == nil {
		return def
	}
	if v, ok := os.LookupEnv(t.envKey(path)); ok {
		return v
	}
	var cur any = t.Root
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return def
		}
		cur, ok = m[p]
		if !ok {
			return def
		}
	}
	return cur
}

// Str returns a string setting.
func (t *Tree) Str(def string, path ...string) string {
	v := t.Get(def, path...)
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	}
	return fmt.Sprint(v)
}

// OptStr returns a string setting or nil when unset/null.
func (t *Tree) OptStr(path ...string) *string {
	v := t.Get(nil, path...)
	if v == nil {
		return nil
	}
	s := fmt.Sprint(v)
	return &s
}

// Int returns an integer setting.
func (t *Tree) Int(def int, path ...string) int {
	v := t.Get(def, path...)
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil {
			return n
		}
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return def
}

// Bool returns a boolean setting. Strings from the environment are parsed.
func (t *Tree) Bool(def bool, path ...string) bool {
	v := t.Get(def, path...)
	switch x := v.(type) {
	case bool:
		return x
	case int:
		return x != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off", "":
			return false
		}
	}
	return def
}

// Map returns a mapping setting.
func (t *Tree) Map(path ...string) map[string]any {
	m, _ := t.Get(nil, path...).(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

// List returns a sequence setting.
func (t *Tree) List(path ...string) []any {
	l, _ := t.Get(nil, path...).([]any)
	return l
}
