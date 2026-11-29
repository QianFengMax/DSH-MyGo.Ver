package app

// ensureRuntimeDir re-runs discovery when the runtime went missing after the
// process started — the in-app updater replaced it, a portable archive moved, or
// the -runtime flag points at a directory that is no longer a DSH project.
// Discovery only costs one stat per candidate, so it runs on the failure path.
func (a *desktop) ensureRuntimeDir() bool {
	if isInstalledRuntimeRoot(a.runtimeDir) {
		return true
	}
	if dir := discoverRuntime(a.stateDir); dir != "" {
		a.runtimeDir = dir
		return true
	}
	return false
}

// runtimeUnavailableNotice explains the failure in the user's language and says
// what to do, instead of surfacing the host's internal validation error
// ("RuntimeRoot must name the installed DSH project"), which names no fix.
func (a *desktop) runtimeUnavailableNotice() string {
	locale := a.nativeLocale()
	return nativeDesktopText(locale, "startupFailed") + " — " + nativeDesktopText(locale, "runtimeMissing")
}
