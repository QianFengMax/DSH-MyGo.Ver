package nativeplugin

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// diff.go owns the frame: one whole-tree rebuild per frame, with stable keys so
// the ui package keeps focus, scrolling and input state on the controls that
// survive. State changes never rebuild in place; they bump the revision and ask
// for the next frame, which is the only place the tree is built.

// renderFrame is one build pass of one component.
type renderFrame struct {
	area      *sessionAreaScope
	scopeRoot string
	rt        *Runtime
	c         *ui.Context
	// component is the IR definition (the element-key segment). instance is the
	// stable occurrence key that owns hook state, effects and refs; a definition
	// may have many instances under one root. definition is kept beside it so a
	// call can name the hooks without re-deriving them from the instance.
	component  string
	instance   string
	definition string
	root       *rootLifecycle
	props      map[string]any
	path       []string
	binding    *listBinding
	depth      int
	built      int
	effects    []effectRun
	seen       map[string]bool
	// refs is the native controls this frame built for IR ref ids. The
	// outermost frame hands the table to the runtime (settleRefs) when it ends;
	// a nested frame, slot content rendered inside a build, merges its refs into
	// its parent so one settle sees the whole tree.
	refs     map[string]*refSlot
	refOrder []string
	err      error
	// parent is the frame this one was built inside, when slot content renders
	// another component of the same instance during a build.
	parent *renderFrame
	// prefix is the render site's frame key, set for slot content.
	prefix      string
	anchorScope string
	anchors     map[string]ui.Handle
}

// rootLifecycle is one outer render root (one RenderComponent/renderComponentAt
// call site in one window). Its zero-sized native anchor gives the root a stable
// identity across frames and an unmount notification; seen is the set of
// component instances the root built in this pass, previous in the last one.
type rootLifecycle struct {
	key        string
	window     *ui.Context
	definition string
	instance   string
	seen       map[string]bool
	previous   map[string]bool
}

// callScope is the frozen logic scope of one invocation: the instance whose
// hooks and refs it owns, the definition that declares them, and the props and
// list item it was built with. Closures that outlive the build (primitive
// events, ref callbacks, effects, native listeners) carry one of these instead
// of reading the mutable frame later.
type callScope struct {
	instance   string
	definition string
	props      map[string]any
	item       any
	index      int
	hasItem    bool
}

func (f *renderFrame) callScope() callScope {
	scope := callScope{instance: f.instance, definition: f.definition, props: f.props}
	if f.binding != nil {
		scope.item = f.binding.itemValue()
		scope.index = f.binding.indexValue()
		scope.hasItem = true
	}
	return scope
}

func (s callScope) call(effect string) Call {
	return Call{
		Component: s.instance, Definition: s.definition, Props: s.props,
		Item: s.item, Index: s.index, HasItem: s.hasItem, Effect: effect,
	}
}

// listBinding carries the item a list item template sees through ctx.item and
// ctx.index.
type listBinding struct {
	parent *listBinding
	item   any
	index  int
	depth  int
}

func (b *listBinding) itemValue() any {
	if b == nil {
		return nil
	}
	return b.item
}

func (b *listBinding) indexValue() int {
	if b == nil {
		return 0
	}
	return b.index
}

func (b *listBinding) has() bool { return b != nil }

// key builds the frame key of one node: the component, the node ids from the
// root, and the list indices on the way. The ui package uses it to keep the
// identity of a control across frames. A frame built as slot content also
// carries the key of the render site, so two renderings of the same content
// under one parent never share element keys.
func (f *renderFrame) key(id string) string {
	segments := make([]string, 0, len(f.path)+4)
	if f.anchorScope != "" {
		segments = append(segments, f.anchorScope)
	}
	if f.prefix != "" {
		segments = append(segments, f.prefix)
	}
	segments = append(segments, f.component)
	segments = append(segments, f.path...)
	segments = append(segments, f.keySegment(id))
	return strings.Join(segments, "/")
}

// keySegment is the node's own identity in a frame key. An explicit JSX key
// replaces the bare node id so a keyed control keeps its identity when its
// position changes; without one the node id is the identity as before.
func (f *renderFrame) keySegment(id string) string {
	node := f.rt.ir.Nodes[id]
	if node == nil {
		return id
	}
	if node.Key != "" {
		return id + "#" + node.Key
	}
	if node.KeyExpr != "" {
		key, ok, err := f.nodeKey(node)
		if err != nil {
			f.fail(err)
		} else if ok {
			return id + "#" + key
		}
	}
	return id
}

