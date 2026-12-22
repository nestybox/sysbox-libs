//
// Copyright 2026 Nestybox, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package overlayUtils

import (
	"strings"
	"testing"

	"github.com/nestybox/sysbox-libs/mount"
)

func TestSplitOpts(t *testing.T) {
	const mlsContext = `context="system_u:object_r:container_file_t:s0:c47,c884"`

	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "plain options",
			in:   "lowerdir=/a:/b,upperdir=/c,workdir=/d,index=on",
			want: []string{"lowerdir=/a:/b", "upperdir=/c", "workdir=/d", "index=on"},
		},
		{
			name: "quoted SELinux MLS context with comma",
			in:   "lowerdir=/a,upperdir=/c,workdir=/d," + mlsContext,
			want: []string{"lowerdir=/a", "upperdir=/c", "workdir=/d", mlsContext},
		},
		{
			name: "MLS context first",
			in:   mlsContext + ",lowerdir=/a",
			want: []string{mlsContext, "lowerdir=/a"},
		},
		{
			name: "no options",
			in:   "",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitOpts(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("SplitOpts(%q) = %q (%d options), want %q (%d options)",
					tt.in, got, len(got), tt.want, len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("SplitOpts(%q)[%d] = %q, want %q", tt.in, i, got[i], tt.want[i])
				}
			}
		})
	}
}

// TestGetMountOptSELinuxContext verifies that the SELinux MLS context label
// of an overlayfs mount - whose value contains a comma inside quotes -
// survives the round-trip through GetMountOpt() intact. Before the fix the
// option string was split on every comma, cutting the context in two; the
// pieces were then reassembled in arbitrary order, so the kernel received a
// garbage option and rejected the mount with EINVAL.
func TestGetMountOptSELinuxContext(t *testing.T) {
	const mlsContext = `context="system_u:object_r:container_file_t:s0:c47,c884"`

	mi := &mount.Info{
		VfsOpts:  "rw,lowerdir=/lower1:/lower2,upperdir=/upper,workdir=/work,index=on," + mlsContext,
		Optional: "shared",
	}

	mntOpts := GetMountOpt(mi)

	// The context label must be present as a single intact option.
	found := false
	for _, opt := range SplitOpts(mntOpts.Opts) {
		if opt == mlsContext {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("SELinux context %q not found intact in mount options %q",
			mlsContext, mntOpts.Opts)
	}

	// The other overlayfs options must survive as well.
	for _, want := range []string{
		"lowerdir=/lower1:/lower2",
		"upperdir=/upper",
		"workdir=/work",
		"index=on",
	} {
		if !strings.Contains(mntOpts.Opts, want) {
			t.Errorf("mount option %q missing from %q", want, mntOpts.Opts)
		}
	}
}
