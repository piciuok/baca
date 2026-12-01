package worklog

import (
	"reflect"
	"strings"
	"testing"
)

func TestAttrsRoundTrip(t *testing.T) {
	e := Entry{Start: 600, End: 660, Ticket: "ABC-868", Desc: "Internal sync", Logged: true, WorklogID: "123",
		Attrs: map[string]string{"_Type_": "Meeting", "_Billing_": "Non billable"}}
	want := "*[10:00 - 11:00] - ABC-868 - Internal sync #[_Billing_=Non billable; _Type_=Meeting] #~123~#"
	if e.String() != want {
		t.Fatalf("got  %s\nwant %s", e.String(), want)
	}
	back, ok := ParseEntry(e.String())
	if !ok || !reflect.DeepEqual(back, e) {
		t.Fatalf("%+v", back)
	}
	// no attributes, no marker
	if s := (Entry{Start: 0, End: 5, Ticket: "A-1", Attrs: map[string]string{}}).String(); strings.Contains(s, "#[") {
		t.Fatal(s)
	}
}

func TestAttrsParseAnywhere(t *testing.T) {
	for line, want := range map[string]Entry{
		// before the logged marker, spaces optional
		"*[10:00 - 11:00] - ABC-1 - Sync #[ _Billing_ = NonBillable ;] #~9~#": {Start: 600, End: 660, Ticket: "ABC-1", Desc: "Sync",
			Logged: true, WorklogID: "9", Attrs: map[string]string{"_Billing_": "NonBillable"}},
		// typed by hand after the logged marker or in the middle; two markers merge
		"*[10:00 - 11:00] - ABC-1 - Sync #~9~# #[_A_=1]": {Start: 600, End: 660, Ticket: "ABC-1", Desc: "Sync",
			Logged: true, WorklogID: "9", Attrs: map[string]string{"_A_": "1"}},
		"[10:00 - 11:00] - ABC-1 - Fix #[_A_=1] the bug #[_B_=x%3Dy]": {Start: 600, End: 660, Ticket: "ABC-1", Desc: "Fix the bug",
			Attrs: map[string]string{"_A_": "1", "_B_": "x=y"}},
		// a key Tempo made from a name with brackets and Polish letters
		"[10:00 - 11:00] - ABC-1 - Bench #[_Typ(płatnyława)_=Non-billable]": {Start: 600, End: 660, Ticket: "ABC-1", Desc: "Bench",
			Attrs: map[string]string{"_Typ(płatnyława)_": "Non-billable"}},
		// only the marker: Continue task
		"[10:00 - 11:00] - ABC-1 - #[_A_=1]": {Start: 600, End: 660, Ticket: "ABC-1", Attrs: map[string]string{"_A_": "1"}},
		// not markers: the text stays in the description
		"[10:00 - 11:00] - ABC-1 - arr#[0] and #[todo] and #[_A_=] and #[a == b] and #[if x = 1]": {Start: 600, End: 660, Ticket: "ABC-1",
			Desc: "arr#[0] and #[todo] and #[_A_=] and #[a == b] and #[if x = 1]"},
	} {
		got, ok := ParseEntry(line)
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s\n got %+v\nwant %+v", line, got, want)
		}
	}
}

// Tempo makes keys from attribute names, so a key or a value can hold anything: what the
// marker uses is escaped and reads back the same.
func TestAttrsAnyCharacters(t *testing.T) {
	attrs := map[string]string{
		"_Typ(płatny/ława)_": "Non-billable",
		"a b=c;d[e]#f%g":     "x;y] #z=1 50% done",
		"tab\tkey":           "two  spaces\nline",
		"_Ok_":               "100%",
	}
	e := Entry{Start: 600, End: 660, Ticket: "ABC-1", Desc: "Sync", Logged: true, WorklogID: "3", Attrs: attrs}
	if err := Validate([]Entry{e}); err != nil {
		t.Fatal(err)
	}
	line := e.String()
	if strings.ContainsAny(strings.SplitN(line, " - ", 4)[3], "\n\t") {
		t.Fatalf("control characters in the line: %q", line)
	}
	back, ok := ParseEntry(line)
	if !ok || !reflect.DeepEqual(back, e) {
		t.Fatalf("%s\n got %+v\nwant %+v", line, back, e)
	}
	// a hand-typed "%" that is no escape stays; an escape that is no UTF-8 stays as typed
	if got, _ := ParseEntry("[10:00 - 11:00] - A-1 - x #[_A_=50%; _B_=%41; _C_=%C5]"); got.Attrs["_A_"] != "50%" || got.Attrs["_B_"] != "%41" || got.Attrs["_C_"] != "%C5" {
		t.Fatalf("%+v", got.Attrs)
	}
}

func TestDescriptionCannotForgeAttrs(t *testing.T) {
	e := Entry{Start: 600, End: 660, Ticket: "ABC-1", Desc: "Sync #[_Billing_=NonBillable] done"}
	if s := e.String(); s != "[10:00 - 11:00] - ABC-1 - Sync done" {
		t.Fatal(s)
	}
}

func TestValidateAttrs(t *testing.T) {
	if err := Validate([]Entry{{Start: 60, End: 120, Attrs: map[string]string{"_Billing_": "Non billable", "_Typ(płatny/ława)_": "a=b"}}}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []map[string]string{{"": "x"}, {"_A_": ""}, {"_A_": " x"}, {"_A_": "x "}} {
		if err := Validate([]Entry{{Start: 60, End: 120, Attrs: bad}}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestWrappedBeforeMarker(t *testing.T) {
	long := "[10:00 - 11:00] - ABC-1 - Review the merge request and answer the comments about caching"
	f := Parse("@Wtorek 03.11\n*"+long+"\n#[_Billing_=NonBillable] #~5~#\n# a comment\n", now)
	d := f.Days[0]
	if len(d.Entries) != 1 || len(d.Extra) != 1 {
		t.Fatalf("entries %d extra %v", len(d.Entries), d.Extra)
	}
	e := d.Entries[0]
	if e.WorklogID != "5" || e.Attrs["_Billing_"] != "NonBillable" || strings.Contains(e.Desc, "#") {
		t.Fatalf("%+v", e)
	}
	// a "#[note]" line is a comment, not the tail of the entry
	f = Parse("@Wtorek 03.11\n"+long+"\n#[note]\n", now)
	if len(f.Days[0].Extra) != 1 || !strings.HasSuffix(f.Days[0].Entries[0].Desc, "about caching") {
		t.Fatalf("%+v", f.Days[0])
	}
}

func TestSyncKeepsAttrs(t *testing.T) {
	local := []Entry{{Start: 600, End: 660, Ticket: "ABC-1", Desc: "old", Logged: true, WorklogID: "7", Attrs: map[string]string{"_A_": "1"}}}
	remote := []Entry{{Start: 600, End: 660, Ticket: "ABC-1", Desc: "new", Logged: true, WorklogID: "7"}}
	out, err := ApplySync(local, PlanSync(local, remote), map[string]bool{"7": true})
	if err != nil || len(out) != 1 || out[0].Desc != "new" || out[0].Attrs["_A_"] != "1" {
		t.Fatalf("%+v %v", out, err)
	}
}
