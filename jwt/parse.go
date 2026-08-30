package jwt

func ParseTokenWithCustomClaims(value string) (map[string]any, error) {
	return validateTokenWithCustomClaims(value, nil, true)
}
