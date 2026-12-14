// Copyright (C) 2019-2026 GoRE Authors.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package gore

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildInfoCompilerVersion(t *testing.T) {
	known := ResolveGoVersion("go1.23.0")
	require.NotNil(t, known)
	require.Same(t, known, buildInfoCompilerVersion("go1.23.0 X:foo"))

	for _, tc := range []struct{ raw, want string }{
		{"go1.999.1", "go1.999.1"},
		{"go1.999rc1", "go1.999rc1"},
		{"go1.999beta2 X:foo", "go1.999beta2"},
		{"go1.999.0-X:foo", "go1.999.0"},
		{"go1.999-devel_abcdef Mon Jan 2 15:04:05 2006 +0000", "go1.999-devel_abcdef"},
		{"devel go1.999-abcdef Mon Jan 2 15:04:05 2006 +0000", "go1.999-abcdef"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			require.Nil(t, ResolveGoVersion(tc.raw))
			require.Equal(t, &GoVersion{Name: tc.want}, buildInfoCompilerVersion(tc.raw))
		})
	}
	for _, raw := range []string{"", "devel", "unknown", "go1.", "go1.2.3.4", "go1234"} {
		require.Nil(t, buildInfoCompilerVersion(raw), raw)
	}
}

func TestBuildInfo(t *testing.T) {
	goldFiles, err := getGoldenResources()
	if err != nil || len(goldFiles) == 0 {
		// Golden folder does not exist
		t.Skip("No golden files")
	}

	for _, test := range goldFiles {
		t.Run("extracting build info for "+test, func(t *testing.T) {
			r := require.New(t)

			fp, err := getTestResourcePath("gold/" + test)
			r.NoError(err, "Failed to get path to resource")

			if _, err = os.Stat(fp); os.IsNotExist(err) {
				// Skip this file because it doesn't exist
				t.Skipf("[SKIPPING TEST] golden fille %s does not exist\n", test)
			}

			f, err := Open(fp)
			r.NoError(err)

			ver, err := f.GetCompilerVersion()
			r.NoError(err)

			if GoVersionCompare(ver.Name, "go1.13") == -1 {
				// No build info available for these builds.
				r.Nil(f.BuildInfo)
			} else {
				// Version with build info.
				r.NotNil(f.BuildInfo)
				r.NotNil(f.BuildInfo.Compiler)

				if GoVersionCompare(ver.Name, "go1.16") < 0 {
					t.Skip("No mod info available for Go versions earlier than 1.16")
				}

				switch {
				case GoVersionCompare(ver.Name, "go1.19beta1") >= 0:
					r.Equal("github.com/goretk/gore/gold", f.BuildInfo.ModInfo.Path)
				case GoVersionCompare(ver.Name, "go1.16.0") >= 0 && strings.Contains(test, "darwin-arm64"):
					r.Equal("github.com/goretk/gore/gold", f.BuildInfo.ModInfo.Path)
				default:
					r.Equal("command-line-arguments", f.BuildInfo.ModInfo.Path)
				}

				switch {
				case GoVersionCompare(ver.Name, "go1.19beta1") >= 0:
					r.Equal("(devel)", f.BuildInfo.ModInfo.Main.Version)
				case GoVersionCompare(ver.Name, "go1.18beta1") >= 0 && strings.Contains(test, "darwin-arm64"):
					r.Equal("(devel)", f.BuildInfo.ModInfo.Main.Version)
				case GoVersionCompare(ver.Name, "go1.18beta1") >= 0:
					r.Equal("", f.BuildInfo.ModInfo.Main.Version)
				default:
					r.Equal("(devel)", f.BuildInfo.ModInfo.Main.Version)
				}

			}
		})
	}
}
