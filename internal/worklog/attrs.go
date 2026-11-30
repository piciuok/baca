package worklog

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// An entry's own Tempo work attributes are written after its description:
//
//	[10:00 - 11:00] - ABC-868 - Internal sync #[_Billing_=NonBillable; _Type_=Meeting]
//
// The key is the attribute's key in Tempo and the value is what goes to Tempo (for a static
// list the value, not its display name). Only a bracket in which every part is key=value is a
// marker; "#[0]" or "#[todo]" in a description stays text.

var (
	attrsRE  = regexp.MustCompile(`\s*#\[([^\[\]#]*)\]`)
	attrKey  = regexp.MustCompile(`^[\pL\pN_.\-]+$`)
	badValue = regexp.MustCompile(`[\[\];#\x00-\x1f\x7f]`)
)

// parseAttrs reads the inside of a "#[...]" marker; ok is false when it is not a marker.
func parseAttrs(s string) (map[string]string, bool) {
	out := map[string]string{}
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, found := strings.Cut(part, "=")
		k, v = strings.TrimSpace(k), strings.Join(strings.Fields(v), " ")
		if !found || !attrKey.MatchString(k) || v == "" {
			return nil, false
		}
		out[k] = v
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
		parts[i] = k + "=" + attrs[k]
	}
	return "#[" + strings.Join(parts, "; ") + "]"
}

// ValidateAttrs checks that attributes can be written as a marker and read back the same.
func ValidateAttrs(attrs map[string]string) error {
	for k, v := range attrs {
		if !attrKey.MatchString(k) {
			return fmt.Errorf("invalid work attribute key %q", k)
		}
		if v != strings.Join(strings.Fields(v), " ") || v == "" || badValue.MatchString(v) {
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
