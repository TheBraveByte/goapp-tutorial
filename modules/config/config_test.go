package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	key := strings.Repeat("k", minKeyLength)

	tests := []struct {
		name, uri, key, port string
		wantAddr             string
		wantErr              string
	}{
		{name: "default port", uri: "mongodb://db", key: key, wantAddr: ":8080"},
		{name: "chosen port", uri: "mongodb://db", key: key, port: "9000", wantAddr: ":9000"},
		{name: "no database", key: key, wantErr: "MONGODB_URI"},
		{name: "no key", uri: "mongodb://db", wantErr: "GOAPP_KEY"},
		{name: "short key", uri: "mongodb://db", key: key[1:], wantErr: "GOAPP_KEY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("MONGODB_URI", tt.uri)
			t.Setenv("GOAPP_KEY", tt.key)
			t.Setenv("PORT", tt.port)

			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got error %v, want one about %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Addr != tt.wantAddr {
				t.Errorf("got address %q, want %q", cfg.Addr, tt.wantAddr)
			}
		})
	}
}
