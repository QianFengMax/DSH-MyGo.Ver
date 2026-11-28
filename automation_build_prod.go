//go:build !e2e

package main

// automationBuild is false for shipped builds: closing hides to the tray and
// quitting asks the official confirmation.
const automationBuild = false

func automationFirstRun() bool { return false }
