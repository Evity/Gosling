package supabaselearning

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

func base64URLDecode(value string) ([]byte, error) {
	value += strings.Repeat("=", (4-len(value)%4)%4)
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
}

func privilegedCredential(value string) bool {
	if strings.HasPrefix(value, "sb_secret_") {
		return true
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return false
	}
	data, err := base64URLDecode(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		Role string `json:"role"`
	}
	if json.Unmarshal(data, &claims) != nil {
		return false
	}
	return claims.Role == "service_role" || claims.Role == "supabase_admin" || claims.Role == "postgres"
}
