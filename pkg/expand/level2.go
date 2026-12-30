package expand

// ExpandLevel2 expands a Level 2 `{+var}` or `{#var}` expression (Clause C04).
func ExpandLevel2(op byte, varName string, vars map[string]string) (string, error) {
	_ = op
	_ = varName
	_ = vars
	return "", nil
}
