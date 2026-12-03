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
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/looker-open-source/looker-cli/internal/client"
	"github.com/looker-open-source/looker-cli/internal/config"
	v4 "github.com/looker-open-source/sdk-codegen/go/sdk/v4"
)

func resetSessionLoginFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"oauth", "text"} {
		f := sessionLoginCmd.Flags().Lookup(name)
		if f == nil {
			t.Fatalf("unknown session login flag %q", name)
		}
		if err := f.Value.Set(f.DefValue); err != nil {
			t.Fatalf("failed to reset session login flag %q: %v", name, err)
		}
		f.Changed = false
	}
}

func TestSessionLogin_SuTextReturnsImpersonatedToken(t *testing.T) {
	const (
		callerToken       = "caller_api3_token"
		impersonatedToken = "impersonated_user_42_token"
		existingDefault   = "existing_default_slot_token"
		targetUserID      = "42"
	)

	var (
		mu             sync.Mutex
		loginCalls     int
		loginUserCalls int
		loginUserAuth  []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/4.0/login":
			mu.Lock()
			loginCalls++
			mu.Unlock()
			_, _ = fmt.Fprintf(w, `{"access_token":%q,"token_type":"Bearer","expires_in":3600}`, callerToken)
		case "/api/4.0/login/" + targetUserID:
			mu.Lock()
			loginUserCalls++
			loginUserAuth = append(loginUserAuth, r.Header.Get("Authorization"))
			mu.Unlock()
			_, _ = fmt.Fprintf(w, `{"access_token":%q,"token_type":"Bearer","expires_in":3600}`, impersonatedToken)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}
	host, port := u.Hostname(), u.Port()

	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("LOOKERSDK_CLIENT_ID", "")
	t.Setenv("LOOKERSDK_CLIENT_SECRET", "")
	t.Setenv("LOOKERSDK_BASE_URL", "")
	origConfig := config.ConfigPathOverride
	config.ConfigPathOverride = filepath.Join(tmpDir, "config.yaml")
	t.Cleanup(func() {
		config.ConfigPathOverride = origConfig
		MockSDK = nil
		RootCmd.SetArgs(nil)
		resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "su", "ssl", "verify-ssl", "token-file", "profile")
		resetSessionLoginFlags(t)
	})

	// Seed an existing default slot entry to verify --su --text does not overwrite it.
	if err := client.StoreToken(host, "", existingDefault, "", "", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("StoreToken failed: %v", err)
	}

	t.Run("ClientCredentialsWithSuTextPrintsImpersonatedToken", func(t *testing.T) {
		MockSDK = nil
		resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "su", "ssl", "verify-ssl", "token-file", "profile")
		resetSessionLoginFlags(t)

		out, err := executeCommand(
			"session", "login",
			"--host", host,
			"--port", port,
			"--ssl=false",
			"--client-id", "api-id",
			"--client-secret", "api-secret",
			"--su", targetUserID,
			"--text",
		)
		if err != nil {
			t.Fatalf("session login --su --text failed: %v", err)
		}

		got := strings.TrimSpace(out)
		if got != impersonatedToken {
			t.Fatalf("printed token = %q, want %q", got, impersonatedToken)
		}

		mu.Lock()
		gotLoginCalls := loginCalls
		gotLoginUserCalls := loginUserCalls
		gotAuth := append([]string(nil), loginUserAuth...)
		mu.Unlock()

		if gotLoginCalls != 1 {
			t.Errorf("expected 1 /login call (for client credentials), got %d", gotLoginCalls)
		}
		if gotLoginUserCalls != 1 {
			t.Errorf("expected 1 /login/%s call, got %d", targetUserID, gotLoginUserCalls)
		}
		if len(gotAuth) != 1 || gotAuth[0] != "Bearer "+callerToken {
			t.Errorf("expected login_user authorized with caller token, got %v", gotAuth)
		}

		defEntry, err := client.GetTokenEntry(host, "")
		if err != nil {
			t.Fatalf("expected existing default token slot to remain intact: %v", err)
		}
		if defEntry.Token != existingDefault {
			t.Errorf("default slot token = %q, want %q", defEntry.Token, existingDefault)
		}
	})

	t.Run("BearerTokenWithSuTextPrintsImpersonatedToken", func(t *testing.T) {
		MockSDK = nil
		resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "su", "ssl", "verify-ssl", "token-file", "profile")
		resetSessionLoginFlags(t)

		out, err := executeCommand(
			"session", "login",
			"--host", host,
			"--port", port,
			"--ssl=false",
			"--token", "direct_caller_token",
			"--su", targetUserID,
			"--text",
		)
		if err != nil {
			t.Fatalf("session login --token --su --text failed: %v", err)
		}

		if got := strings.TrimSpace(out); got != impersonatedToken {
			t.Fatalf("printed token = %q, want %q", got, impersonatedToken)
		}
	})

	t.Run("ClientCredentialsTextWithoutSuPrintsCallerToken", func(t *testing.T) {
		MockSDK = nil
		resetRootFlags(t, "host", "port", "client-id", "client-secret", "token", "su", "ssl", "verify-ssl", "token-file", "profile")
		resetSessionLoginFlags(t)

		out, err := executeCommand(
			"session", "login",
			"--host", host,
			"--port", port,
			"--ssl=false",
			"--client-id", "api-id",
			"--client-secret", "api-secret",
			"--text",
		)
		if err != nil {
			t.Fatalf("session login --text failed: %v", err)
		}

		if got := strings.TrimSpace(out); got != callerToken {
			t.Fatalf("printed token = %q, want %q", got, callerToken)
		}
	})
}

func TestSessionLogout_DifferentHostDoesNotClearDefaultProfile(t *testing.T) {
	tmpDir := setupTempConfig(t)
	defer teardownTempConfig(t, tmpDir)
	resetRootFlags(t, "host", "profile", "su", "token-file")
	defer func() {
		MockSDK = nil
		RootCmd.SetArgs(nil)
		resetRootFlags(t, "host", "profile", "su", "token-file")
	}()

	t.Setenv("HOME", tmpDir)
	mockDoer := &statefulMockDoer{t: t}
	MockSDK = v4.NewLookerSDK(mockDoer)

	exp := time.Now().Add(time.Hour)
	cfg := &config.Config{
		Default: "prof1",
		Profiles: map[string]config.Profile{
			"prof1": {
				Host:         "profile-host.com",
				Port:         "1234",
				ClientID:     "prof-id",
				ClientSecret: "prof-sec",
				AccessToken:  "profile_tok_keep",
				RefreshToken: "profile_ref_keep",
				Expiration:   exp.Format(client.TimeFormat),
			},
		},
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}
	if err := client.StoreToken("other.example.invalid", "", "other_tok", "", "", exp); err != nil {
		t.Fatalf("failed to store other host token: %v", err)
	}

	if _, err := executeCommand("session", "logout", "--host", "other.example.invalid"); err != nil {
		t.Fatalf("session logout failed: %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	prof := loaded.Profiles["prof1"]
	if prof.AccessToken != "profile_tok_keep" || prof.RefreshToken != "profile_ref_keep" {
		t.Errorf("default profile tokens were cleared when logging out of another host: %+v", prof)
	}
	if _, err := client.GetTokenEntry("other.example.invalid", ""); err == nil {
		t.Errorf("expected other.example.invalid token to be deleted")
	}
}
