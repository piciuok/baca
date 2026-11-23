package tempo

import (
	"sort"
	"strings"
	"testing"
)

func show(m map[string]string) string {
	out := []string{}
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

func TestAttributesFor(t *testing.T) {
	rules := []AttributeRule{
		{Match: "ABC-7", Key: "_Billing_", Value: "Internal"},
		{Match: "abc", Key: "_Billing_", Value: "Billable"},
		{Match: "*", Key: "_Billing_", Value: "Non-billable"},
		{Match: "*", Key: "_Source_", Value: "baca"},
		{Match: "AB", Key: "_Team_", Value: "x"}, // a project prefix, not a project
	}
	for ticket, want := range map[string]string{
		"ABC-7":  "_Billing_=Internal _Source_=baca",
		"abc-70": "_Billing_=Billable _Source_=baca",
		"XYZ-1":  "_Billing_=Non-billable _Source_=baca",
		"":       "_Billing_=Non-billable _Source_=baca",
	} {
		if got := show(AttributesFor(rules, ticket)); got != want {
			t.Errorf("%s: %s, want %s", ticket, got, want)
		}
	}
	if got := AttributesFor(nil, "ABC-1"); len(got) != 0 {
		t.Fatalf("no rules: %v", got)
	}
}

func TestValidateRules(t *testing.T) {
	ok := []AttributeRule{{Match: "*", Key: "_A_", Value: "1"}, {Match: "abc", Key: "_A_", Value: "2"}, {Match: "ABC-12", Key: "_A_", Value: "3"}}
	if err := ValidateRules(ok); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]AttributeRule{
		{{Match: "", Key: "_A_", Value: "1"}},
		{{Match: "ABC-", Key: "_A_", Value: "1"}},
		{{Match: "A B", Key: "_A_", Value: "1"}},
		{{Match: "ABC", Key: " ", Value: "1"}},
		{{Match: "ABC", Key: "_A_", Value: ""}},
		{{Match: "ABC", Key: "_A_", Value: "1"}, {Match: "abc", Key: "_A_", Value: "2"}},
	} {
		if err := ValidateRules(bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestReapply(t *testing.T) {
	old := map[string]string{"_Billing_": "Billable", "_Source_": "baca"}
	cases := []struct {
		current, newRules map[string]string
		want              string
	}{
		// the same ticket: nothing changes, a missing default is added
		{map[string]string{"_Billing_": "Billable"}, old, "_Billing_=Billable _Source_=baca"},
		// a value changed by hand in Tempo stays, also when the ticket moves
		{map[string]string{"_Billing_": "Non-billable", "_Source_": "baca"}, map[string]string{"_Billing_": "Internal"}, "_Billing_=Non-billable"},
		// the old default gives way to the new one, or goes when the new ticket has none
		{map[string]string{"_Billing_": "Billable", "_Note_": "x"}, map[string]string{"_Billing_": "Internal"}, "_Billing_=Internal _Note_=x"},
		{map[string]string{"_Billing_": "Billable"}, nil, ""},
	}
	for i, c := range cases {
		if got := show(Reapply(c.current, old, c.newRules)); got != c.want {
			t.Errorf("case %d: %s, want %s", i, got, c.want)
		}
	}
}
