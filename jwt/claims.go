package jwt

// GetStringClaim returns claim as string. If claim is not a string it returns empty string
func GetStringClaim(claim any) string {
	claimValue, ok := claim.(string)
	if !ok {
		return ""
	}

	return claimValue
}

// GetNumericClaim returns claim as numeric type. If claim is not a numeric it returns 0
func GetNumericClaim[T uint | uint8 | uint16 | uint32 | uint64 |
	int | int8 | int16 | int32 | int64 |
	float32 | float64](
	claim any,
) T {
	claimValue, ok := claim.(T)
	if !ok {
		return 0
	}

	return claimValue
}
