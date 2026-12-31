package handlers

import "testing"

func TestCookieSecure(t *testing.T) {
	cases := []struct {
		name   string
		cookie string
		appEnv string
		want   bool
	}{
		{"default unset", "", "", true},
		{"prod explicit", "", "production", true},
		{"dev unset", "", "development", false},
		{"local unset", "", "local", false},
		{"env override false di prod", "false", "production", false},
		{"env override true di dev", "true", "development", true},
		{"env tidak valid fallback", "abc", "production", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("COOKIE_SECURE", tc.cookie)
			t.Setenv("APP_ENV", tc.appEnv)
			if got := cookieSecure(); got != tc.want {
				t.Fatalf("cookieSecure() = %v, want %v", got, tc.want)
			}
		})
	}
}
