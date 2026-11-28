package main

// publishAssistant commits one presentation decision while the scope feed is held.
func (s *nativeSessionScope) publishAssistant(result nativeAssistantResult) {
	if result.rebaseline {
		s.restartAssistant()
		return
	}
	if result.entry != nil {
		s.events.appendEntry(*result.entry, true, nil, result.retire)
	} else if result.retire != "" {
		s.events.appendEntry(nativeWindowEntry{}, false, nil, result.retire)
	}
}

// A dense revision/index gap requires a fresh atomic history/baseline pair.
// Reuse the connection worker so cancellation and old-owner rejection stay shared.
func (s *nativeSessionScope) restartAssistant() {
	s.mu.Lock()
	if s.disposed || !s.connectionDesired || s.connectionActiveVersion != s.connectionVersion {
		s.mu.Unlock()
		return
	}
	s.connectionVersion++
	cancel := s.connectionCancel
	s.state["openState"] = "loading"
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.publish()
	select {
	case s.connectionWake <- struct{}{}:
	default:
	}
}
