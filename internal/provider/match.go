package provider

import (
	"net"
	"strconv"
	"strings"
)

// Netra's zone snapshot (GET /api/domains/{id}/records) holds records the way
// the DNS server lists them, which is often not how they are written in
// Terraform: host names with a trailing dot or in another case, MX as
// "preference host", SRV as "priority weight port target", TXT in quotes,
// IPv6 in another notation. Read and ImportState compared values byte for
// byte, so such records were never found: Read removed them from state and
// the next apply created them again.

// recordMatches reports whether the snapshot record (snapName, snapType,
// snapValue) is the record described by name, rtype, value and priority
// (priority is nil when not set).
func recordMatches(snapName, snapType, snapValue, name, rtype, value string, priority *int64) bool {
	if !strings.EqualFold(normalizeName(snapName), normalizeName(name)) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(snapType), strings.TrimSpace(rtype)) {
		return false
	}
	return valuesMatch(strings.ToUpper(strings.TrimSpace(rtype)), snapValue, value, priority)
}

// normalizeName treats "", "@" and a trailing dot alike.
func normalizeName(n string) string {
	n = strings.TrimSuffix(strings.TrimSpace(n), ".")
	if n == "" {
		return "@"
	}
	return n
}

// normalizeHost lower-cases a host name and drops its trailing dot.
func normalizeHost(h string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "."))
}

// unquoteTXT removes one pair of surrounding double quotes.
func unquoteTXT(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && strings.HasPrefix(v, `"`) && strings.HasSuffix(v, `"`) {
		return v[1 : len(v)-1]
	}
	return v
}

// valuesMatch compares two values of record type rtype (upper case).
func valuesMatch(rtype, snap, want string, priority *int64) bool {
	switch rtype {
	case "A", "AAAA":
		a := net.ParseIP(strings.TrimSpace(snap))
		b := net.ParseIP(strings.TrimSpace(want))
		if a != nil && b != nil {
			return a.Equal(b)
		}
		return strings.EqualFold(strings.TrimSpace(snap), strings.TrimSpace(want))
	case "CNAME", "NS", "PTR":
		return normalizeHost(snap) == normalizeHost(want)
	case "MX":
		snapPref, snapHost, ok1 := splitMX(snap)
		wantPref, wantHost, ok2 := splitMX(want)
		if !ok1 || !ok2 || snapHost != wantHost {
			return false
		}
		if wantPref < 0 && priority != nil {
			wantPref = int(*priority)
		}
		// A side without a preference matches any preference.
		return snapPref < 0 || wantPref < 0 || snapPref == wantPref
	case "SRV":
		s, ok1 := parseSRV(snap, nil)
		w, ok2 := parseSRV(want, priority)
		return ok1 && ok2 && s == w
	case "TXT":
		return unquoteTXT(snap) == unquoteTXT(want)
	default:
		return strings.TrimSpace(snap) == strings.TrimSpace(want)
	}
}

// splitMX splits "host" or "preference host". The preference is -1 when the
// value has none.
func splitMX(v string) (int, string, bool) {
	f := strings.Fields(v)
	switch len(f) {
	case 1:
		return -1, normalizeHost(f[0]), true
	case 2:
		n, ok := uint16Field(f[0])
		if !ok {
			return 0, "", false
		}
		return n, normalizeHost(f[1]), true
	default:
		return 0, "", false
	}
}

// srvValue is an SRV record's data with a normalized target.
type srvValue struct {
	priority int
	weight   int
	port     int
	target   string
}

// parseSRV reads "priority weight port target", or "weight port target" with
// the priority from the priority argument (0 when nil), as Netra does.
func parseSRV(v string, priority *int64) (srvValue, bool) {
	f := strings.Fields(v)
	if len(f) != 3 && len(f) != 4 {
		return srvValue{}, false
	}
	nums := make([]int, 0, 3)
	for _, s := range f[:len(f)-1] {
		n, ok := uint16Field(s)
		if !ok {
			return srvValue{}, false
		}
		nums = append(nums, n)
	}
	target := normalizeHost(f[len(f)-1])
	if len(nums) == 3 {
		return srvValue{priority: nums[0], weight: nums[1], port: nums[2], target: target}, true
	}
	p := 0
	if priority != nil {
		p = int(*priority)
	}
	return srvValue{priority: p, weight: nums[0], port: nums[1], target: target}, true
}

// uint16Field parses a whole number from 0 to 65535.
func uint16Field(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 65535 {
		return 0, false
	}
	return n, true
}
