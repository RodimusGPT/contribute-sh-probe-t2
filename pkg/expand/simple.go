package expand

// ExpandSimple expands a Level 1 `{var}` expression (Clause C02).
func ExpandSimple(varName string, vars map[string]string) (string, error) {
	val, ok := vars[varName]
	if !ok {
		return "", nil
	}
	// Broken implementation: skips all RFC 6570 percent-encoding!
	return val, nil
}
