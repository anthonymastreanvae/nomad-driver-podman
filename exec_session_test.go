// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/nomad-driver-podman/ci"
	"github.com/shoenig/test/must"
)

func TestReadProcStat(t *testing.T) {
	ci.Parallel(t)

	cases := []struct {
		name string
		stat string
		want procStat
		ok   bool
	}{
		{
			name: "plain name",
			stat: "3160 (sleep) S 3159 3160 3159 34816 3159 4194560 89 0 0 0",
			want: procStat{pid: 3160, state: "S", session: 3159},
			ok:   true,
		},
		{
			name: "name holding a parenthesis and spaces",
			stat: "42 (a) b c) R 1 42 7 0 -1",
			want: procStat{pid: 42, state: "R", session: 7},
			ok:   true,
		},
		{
			name: "zombie",
			stat: "77 (sh) Z 1 77 77 0 -1",
			want: procStat{pid: 77, state: "Z", session: 77},
			ok:   true,
		},
		{
			name: "truncated after the name",
			stat: "9 (sh) S 1",
			ok:   false,
		},
		{
			name: "no name",
			stat: "9 S 1 9 9",
			ok:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stat")
			must.NoError(t, os.WriteFile(path, []byte(tc.stat+"\n"), 0o600))

			got, ok := readProcStat(path)
			must.Eq(t, tc.ok, ok)
			must.EqOp(t, tc.want, got)
		})
	}
}

func TestReadProcStat_Missing(t *testing.T) {
	ci.Parallel(t)

	_, ok := readProcStat(filepath.Join(t.TempDir(), "stat"))
	must.False(t, ok)
}
