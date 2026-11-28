package app

import (
	"context"
	"encoding/json"
	"errors"

	"dsh-mygo/internal/host/dsh"
)

func nativeHistoryFirst(records []json.RawMessage) (int64, bool) {
	if len(records) == 0 {
		return 0, false
	}
	var row struct {
		Event struct {
			Seq int64 `json:"seq"`
		} `json:"event"`
		Span *struct {
			FirstSeq int64 `json:"firstSeq"`
		} `json:"span"`
	}
	if json.Unmarshal(records[0], &row) != nil {
		return 0, false
	}
	if row.Span != nil {
		return row.Span.FirstSeq, true
	}
	return row.Event.Seq, true
}
func (s *nativeSessionScope) loadOlder(ctx context.Context, deferConsumption bool) error {
	end := s.beginFeed()
	base, more := s.events.BaseSeq(), s.events.HasMore()
	s.mu.Lock()
	if s.state["openState"] != "open" || !more {
		s.mu.Unlock()
		end()
		return nil
	}
	req := s.older
	var requestCtx context.Context
	start := req == nil
	if start {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithCancel(s.ctx)
		req = &nativeOlderRequest{before: base, epoch: s.epoch, done: make(chan struct{}), cancel: cancel}
		s.older = req
		s.state["historyLoadStatus"] = "loading"
		s.state["loadingOlder"] = true
	}
	s.mu.Unlock()
	if start {
		s.publish()
	}
	end()
	if start {
		go s.prepareOlder(requestCtx, req)
	}
	if req.jump {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-req.done:
	}
	if !deferConsumption || (req.page != nil && len(req.page.Records) == 0) {
		s.consumeOlderFor(req)
	}
	return nil
}
func (s *nativeSessionScope) prepareOlder(ctx context.Context, req *nativeOlderRequest) {
	defer close(req.done)
	defer req.cancel()
	var page dsh.SessionHistoryPage
	var err error
	if records, more, ok := s.events.TakeBuffered(); ok {
		page = dsh.SessionHistoryPage{Records: records, HasMore: more}
	} else {
		s.mu.Lock()
		conn := s.conn
		s.mu.Unlock()
		if conn == nil {
			err = errors.New("session history is disconnected")
		} else {
			before := req.before
			page, err = conn.Page(ctx, dsh.SessionPageRequest{BeforeSeq: &before, MaxMessages: 500, TurnWindow: &dsh.SessionTurnWindow{MinMessages: 50, MinTurns: 2}})
		}
	}
	if err == nil {
		first, ok := nativeHistoryFirst(page.Records)
		if (!ok && page.HasMore) || (ok && first >= req.before) {
			err = errors.New("session history page made no backwards progress")
		}
	}
	s.mu.Lock()
	if s.older != req || s.epoch != req.epoch {
		s.mu.Unlock()
		return
	}
	req.err = err
	if err != nil {
		s.older = nil
		s.state["historyLoadStatus"] = "error"
	} else {
		req.page = &page
		s.state["historyLoadStatus"] = "pendingConsumption"
	}
	s.state["loadingOlder"] = false
	s.mu.Unlock()
	s.publish()
}
func (s *nativeSessionScope) consumeOlder() bool { return s.consumeOlderFor(nil) }
func (s *nativeSessionScope) consumeOlderFor(expected *nativeOlderRequest) bool {
	end := s.beginFeed()
	defer end()
	base := s.events.BaseSeq()
	s.mu.Lock()
	req := s.older
	if (expected != nil && req != expected) || req == nil || req.jump || req.page == nil || req.epoch != s.epoch || req.before != base || s.state["historyLoadStatus"] != "pendingConsumption" {
		s.mu.Unlock()
		return false
	}
	page := req.page
	s.older = nil
	s.state["historyLoadStatus"] = "idle"
	s.state["loadingOlder"] = false
	s.mu.Unlock()
	s.events.Prepend(page.Records, page.HasMore)
	if err := s.events.Err(); err != nil {
		s.mu.Lock()
		s.state["historyLoadStatus"] = "error"
		s.mu.Unlock()
	}
	s.publish()
	return true
}
func (s *nativeSessionScope) loadThrough(ctx context.Context, target int64) error {
	s.consumeOlder()
	end := s.beginFeed()
	base, more := s.events.BaseSeq(), s.events.HasMore()
	s.mu.Lock()
	if s.state["openState"] != "open" || !more || base <= target {
		s.mu.Unlock()
		end()
		return nil
	}
	req := s.older
	var requestCtx context.Context
	start := req == nil
	if !start {
		if !req.jump {
			s.mu.Unlock()
			end()
			return nil
		}
		if target < req.target {
			req.target = target
		}
	} else {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithCancel(s.ctx)
		req = &nativeOlderRequest{before: base, epoch: s.epoch, done: make(chan struct{}), cancel: cancel, jump: true, target: target}
		s.older = req
		s.state["historyLoadStatus"] = "loading"
		s.state["loadingOlder"] = true
	}
	s.mu.Unlock()
	if start {
		s.publish()
	}
	end()
	if start {
		go s.pageThrough(requestCtx, req)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-req.done:
		return nil
	}
}
func (s *nativeSessionScope) pageThrough(ctx context.Context, req *nativeOlderRequest) {
	defer close(req.done)
	defer req.cancel()
	before := req.before
	hasMore := true
	pages := [][]json.RawMessage{}
	var loadErr error
	for {
		s.mu.Lock()
		valid := s.older == req && s.epoch == req.epoch
		target := req.target
		conn := s.conn
		s.mu.Unlock()
		if !valid || ctx.Err() != nil {
			return
		}
		if !hasMore || before <= target {
			break
		}
		var page dsh.SessionHistoryPage
		var err error
		if records, more, ok := s.events.TakeBuffered(); ok {
			page = dsh.SessionHistoryPage{Records: records, HasMore: more}
		} else if conn == nil {
			err = errors.New("session history is disconnected")
		} else {
			cursor := before
			page, err = conn.Page(ctx, dsh.SessionPageRequest{BeforeSeq: &cursor, MaxMessages: 500, TurnWindow: &dsh.SessionTurnWindow{MinMessages: 200, MinTurns: 2}})
		}
		if err != nil {
			loadErr = err
			break
		}
		first, ok := nativeHistoryFirst(page.Records)
		if (!ok && page.HasMore) || (ok && first >= before) {
			loadErr = errors.New("session history page made no backwards progress")
			break
		}
		hasMore = page.HasMore
		if ok {
			before = first
		}
		pages = append(pages, page.Records)
	}
	end := s.beginFeed()
	defer end()
	records := []json.RawMessage{}
	for i := len(pages) - 1; i >= 0; i-- {
		records = append(records, pages[i]...)
	}
	s.mu.Lock()
	if s.older != req || s.epoch != req.epoch {
		s.mu.Unlock()
		return
	}
	s.older = nil
	s.state["historyLoadStatus"] = "idle"
	if loadErr != nil {
		s.state["historyLoadStatus"] = "error"
	}
	s.state["loadingOlder"] = false
	s.mu.Unlock()
	if len(pages) > 0 {
		s.events.Prepend(records, hasMore)
	}
	s.publish()
}
