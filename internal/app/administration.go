package app

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"dsh-mygo/internal/host/dsh"
)

type adminRequest struct {
	service, method string
	args            []any
	done            func(json.RawMessage, error)
}

type administration struct {
	epoch      uint64
	client     *dsh.Client
	connecting bool
	queue      []adminRequest
	error      string
}

// adminCall dispatches only the official service contract supported by the
// native adapter. Session-owned operations stay with their workspace runtime.
func (a *desktop) adminCall(service, method string, args []any, done func(json.RawMessage, error)) {
	if a.hostsAreClosing() {
		if done != nil {
			done(nil, fmt.Errorf("Host is stopping for restart"))
		}
		return
	}
	request := adminRequest{service, method, args, done}
	switch service {
	case "session", "schedule", "modelSelection", "permissions", "agentPreset", "permissionPresets", "agentPresets", "subagent", "subagents", "jobs", "fileUploads":
		if a.client == nil {
			done(nil, fmt.Errorf("请先打开工作区，等待 DSH 连接完成"))
			return
		}
		a.runAdminRequest(a.client, request)
	default:
		if a.admin.client != nil {
			a.runAdminRequest(a.admin.client, request)
			return
		}
		a.admin.queue = append(a.admin.queue, request)
		if !a.admin.connecting {
			a.connectAdministration()
		}
	}
}

func (a *desktop) connectAdministration() {
	if a.hostsAreClosing() || a.appContext().Err() != nil || shellWindow.quitting() || a.admin.connecting || a.admin.client != nil {
		return
	}
	if a.ctx == nil || a.window == nil {
		queued := a.admin.queue
		a.admin.queue = nil
		a.admin.error = "管理运行时尚未初始化。"
		for _, request := range queued {
			if request.done != nil {
				request.done(nil, fmt.Errorf("%s", a.admin.error))
			}
		}
		return
	}
	a.admin.connecting, a.admin.error = true, ""
	a.admin.epoch++
	epoch := a.admin.epoch
	hostConfig, err := loadHostApplicationConfig(a.stateDir)
	if err != nil {
		a.admin.connecting = false
		a.admin.error = "宿主运行配置无效。" + err.Error()
		queued := a.admin.queue
		a.admin.queue = nil
		for _, request := range queued {
			if request.done != nil {
				request.done(nil, fmt.Errorf("%s", a.admin.error))
			}
		}
		return
	}
	cfg := dsh.Config{
		NodePath:                   a.node,
		RuntimeRoot:                a.runtimeDir,
		StateDir:                   filepath.Join(a.stateDir, "admin"),
		ManagementStateDir:         filepath.Join(a.stateDir, "admin"),
		WorkingDirectory:           a.project.Path,
		PermissionMode:             a.permissionMode,
		InheritProviderCredentials: a.providerEnv,
		Administration:             true,
		HeapMB:                     hostConfig.HeapMB,
		ProxyURL:                   hostConfig.ProxyURL,
	}
	a.hostStarts.Add(1)
	go func() {
		defer a.hostStarts.Done()
		ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		defer cancel()
		client, err := dsh.New(ctx, cfg)
		if a.ctx.Err() != nil {
			if client != nil {
				_ = client.Close()
			}
			return
		}
		installed := false
		a.updateRuntimeUI(func() {
			if a.admin.epoch != epoch || a.hostsAreClosing() || a.ctx.Err() != nil {
				return
			}
			a.admin.connecting = false
			queued := a.admin.queue
			a.admin.queue = nil
			if err != nil {
				a.admin.error = err.Error()
			} else {
				installed = true
				a.admin.client = client
				a.publishNativeRemoteGeneration()
				go a.followAdministration(client)
			}
			for _, request := range queued {
				if err != nil {
					request.done(nil, err)
				} else {
					a.runAdminRequest(client, request)
				}
			}
		})
		if client != nil && !installed {
			_ = client.Close()
		}
	}()
}

func (a *desktop) runAdminRequest(client *dsh.Client, request adminRequest) {
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		defer cancel()
		raw, err := client.Call(ctx, request.service, request.method, request.args...)
		if a.ctx.Err() != nil {
			return
		}
		a.window.Update(func() { request.done(raw, err) })
	}()
}

func (a *desktop) followAdministration(client *dsh.Client) {
	for event := range client.Events() {
		a.updateRuntimeUI(func() {
			if a.admin.client != client {
				return
			}
			a.acceptPlatformEvent(client, event)
			if event.Type == "connector-accounts" {
				a.applyConnectorAccounts(event.Raw)
			}
			switch event.Type {
			case "llm/adapters-updated", "credentials/record-updated", "credentials/reference-updated":
				a.invalidateModelCatalog()
			case "account-capabilities":
				a.acceptAccountNoticeCapabilities(event.Raw)
			case "account-stream-failed":
				a.accountStreamsFailed(event.Raw)
			case "account":
				a.account.loaded = true
				a.acceptAccount(event.Raw)
			case "plugin-manager/changed", "plugin-manager/install-state", "plugin-manager/install-log", "plugin-market/changed":
				a.pluginsChanged(event.Type, event.Raw)
			case "settings/document-updated":
				a.settingsDocumentChanged()
			case "deepseek-account/session-expired":
				a.accountSessionExpired()
			}
		})
	}
	if a.ctx.Err() == nil {
		a.updateRuntimeUI(func() {
			if a.admin.client == client {
				a.admin.client = nil
				a.admin.error = "与设置服务的连接已断开，请重试。"
				a.account.error = a.admin.error
				a.accountStreamsFailed(json.RawMessage(`{"stream":"connection","code":"account/disconnected"}`))
				a.publishNativeRemoteGeneration()
				if !a.hostsAreClosing() && a.appContext().Err() == nil && !shellWindow.quitting() {
					a.connectAdministration()
				}
			}
		})
	}
}
