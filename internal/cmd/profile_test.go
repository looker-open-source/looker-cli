// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/looker-open-source/looker-cli/internal/client"
	"github.com/looker-open-source/looker-cli/internal/config"
	v4 "github.com/looker-open-source/sdk-codegen/go/sdk/v4"
)

func setupTempConfig(t *testing.T) string {
	t.Helper()
	// Create temp dir in current directory (internal/cmd) to keep it in workspace
	tmpDir, err := os.MkdirTemp(".", "gzr-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	absTmpDir, err := filepath.Abs(tmpDir)
	if err != nil {
		t.Fatalf("failed to get absolute path: %v", err)
	}
	configPath := filepath.Join(absTmpDir, "config.yaml")
	config.ConfigPathOverride = configPath
	return absTmpDir
}

func teardownTempConfig(t *testing.T, tmpDir string) {
	t.Helper()
	_ = os.RemoveAll(tmpDir)
	config.ConfigPathOverride = ""
}

func executeCommand(args ...string) (string, error) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	RootCmd.SetArgs(args)
	err := RootCmd.Execute()

	_ = w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String(), err
}

func resetProfileAddFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"host", "port", "client-id", "client-secret", "token", "refresh-token"} {
		f := profileAddCmd.Flags().Lookup(name)
		if f == nil {
			t.Fatalf("unknown profile add flag %q", name)
		}
		if err := f.Value.Set(f.DefValue); err != nil {
			t.Fatalf("failed to reset profile add flag %q: %v", name, err)
		}
		f.Changed = false
	}
}

func TestProfileCommands(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)
	defer func() {
		RootCmd.SetArgs(nil)
		resetRootFlags(t, "ssl")
		resetProfileAddFlags(t)
	}()

	// 1. List profiles (empty)
	out, err := executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if !strings.Contains(out, "No profiles found.") {
		t.Errorf("expected 'No profiles found.', got %q", out)
	}

	// 2. Add profile
	out, err = executeCommand("profile", "add", "test-prof", "--host", "test.looker.com", "--port", "19999", "--client-id", "id1", "--client-secret", "sec1")
	if err != nil {
		t.Fatalf("profile add failed: %v", err)
	}
	if !strings.Contains(out, "Profile \"test-prof\" added.") {
		t.Errorf("expected success message, got %q", out)
	}

	// 3. List profiles again
	out, err = executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if !strings.Contains(out, "* test-prof (test.looker.com:19999)") {
		t.Errorf("expected '* test-prof (test.looker.com:19999)', got %q", out)
	}

	// 4. Add another profile with --ssl=false
	_, err = executeCommand("profile", "add", "test-prof2", "--host", "test2.looker.com", "--port", "20000", "--ssl=false")
	if err != nil {
		t.Fatalf("profile add failed: %v", err)
	}

	cfgCheck, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if cfgCheck.Profiles["test-prof2"].SSL == nil || *cfgCheck.Profiles["test-prof2"].SSL != false {
		t.Errorf("expected test-prof2 SSL to be false, got %v", cfgCheck.Profiles["test-prof2"].SSL)
	}

	// 5. List profiles (check default marker)
	out, err = executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if !strings.Contains(out, "* test-prof ") || !strings.Contains(out, "  test-prof2 ") {
		t.Errorf("expected test-prof to be default, got %q", out)
	}

	// 6. Use profile
	out, err = executeCommand("profile", "use", "test-prof2")
	if err != nil {
		t.Fatalf("profile use failed: %v", err)
	}
	if !strings.Contains(out, "Using profile \"test-prof2\" as default.") {
		t.Errorf("expected success message, got %q", out)
	}

	// 7. List profiles (check default marker changed)
	out, err = executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if !strings.Contains(out, "  test-prof ") || !strings.Contains(out, "* test-prof2 ") {
		t.Errorf("expected test-prof2 to be default, got %q", out)
	}

	// 8. Remove profile
	out, err = executeCommand("profile", "rm", "test-prof")
	if err != nil {
		t.Fatalf("profile rm failed: %v", err)
	}
	if !strings.Contains(out, "Profile \"test-prof\" deleted.") {
		t.Errorf("expected success message, got %q", out)
	}

	// 9. List profiles (check removed)
	out, err = executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if strings.Contains(out, "test-prof ") {
		t.Errorf("expected test-prof to be removed, got %q", out)
	}
	if !strings.Contains(out, "* test-prof2 ") {
		t.Errorf("expected test-prof2 to still exist and be default, got %q", out)
	}
}

