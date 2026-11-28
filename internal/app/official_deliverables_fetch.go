package app

import (
	"context"
	"crypto/rand"
	"dsh-mygo/internal/plugins/nativeplugin"
	"encoding/hex"
	"net/url"
	"strings"
)

type nativeDeliverableFetch struct{ desktop *desktop }

func (a *desktop) nativeDeliverableActionURL(state *nativeDeliverableActionState, absolute string) string {
	if state.ActionURL == "" {
		var token [16]byte
		if _, err := rand.Read(token[:]); err != nil {
			return ""
		}
		state.ActionURL = "/api/native/file-actions?owner=" + hex.EncodeToString(token[:]) + "&sessionId=" + url.QueryEscape(a.sessionID)
	}
	state.Absolute = absolute
	state.Project = a.project.Path
	state.Session = a.sessionID
	state.Root = a.runtimeDir
	state.Node = a.node
	return state.ActionURL
}
func (f *nativeDeliverableFetch) PrepareNativeFetch(address, method string) (func(context.Context) (nativeplugin.NativeFetchResult, error), error) {
	response := func(status int) func(context.Context) (nativeplugin.NativeFetchResult, error) {
		return func(context.Context) (nativeplugin.NativeFetchResult, error) {
			return nativeplugin.NativeFetchResult{Status: status}, nil
		}
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.IsAbs() || parsed.Path != "/api/native/file-actions" {
		return response(404), nil
	}
	if strings.ToUpper(method) != "GET" {
		return response(405), nil
	}
	a := f.desktop
	var owner *nativeDeliverableActionState
	for _, state := range a.nativePlugins.DeliverableActions {
		if state.ActionURL == address {
			owner = state
			break
		}
	}
	if owner == nil || owner.Project != a.project.Path || owner.Session != a.sessionID {
		return response(403), nil
	}
	absolute, root, node := owner.Absolute, owner.Root, owner.Node
	return func(ctx context.Context) (nativeplugin.NativeFetchResult, error) {
		applications, err := runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: absolute})
		if err != nil {
			return nativeplugin.NativeFetchResult{}, err
		}
		if applications == nil {
			applications = []officialFileApplication{}
		}
		return nativeplugin.NativeFetchResult{Status: 200, Body: applications}, nil
	}, nil
}