// nodeKey evaluates one node's explicit key expression. ok is false when the
// expression answered undefined or null: that is the compiler's "no key", so
// the caller falls back to the node id or the list index instead of inventing a
// key from the value.
func (f *renderFrame) nodeKey(node *Node) (key string, ok bool, err error) {
	if node.KeyExpr == "" {
		return "", false, nil
	}
	value, err := f.evaluate("", node.KeyExpr)
	if err != nil {
		return "", false, err
	}
	return explicitKeyString(value)
}

// explicitKeyString is JavaScript's String() for the key values a compiler can
// emit: strings keep their text, numbers drop a trailing .0, booleans spell out,
// and null/undefined mean "no key".
func explicitKeyString(value any) (string, bool, error) {
	switch typed := value.(type) {
	case nil:
		return "", false, nil
	case string:
		return typed, true, nil
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), true, nil
	case int64:
		return strconv.FormatInt(typed, 10), true, nil
	case int:
		return strconv.Itoa(typed), true, nil
	case bool:
		if typed {
			return "true", true, nil
		}
		return "false", true, nil
	}
	return "", false, &Error{Code: CodeInvalidProp, Path: "keyExpr", Detail: fmt.Sprintf("explicit key evaluated to %T, not a scalar", value)}
}

// markSeen records this frame's component instance under its outer root. A
// component that renders null still reaches here, because it was reached by its
// parent: it stays mounted with its state.
func (f *renderFrame) markSeen(instance string) {
	if f.root == nil {
		return
	}
	f.rt.mu.Lock()
	if f.root.seen == nil {
		f.root.seen = make(map[string]bool)
	}
	f.root.seen[instance] = true
	f.rt.mu.Unlock()
}

func (f *renderFrame) push(segment string) func() {
	f.path = append(f.path, segment)
	return func() { f.path = f.path[:len(f.path)-1] }
}

func (f *renderFrame) fail(err error) {
	if err != nil && f.err == nil {
		f.err = err
	}
}

func (r *Runtime) beginFrame(c *ui.Context, definition, instance string, props map[string]any, at string, root *rootLifecycle) *renderFrame {
	frame := &renderFrame{
		rt:          r,
		c:           c,
		component:   definition,
		instance:    instance,
		definition:  definition,
		root:        root,
		seen:        make(map[string]bool),
		refs:        make(map[string]*refSlot),
		prefix:      at,
		anchorScope: at + "|" + definition,
		anchors:     make(map[string]ui.Handle),
	}
	r.mu.Lock()
	if props == nil {
		props = r.componentProps[instance]
	}
	// ctx.props is an object even when the host passes no owner props: compiled
	// logic reads properties of it (ctx.props.view) and must not see undefined.
	if props == nil {
		props = map[string]any{}
	}
	frame.props = props
	frame.area, _ = props[sessionAreaProp].(*sessionAreaScope)
	frame.scopeRoot = at + "|" + definition
	// A build pass starts at the outermost frame and folds in every frame the
	// build opens (slot content rendering another component), so a ref id can be
	// checked for double use across all of them.
	outermost := r.depth == 0
	if outermost {
		r.build++
		// One build owns one set of render-local cells: the outermost frame
		// creates them and the outermost endFrame drops them, so a cell can
		// never leak into the next render.
		r.locals = make(map[string]map[int]any)
	}
	// Slot content can render another component of this instance during the
	// build that asked for it: the nested frame keeps its parent so only the
	// outermost frame prunes interaction state and reports the frame stats.
	frame.parent = r.frame
	if frame.parent != nil {
		frame.anchors = frame.parent.anchors
		frame.scopeRoot = frame.parent.scopeRoot
		frame.root = frame.parent.root
		if frame.area == nil {
			frame.area = frame.parent.area
		}
	}
	// Each outer root starts a new seen set; previous keeps the last pass so
	// endFrame can tell which nested occurrences disappeared. Nested frames of
	// the same build share the root and just add their instances to it.
	if frame.root != nil {
		if outermost {
			frame.root.previous = frame.root.seen
			frame.root.seen = make(map[string]bool)
		}
		if frame.root.seen == nil {
			frame.root.seen = make(map[string]bool)
		}
		frame.root.seen[instance] = true
	}
	r.frame = frame
	r.depth++
	r.renders++
	r.invalidate = c.Invalidate
	// Viewport lengths and max-width media patches read the size the frame
	// builds at; a resize rebuilds the frame, so both follow the window.
	r.viewportWidth, r.viewportHeight = c.Size()
	logic := r.logic
	r.mu.Unlock()
	r.nativeFrameClock(c, false)
	// Resolve the host calls that finished since the last frame before building:
	// their promise callbacks run on this thread, so a setState they make is part
	// of the frame that is about to be built.
	if pump, ok := logic.(HostCallPump); ok {
		pump.PumpHostCalls()
	}
	return frame
}

