// Copyright 2026 The HuaTuo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package toolcli

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"huatuo-bamai/internal/utils/executil"
)

func TestCommandCoverageAndChildDispatch(t *testing.T) {
	dirs, err := os.ReadDir("../../cmd")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if dir.IsDir() && !slices.Contains(Names(), dir.Name()) {
			t.Errorf("missing command %s", dir.Name())
		}
	}
	root := t.TempDir()
	status, err := Run([]string{"perf", "--help"}, root, "inspect")
	if err != nil || status != 0 {
		t.Fatalf("help: %d, %v", status, err)
	}
	child := executil.CommandContext(context.Background(), filepath.Join(root, "bin", "perf"), "--help")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(child.Args, []string{exe, "inspect", "perf", "--help"}) {
		t.Fatal(child.Args)
	}
}
