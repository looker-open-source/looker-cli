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
	"archive/tar"
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/looker-open-source/sdk-codegen/go/rtl"
	v4 "github.com/looker-open-source/sdk-codegen/go/sdk/v4"
)

func TestSanitizeFilename(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "Sales Report 2026", want: "Sales Report 2026"},
		{name: "unix separator", in: "a/b", want: "a_b"},
		{name: "windows separator", in: `a\b`, want: "a_b"},
		{name: "parent prefix unix", in: "../outside", want: ".._outside"},
		{name: "parent prefix windows", in: `..\outside`, want: ".._outside"},
		{name: "reserved chars", in: `a:b*c?d"e<f>g|h`, want: "a_b_c_d_e_f_g_h"},
		{name: "control chars", in: "a\x00b\nc\x7fd", want: "a_b_c_d"},
		{name: "dot", in: ".", want: "_"},
		{name: "dotdot", in: "..", want: "__"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeFilename(tc.in)
			if got != tc.want {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tc.in, got, tc.want)
			}
			if strings.ContainsAny(got, `/\`) {
				t.Errorf("sanitizeFilename(%q) still contains path separator: %q", tc.in, got)
			}
		})
	}
}

func TestSafeJoinUnderDir(t *testing.T) {
	baseDir := t.TempDir()

	t.Run("accepts single clean filename", func(t *testing.T) {
		got, err := safeJoinUnderDir(baseDir, "Model_sales.json")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := filepath.Join(baseDir, "Model_sales.json")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("accepts sanitized malformed names", func(t *testing.T) {
		for _, raw := range []string{"../outside", `..\outside`, "a/b", `a\b`, "..", "."} {
			name := fmt.Sprintf("Item_%s.json", sanitizeFilename(raw))
			got, err := safeJoinUnderDir(baseDir, name)
			if err != nil {
				t.Fatalf("safeJoinUnderDir(%q) failed: %v", name, err)
			}
			rel, err := filepath.Rel(baseDir, got)
			if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
				t.Errorf("resolved path %q is not inside %q (rel=%q, err=%v)", got, baseDir, rel, err)
			}
		}
	})

	t.Run("rejects unsanitized separators and parent references", func(t *testing.T) {
		invalid := []string{
			"",
			".",
			"..",
			"../outside",
			`..\outside`,
			"a/b",
			`a\b`,
			"/absolute.json",
		}
		for _, name := range invalid {
			if got, err := safeJoinUnderDir(baseDir, name); err == nil {
				t.Errorf("safeJoinUnderDir(%q) succeeded with %q, want error", name, got)
			}
		}
	})
}

func TestValidateArchiveEntryName(t *testing.T) {
	valid := []string{
		"Folder_1_Root/Folder_1_Root.json",
		"Folder_1_Root/Look_2_a_b.json",
		"Folder_1_Root/Sub/Dashboard_3_.._outside.json",
	}
	for _, name := range valid {
		if err := validateArchiveEntryName(name); err != nil {
			t.Errorf("validateArchiveEntryName(%q) returned unexpected error: %v", name, err)
		}
	}

	invalid := []string{
		"",
		"/leading/slash.json",
		"../outside.json",
		"Folder_1/../outside.json",
		`Folder_1\back.json`,
		"./current.json",
	}
	for _, name := range invalid {
		if err := validateArchiveEntryName(name); err == nil {
			t.Errorf("validateArchiveEntryName(%q) succeeded, want error", name)
		}
	}
}

func TestCatAndExportDir_SanitizesMalformedNamesAndKeepsFilesInDir(t *testing.T) {
	marshalInto := func(result interface{}, v interface{}) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, result)
	}

	malformedName := `../outside/a\b`

	MockSDK = v4.NewLookerSDK(funcDoer(func(result interface{}, method, ver, path string, reqPars map[string]interface{}, body interface{}, options *rtl.ApiSettings) error {
		switch {
		case method == "GET" && strings.HasPrefix(path, "/lookml_models/"):
			return marshalInto(result, v4.LookmlModel{Name: ptr(malformedName)})
		case method == "GET" && strings.HasPrefix(path, "/model_sets/"):
			return marshalInto(result, v4.ModelSet{Id: ptr("5"), Name: ptr(malformedName)})
		case method == "GET" && strings.HasPrefix(path, "/permission_sets/"):
			return marshalInto(result, v4.PermissionSet{Id: ptr("3"), Name: ptr(malformedName)})
		case method == "GET" && strings.HasPrefix(path, "/dashboards/"):
			return marshalInto(result, v4.Dashboard{Id: ptr(`../dash\1`), Title: ptr(malformedName)})
		case method == "GET" && strings.HasPrefix(path, "/looks/"):
			return marshalInto(result, v4.LookWithQuery{Id: ptr(`../look\1`), Title: ptr(malformedName)})
		case method == "GET" && path == "/alerts/search":
			return marshalInto(result, []v4.Alert{})
		case method == "GET" && strings.HasPrefix(path, "/alerts/"):
			return marshalInto(result, v4.Alert{Id: ptr("42"), CustomTitle: ptr(malformedName)})
		case method == "GET" && strings.HasPrefix(path, "/scheduled_plans/"):
			return marshalInto(result, v4.ScheduledPlan{Id: ptr("77"), Name: ptr(malformedName)})
		case method == "GET" && path == "/folders/100/children":
			return marshalInto(result, []v4.Folder{})
		case method == "GET" && strings.HasPrefix(path, "/folders/"):
			return marshalInto(result, v4.Folder{
				Id:   ptr("100"),
				Name: malformedName,
				Looks: &[]v4.LookWithDashboards{
					{Id: ptr(`../look\1`), Title: ptr(malformedName)},
				},
				Dashboards: &[]v4.DashboardBase{
					{Id: ptr(`../dash\1`), Title: ptr(malformedName)},
				},
			})
		default:
			return fmt.Errorf("unexpected mock request: %s %s", method, path)
		}
	}))
	t.Cleanup(func() {
		MockSDK = nil
		RootCmd.SetArgs(nil)
		alertCatDir = ""
		dashboardCatDir = ""
		folderCatDir = ""
		folderExportDir = ""
		folderExportZip = ""
		folderExportTar = ""
		folderExportTgz = ""
		folderExportExclude = nil
		lookCatDir = ""
		modelCatDir = ""
		modelSetCatDir = ""
		permissionSetCatDir = ""
		planCatDir = ""
	})

	parentDir := t.TempDir()
	outDir := filepath.Join(parentDir, "export_target")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("failed to create outDir: %v", err)
	}

	commands := [][]string{
		{"model", "cat", malformedName, "--dir", outDir},
		{"model", "set", "cat", "5", "--dir", outDir},
		{"permission", "set", "cat", "3", "--dir", outDir},
		{"dashboard", "cat", `../dash\1`, "--dir", outDir},
		{"look", "cat", `../look\1`, "--dir", outDir},
		{"alert", "cat", `../alert\1`, "--dir", outDir},
		{"plan", "cat", `../plan\1`, "--dir", outDir},
		{"folder", "cat", `../folder\1`, "--dir", outDir},
		{"folder", "export", "100", "--dir", outDir},
	}

	for _, args := range commands {
		_, _, err := captureStdStreams(t, func() error {
			RootCmd.SetArgs(args)
			return RootCmd.Execute()
		})
		if err != nil {
			t.Fatalf("command %v failed: %v", args, err)
		}
	}

	// Verify nothing was created in parentDir outside outDir.
	parentEntries, err := os.ReadDir(parentDir)
	if err != nil {
		t.Fatalf("failed to read parentDir: %v", err)
	}
	if len(parentEntries) != 1 || parentEntries[0].Name() != "export_target" {
		names := make([]string, 0, len(parentEntries))
		for _, e := range parentEntries {
			names = append(names, e.Name())
		}
		t.Fatalf("unexpected files created outside target dir: %v", names)
	}

	// Verify files were created inside outDir.
	outEntries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("failed to read outDir: %v", err)
	}
	if len(outEntries) < 9 {
		t.Errorf("expected at least 9 exported entries in %s, got %d", outDir, len(outEntries))
	}

	// Verify zip archive entries also sanitize IDs and titles.
	folderExportDir = ""
	zipPath := filepath.Join(parentDir, "export.zip")
	_, _, err = captureStdStreams(t, func() error {
		RootCmd.SetArgs([]string{"folder", "export", "100", "--zip", zipPath})
		return RootCmd.Execute()
	})
	if err != nil {
		t.Fatalf("folder export --zip failed: %v", err)
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer func() { _ = zr.Close() }()

	if len(zr.File) != 3 {
		t.Fatalf("expected 3 zip entries, got %d", len(zr.File))
	}
	for _, f := range zr.File {
		if err := validateArchiveEntryName(f.Name); err != nil {
			t.Errorf("zip entry %q failed validation: %v", f.Name, err)
		}
	}
}

func TestFolderExport_CycleAndDepthGuards(t *testing.T) {
	marshalInto := func(result interface{}, v interface{}) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, result)
	}

	resetExportFlags := func() {
		folderExportDir = ""
		folderExportZip = ""
		folderExportTar = ""
		folderExportTgz = ""
		folderExportTrim = false
		folderExportExclude = nil
	}

	t.Cleanup(func() {
		MockSDK = nil
		RootCmd.SetArgs(nil)
		resetExportFlags()
	})

	t.Run("CyclicFolderReferencesStopCleanlyInDirExport", func(t *testing.T) {
		resetExportFlags()
		MockSDK = v4.NewLookerSDK(funcDoer(func(result interface{}, method, ver, path string, reqPars map[string]interface{}, body interface{}, options *rtl.ApiSettings) error {
			switch {
			case method == "GET" && path == "/folders/100":
				return marshalInto(result, v4.Folder{Id: ptr("100"), Name: "Parent"})
			case method == "GET" && path == "/folders/100/children":
				return marshalInto(result, []v4.Folder{{Id: ptr("101"), Name: "Child"}})
			case method == "GET" && path == "/folders/101":
				return marshalInto(result, v4.Folder{Id: ptr("101"), Name: "Child"})
			case method == "GET" && path == "/folders/101/children":
				return marshalInto(result, []v4.Folder{{Id: ptr("100"), Name: "Parent"}})
			default:
				return fmt.Errorf("unexpected mock request: %s %s", method, path)
			}
		}))

		outDir := t.TempDir()
		_, _, err := captureStdStreams(t, func() error {
			RootCmd.SetArgs([]string{"folder", "export", "100", "--dir", outDir})
			return RootCmd.Execute()
		})
		if err == nil || !strings.Contains(err.Error(), "cyclic folder reference") {
			t.Fatalf("expected cyclic folder reference error, got %v", err)
		}

		// Folders 100 and 101 were exported once before the cycle was stopped.
		if _, statErr := os.Stat(filepath.Join(outDir, "Folder_100_Parent", "Folder_101_Child", "Folder_101_Child.json")); statErr != nil {
			t.Errorf("expected child folder export to exist: %v", statErr)
		}
	})

	t.Run("CyclicFolderReferencesStopCleanlyInTarExport", func(t *testing.T) {
		resetExportFlags()
		MockSDK = v4.NewLookerSDK(funcDoer(func(result interface{}, method, ver, path string, reqPars map[string]interface{}, body interface{}, options *rtl.ApiSettings) error {
			switch {
			case method == "GET" && path == "/folders/100":
				return marshalInto(result, v4.Folder{Id: ptr("100"), Name: "Parent"})
			case method == "GET" && path == "/folders/100/children":
				return marshalInto(result, []v4.Folder{{Id: ptr("100"), Name: "Parent"}})
			default:
				return fmt.Errorf("unexpected mock request: %s %s", method, path)
			}
		}))

		tarPath := filepath.Join(t.TempDir(), "cycle.tar")
		_, _, err := captureStdStreams(t, func() error {
			RootCmd.SetArgs([]string{"folder", "export", "100", "--tar", tarPath})
			return RootCmd.Execute()
		})
		if err == nil || !strings.Contains(err.Error(), "cyclic folder reference") {
			t.Fatalf("expected cyclic folder reference error for tar export, got %v", err)
		}
		if _, statErr := os.Stat(tarPath); !os.IsNotExist(statErr) {
			t.Errorf("expected tar file not to be written on cycle error, got %v", statErr)
		}
	})

	t.Run("MaxNestingDepthCapStopsDeepTrees", func(t *testing.T) {
		resetExportFlags()
		MockSDK = v4.NewLookerSDK(funcDoer(func(result interface{}, method, ver, path string, reqPars map[string]interface{}, body interface{}, options *rtl.ApiSettings) error {
			if method != "GET" || !strings.HasPrefix(path, "/folders/") {
				return fmt.Errorf("unexpected mock request: %s %s", method, path)
			}
			trimmed := strings.TrimPrefix(path, "/folders/")
			if strings.HasSuffix(trimmed, "/children") {
				idStr := strings.TrimSuffix(trimmed, "/children")
				n, err := strconv.Atoi(idStr)
				if err != nil {
					return err
				}
				next := strconv.Itoa(n + 1)
				return marshalInto(result, []v4.Folder{{Id: ptr(next), Name: "Level_" + next}})
			}
			return marshalInto(result, v4.Folder{Id: ptr(trimmed), Name: "Level_" + trimmed})
		}))

		tarPath := filepath.Join(t.TempDir(), "deep.tar")
		_, _, err := captureStdStreams(t, func() error {
			RootCmd.SetArgs([]string{"folder", "export", "0", "--tar", tarPath})
			return RootCmd.Execute()
		})
		if err == nil || !strings.Contains(err.Error(), "maximum nesting depth") {
			t.Fatalf("expected maximum nesting depth error, got %v", err)
		}
		// Ensure tar reader import is exercised and verify clean tar behavior on non-cyclic folder.
		MockSDK = newFolderExportExcludeMock(t)
		resetExportFlags()
		okTarPath := filepath.Join(t.TempDir(), "ok.tar")
		_, _, err = captureStdStreams(t, func() error {
			RootCmd.SetArgs([]string{"folder", "export", "100", "--tar", okTarPath, "--exclude", "102,103,202"})
			return RootCmd.Execute()
		})
		if err != nil {
			t.Fatalf("expected valid tar export to succeed: %v", err)
		}
		tf, err := os.Open(okTarPath)
		if err != nil {
			t.Fatalf("open tar: %v", err)
		}
		defer func() { _ = tf.Close() }()
		tr := tar.NewReader(tf)
		count := 0
		for {
			hdr, err := tr.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("tar next: %v", err)
			}
			if err := validateArchiveEntryName(hdr.Name); err != nil {
				t.Errorf("tar entry %q failed validation: %v", hdr.Name, err)
			}
			count++
		}
		if count == 0 {
			t.Errorf("expected non-empty tar archive")
		}
	})
}