func (r *Runtime) endFrame(frame *renderFrame) {
	r.mu.Lock()
	outermost := r.depth == 1
	if frame.parent != nil {
		// The parent's interaction state covers the controls slot content built.
		for key := range frame.seen {
			frame.parent.seen[key] = true
		}
		// The refs of slot content belong to the same tree, so the frame that
		// asked for the content settles them.
		for id, slot := range frame.refs {
			if existing, taken := frame.parent.refs[id]; taken {
				frame.fail(&Error{
					Code:   CodeDuplicateRef,
					Path:   "nodes." + slot.node + ".ref",
					Detail: fmt.Sprintf("ref %q is already used by node %q in this frame", id, existing.node),
				})
				continue
			}
			frame.parent.refs[id] = slot
		}
		frame.parent.refOrder = append(frame.parent.refOrder, frame.refOrder...)
	}
	if r.frame == frame {
		r.frame = frame.parent
	}
	if r.depth > 0 {
		r.depth--
	}
	if r.depth == 0 {
		// The render is over: its render-local cells go with it, whether the
		// build succeeded or failed. The next render starts from their init.
		r.locals = nil
		// Drop interaction state of controls that left the tree, so a later
		// frame does not report a pointer leave for a node that no longer
		// exists.
		for key := range r.interactions {
			if !frame.seen[key] {
				delete(r.interactions, key)
			}
		}
		r.lastFrame = FrameStats{Component: frame.component, Nodes: frame.built, Revision: r.revision}
	}
	r.mu.Unlock()
	// The refs of the whole tree settle before effects run: a callback ref is
	// where a plugin focuses or measures the control it just mounted, and an
	// effect of the same component expects that to have happened.
	if outermost {
		r.pruneSessionAreas(frame)
		r.finishRootSourceFrame(frame)
		r.settleRefs(frame)
		// A nested component occurrence this root no longer builds is retired
		// after the frame's refs settle, so its unmount callbacks and effects see
		// the state it last rendered with. Only this root's instances are
		// considered: a sibling root keeps whatever it still renders.
		r.retireMissingInstances(frame.root)
	}
	if frame.err != nil {
		r.report(frame.err)
	}
	effects := frame.effects
	frame.effects = nil
	for _, effect := range effects {
		r.runEffect(effect)
	}
	r.nativeFrameClock(frame.c, true)
}

// View renders the plugin's own page. A host calls it once per frame from a
// settings section or a panel body.
func (r *Runtime) View(c *ui.Context) {
	if r.isClosed() {
		return
	}
	r.RenderComponent(c, r.rootComponent(), nil)
}

// RenderComponent renders one component entry with the owner props a slot
// registration passes. The host also calls it directly for slot bodies.
func (r *Runtime) RenderComponent(c *ui.Context, component string, props map[string]any) {
	r.renderComponentAt(c, component, props, "")
}

// renderComponentAt is RenderComponent under a frame-key prefix: slot content
// can appear under several render sites of one parent, and each instance needs
// element keys of its own so their state never merges.
func (r *Runtime) renderComponentAt(c *ui.Context, component string, props map[string]any, at string) {
	if r.isClosed() {
		return
	}
	if component == "" {
		// The root node is not a component entry: render it as an anonymous
		// component so state slots still work.
		component = "root"
	}
	// Owner props carry inject-face hook snapshots under "__hooks"; the same
	// map reaches logic as ctx.props. A caller that passes props keeps them.
	instance, root := r.beginRenderRoot(c, component, at)
	props = r.resolveOwnerProps(component, instance, props)
	props = r.rootSourceSeat(props)
	r.initialized(instance, component, props)
	frame := r.beginFrame(c, component, instance, props, at, root)
	entry, err := r.entryNode(component)
	if err != nil {
		frame.fail(err)
	} else {
		frame.node(entry)
		// Component hook initializers (including stable callback/ref cells) run
		// while the body materializes. Queue dependencies only after the body so
		// compiler-generated depsExpr sees the initialized hook values.
		if _, ok := r.ir.Components[component]; ok {
			r.queueEffects(frame, frame.callScope())
		}
	}
	r.endFrame(frame)
	if frame.err != nil {
		r.renderProblems(c)
	}
}

