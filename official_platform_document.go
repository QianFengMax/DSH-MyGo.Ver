package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/egoist/mygo"
)

func platformSameOrigin(target, origin string) bool {
	a, err := url.Parse(target)
	if err != nil || a.User != nil {
		return false
	}
	b, err := url.Parse(origin)
	if err != nil || b.User != nil || a.Hostname() == "" || b.Hostname() == "" {
		return false
	}
	port := func(u *url.URL) string {
		if p := u.Port(); p != "" {
			return p
		}
		if strings.EqualFold(u.Scheme, "https") {
			return "443"
		}
		if strings.EqualFold(u.Scheme, "http") {
			return "80"
		}
		return ""
	}
	return strings.EqualFold(a.Scheme, b.Scheme) && (a.Scheme == "https" || a.Scheme == "http") && strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
}

func newPlatformSession(origin string, userID *string) *mygo.Session {
	name := platformSessionName(origin, userID)
	if name == "" {
		return mygo.NewEphemeralSession()
	}
	return mygo.NewSession(name)
}

func platformSessionName(origin string, userID *string) string {
	if userID == nil {
		return ""
	}
	sum := sha256.Sum256([]byte(origin + "\x00" + *userID))
	return fmt.Sprintf("dsh-platform-%x", sum[:16])
}

// Credentials stay in the current main document's closure; neither the
// deployment headers nor the application's Go IPC is exposed to the page.
func platformPreload(origin, token, locale string) string {
	value, _ := json.Marshal(map[string]string{"origin": origin, "token": token, "locale": locale})
	return ";(()=>{if(window.top!==window)return;const initial=" + string(value) + ";if(location.origin!==initial.origin)return;let locale=initial.locale;const listeners=new Set();const current=()=>{if(window.top!==window||location.origin!==initial.origin)throw new Error('Platform document unavailable')};Object.defineProperty(window,'dsh',{configurable:false,writable:false,value:Object.freeze({protocolVersion:1,displayMode:'embedded',getAuthToken:()=>{current();return initial.token},getLocale:()=>{current();return locale},onLocaleChange:listener=>{current();if(typeof listener!=='function')throw new TypeError('Expected a locale listener');listeners.add(listener);return()=>listeners.delete(listener)}})});window.addEventListener('dsh-platform-locale',event=>{current();if(event.detail!=='en_US'&&event.detail!=='zh_CN')return;locale=event.detail;for(const listener of listeners){try{listener(locale)}catch(error){console.error('Platform locale listener failed')}}});})();"
}
