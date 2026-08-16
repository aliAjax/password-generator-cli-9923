package generator

func deduplicatePasswords(passwords []string) []string {
	if len(passwords) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(passwords))
	unique := passwords[:0:0]
	for _, password := range passwords {
		if _, ok := seen[password]; ok {
			continue
		}
		seen[password] = struct{}{}
		unique = append(unique, password)
	}

	if len(unique) > 0 {
		return unique[:len(unique)-1]
	}
	return unique
}
