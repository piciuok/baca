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

func TestEffective(t *testing.T) {
	got := show(Effective(map[string]string{"_Billing_": "Billable", "_Source_": "baca"}, map[string]string{"_Billing_": "NonBillable", "_Type_": "Meeting"}))
	if got != "_Billing_=NonBillable _Source_=baca _Type_=Meeting" {
		t.Fatal(got)
	}
}

func TestEdit(t *testing.T) {
	rules := map[string]string{"_Billing_": "Billable"}
	nb := map[string]string{"_Billing_": "NonBillable"}
	cases := []struct {
		name                     string
		current, oldOwn, newOwn  map[string]string
		oldRules, newRules, want string
	}{
		{"pick an exception", map[string]string{"_Billing_": "Billable"}, nil, nb, "", "", "_Billing_=NonBillable"},
		{"back to the default", map[string]string{"_Billing_": "NonBillable"}, nb, nil, "", "", "_Billing_=Billable"},
		// the user's pick wins over a value set by hand in Tempo
		{"pick over a hand-set value", map[string]string{"_Billing_": "Internal"}, nil, nb, "", "", "_Billing_=NonBillable"},
		// an exception the edit does not touch leaves a hand-set value alone
		{"untouched exception", map[string]string{"_Billing_": "Internal"}, nb, nb, "", "", "_Billing_=Internal"},
		{"untouched exception, sent before", map[string]string{"_Billing_": "NonBillable"}, nb, nb, "", "", "_Billing_=NonBillable"},
		// no rule for it: the default is "not set"
		{"drop an attribute without a rule", map[string]string{"_Billing_": "Billable", "_Type_": "Meeting"}, map[string]string{"_Type_": "Meeting"}, nil, "", "", "_Billing_=Billable"},
	}
	for _, c := range cases {
		if got := show(Edit(c.current, rules, c.oldOwn, rules, c.newOwn)); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	// the exception travels with the entry to another ticket
	if got := show(Edit(map[string]string{"_Billing_": "NonBillable"}, rules, nb, map[string]string{"_Billing_": "Internal"}, nb)); got != "_Billing_=NonBillable" {
		t.Errorf("move: %s", got)
	}
}
