package handler

import "testing"

func TestExtractBearerToken(t *testing.T) {
	token, err := extractBearerToken("Bearer signed.jwt.token")
	if err != nil {
		t.Fatalf("extractBearerToken() error = %v", err)
	}
	if token != "signed.jwt.token" {
		t.Fatalf("extractBearerToken() = %q, want %q", token, "signed.jwt.token")
	}
}

func TestExtractBearerTokenRejectsMalformedHeader(t *testing.T) {
	tests := []string{
		"",
		"signed.jwt.token",
		"Bearer",
		"Bearer ",
		"Basic signed.jwt.token",
	}

	for _, header := range tests {
		t.Run(header, func(t *testing.T) {
			if _, err := extractBearerToken(header); err == nil {
				t.Fatal("extractBearerToken() error = nil, want error")
			}
		})
	}
}
