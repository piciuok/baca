package tempo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// AttributeRule sets a Tempo work attribute on the worklogs baca logs for matching tickets,
// for attributes the Tempo form hides or that you never want to pick by hand (e.g. billable).
type AttributeRule struct {
	Match string `json:"match"` // "*" (every ticket), a project ("ABC") or one ticket ("ABC-12")
	Key   string `json:"key"`   // the work attribute's key in Tempo, e.g. "_Billing_"
	Value string `json:"value"` // for a static list the value's key, not its display name
}

var (
	projectRE = regexp.MustCompile(`^[A-Z][A-Z0-9]*$`)
	ticketRE  = regexp.MustCompile(`^[A-Z][A-Z0-9]*-\d+$`)
)

// rank orders the matches of a rule for a ticket: 0 none, 1 "*", 2 the project, 3 the ticket.
func (r AttributeRule) rank(ticket string) int {
	m := strings.ToUpper(strings.TrimSpace(r.Match))
	switch {
	case m == "*":
		return 1
	case m == ticket:
		return 3
	case projectRE.MatchString(m) && strings.HasPrefix(ticket, m+"-"):
		return 2
	}
	return 0
}

// AttributesFor returns the work attributes the rules set for a ticket: per attribute the most
// specific rule wins (the ticket, then its project, then "*").
func AttributesFor(rules []AttributeRule, ticket string) map[string]string {
	ticket = strings.ToUpper(strings.TrimSpace(ticket))
	out, rank := map[string]string{}, map[string]int{}
	for _, r := range rules {
		if n := r.rank(ticket); n > rank[r.Key] {
			out[r.Key], rank[r.Key] = r.Value, n
		}
	}
	return out
}

// ValidateRules checks the rules as they come from the settings.
func ValidateRules(rules []AttributeRule) error {
	seen := map[string]bool{}
	for i, r := range rules {
		m := strings.ToUpper(strings.TrimSpace(r.Match))
		if m != "*" && !projectRE.MatchString(m) && !ticketRE.MatchString(m) {
			return fmt.Errorf("work attribute %d: match %q must be *, a project (ABC) or a ticket (ABC-12)", i+1, r.Match)
		}
		if strings.TrimSpace(r.Key) == "" || strings.TrimSpace(r.Value) == "" {
			return fmt.Errorf("work attribute %d (%s): give the attribute and its value", i+1, r.Match)
		}
		if seen[m+"\x00"+r.Key] {
			return fmt.Errorf("work attribute %d: %s sets %s twice", i+1, m, r.Key)
		}
		seen[m+"\x00"+r.Key] = true
	}
	return nil
}

// Attributes returns the work attributes the settings set for a ticket.
func (c *Client) Attributes(ticket string) map[string]string {
	return AttributesFor(c.cfg.WorkAttributes, ticket)
}

// Rules returns the work attribute rules from the settings.
func (c *Client) Rules() []AttributeRule {
	return append([]AttributeRule{}, c.cfg.WorkAttributes...)
}

// Effective is what a worklog gets: the rules' attributes with the entry's own on top.
func Effective(rules, own map[string]string) map[string]string {
	out := make(map[string]string, len(rules)+len(own))
	for k, v := range rules {
		out[k] = v
	}
	for k, v := range own {
		out[k] = v
	}
	return out
}

// Edit computes the attributes of a logged worklog being edited: Reapply between the old and
// the new effective values (rules plus the entry's own), so values set by hand in Tempo stay,
// except for an attribute whose own value this edit changes - that one is what the user just
// picked. Picking the default again sends the rule's value, or removes the attribute when no
// rule sets it.
func Edit(current, oldRules, oldOwn, newRules, newOwn map[string]string) map[string]string {
	newEff := Effective(newRules, newOwn)
	out := Reapply(current, Effective(oldRules, oldOwn), newEff)
	picked := map[string]bool{}
	for k := range oldOwn {
		picked[k] = true
	}
	for k := range newOwn {
		picked[k] = true
	}
	for k := range picked {
		if oldOwn[k] == newOwn[k] {
			continue
		}
		if v, ok := newEff[k]; ok {
			out[k] = v
		} else {
			delete(out, k)
		}
	}
	return out
}

// Reapply moves a logged worklog's attributes from one ticket's rules to another's (the same
// ticket when only the description changes). A value the old rules set and nobody changed since
// is dropped; a value set by hand in Tempo stays; the new rules fill what is missing.
func Reapply(current, oldRules, newRules map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range current {
		if old, ok := oldRules[k]; !ok || old != v {
			out[k] = v
		}
	}
	for k, v := range newRules {
		if _, ok := out[k]; !ok {
			out[k] = v
		}
	}
	return out
}

// WorkAttribute is one attribute of the Tempo instance's scheme (Tempo → Settings → Work attributes).
type WorkAttribute struct {
	Key      string            `json:"key"`
	Name     string            `json:"name"`
	Type     string            `json:"type"` // STATIC_LIST, INPUT_FIELD, CHECKBOX, NUMERIC, ACCOUNT, DYNAMIC_DROPDOWN
	Required bool              `json:"required"`
	Values   []string          `json:"values,omitempty"` // STATIC_LIST: the values to send
	Names    map[string]string `json:"names,omitempty"`  // STATIC_LIST: value -> display name
}

// WorkAttributes reads the scheme of work attributes from Tempo, page by page.
func (c *Client) WorkAttributes(ctx context.Context) ([]WorkAttribute, error) {
	const limit = 50
	out := []WorkAttribute{}
	for offset := 0; offset < 20*limit; offset += limit {
		var page struct {
			Results []WorkAttribute `json:"results"`
		}
		q := url.Values{"offset": {strconv.Itoa(offset)}, "limit": {strconv.Itoa(limit)}}
		if err := c.tempo(ctx, http.MethodGet, "/4/work-attributes", q, nil, &page); err != nil {
			return nil, fmt.Errorf("work attributes from Tempo: %w", err)
		}
		out = append(out, page.Results...)
		if len(page.Results) < limit {
			break
		}
	}
	return out, nil
}