// beginRenderRoot gives one renderComponentAt call its occurrence identity and,
// for an outermost call, the native anchor that observes it leaving the window.
// The anchor is a zero-sized, input-less, access-hidden box (the same technique
// slot_factory uses): it reserves no space and paints nothing, but its stable
// identity names the root and its OnUnmount retires exactly that root's
// instances when the host stops rendering it.
func (r *Runtime) beginRenderRoot(c *ui.Context, component, at string) (string, *rootLifecycle) {
	r.mu.Lock()
	nested := r.depth > 0
	r.mu.Unlock()
	if nested {
		// Slot content rendered inside another component's build: the enclosing
		// root already owns the lifecycle, but this render site still needs an
		// instance of its own.
		return fmt.Sprintf("nested|%p|%s|%s", c, at, component), nil
	}
	anchorKey := "native-root/" + component + "/" + at
	anchor := ui.Box(c.Key(anchorKey)).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
	root := r.acquireRoot(c, anchor.ID())
	if root.definition == "" {
		r.mu.Lock()
		root.definition = component
		r.mu.Unlock()
	}
	anchor.OnUnmount(func() { r.closeRoot(root) })
	return r.rootInstance(root, component, at), root
}

// acquireRoot returns the lifecycle of one anchored render root, creating it on
// the first frame. The anchor identity is stable across frames, so a rerender
// keeps the same root and its instances.
func (r *Runtime) acquireRoot(c *ui.Context, identity uint64) *rootLifecycle {
	key := fmt.Sprintf("%p|%d", c, identity)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.roots == nil {
		r.roots = make(map[string]*rootLifecycle)
	}
	if root := r.roots[key]; root != nil {
		return root
	}
	root := &rootLifecycle{key: key, window: c}
	r.roots[key] = root
	return root
}

// rootInstance names the component occurrence of one root. The first legacy
// RenderComponent("comp1") in a window keeps the plain component name so
// State("comp1") keeps working; a second root or window rendering the same
// definition gets an identity derived from its root anchor. Slot/factory roots
// always carry their render-site prefix, so they are unique from the start.
func (r *Runtime) rootInstance(root *rootLifecycle, component, at string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if root.instance != "" {
		return root.instance
	}
	if at != "" {
		// Slot content is owned by its render site AND its window: the root
		// anchor identity keeps two windows (or two roots) at the same site from
		// sharing hook state, refs, listeners or timers.
		root.instance = "slot|" + root.key + "|" + component
		return root.instance
	}
	if owner, taken := r.legacyOwners[component]; !taken || owner == "" || owner == root.key {
		r.legacyOwners[component] = root.key
		root.instance = component
		return root.instance
	}
	root.instance = component + "@" + root.key
	return root.instance
}

// closeRoot is the anchor's unmount: it retires the instances this root still
// owned and releases the legacy name when this root was its owner. A sibling
// root that still renders an instance keeps it.
func (r *Runtime) closeRoot(root *rootLifecycle) {
	if root == nil {
		return
	}
	r.mu.Lock()
	if r.closed || r.roots[root.key] != root {
		r.mu.Unlock()
		return
	}
	delete(r.roots, root.key)
	if root.definition != "" && r.legacyOwners[root.definition] == root.key {
		delete(r.legacyOwners, root.definition)
	}
	instances := make([]string, 0, len(root.seen))
	for instance := range root.seen {
		if !r.instanceSeenByOtherRootLocked(root, instance) {
			instances = append(instances, instance)
		}
	}
	r.mu.Unlock()
	r.retireInstances(instances)
}

// retireMissingInstances retires the nested occurrences one root built last
// frame and no longer builds. The root's own instance stays: beginFrame marks
// it seen on every pass, even when the component renders null.
func (r *Runtime) retireMissingInstances(root *rootLifecycle) {
	if root == nil {
		return
	}
	r.mu.Lock()
	instances := make([]string, 0)
	for instance := range root.previous {
		if root.seen[instance] || r.instanceSeenByOtherRootLocked(root, instance) {
			continue
		}
		instances = append(instances, instance)
	}
	r.mu.Unlock()
	r.retireInstances(instances)
}

