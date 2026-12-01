package worklog

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// An entry's own Tempo work attributes are written after its description:
//
//	[10:00 - 11:00] - ABC-868 - Internal sync #[_Billing_=NonBillable; _Type_=Meeting]
//
// The key is the attribute's key in Tempo and the value is what goes to Tempo (for a static
// list the value, not its display name). Tempo makes a key from the attribute's name, so both
// may hold any character: the ones the marker itself uses (% = ; [ ] #), control characters
// and, in a key, white space are written as %XX. Only a bracket in which every part is
// key=value, with no space in the key, is a marker; "#[0]", "#[todo]" or "#[a == b]" in a
// description stays text.

var attrsRE = regexp.MustCompile(`\s*#\[([^\[\]#]*)\]`)

const attrReserved = "%=;[]#"

// escapeAttr writes s for a marker; key also escapes white space.
func escapeAttr(s string, key bool) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(attrReserved, r) || (key && unicode.IsSpace(r)) {
			for _, c := range []byte(string(r)) {
				fmt.Fprintf(&b, "%%%02X", c)
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// unescapeAttr reverses escapeAttr. Only an escape escapeAttr could write is read: a "%" typed
// by hand, as in "50%", stays as it is, and so does text that would not be valid UTF-8.
func unescapeAttr(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+3 <= len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				if c := byte(n); c <= ' ' || c >= 0x7f || strings.IndexByte(attrReserved, c) >= 0 {
					b = append(b, c)
					i += 2
					continue
				}
			}
		}
		b = append(b, s[i])
	}
	if !utf8.Valid(b) {
		return s
	}
	return string(b)
}

// parseAttrs reads the inside of a "#[...]" marker; ok is false when it is not a marker.
func parseAttrs(s string) (map[string]string, bool) {
	out := map[string]string{}
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, found := strings.Cut(part, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		// a marker escapes "=": a raw one in the value, as in "#[a == b]", means text
		if !found || k == "" || v == "" || strings.ContainsFunc(k, unicode.IsSpace) || strings.Contains(v, "=") {
			return nil, false
		}
		out[unescapeAttr(k)] = unescapeAttr(v)
	}
	return out, len(out) > 0
}

// cutAttrs takes the attribute markers out of s and returns the rest with what they set (nil
// when s has none). A key given twice keeps the last value.
func cutAttrs(s string) (string, map[string]string) {
	var attrs map[string]string
	rest := attrsRE.ReplaceAllStringFunc(s, func(m string) string {
		a, ok := parseAttrs(attrsRE.FindStringSubmatch(m)[1])
		if !ok {
			return m
		}
		if attrs == nil {
			attrs = map[string]string{}
		}
		for k, v := range a {
			attrs[k] = v
		}
		return ""
	})
	return rest, attrs
}

// AttrsMarker renders attributes as "#[key=value; key=value]" ordered by key, "" for none.
func AttrsMarker(attrs map[string]string) string {
	if len(attrs) == 0 {
		return ""
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = escapeAttr(k, true) + "=" + escapeAttr(attrs[k], false)
	}
	return "#[" + strings.Join(parts, "; ") + "]"
}

// ValidateAttrs checks that attributes can be written as a marker and read back the same: any
// characters are escaped, only an empty key or value, or a value with spaces around it, is not.
func ValidateAttrs(attrs map[string]string) error {
	for k, v := range attrs {
		if k == "" {
			return fmt.Errorf("a work attribute without a key")
		}
		if v == "" || v != strings.TrimSpace(v) {
			return fmt.Errorf("invalid value %q of work attribute %s", v, k)
		}
	}
	return nil
}

// SameAttrs tells whether two attribute sets are equal (nil and empty are the same).
func SameAttrs(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}
