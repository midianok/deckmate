//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The driver exposes the real Decky entry point to the Go test over stdio.
const bridgeDriver = `
import asyncio
import importlib.util
import json
import logging
import sys
from types import SimpleNamespace

sys.modules["decky"] = SimpleNamespace(
    DECKY_PLUGIN_DIR=sys.argv[2], logger=logging.getLogger("decky-mock")
)
spec = importlib.util.spec_from_file_location("deckmate", sys.argv[1])
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
plugin = module.Plugin()

async def run():
    try:
        for line in sys.stdin:
            action = line.strip()
            if action == "load":
                await plugin._main()
                reply = {"pid": plugin.core.pid, "socket": plugin.socket_path}
            elif action == "version":
                reply = await plugin.get_version()
            elif action == "unload":
                core = plugin.core
                await plugin._unload()
                reply = {"exit_code": core.returncode}
            else:
                raise ValueError(f"Unknown action: {action}")
            print(json.dumps(reply), flush=True)
    finally:
        await plugin._unload()

asyncio.run(run())
`

func TestDeckyBridgeLifecycle(t *testing.T) {
	pluginDir := t.TempDir()
	binDir := filepath.Join(pluginDir, "bin")
	if err := os.Mkdir(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(binDir, service), ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build core: %v\n%s", err, output)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	entry := filepath.Join("..", "..", "..", "decky-main", "main.py")
	driver := exec.CommandContext(ctx, "python3", "-B", "-c", bridgeDriver, entry, pluginDir)
	driver.Stderr = os.Stderr
	input, err := driver.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := driver.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.Start(); err != nil {
		t.Fatalf("start Python bridge driver: %v", err)
	}
	defer func() {
		_ = input.Close()
		if err := driver.Wait(); err != nil {
			t.Errorf("Python bridge driver: %v", err)
		}
	}()

	decoder := json.NewDecoder(output)
	call := func(action string, reply any) {
		t.Helper()
		if _, err := fmt.Fprintln(input, action); err != nil {
			t.Fatalf("send %s: %v", action, err)
		}
		if err := decoder.Decode(reply); err != nil {
			t.Fatalf("read %s result: %v", action, err)
		}
	}

	for cycle := range 2 {
		var started, duplicate struct {
			PID    int
			Socket string
		}
		call("load", &started)
		call("load", &duplicate)
		if started.PID <= 0 || started.Socket == "" || started != duplicate {
			t.Fatalf("cycle %d: unexpected core after duplicate load: %+v then %+v", cycle+1, started, duplicate)
		}
		waitForBridgeSocket(t, started.Socket)

		var reply versionResponse
		call("version", &reply)
		if reply.Service != service || reply.Version != version {
			t.Fatalf("cycle %d: unexpected version: %+v", cycle+1, reply)
		}

		var stopped struct {
			ExitCode *int `json:"exit_code"`
		}
		call("unload", &stopped)
		if stopped.ExitCode == nil || *stopped.ExitCode != 0 {
			t.Fatalf("cycle %d: core failed to stop gracefully", cycle+1)
		}
		if _, err := os.Stat(filepath.Dir(started.Socket)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("cycle %d: socket directory should be removed, got %v", cycle+1, err)
		}
	}
}

func waitForBridgeSocket(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		info, err := os.Stat(path)
		if err == nil && info.Mode()&os.ModeSocket != 0 && info.Mode().Perm() == 0o600 {
			return
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("core did not create an owner-only socket at %s", path)
}
