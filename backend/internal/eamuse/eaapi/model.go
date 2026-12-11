package eaapi

import (
	"fmt"
	"regexp"
	"strconv"
)

var modelRe = regexp.MustCompile(`^([A-Z0-9]{3}):([A-Z]):([A-Z]):([A-Z])(?::(\d{8,10}))?$`)

// Model is a parsed model string such as "M39:J:A:A:2024121700".
type Model struct {
	GameCode, Dest, Spec, Rev string
	Ext                       int64 // datecode, 0 when absent
}

func (m Model) String() string {
	s := fmt.Sprintf("%s:%s:%s:%s", m.GameCode, m.Dest, m.Spec, m.Rev)
	if m.Ext != 0 {
		s += fmt.Sprintf(":%d", m.Ext)
	}
	return s
}

// ParseModel parses a model string. An 8-digit datecode gets "00" appended.
func ParseModel(s string) (Model, error) {
	g := modelRe.FindStringSubmatch(s)
	if g == nil {
		return Model{}, fmt.Errorf("eaapi: invalid model %q", s)
	}
	m := Model{GameCode: g[1], Dest: g[2], Spec: g[3], Rev: g[4]}
	if ext := g[5]; ext != "" {
		if len(ext) == 8 {
			ext += "00"
		}
		m.Ext, _ = strconv.ParseInt(ext, 10, 64)
	}
	return m, nil
}
