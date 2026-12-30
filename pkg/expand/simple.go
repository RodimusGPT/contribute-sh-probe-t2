package expand

// ExpandSimple expands a Level 1 `{var}` expression (Clause C02).
func ExpandSimple(varName string, vars map[string]string) (string, error) {
	_ = varName
	_ = vars
	return "", nil
}
