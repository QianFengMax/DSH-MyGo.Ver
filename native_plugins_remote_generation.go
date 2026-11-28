package main

import "context"

const nativeRemoteGenerationEvent = "native-host/generation"

// Preserve the old carrier identity when an in-flight stream open loses it.
type nativeRemoteCarrierFailure struct {
	err  error
	done <-chan struct{}
}

func (failure *nativeRemoteCarrierFailure) Error() string                { return failure.err.Error() }
func (failure *nativeRemoteCarrierFailure) Unwrap() error                { return failure.err }
func (failure *nativeRemoteCarrierFailure) CarrierDone() <-chan struct{} { return failure.done }

// The EventHub carries a wake-up only. Client selection stays on the application
// owner, and neither the Client nor its Go channel enters a public JS event.
func (a *desktop) publishNativeRemoteGeneration() {
	if a.nativePlugins.Events != nil {
		a.nativePlugins.Events.Emit(nativeRemoteGenerationEvent)
	}
}

func (a *desktop) subscribeNativeRemoteGeneration(listener func(<-chan struct{})) func() {
	publish := func() {
		var done <-chan struct{}
		if client := a.nativePluginAdminClient("remote"); client != nil {
			done = client.CarrierDone()
		}
		listener(done)
	}
	stop := a.nativePublicEvents().Subscribe(nativeRemoteGenerationEvent, func(ctx context.Context, _ []any) error {
		if ctx.Err() == nil && a.appContext().Err() == nil {
			a.onRuntimeUI(publish)
		}
		return nil
	})
	// VM apply may run on a loader worker. Both registration and subsequent
	// notifications capture the current source through the application owner.
	a.onRuntimeUI(publish)
	return stop
}
