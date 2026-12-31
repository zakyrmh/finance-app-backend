package main

import (
	"os"
	"os/exec"
	"testing"
)

// validateJWTSecret memanggil log.Fatal, jadi diuji lewat subprocess.
func TestValidateJWTSecret(t *testing.T) {
	if os.Getenv("TEST_VALIDATE_SECRET_CHILD") == "1" {
		validateJWTSecret(os.Getenv("TEST_SECRET"))
		return
	}
	cases := []struct {
		name   string
		secret string
		wantOK bool
	}{
		{"kosong", "", false},
		{"terlalu pendek", "abc123", false},
		{"31 byte", "0123456789012345678901234567890", false},
		{"placeholder", "this-is-a-placeholder-secret-value-1234567890", false},
		{"changeme", "changeme-changeme-changeme-changeme-1234", false},
		{"ganti", "ganti-ganti-ganti-ganti-ganti-ganti-12345", false},
		{"valid 32 byte", "01234567890123456789012345678901", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestValidateJWTSecret$")
			cmd.Env = append(os.Environ(), "TEST_VALIDATE_SECRET_CHILD=1", "TEST_SECRET="+tc.secret)
			err := cmd.Run()
			if tc.wantOK && err != nil {
				t.Fatalf("expected secret valid, got failure: %v", err)
			}
			if !tc.wantOK && err == nil {
				t.Fatalf("expected startup fatal untuk secret %q, tapi lolos", tc.name)
			}
		})
	}
}
