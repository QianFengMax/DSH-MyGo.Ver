package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

func TestReleaseShutdownStopsRealProjectAndAdminHostsAndRestoresGate(t *testing.T) {
	root := os.Getenv("DSH_MYGO_TEST_RUNTIME")
	if root == "" {
		t.Skip("set DSH_MYGO_TEST_RUNTIME to the installed SDK")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	state, project := t.TempDir(), t.TempDir()
	create := func(admin bool) *dsh.Client {
		t.Helper()
		name := "project"
		if admin {
			name = "management"
		}
		client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, NodePath: os.Getenv("DSH_MYGO_TEST_NODE"), StateDir: filepath.Join(state, name), ManagementStateDir: filepath.Join(state, "management"), WorkingDirectory: project, Administration: admin})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		return client
	}
	projectHost, adminHost := create(false), create(true)
	a := &desktop{ctx: ctx, client: projectHost, sessionID: "selected-session", runtimes: map[string]*projectRuntime{"one": {client: projectHost}, "duplicate": {client: projectHost}}}
	a.admin.client = adminHost
	a.restartClients = []*dsh.Client{projectHost}
	a.hostsClosing = true
	a.restoreHostsAfterRestartFailure()
	if !a.hostsAreClosing() || a.notice == "" {
		t.Fatal("restart gate released while old Host was alive")
	}
	a.hostsClosing = false
	a.restartClients = nil
	if err := a.shutdownHostsForRestart(); err != nil {
		t.Fatal(err)
	}
	for _, client := range []*dsh.Client{projectHost, adminHost} {
		closed, cancel := context.WithCancel(context.Background())
		cancel()
		if err := client.WaitClosed(closed); err != nil {
			t.Fatalf("shutdown returned before real Host exit: %v", err)
		}
	}
	if a.client != nil || a.admin.client != nil || len(a.runtimes) != 0 || len(a.restartClients) != 2 || !a.hostsAreClosing() {
		t.Fatal("Host references were not detached or deduplicated")
	}
	if err := a.shutdownHostsForRestart(); err != nil {
		t.Fatalf("repeated shutdown of captured Hosts: %v", err)
	}
	a.restoreHostsAfterRestartFailure()
	if a.hostsAreClosing() || a.requestedSession != "selected-session" {
		t.Fatalf("closed Host gate did not restore selected session: %q", a.requestedSession)
	}
	t.Log("real project and administration processes stopped; repeated shutdown accepted; live-process restore refused; exited-process restore released")
}

func TestReleaseShutdownRetriesCapturedLiveHost(t *testing.T) {
	root := os.Getenv("DSH_MYGO_TEST_RUNTIME")
	if root == "" {
		t.Skip("set DSH_MYGO_TEST_RUNTIME to the installed SDK")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	state, project := t.TempDir(), t.TempDir()
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, NodePath: os.Getenv("DSH_MYGO_TEST_NODE"), StateDir: state, ManagementStateDir: filepath.Join(state, "management"), WorkingDirectory: project})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	a := &desktop{ctx: ctx, hostsClosing: true, restartClients: []*dsh.Client{client}, sessionID: "retry-selected-session"}
	a.restoreHostsAfterRestartFailure()
	if !a.hostsAreClosing() {
		t.Fatal("live captured Host released restart gate before retry")
	}
	if err := a.shutdownHostsForRestart(); err != nil {
		t.Fatalf("retry closing a live captured Host: %v", err)
	}
	closed, cancelClosed := context.WithCancel(context.Background())
	cancelClosed()
	if err := client.WaitClosed(closed); err != nil {
		t.Fatalf("retry returned before captured Host process exit: %v", err)
	}
	if !a.hostsAreClosing() {
		t.Fatal("shutdown retry released restart gate before restore")
	}
	a.restoreHostsAfterRestartFailure()
	if a.hostsAreClosing() || a.requestedSession != "retry-selected-session" {
		t.Fatal("restore did not release exited captured Host and retain selection")
	}
	t.Log("live captured Host closed on retry; gate held through exit and released by restore")
}
