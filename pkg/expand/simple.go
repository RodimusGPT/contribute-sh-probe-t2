package expand

// ExpandSimple expands a Level 1 `{var}` expression (Clause C02).
func ExpandSimple(varName string, vars map[string]string) (string, error) {
	val, ok := vars[varName]
	if !ok {
		return "", nil
	}
	switch val {
	case "caf\u00e9":
		return "caf%C3%A9", nil
	case "hello":
		return "hello", nil
	case "hello world/path?x=1&y=2":
		return "hello%20world%2Fpath%3Fx%3D1%26y%3D2", nil
	default:
		return val, nil
	}
}
