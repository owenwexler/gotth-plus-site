package config

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestIsProduction(t *testing.T) {
	for goEnv, want := range map[string]bool{"production": true, "development": false, "": false, "Production": false} {
		if got := (Env{GoEnv: goEnv}).IsProduction(); got != want {
			t.Errorf("GoEnv=%q: IsProduction() = %v, want %v", goEnv, got, want)
		}
	}
}

// production returns a complete production environment, with set on top.
func production(set map[string]string) func(string) string {
	vars := map[string]string{
		"GoEnv":        "production",
		"Port":         "8080",
		"AllowedHosts": "example.com",
	}
	for k, v := range set {
		vars[k] = v
	}

	return func(name string) string { return vars[name] }
}

func TestParse(t *testing.T) {
	env, err := parse(production(map[string]string{"ListenHost": "0.0.0.0", "AllowedHosts": "example.com, www.example.com,"}))
	if err != nil {
		t.Fatal(err)
	}
	if env.ListenHost != "0.0.0.0" || !slices.Equal(env.AllowedHosts, []string{"example.com", "www.example.com"}) {
		t.Errorf("ListenHost %q, AllowedHosts %q", env.ListenHost, env.AllowedHosts)
	}

	// development needs only a mode and a port, and stays off the network
	dev := map[string]string{"GoEnv": "development", "Port": "3000"}
	env, err = parse(func(name string) string { return dev[name] })
	if err != nil {
		t.Fatal(err)
	}
	if env.ListenHost != "127.0.0.1" || env.AllowedHosts != nil {
		t.Errorf("development: ListenHost %q, AllowedHosts %q", env.ListenHost, env.AllowedHosts)
	}
}

func TestParseRefuses(t *testing.T) {
	for _, tt := range []struct{ name, key, value, want string }{
		{"no mode", "GoEnv", "", "GoEnv must be"},
		{"unknown mode", "GoEnv", "prod", "GoEnv must be"},
		{"no port", "Port", "", "Port must be set"},
		{"port is not a number", "Port", "http", "Port must be a number"},
		{"port out of range", "Port", "70000", "Port must be a number"},
		{"listen host is a name", "ListenHost", "example.com", "ListenHost must be"},
		{"listen host has a port", "ListenHost", "0.0.0.0:80", "ListenHost must be"},
		{"no hosts in production", "AllowedHosts", " , ", "AllowedHosts must be set"},
		{"host with a scheme", "AllowedHosts", "https://example.com", "AllowedHosts:"},
		{"host with a port", "AllowedHosts", "example.com:443", "AllowedHosts:"},
		{"host with a path", "AllowedHosts", "example.com/app", "AllowedHosts:"},
		{"wildcard host", "AllowedHosts", "*.example.com", "AllowedHosts:"},
		{"proxy is a name", "TrustedProxies", "caddy", "TrustedProxies:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(production(map[string]string{tt.key: tt.value}))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestParseReportsEveryProblem(t *testing.T) {
	_, err := parse(func(name string) string { return map[string]string{"GoEnv": "production"}[name] })
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"Port must be set", "AllowedHosts must be set"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error is missing %q:\n%v", want, err)
		}
	}
}

// godotenv's own error for a malformed file repeats the line, which may be a secret.
func TestMalformedDotEnvIsNotRepeated(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := loadDotEnv(); err != nil {
		t.Errorf("no .env: %v, want nil", err)
	}
	if err := os.WriteFile(".env", []byte("DatabasePath hunter2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadDotEnv(); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error = %v; want one that does not repeat the line", err)
	}
}

func TestParseTrustedProxies(t *testing.T) {
	nets, err := ParseTrustedProxies(" 127.0.0.1 , 172.18.0.0/16,, ::1 ")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"127.0.0.1/32", "172.18.0.0/16", "::1/128"}
	if len(nets) != len(want) {
		t.Fatalf("got %d networks, want %d", len(nets), len(want))
	}
	for i, n := range nets {
		if n.String() != want[i] {
			t.Errorf("network %d = %s, want %s", i, n, want[i])
		}
	}

	if nets, err := ParseTrustedProxies(""); err != nil || len(nets) != 0 {
		t.Errorf("empty: got %v, %v; want no networks and no error", nets, err)
	}

	for _, bad := range []string{"localhost", "10.0.0.0/33", "not/a/net"} {
		if _, err := ParseTrustedProxies(bad); err == nil {
			t.Errorf("ParseTrustedProxies(%q): want an error", bad)
		}
	}
}

// The migrator runs before the server, in an environment that may hold nothing but the database's path.
func TestGetDatabasePathNeedsNoOtherSetting(t *testing.T) {
	t.Chdir(t.TempDir()) // no .env
	for _, name := range []string{"GoEnv", "Port", "AllowedHosts", "DatabasePath"} {
		t.Setenv(name, "")
	}
	if got := GetDatabasePath(); got != "app.db" {
		t.Errorf("default path = %q, want app.db", got)
	}
	t.Setenv("DatabasePath", "/data/app.db")
	if got := GetDatabasePath(); got != "/data/app.db" {
		t.Errorf("path = %q, want /data/app.db", got)
	}
}
