package nativeplugin

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// image keeps a decoded local source on its native control. Network sources use
// the toolkit loader, including its existing cache and cancellation ownership.
func (f *renderFrame) image(id string, node *Node, key string, props map[string]any, disabled bool) ui.Element {
	el := ui.Box(f.c).Key(key).Role(ui.RoleImage).Label(stringProp(props, "alt", ""))
	if width, ok := numericProp(props, "width"); ok {
		el = el.Width(float32(width))
	}
	if height, ok := numericProp(props, "height"); ok {
		el = el.Height(float32(height))
	}
	if disabled {
		el = el.Disabled(true)
	}
	type imageState struct {
		address string
		source  ui.ImageSource
		err     error
	}
	state := ui.Local(el, "native-image-source", func() imageState { return imageState{} })
	address := stringProp(props, "src", "")
	var source ui.ImageSource
	var err error
	if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") {
		source, err = netimage.Load(f.c, address)
	} else if address != "" {
		if state.address != address {
			state.address = address
			var data []byte
			if strings.HasPrefix(address, "data:") {
				header, payload, found := strings.Cut(address, ",")
				if !found {
					state.err = fmt.Errorf("invalid image data URL")
				} else if strings.HasSuffix(header, ";base64") {
					data, state.err = base64.StdEncoding.DecodeString(payload)
				} else {
					var text string
					text, state.err = url.PathUnescape(payload)
					data = []byte(text)
				}
			} else {
				data, state.err = os.ReadFile(address)
			}
			state.source = nil
			if state.err == nil {
				state.source, state.err = ui.DecodeImage(data)
			}
		}
		source, err = state.source, state.err
	}
	if err != nil {
		f.fail(&Error{Code: CodeLayout, Path: "nodes." + id + ".props.src", Detail: err.Error()})
	}
	if source != nil {
		width, height := ui.ImageSize(source)
		w, hasWidth := numericProp(props, "width")
		h, hasHeight := numericProp(props, "height")
		if !hasWidth {
			if hasHeight && height > 0 {
				width *= float32(h) / height
			}
			el = el.Width(width)
		}
		if !hasHeight {
			if hasWidth && width > 0 {
				height *= float32(w) / width
			}
			el = el.Height(height)
		}
	}
	el = f.apply(el, f.style(id, el, disabled)).Children(func() {
		if source != nil {
			ui.Image(f.c, source).Fit(ui.Contain).Fill().IgnoreInput(true).AccessHidden(true)
		}
	})
	el = f.bind(key, id, node, el, disabled)
	f.click(id, node, el, disabled)
	return el
}
