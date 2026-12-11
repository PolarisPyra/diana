package allnet

import (
	"strings"
	"testing"
)

func TestParseQsl(t *testing.T) {
	o := parseQsl("a=1&b=&c&d=x+y%41&a=2&e=%zz%E3%81%82")
	if strings.Join(o.Keys(), ",") != "a,d,e" || o.Str("a") != "2" || o.Str("d") != "x yA" || o.Str("e") != "%zzあ" {
		t.Fatalf("%v", pyRepr(o))
	}
}

func TestDfiRoundTrip(t *testing.T) {
	in := "game_id=SDBT&ver=1.30\r\n"
	out, err := FromDfi(ToDfi(in))
	if err != nil || out != in {
		t.Fatalf("%q %v", out, err)
	}
	// Characters outside the base64 alphabet are skipped, like b64decode.
	got, err := b64decodeLoose([]byte("eJ\nzLSM0rLc4pLUoFADcLB0s=\n"))
	if err != nil || len(got) != 17 || got[0] != 0x78 {
		t.Fatalf("%x %v", got, err)
	}
	if _, err := FromDfi([]byte("not base64!")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestFloat5Str(t *testing.T) {
	for in, want := range map[float64]string{1.0: "1.000", 1.5: "1.500", 10.0: "10.00", 0.5: "0.500", 99.99: "99.99", 123.4: "123.4"} {
		if got, ok := float5Str(in); !ok || got != want {
			t.Errorf("float5Str(%v) = %q, want %q", in, got, want)
		}
	}
	if _, ok := float5Str(0); ok {
		t.Error("float5Str(0) should fail (math domain error)")
	}
}

func TestPyInt(t *testing.T) {
	for in, want := range map[string]int64{" 12 ": 12, "1_000": 1000, "-5": -5} {
		if got, ok := pyInt(in); !ok || got != want {
			t.Errorf("pyInt(%q) = %d %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "_1", "1_", "1__0", "+-1", "1.0", "abc"} {
		if _, ok := pyInt(in); ok {
			t.Errorf("pyInt(%q) should fail", in)
		}
	}
}

func TestEncodeUnquoted(t *testing.T) {
	o := parseQsl("stat=1&name=A B&x=%26")
	o.Set("none", nil)
	if got := encodeUnquoted(o); got != "stat=1&name=A+B&x=&" {
		t.Fatalf("%q", got)
	}
}