func TestInitClient_Profile(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)

	// Create a profile
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	cfg.Profiles["prof1"] = config.Profile{
		Host:         "profile-host.com",
		Port:         "1234",
		ClientID:     "prof-id",
		ClientSecret: "prof-sec",
	}
	cfg.Default = "prof1"
	err = cfg.Save()
	if err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Reset flags to default/unchanged
	_ = RootCmd.PersistentFlags().Set("host", "localhost")
	_ = RootCmd.PersistentFlags().Set("port", "19999")
	_ = RootCmd.PersistentFlags().Set("client-id", "")
	_ = RootCmd.PersistentFlags().Set("client-secret", "")
	_ = RootCmd.PersistentFlags().Set("ssl", "true")
	_ = RootCmd.PersistentFlags().Set("verify-ssl", "true")
	RootCmd.PersistentFlags().Lookup("host").Changed = false
	RootCmd.PersistentFlags().Lookup("port").Changed = false
	RootCmd.PersistentFlags().Lookup("client-id").Changed = false
	RootCmd.PersistentFlags().Lookup("client-secret").Changed = false
	RootCmd.PersistentFlags().Lookup("ssl").Changed = false
	RootCmd.PersistentFlags().Lookup("verify-ssl").Changed = false
	cfgProfile = ""

	t.Run("Default profile is used when no flags are set", func(t *testing.T) {
		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Host != "profile-host.com" {
			t.Errorf("expected host 'profile-host.com' from profile, got '%s'", wrapper.Host)
		}
		if wrapper.Session.Config.BaseUrl != "https://profile-host.com:1234" {
			t.Errorf("expected base URL 'https://profile-host.com:1234', got '%s'", wrapper.Session.Config.BaseUrl)
		}
		if wrapper.Session.Config.ClientId != "prof-id" {
			t.Errorf("expected client ID 'prof-id', got '%s'", wrapper.Session.Config.ClientId)
		}
	})

	t.Run("Explicit profile flag overrides default profile", func(t *testing.T) {
		// Add another profile
		cfg, _ := config.Load()
		cfg.Profiles["prof2"] = config.Profile{
			Host:         "profile2-host.com",
			Port:         "5678",
			ClientID:     "prof2-id",
			ClientSecret: "prof2-sec",
		}
		_ = cfg.Save()

		// Set profile flag
		_ = RootCmd.PersistentFlags().Set("profile", "prof2")

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Host != "profile2-host.com" {
			t.Errorf("expected host 'profile2-host.com', got '%s'", wrapper.Host)
		}
		// Reset profile flag for next tests
		_ = RootCmd.PersistentFlags().Set("profile", "")
		cfgProfile = ""
	})

	t.Run("Explicit flags override profile values", func(t *testing.T) {
		_ = RootCmd.PersistentFlags().Set("profile", "prof1")
		_ = RootCmd.PersistentFlags().Set("host", "override-host.com")
		RootCmd.PersistentFlags().Lookup("host").Changed = true
		defer func() {
			resetRootFlags(t, "profile", "host")
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Host != "override-host.com" {
			t.Errorf("expected host 'override-host.com', got '%s'", wrapper.Host)
		}
		// Port should still come from explicit profile
		if wrapper.Session.Config.BaseUrl != "https://override-host.com:1234" {
			t.Errorf("expected base URL 'https://override-host.com:1234', got '%s'", wrapper.Session.Config.BaseUrl)
		}
	})

	t.Run("Explicit host targeting different host ignores default profile", func(t *testing.T) {
		falseVal := false
		future := time.Now().Add(time.Hour).Format(client.TimeFormat)
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("failed to load config: %v", err)
		}
		origDefault := cfg.Default
		cfg.Profiles["prof-default-custom"] = config.Profile{
			Host:         "profile-host.com",
			Port:         "1234",
			ClientID:     "prof-id",
			ClientSecret: "prof-sec",
			AccessToken:  "prof-access-tok",
			RefreshToken: "prof-refresh-tok",
			Expiration:   future,
			SSL:          &falseVal,
			VerifySSL:    &falseVal,
		}
		cfg.Default = "prof-default-custom"
		if err := cfg.Save(); err != nil {
			t.Fatalf("failed to save config: %v", err)
		}
		defer func() {
			cfg.Default = origDefault
			delete(cfg.Profiles, "prof-default-custom")
			_ = cfg.Save()
			resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "ssl", "verify-ssl", "profile")
		}()

		t.Setenv("LOOKERSDK_CLIENT_ID", "")
		t.Setenv("LOOKERSDK_CLIENT_SECRET", "")
		t.Setenv("LOOKERSDK_BASE_URL", "")
		t.Setenv("LOOKERSDK_VERIFY_SSL", "")
		t.Setenv("HOME", t.TempDir())

		// Without credentials for the other host, initClient must not reuse default profile credentials/tokens.
		_ = RootCmd.PersistentFlags().Set("host", "other.example.invalid")
		RootCmd.PersistentFlags().Lookup("host").Changed = true
		if _, err := initClient(context.Background(), false); err == nil {
			t.Fatal("expected initClient to fail when no credentials exist for other.example.invalid")
		}

		// With explicit token for the other host, default profile credentials/TLS/port/profile must not be inherited.
		_ = RootCmd.PersistentFlags().Set("token", "other-host-tok")
		RootCmd.PersistentFlags().Lookup("token").Changed = true
		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient with explicit token failed: %v", err)
		}
		if wrapper.Host != "other.example.invalid" {
			t.Errorf("wrapper.Host = %q, want %q", wrapper.Host, "other.example.invalid")
		}
		if wrapper.ActiveProfile != "" {
			t.Errorf("wrapper.ActiveProfile = %q, want empty", wrapper.ActiveProfile)
		}
		if wrapper.Session.Config.ClientId != "" || wrapper.Session.Config.ClientSecret != "" {
			t.Errorf("expected empty client credentials, got id=%q secret=%q", wrapper.Session.Config.ClientId, wrapper.Session.Config.ClientSecret)
		}
		if got := wrapper.Session.Config.Headers["Authorization"]; got != "Bearer other-host-tok" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer other-host-tok")
		}
		if !wrapper.Session.Config.VerifySsl {
			t.Errorf("expected VerifySsl=true (default), got false from default profile")
		}
		if wrapper.Session.Config.BaseUrl != "https://other.example.invalid:19999" {
			t.Errorf("BaseUrl = %q, want %q", wrapper.Session.Config.BaseUrl, "https://other.example.invalid:19999")
		}

		// With host-keyed .netrc entry for the other host, netrc credentials are used instead of default profile.
		resetRootFlags(t, "token")
		homeWithNetrc := t.TempDir()
		t.Setenv("HOME", homeWithNetrc)
		netrcPath := filepath.Join(homeWithNetrc, ".netrc")
		if err := os.WriteFile(netrcPath, []byte("machine other.example.invalid login netrc-id password netrc-sec\n"), 0o600); err != nil {
			t.Fatalf("failed to write .netrc: %v", err)
		}
		wrapper, err = initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient with .netrc failed: %v", err)
		}
		if wrapper.ActiveProfile != "" {
			t.Errorf("wrapper.ActiveProfile = %q, want empty", wrapper.ActiveProfile)
		}
		if wrapper.Session.Config.ClientId != "netrc-id" || wrapper.Session.Config.ClientSecret != "netrc-sec" {
			t.Errorf("expected netrc credentials, got id=%q secret=%q", wrapper.Session.Config.ClientId, wrapper.Session.Config.ClientSecret)
		}
		if got := wrapper.Session.Config.Headers["Authorization"]; got != "" {
			t.Errorf("expected no inherited Authorization header, got %q", got)
		}
		if !wrapper.Session.Config.VerifySsl {
			t.Errorf("expected VerifySsl=true (default), got false from default profile")
		}
	})

	t.Run("Explicit host matching default profile host reuses default profile", func(t *testing.T) {
		resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "ssl", "verify-ssl", "profile")
		defer resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "ssl", "verify-ssl", "profile")

		_ = RootCmd.PersistentFlags().Set("host", "https://PROFILE-HOST.COM/")
		RootCmd.PersistentFlags().Lookup("host").Changed = true

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}
		if wrapper.ActiveProfile != "prof1" {
			t.Errorf("wrapper.ActiveProfile = %q, want %q", wrapper.ActiveProfile, "prof1")
		}
		if wrapper.Session.Config.ClientId != "prof-id" {
			t.Errorf("ClientId = %q, want %q", wrapper.Session.Config.ClientId, "prof-id")
		}
		if wrapper.Session.Config.BaseUrl != "https://PROFILE-HOST.COM:1234" {
			t.Errorf("BaseUrl = %q, want %q", wrapper.Session.Config.BaseUrl, "https://PROFILE-HOST.COM:1234")
		}
	})

	t.Run("Profile verify-ssl is used when flag is omitted", func(t *testing.T) {
		cfg, _ := config.Load()
		falseVal := false
		cfg.Profiles["prof-no-ssl"] = config.Profile{
			Host:         "profile-host.com",
			Port:         "1234",
			ClientID:     "prof-id",
			ClientSecret: "prof-sec",
			VerifySSL:    &falseVal,
		}
		_ = cfg.Save()
		_ = RootCmd.PersistentFlags().Set("profile", "prof-no-ssl")
		defer func() {
			_ = RootCmd.PersistentFlags().Set("profile", "")
			cfgProfile = ""
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Session.Config.VerifySsl {
			t.Errorf("expected verifySSL to be false from profile, got true")
		}
	})

	t.Run("Explicit verify-ssl flag overrides profile value", func(t *testing.T) {
		cfg, _ := config.Load()
		falseVal := false
		cfg.Profiles["prof-no-ssl"] = config.Profile{
			Host:         "profile-host.com",
			Port:         "1234",
			ClientID:     "prof-id",
			ClientSecret: "prof-sec",
			VerifySSL:    &falseVal,
		}
		_ = cfg.Save()
		_ = RootCmd.PersistentFlags().Set("profile", "prof-no-ssl")
		_ = RootCmd.PersistentFlags().Set("verify-ssl", "true")
		RootCmd.PersistentFlags().Lookup("verify-ssl").Changed = true
		defer func() {
			_ = RootCmd.PersistentFlags().Set("profile", "")
			cfgProfile = ""
			_ = RootCmd.PersistentFlags().Set("verify-ssl", "true")
			RootCmd.PersistentFlags().Lookup("verify-ssl").Changed = false
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if !wrapper.Session.Config.VerifySsl {
			t.Errorf("expected verifySSL to be true from flag, got false")
		}
	})

	t.Run("Profile ssl is used when flag is omitted", func(t *testing.T) {
		cfg, _ := config.Load()
		falseVal := false
		cfg.Profiles["prof-no-https"] = config.Profile{
			Host:         "profile-host.com",
			Port:         "1234",
			ClientID:     "prof-id",
			ClientSecret: "prof-sec",
			SSL:          &falseVal,
		}
		_ = cfg.Save()
		_ = RootCmd.PersistentFlags().Set("profile", "prof-no-https")
		_ = RootCmd.PersistentFlags().Set("ssl", "true")
		RootCmd.PersistentFlags().Lookup("ssl").Changed = false
		defer func() {
			_ = RootCmd.PersistentFlags().Set("profile", "")
			cfgProfile = ""
			_ = RootCmd.PersistentFlags().Set("ssl", "true")
			if flag := RootCmd.PersistentFlags().Lookup("ssl"); flag != nil {
				flag.Changed = false
			}
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Session.Config.BaseUrl != "http://profile-host.com:1234" {
			t.Errorf("expected base URL 'http://profile-host.com:1234', got '%s'", wrapper.Session.Config.BaseUrl)
		}
	})

	t.Run("Explicit ssl flag overrides profile value", func(t *testing.T) {
		cfg, _ := config.Load()
		falseVal := false
		cfg.Profiles["prof-no-https"] = config.Profile{
			Host:         "profile-host.com",
			Port:         "1234",
			ClientID:     "prof-id",
			ClientSecret: "prof-sec",
			SSL:          &falseVal,
		}
		_ = cfg.Save()
		_ = RootCmd.PersistentFlags().Set("profile", "prof-no-https")
		_ = RootCmd.PersistentFlags().Set("ssl", "true")
		RootCmd.PersistentFlags().Lookup("ssl").Changed = true
		defer func() {
			_ = RootCmd.PersistentFlags().Set("profile", "")
			cfgProfile = ""
			_ = RootCmd.PersistentFlags().Set("ssl", "true")
			RootCmd.PersistentFlags().Lookup("ssl").Changed = false
			_ = RootCmd.PersistentFlags().Set("ssl", "true")
			if flag := RootCmd.PersistentFlags().Lookup("ssl"); flag != nil {
				flag.Changed = false
			}
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}

		if wrapper.Session.Config.BaseUrl != "https://profile-host.com:1234" {
			t.Errorf("expected base URL 'https://profile-host.com:1234', got '%s'", wrapper.Session.Config.BaseUrl)
		}
	})
}

func TestSessionLogout_DeletesTokens(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)
	resetRootFlags(t, "host", "profile", "su", "token-file")
	defer func() {
		RootCmd.SetArgs(nil)
		resetRootFlags(t, "host", "profile", "su", "token-file")
	}()

	origHome := os.Getenv("HOME")
	defer func() { _ = os.Setenv("HOME", origHome) }()
	_ = os.Setenv("HOME", tmpDir)

	mockDoer := &statefulMockDoer{t: t}
	MockSDK = v4.NewLookerSDK(mockDoer)
	defer func() { MockSDK = nil }()

	exp := time.Now().Add(1 * time.Hour)
	cfg := &config.Config{
		Default: "prof1",
		Profiles: map[string]config.Profile{
			"prof1": {
				Host:         "profile-host.com",
				Port:         "1234",
				ClientID:     "prof-id",
				ClientSecret: "prof-sec",
				AccessToken:  "session_tok_123",
				RefreshToken: "refresh_tok_456",
				Expiration:   exp.Format(client.TimeFormat),
			},
		},
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	if err := client.StoreToken("profile-host.com", "", "file_tok_123", "file_refresh_456", "prof-id", exp); err != nil {
		t.Fatalf("failed to store token in file: %v", err)
	}

	out, err := executeCommand("session", "logout")
	if err != nil {
		t.Fatalf("session logout failed: %v", err)
	}
	if !strings.Contains(out, "Logged out.") {
		t.Errorf("expected 'Logged out.', got %q", out)
	}

	loadedCfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	prof := loadedCfg.Profiles["prof1"]
	if prof.AccessToken != "" || prof.RefreshToken != "" || prof.Expiration != "" {
		t.Errorf("expected profile auth token fields to be cleared after logout, got %+v", prof)
	}
	if prof.ClientID != "prof-id" || prof.ClientSecret != "prof-sec" {
		t.Errorf("expected profile client credentials to be preserved, got %+v", prof)
	}

	if _, err := client.GetTokenEntry("profile-host.com", ""); err == nil {
		t.Errorf("expected token in token file to be deleted after logout")
	}
}

func TestProfileCommands_CleanHost(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)
	defer func() {
		RootCmd.SetArgs(nil)
		resetProfileAddFlags(t)
	}()

	// Add profile with https:// and trailing slash
	out, err := executeCommand("profile", "add", "prof-https", "--host", "https://test-https.looker.com/", "--port", "19999")
	if err != nil {
		t.Fatalf("profile add failed: %v", err)
	}
	if !strings.Contains(out, "Profile \"prof-https\" added.") {
		t.Errorf("expected success message, got %q", out)
	}

	// Add profile with http:// and trailing slash
	_, err = executeCommand("profile", "add", "prof-http", "--host", "http://test-http.looker.com/", "--port", "19999")
	if err != nil {
		t.Fatalf("profile add failed: %v", err)
	}

	// Add profile with trailing slash only
	_, err = executeCommand("profile", "add", "prof-slash", "--host", "test-slash.looker.com/", "--port", "19999")
	if err != nil {
		t.Fatalf("profile add failed: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}

	if h := cfg.Profiles["prof-https"].Host; h != "test-https.looker.com" {
		t.Errorf("expected host 'test-https.looker.com', got %q", h)
	}
	if h := cfg.Profiles["prof-http"].Host; h != "test-http.looker.com" {
		t.Errorf("expected host 'test-http.looker.com', got %q", h)
	}
	if h := cfg.Profiles["prof-slash"].Host; h != "test-slash.looker.com" {
		t.Errorf("expected host 'test-slash.looker.com', got %q", h)
	}

	// List profiles and verify cleaned hostnames
	out, err = executeCommand("profile", "ls")
	if err != nil {
		t.Fatalf("profile ls failed: %v", err)
	}
	if !strings.Contains(out, "prof-https (test-https.looker.com:19999)") {
		t.Errorf("expected cleaned host in ls output, got %q", out)
	}
	if !strings.Contains(out, "prof-http (test-http.looker.com:19999)") {
		t.Errorf("expected cleaned host in ls output, got %q", out)
	}
	if !strings.Contains(out, "prof-slash (test-slash.looker.com:19999)") {
		t.Errorf("expected cleaned host in ls output, got %q", out)
	}
}

func TestInitClient_CleanHost(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)
	resetRootFlags(t, "ssl")
	defer resetRootFlags(t, "ssl")

	origBaseURL, hasBaseURL := os.LookupEnv("LOOKERSDK_BASE_URL")
	_ = os.Unsetenv("LOOKERSDK_BASE_URL")
	defer func() {
		if hasBaseURL {
			_ = os.Setenv("LOOKERSDK_BASE_URL", origBaseURL)
		} else {
			_ = os.Unsetenv("LOOKERSDK_BASE_URL")
		}
	}()

	_ = RootCmd.PersistentFlags().Set("token", "dummy_token")
	RootCmd.PersistentFlags().Lookup("token").Changed = true
	defer func() {
		_ = RootCmd.PersistentFlags().Set("token", "")
		RootCmd.PersistentFlags().Lookup("token").Changed = false
	}()

	testCases := []struct {
		name     string
		cliHost  string
		wantHost string
		wantBase string
	}{
		{
			name:     "https prefix and trailing slash",
			cliHost:  "https://cli-test.looker.com/",
			wantHost: "cli-test.looker.com",
			wantBase: "https://cli-test.looker.com:19999",
		},
		{
			name:     "http prefix and trailing slash",
			cliHost:  "http://cli-test.looker.com/",
			wantHost: "cli-test.looker.com",
			wantBase: "https://cli-test.looker.com:19999",
		},
		{
			name:     "trailing slash only",
			cliHost:  "cli-test.looker.com/",
			wantHost: "cli-test.looker.com",
			wantBase: "https://cli-test.looker.com:19999",
		},
		{
			name:     "https prefix without trailing slash",
			cliHost:  "https://cli-test.looker.com",
			wantHost: "cli-test.looker.com",
			wantBase: "https://cli-test.looker.com:19999",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_ = RootCmd.PersistentFlags().Set("host", tc.cliHost)
			_ = RootCmd.PersistentFlags().Set("port", "19999")
			RootCmd.PersistentFlags().Lookup("host").Changed = true
			RootCmd.PersistentFlags().Lookup("port").Changed = false
			defer func() {
				_ = RootCmd.PersistentFlags().Set("host", "localhost")
				RootCmd.PersistentFlags().Lookup("host").Changed = false
			}()

			wrapper, err := initClient(context.Background(), false)
			if err != nil {
				t.Fatalf("initClient failed: %v", err)
			}
			if wrapper.Host != tc.wantHost {
				t.Errorf("wrapper.Host = %q, want %q", wrapper.Host, tc.wantHost)
			}
			if wrapper.Session.Config.BaseUrl != tc.wantBase {
				t.Errorf("BaseUrl = %q, want %q", wrapper.Session.Config.BaseUrl, tc.wantBase)
			}
		})
	}

	t.Run("Profile with unstripped host is cleaned on load", func(t *testing.T) {
		cfg := &config.Config{
			Default: "raw-prof",
			Profiles: map[string]config.Profile{
				"raw-prof": {
					Host:         "https://raw-profile-host.com/",
					Port:         "1234",
					ClientID:     "prof-id",
					ClientSecret: "prof-sec",
				},
			},
		}
		if err := cfg.Save(); err != nil {
			t.Fatalf("cfg.Save failed: %v", err)
		}

		_ = RootCmd.PersistentFlags().Set("host", "localhost")
		RootCmd.PersistentFlags().Lookup("host").Changed = false
		cfgProfile = "raw-prof"
		defer func() {
			cfgProfile = ""
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}
		if wrapper.Host != "raw-profile-host.com" {
			t.Errorf("wrapper.Host = %q, want 'raw-profile-host.com'", wrapper.Host)
		}
		if wrapper.Session.Config.BaseUrl != "https://raw-profile-host.com:1234" {
			t.Errorf("BaseUrl = %q, want 'https://raw-profile-host.com:1234'", wrapper.Session.Config.BaseUrl)
		}
	})

	t.Run("LOOKERSDK_BASE_URL with unstripped host is cleaned", func(t *testing.T) {
		cfg := &config.Config{}
		if err := cfg.Save(); err != nil {
			t.Fatalf("cfg.Save failed: %v", err)
		}

		_ = os.Setenv("LOOKERSDK_BASE_URL", "https://env-test.looker.com:20000/")
		defer func() {
			_ = os.Unsetenv("LOOKERSDK_BASE_URL")
		}()

		_ = RootCmd.PersistentFlags().Set("host", "localhost")
		RootCmd.PersistentFlags().Lookup("host").Changed = false
		defer func() {
			_ = RootCmd.PersistentFlags().Set("host", "localhost")
			RootCmd.PersistentFlags().Lookup("host").Changed = false
		}()

		wrapper, err := initClient(context.Background(), false)
		if err != nil {
			t.Fatalf("initClient failed: %v", err)
		}
		if wrapper.Host != "env-test.looker.com" {
			t.Errorf("wrapper.Host = %q, want 'env-test.looker.com'", wrapper.Host)
		}
		if wrapper.Session.Config.BaseUrl != "https://env-test.looker.com:20000" {
			t.Errorf("BaseUrl = %q, want 'https://env-test.looker.com:20000'", wrapper.Session.Config.BaseUrl)
		}
	})
}
