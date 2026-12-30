// SPDX-License-Identifier: Apache-2.0

package provideracceptance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResults(t *testing.T) {
	var out []byte
	for _, name := range expected {
		if validate(out) == nil {
			t.Fatalf("accepted results without %s", name)
		}
		out = fmt.Appendf(out, "{\"Action\":\"pass\",\"Test\":%q}\n", name)
	}
	if err := validate(out); err != nil {
		t.Fatal(err)
	}
	if validate(append(out, []byte(`{"Action":"skip","Test":"TestAccLifecycle/step"}`)...)) == nil {
		t.Fatal("accepted skip")
	}
}

func TestRoles(t *testing.T) {
	owner := databaseEnv("localhost", "alertboard", "test")
	runtime := databaseEnv("localhost", "board_runtime", "test")
	if owner["API_DATABASE_RUNTIME_ROLE"] != "board_runtime" || runtime["API_DATABASE_RUNTIME_ROLE"] != "" || !strings.Contains(runtime["API_DATABASE_URL"], "//board_runtime:") {
		t.Fatal("wrong role")
	}
}

func TestTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if !errors.Is(wait(ctx, func(context.Context) bool { return false }), context.DeadlineExceeded) {
		t.Fatal("expected timeout")
	}
}

func TestIssuer(t *testing.T) {
	issuer := startIssuer(t, "http://127.0.0.1:8000")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, issuer+"/.well-known/openid-configuration", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var discovery struct{ Issuer string }
	if err := json.NewDecoder(resp.Body).Decode(&discovery); err != nil || discovery.Issuer != issuer {
		t.Fatal("wrong issuer", err)
	}
}

func TestEngineCleanup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "engine")
	log := filepath.Join(dir, "args")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho \"$@\" >> \"$ARGS\"\n"), 0o700); err != nil { //nolint:gosec // The fake engine must be executable.
		t.Fatal(err)
	}
	t.Setenv("ENGINE", path)
	t.Setenv("ARGS", log)
	t.Run("launch", func(t *testing.T) { launch(t, map[string]string{"API_DATABASE_URL": "private"}, "serve") })
	data, err := os.ReadFile(log) //nolint:gosec // Private temporary log of the fake engine.
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 || string(data) != fmt.Sprintf("run --name %s --network host -d -e API_DATABASE_URL %s serve\nrm -fv %s\n", fields[2], apiImage, fields[2]) {
		t.Fatal("unexpected engine arguments")
	}
}

func TestEngineCleanupFailure(t *testing.T) {
	if os.Getenv("TEST_CLEANUP_FAILURE") == "1" {
		for range 2 {
			launch(t, map[string]string{"API_DATABASE_URL": "private-value"}, "serve")
		}
		return
	}

	enginePath := filepath.Join(t.TempDir(), "engine")
	script := `#!/bin/sh
case "$1" in
  run) exit 0 ;;
  rm) echo private-value >&2; exit 1 ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(enginePath, []byte(script), 0o700); err != nil { //nolint:gosec // The fake engine must be executable.
		t.Fatal(err)
	}
	t.Setenv("ENGINE", enginePath)
	t.Setenv("TEST_CLEANUP_FAILURE", "1")
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestEngineCleanupFailure$") //nolint:gosec // Run this test binary to observe a failing cleanup.
	output, err := cmd.CombinedOutput()
	if strings.Contains(string(output), "private-value") {
		t.Fatal("cleanup exposed credentials")
	}
	if err == nil || strings.Count(string(output), "remove acceptance-") != 2 {
		t.Fatal("expected both removal failures in the test result")
	}
}
