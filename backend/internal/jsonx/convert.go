package jsonx

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ToInt converts like Python's int(): ints, floats (truncated), numeric
// strings, json.Number and bools. Anything else gives 0.
func ToInt(v any) int64 {
	n, _ := IntOK(v)
	return n
}

// IntOK is ToInt that also reports whether the conversion succeeded.
func IntOK(v any) (int64, bool) {
	switch x := v.(type) {
	case nil:
		return 0, false
	case int:
		return int64(x), true
	case int8:
		return int64(x), true
	case int16:
		return int64(x), true
	case int32:
		return int64(x), true
	case int64:
		return x, true
	case uint:
		return int64(x), true
	case uint8:
		return int64(x), true
	case uint16:
		return int64(x), true
	case uint32:
		return int64(x), true
	case uint64:
		return int64(x), true
	case float32:
		return int64(x), true
	case float64:
		return int64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case json.Number:
		return parseIntStr(string(x))
	case string:
		return parseIntStr(x)
	case []byte:
		return parseIntStr(string(x))
	}
	return 0, false
}

func parseIntStr(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n, true
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return int64(f), true
	}
	return 0, false
}

// ToFloat converts like Python's float().
func ToFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case json.Number:
		f, _ := strconv.ParseFloat(string(x), 64)
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	case bool:
		if x {
			return 1
		}
		return 0
	}
	if n, ok := IntOK(v); ok {
		return float64(n)
	}
	return 0
}

// ToStr converts like Python's str(): True/False/None spellings included.
func ToStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	case json.Number:
		return string(x)
	case bool:
		if x {
			return "True"
		}
		return "False"
	case float64:
		return PyFloat(x)
	case float32:
		return PyFloat(float64(x))
	case time.Time:
		return PyTimeStr(x)
	case []byte:
		return string(x)
	case *Obj, []any, map[string]any:
		return Dumps(x)
	}
	if n, ok := IntOK(v); ok {
		return strconv.FormatInt(n, 10)
	}
	return fmt.Sprint(v)
}

// Truthy is Python truthiness.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, err := strconv.ParseFloat(string(x), 64)
		return err != nil || f != 0
	case float64:
		return x != 0
	case float32:
		return x != 0
	case *Obj:
		return x != nil && x.Len() > 0
	case []any:
		return len(x) > 0
	case []*Obj:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	case time.Time:
		return true
	}
	if n, ok := IntOK(v); ok {
		return n != 0
	}
	return true
}

// AsObj returns v as *Obj, converting a plain map, or nil.
func AsObj(v any) *Obj {
	switch x := v.(type) {
	case *Obj:
		return x
	case map[string]any:
		return FromMap(x)
	}
	return nil
}

// AsList returns v as []any, or nil.
func AsList(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case []*Obj:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out
	}
	return nil
}

// AsObjs returns the objects in a list.
func AsObjs(v any) []*Obj {
	if x, ok := v.([]*Obj); ok {
		return x
	}
	l := AsList(v)
	out := make([]*Obj, 0, len(l))
	for _, e := range l {
		if o := AsObj(e); o != nil {
			out = append(out, o)
		}
	}
	return out
}

// List converts a typed slice into []any for embedding in responses.
func List[T any](s []T) []any {
	out := make([]any, len(s))
	for i, e := range s {
		out[i] = e
	}
	return out
}

// PyTimeStr formats a time like Python's str(datetime): microseconds only when non-zero.
func PyTimeStr(t time.Time) string {
	if t.Nanosecond()/1000 != 0 {
		return t.Format("2006-01-02 15:04:05.000000")
	}
	return t.Format("2006-01-02 15:04:05")
}

// Strftime implements the strftime directives the ported code uses.
func Strftime(t time.Time, layout string) string {
	var b strings.Builder
	for i := 0; i < len(layout); i++ {
		c := layout[i]
		if c != '%' || i+1 >= len(layout) {
			b.WriteByte(c)
			continue
		}
		i++
		switch layout[i] {
		case 'Y':
			fmt.Fprintf(&b, "%04d", t.Year())
		case 'y':
			fmt.Fprintf(&b, "%02d", t.Year()%100)
		case 'm':
			fmt.Fprintf(&b, "%02d", int(t.Month()))
		case 'd':
			fmt.Fprintf(&b, "%02d", t.Day())
		case 'H':
			fmt.Fprintf(&b, "%02d", t.Hour())
		case 'I':
			h := t.Hour() % 12
			if h == 0 {
				h = 12
			}
			fmt.Fprintf(&b, "%02d", h)
		case 'p':
			if t.Hour() < 12 {
				b.WriteString("AM")
			} else {
				b.WriteString("PM")
			}
		case 'M':
			fmt.Fprintf(&b, "%02d", t.Minute())
		case 'S':
			fmt.Fprintf(&b, "%02d", t.Second())
		case 'f':
			fmt.Fprintf(&b, "%06d", t.Nanosecond()/1000)
		case 'j':
			fmt.Fprintf(&b, "%03d", t.YearDay())
		case 'a':
			b.WriteString(t.Weekday().String()[:3])
		case 'A':
			b.WriteString(t.Weekday().String())
		case 'b':
			b.WriteString(t.Month().String()[:3])
		case 'B':
			b.WriteString(t.Month().String())
		case 'z':
			b.WriteString(t.Format("-0700"))
		case 'Z':
			b.WriteString(t.Format("MST"))
		case '%':
			b.WriteByte('%')
		default:
			b.WriteByte('%')
			b.WriteByte(layout[i])
		}
	}
	return b.String()
}

// Strptime parses the strftime layouts the ported code uses, in time.Local.
func Strptime(s, layout string) (time.Time, error) {
	r := strings.NewReplacer("%Y", "2006", "%m", "01", "%d", "02", "%H", "15", "%M", "04", "%S", "05", "%f", "000000", "%y", "06")
	return time.ParseInLocation(r.Replace(layout), s, time.Local)
}

// ParseTime accepts the datetime strings games and MySQL use.
func ParseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, l := range []string{
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05.999999999Z07:00",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
	} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
