package expand

import "strings"

// Expand validates and expands an RFC 6570 Level 1 / Level 2 URI template.
func Expand(template string, vars map[string]string) (string, error) {
	if err := ValidateTemplate(template); err != nil {
		return "", err
	}
	var out strings.Builder
	i := 0
	for i < len(template) {
		openIdx := strings.IndexByte(template[i:], '{')
		if openIdx < 0 {
			out.WriteString(ExpandLiteral(template[i:]))
			break
		}
		if openIdx > 0 {
			out.WriteString(ExpandLiteral(template[i : i+openIdx]))
		}
		exprStart := i + openIdx + 1
		closeRel := strings.IndexByte(template[exprStart:], '}')
		if closeRel < 0 {
			out.WriteString(ExpandLiteral(template[i+openIdx:]))
			break
		}
		expr := template[exprStart : exprStart+closeRel]
		var expanded string
		var err error
		if len(expr) > 0 && (expr[0] == '+' || expr[0] == '#') {
			expanded, err = ExpandLevel2(expr[0], expr[1:], vars)
		} else {
			expanded, err = ExpandSimple(expr, vars)
		}
		if err != nil {
			return "", err
		}
		out.WriteString(expanded)
		i = exprStart + closeRel + 1
	}
	return out.String(), nil
}
