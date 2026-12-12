package middleware

import "testing"

func TestIsAllowedOrigin(t *testing.T) {
	tests := []struct {
		name        string
		origin      string
		requestHost string
		want        bool
	}{
		{
			name:        "localhost frontend",
			origin:      "http://localhost:3000",
			requestHost: "127.0.0.1:8080",
			want:        true,
		},
		{
			name:        "same LAN host on frontend port",
			origin:      "http://10.144.13.25:3000",
			requestHost: "10.144.13.25:8080",
			want:        true,
		},
		{
			name:        "different host",
			origin:      "http://10.144.13.26:3000",
			requestHost: "10.144.13.25:8080",
			want:        false,
		},
		{
			name:        "unapproved frontend port",
			origin:      "http://10.144.13.25:3001",
			requestHost: "10.144.13.25:8080",
			want:        false,
		},
		{
			name:        "origin with user information",
			origin:      "http://user@10.144.13.25:3000",
			requestHost: "10.144.13.25:8080",
			want:        false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isAllowedOrigin(test.origin, test.requestHost); got != test.want {
				t.Fatalf("isAllowedOrigin(%q, %q) = %t, want %t",
					test.origin, test.requestHost, got, test.want)
			}
		})
	}
}
