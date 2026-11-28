package app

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
