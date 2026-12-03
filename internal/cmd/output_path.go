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
	"path/filepath"
	"strings"
)

// sanitizeFilename replaces path separators, reserved filename characters, and
// control characters so arbitrary resource IDs or titles can be safely used as
// part of a single output filename.
func sanitizeFilename(name string) string {
	invalidChars := []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|"}
	clean := name
	for _, char := range invalidChars {
		clean = strings.ReplaceAll(clean, char, "_")
	}
	var sb strings.Builder
	for _, r := range clean {
		if r >= 32 && r != 127 {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	out := sb.String()
	if out == "." || out == ".." {
		return strings.ReplaceAll(out, ".", "_")
	}
	return out
}

// safeJoinUnderDir joins a single filename or subdirectory name under baseDir
// and verifies that the resolved path remains within baseDir.
func safeJoinUnderDir(baseDir, filename string) (string, error) {
	if filename == "" || filename == "." || filename == ".." || strings.ContainsAny(filename, "/\\") {
		return "", fmt.Errorf("invalid output filename %q", filename)
	}
	if filepath.VolumeName(filename) != "" || filepath.IsAbs(filename) {
		return "", fmt.Errorf("invalid output filename %q", filename)
	}

	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve output directory %s: %w", baseDir, err)
	}
	joined := filepath.Join(baseDir, filename)
	absTarget, err := filepath.Abs(joined)
	if err != nil {
		return "", fmt.Errorf("failed to resolve output path %s: %w", joined, err)
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return "", fmt.Errorf("output path %q is outside target directory %q", joined, baseDir)
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("output path %q is outside target directory %q", joined, baseDir)
	}
	return joined, nil
}

// validateArchiveEntryName checks that an archive entry path uses clean
// forward-slash segments without leading separators or parent-directory links.
func validateArchiveEntryName(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("invalid archive entry name %q", name)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "." || seg == ".." {
			return fmt.Errorf("invalid archive entry name %q", name)
		}
	}
	return nil
}
