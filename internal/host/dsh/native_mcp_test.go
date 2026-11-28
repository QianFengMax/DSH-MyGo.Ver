package dsh

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestNativeMCPInstalledRuntime runs the real manager, client Host and account
// services against local stdio and OAuth protocol peers. It never uses a user
// credential or contacts an external authorization provider.
func TestNativeMCPInstalledRuntime(t *testing.T) {
	if os.Getenv("DSH_MYGO_RUNTIME_ROOT") == "" && os.Getenv("DSH_RUNTIME_ROOT") == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to run real MCP stdio and loopback OAuth behavior")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--test", "--test-isolation=none", "--test-reporter=tap", "native_mcp.test.mjs")
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	if err != nil {
		t.Fatalf("real MCP lifecycle and OAuth: %v", err)
	}
}
