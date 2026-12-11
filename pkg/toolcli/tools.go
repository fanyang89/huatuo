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

// Package toolcli exposes the native commands to a Linux multicall executable.
package toolcli

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	dropwatch "huatuo-bamai/cmd/dropwatch/entry"
	huatuoapiserver "huatuo-bamai/cmd/huatuo-apiserver/entry"
	huatuobamai "huatuo-bamai/cmd/huatuo-bamai/entry"
	iotracing "huatuo-bamai/cmd/iotracing/entry"
	perf "huatuo-bamai/cmd/perf/entry"
	profiler "huatuo-bamai/cmd/profiler/entry"
	tcpshark "huatuo-bamai/cmd/tcpshark/entry"
	"huatuo-bamai/internal/bpf"
	"huatuo-bamai/internal/config"
	"huatuo-bamai/internal/utils/executil"
)

var commands = map[string]func([]string) int{
	"dropwatch":        dropwatch.Run,
	"huatuo-apiserver": huatuoapiserver.Run,
	"huatuo-bamai":     huatuobamai.Run,
	"iotracing":        iotracing.Run,
	"perf":             perf.Run,
	"profiler":         profiler.Run,
	"tcpshark":         tcpshark.Run,
}

func Names() []string { return slices.Sorted(maps.Keys(commands)) }

// Run starts one CLI in the current process. Call once, before starting other services.
// Child tools re-enter this executable with prefix followed by the native argv.
func Run(args []string, resourceDir string, prefix ...string) (int, error) {
	if len(args) == 0 {
		return 1, fmt.Errorf("missing Huatuo command")
	}
	run, ok := commands[args[0]]
	if !ok {
		return 1, fmt.Errorf("unknown Huatuo command %q", args[0])
	}
	exe, err := os.Executable()
	if err != nil {
		return 1, err
	}
	config.CoreBinDir = filepath.Join(resourceDir, "bin")
	config.CoreBpfDir = filepath.Join(resourceDir, "bpf")
	bpf.DefaultObjDir = config.CoreBpfDir
	executil.EmbeddedBinDir = config.CoreBinDir
	executil.CommandContext = func(ctx context.Context, path string, argv ...string) *exec.Cmd {
		if filepath.Dir(path) == config.CoreBinDir {
			name := filepath.Base(path)
			if _, ok := commands[name]; ok {
				return exec.CommandContext(ctx, exe, append(append(slices.Clone(prefix), name), argv...)...)
			}
		}
		return exec.CommandContext(ctx, path, argv...)
	}
	return run(args), nil
}
