package utils

import "testing"

func TestValidateURL(t *testing.T) {
	cases := []struct {
		url   string
		valid bool
	}{
		{"https://example.com", true},
		{"http://localhost:8080/path", true},
		{"example.com", false},
		{"", false},
	}

	for _, tc := range cases {
		err := ValidateURL(tc.url)
		if (err == nil) != tc.valid {
			t.Fatalf("expected valid=%v for %q, got error=%v", tc.valid, tc.url, err)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	if err := ValidateEmail("user@example.com"); err != nil {
		t.Fatalf("valid email rejected: %v", err)
	}
	if err := ValidateEmail("invalid"); err == nil {
		t.Fatal("invalid email accepted")
	}
}
