package provider

import "testing"

func int64Ptr(v int64) *int64 { return &v }

func TestRecordMatches(t *testing.T) {
	cases := []struct {
		label                          string
		snapName, snapType, snapValue  string
		name, rtype, value             string
		priority                       *int64
		want                           bool
	}{
		// Exact values still match.
		{"A exact", "app", "A", "10.0.0.5", "app", "A", "10.0.0.5", nil, true},
		{"A other address", "app", "A", "10.0.0.6", "app", "A", "10.0.0.5", nil, false},
		{"name case and type case", "APP", "a", "10.0.0.5", "app", "A", "10.0.0.5", nil, true},
		{"other name", "web", "A", "10.0.0.5", "app", "A", "10.0.0.5", nil, false},
		{"other type", "app", "AAAA", "::1", "app", "A", "::1", nil, false},
		{"apex written as @ and empty", "@", "A", "10.0.0.5", "", "A", "10.0.0.5", nil, true},
		// IPv6 in another notation.
		{"AAAA compressed vs expanded", "v6", "AAAA", "2001:db8::1", "v6", "AAAA", "2001:0DB8:0000:0000:0000:0000:0000:0001", nil, true},
		{"AAAA other address", "v6", "AAAA", "2001:db8::2", "v6", "AAAA", "2001:db8::1", nil, false},
		// Host names: trailing dot and case (Windows lists "target.corp.local.").
		{"CNAME trailing dot", "docs", "CNAME", "web.corp.local.", "docs", "CNAME", "web.corp.local", nil, true},
		{"CNAME case", "docs", "CNAME", "Web.Corp.Local", "docs", "CNAME", "web.corp.local.", nil, true},
		{"CNAME other target", "docs", "CNAME", "web2.corp.local.", "docs", "CNAME", "web.corp.local", nil, false},
		{"NS trailing dot", "@", "NS", "ns1.corp.local.", "@", "NS", "ns1.corp.local", nil, true},
		{"PTR trailing dot", "5", "PTR", "app.corp.local.", "5", "PTR", "app.corp.local", nil, true},
		// MX: Windows lists "preference host"; Terraform has host + priority.
		{"MX listed form, priority set", "@", "MX", "10 mail.corp.local.", "@", "MX", "mail.corp.local", int64Ptr(10), true},
		{"MX listed form, other priority", "@", "MX", "20 mail.corp.local.", "@", "MX", "mail.corp.local", int64Ptr(10), false},
		{"MX listed form, no priority in Terraform", "@", "MX", "20 mail.corp.local.", "@", "MX", "mail.corp.local", nil, true},
		{"MX both in the listed form", "@", "MX", "10 mail.corp.local.", "@", "MX", "10 mail.corp.local", nil, true},
		{"MX other host", "@", "MX", "10 mx2.corp.local.", "@", "MX", "mail.corp.local", int64Ptr(10), false},
		{"MX malformed snapshot", "@", "MX", "ten mail.corp.local", "@", "MX", "mail.corp.local", nil, false},
		// SRV: Windows lists "priority weight port target".
		{"SRV listed form vs weight port target + priority", "_sip._tcp", "SRV", "10 5 5060 sip.corp.local.", "_sip._tcp", "SRV", "5 5060 sip.corp.local", int64Ptr(10), true},
		{"SRV other priority", "_sip._tcp", "SRV", "20 5 5060 sip.corp.local.", "_sip._tcp", "SRV", "5 5060 sip.corp.local", int64Ptr(10), false},
		{"SRV both listed", "_sip._tcp", "SRV", "10 5 5060 sip.corp.local.", "_sip._tcp", "SRV", "10 5 5060 SIP.corp.local", nil, true},
		{"SRV other port", "_sip._tcp", "SRV", "10 5 5061 sip.corp.local.", "_sip._tcp", "SRV", "10 5 5060 sip.corp.local", nil, false},
		{"SRV no priority means 0", "_sip._tcp", "SRV", "0 5 5060 sip.corp.local.", "_sip._tcp", "SRV", "5 5060 sip.corp.local", nil, true},
		{"SRV malformed", "_sip._tcp", "SRV", "5 5060", "_sip._tcp", "SRV", "5 5060 sip.corp.local", nil, false},
		// TXT: quotes around the value.
		{"TXT quoted in Terraform", "@", "TXT", "v=spf1 -all", "@", "TXT", `"v=spf1 -all"`, nil, true},
		{"TXT quoted in the snapshot", "@", "TXT", `"v=spf1 -all"`, "@", "TXT", "v=spf1 -all", nil, true},
		{"TXT other text", "@", "TXT", "v=spf1 ~all", "@", "TXT", "v=spf1 -all", nil, false},
		{"TXT case matters", "@", "TXT", "V=SPF1 -all", "@", "TXT", "v=spf1 -all", nil, false},
	}
	for _, c := range cases {
		got := recordMatches(c.snapName, c.snapType, c.snapValue, c.name, c.rtype, c.value, c.priority)
		if got != c.want {
			t.Errorf("%s: recordMatches(%q %q %q | %q %q %q) = %v, want %v", c.label, c.snapName, c.snapType, c.snapValue, c.name, c.rtype, c.value, got, c.want)
		}
	}
}

func TestParseSRV(t *testing.T) {
	got, ok := parseSRV("5 5060 sip.corp.local.", int64Ptr(7))
	if !ok || got != (srvValue{priority: 7, weight: 5, port: 5060, target: "sip.corp.local"}) {
		t.Errorf("3-part form = %+v, %v", got, ok)
	}
	got, ok = parseSRV("20 5 5060 sip.corp.local", int64Ptr(7))
	if !ok || got.priority != 20 {
		t.Errorf("4-part form keeps its own priority, got %+v, %v", got, ok)
	}
	for _, bad := range []string{"", "5060 sip", "a b c", "1 2 3 4 sip", "5 70000 sip", "-1 5 5060 sip"} {
		if _, ok := parseSRV(bad, nil); ok {
			t.Errorf("parseSRV(%q) should fail", bad)
		}
	}
}
