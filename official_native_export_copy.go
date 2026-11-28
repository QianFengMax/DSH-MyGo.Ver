package main

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"
)

func (a *desktop) copySessionMarkdown() {
	a.ensureBridge()
	if a.sessionID == "" || a.window == nil {
		return
	}
	exporter, sessionID := a.bridge.Export, a.sessionID
	a.notice = "正在复制会话为 Markdown…"
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), time.Minute)
		defer cancel()
		markdown, err := exporter.CopyMarkdown(ctx, sessionID)
		if a.appContext().Err() != nil {
			return
		}
		if err == nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		a.window.Update(func() {
			switch {
			case errors.Is(err, ErrBridgeNotConnected):
				a.notice = "复制会话为 Markdown：桥接层尚未接入"
			case err != nil:
				a.notice = "复制会话为 Markdown 失败：" + err.Error()
			default:
				mygo.Clipboard.WriteText(markdown)
				a.notice = "已复制会话为 Markdown"
			}
		})
	}()
}
