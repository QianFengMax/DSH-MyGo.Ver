//go:build e2e

package main

import "os"

// automationBuild marks the instrumentation build the acceptance harness drives.
// In that build the window's close requests end the process directly: the harness
// has no way to click the tray or the native quit confirmation, and the official
// hide-to-tray behavior is verified from the production build instead.
const automationBuild = true

// automationFirstRun keeps the production first-run route available to isolated GUI acceptance.
func automationFirstRun() bool { return os.Getenv("DSH_MYGO_AUTOMATION_FIRST_RUN") == "1" }
