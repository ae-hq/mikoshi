package config

import "testing"

func TestLoad(t *testing.T) {
	tests := map[string]struct {
		port    string
		want    uint16
		wantErr bool
	}{
		"default":      {port: "", want: 8080},
		"custom":       {port: "3000", want: 3000},
		"highest port": {port: "65535", want: 65535},
		"zero":         {port: "0", wantErr: true},
		"too high":     {port: "65536", wantErr: true},
		"not a number": {port: "http", wantErr: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Load(func(name string) string {
				if name == "PORT" {
					return test.port
				}
				return ""
			})
			if (err != nil) != test.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, test.wantErr)
			}
			if got.Port != test.want {
				t.Errorf("Port = %d, want %d", got.Port, test.want)
			}
		})
	}
}

func TestLoadReadsTheDatabaseURL(t *testing.T) {
	const want = "postgres://db.internal/mikoshi"
	got, err := Load(func(name string) string {
		if name == "DATABASE_URL" {
			return want
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.DatabaseURL != want {
		t.Errorf("DatabaseURL = %q, want %q", got.DatabaseURL, want)
	}
}