func (r *Runtime) instanceSeenByOtherRootLocked(root *rootLifecycle, instance string) bool {
	for _, other := range r.roots {
		if other == root {
			continue
		}
		if other.seen[instance] {
			return true
		}
	}
	return false
}

// resolveInstance is the public-name lookup: the exact legacy instance when it
// exists, else the sole live instance that renders the definition. Two live
// occurrences of one definition are ambiguous and keep the caller's name.
func (r *Runtime) resolveInstance(name string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.resolveInstanceLocked(name)
}

func (r *Runtime) resolveInstanceLocked(name string) string {
	if _, ok := r.state[name]; ok {
		return name
	}
	candidate := ""
	for instance, definition := range r.instanceDef {
		if instance == name || definition != name {
			continue
		}
		if _, live := r.state[instance]; !live {
			continue
		}
		if candidate != "" {
			return name
		}
		candidate = instance
	}
	if candidate != "" {
		return candidate
	}
	return name
}

// resolveOwnerProps picks the props of a component render. The host's owner
// props (Options.OwnerProps, then HostServices.OwnerProps) are the base and the
// caller's props win on a name conflict; with neither, the props stored for the
// instance are reused. It is the seam through which __hooks (inject-face hook
// snapshots) and other owner data reach logic's ctx.props.
func (r *Runtime) resolveOwnerProps(component, instance string, props map[string]any) map[string]any {
	owner := r.hostOwnerProps(component)
	if owner == nil {
		if props != nil {
			return props
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.componentProps[instance]
	}
	if props == nil {
		return owner
	}
	merged := make(map[string]any, len(owner)+len(props))
	for name, value := range owner {
		merged[name] = value
	}
	for name, value := range props {
		merged[name] = value
	}
	return merged
}

// hostOwnerProps is the owner-props source the host configured, if any.
func (r *Runtime) hostOwnerProps(component string) map[string]any {
	if r.options.OwnerProps != nil {
		if owner := r.options.OwnerProps(component); owner != nil {
			return owner
		}
	}
	if r.options.Host.OwnerProps != nil {
		if owner := r.options.Host.OwnerProps(component); owner != nil {
			return owner
		}
	}
	return nil
}

// entryNode is the node a component renders: its declared entry, or the
// document's root when the component is the synthetic "root".
func (r *Runtime) entryNode(component string) (string, error) {
	if definition, ok := r.ir.Components[component]; ok {
		return definition.Render, nil
	}
	if r.ir.Plugin.Root != "" {
		return r.ir.Plugin.Root, nil
	}
	return "", irError(CodeNoRoot, "plugin.root", "plugin renders no root node")
}

// RenderSlot renders every contribution one slot name seats, in registration
// order. One name may seat several bodies (the official slots.register adds one
// entry per call). Each body receives the same owner props plus the seats the
// entry declared (the store's useStore/actions and the locale's t), exactly as a
// slot node dispatch hands them. A name this plugin does not declare is reported
// above its own UI.
func (r *Runtime) RenderSlot(c *ui.Context, slot string, props map[string]any) {
	contributions := settingsSeatPage(slot, ownSlotContributions(r.Slots(), slot))
	if len(contributions) == 0 {
		r.report(irError(CodeMissingField, "slots", "slot %q is not declared by this plugin", slot))
		r.renderProblems(c)
		return
	}
	for _, contribution := range contributions {
		entryProps := r.slotSeatProps(contribution, props)
		if contribution.Render != nil {
			contribution.Render(c, entryProps)
			continue
		}
		r.renderComponentAt(c, contribution.Component, entryProps, "")
	}
}

// slotDeclarationsNamed returns one name's seated declarations in registration
// order.
func (r *Runtime) slotDeclarationsNamed(name string) []SlotDecl {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.slots.named(name)
}

// renderProblems draws the failure banner above the plugin's own UI. A plugin
// that fails still occupies its slot, showing what went wrong instead of an
// empty area.
func (r *Runtime) renderProblems(c *ui.Context) {
	problems := r.Problems()
	if len(problems) == 0 {
		return
	}
	theme := c.Theme()
	ui.Column(c).FillWidth().Gap(2).Padding(8).Radius(6).
		Background(theme.Surface).BorderWidth(1).BorderColor(theme.Danger).Children(func() {
		for _, problem := range problems {
			text := problem.String()
			if problem.Code == "plugin_log" {
				text = problem.Message
			}
			ui.Text(c, text).FontSize(12).TextColor(theme.Danger).Cache()
		}
	})
}

func (r *Runtime) isClosed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}
