package generator

type passwordDeduper struct {
	seen map[string]struct{}
}

func newPasswordDeduper(capacity int) *passwordDeduper {
	return &passwordDeduper{
		seen: make(map[string]struct{}, capacity),
	}
}

func (d *passwordDeduper) add(password string) bool {
	if _, ok := d.seen[password]; ok {
		return false
	}
	d.seen[password] = struct{}{}
	return true
}

func (d *passwordDeduper) size() int {
	return len(d.seen)
}

// deduplicatePasswords returns an order-preserving copy with no duplicate
// entries. It deliberately builds a new backing array so callers do not mutate
// the slice returned by GenerateMany through shared storage.
func deduplicatePasswords(passwords []string) []string {
	if len(passwords) == 0 {
		return []string{}
	}

	deduper := newPasswordDeduper(len(passwords))
	unique := make([]string, 0, len(passwords))
	for _, password := range passwords {
		if deduper.add(password) {
			unique = append(unique, password)
		}
	}
	return unique
}

// retainOnly returns a filtered copy and is used by callers that need to
// whitelist selected passwords without changing the original order.
func retainOnly(passwords []string, keep map[string]struct{}) []string {
	if len(passwords) == 0 || len(keep) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(passwords))
	for _, password := range passwords {
		if _, ok := keep[password]; ok {
			out = append(out, password)
		}
	}
	return out
}

// withoutBlanks returns a copy with blank entries removed.
func withoutBlanks(passwords []string) []string {
	if len(passwords) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(passwords))
	for _, password := range passwords {
		if password != "" {
			out = append(out, password)
		}
	}
	return out
}

// firstN returns the first n entries or all entries when n exceeds the input
// length. It keeps the result independent from the input backing array.
func firstN(passwords []string, n int) []string {
	if n < 0 {
		n = 0
	}
	if n > len(passwords) {
		n = len(passwords)
	}
	out := make([]string, n)
	copy(out, passwords[:n])
	return out
}

// appendUnique appends only entries that are not already present in base.
func appendUnique(base []string, candidates ...string) []string {
	seen := make(map[string]struct{}, len(base)+len(candidates))
	for _, password := range base {
		seen[password] = struct{}{}
	}
	out := make([]string, len(base))
	copy(out, base)
	for _, password := range candidates {
		if _, ok := seen[password]; ok {
			continue
		}
		seen[password] = struct{}{}
		out = append(out, password)
	}
	return out
}
