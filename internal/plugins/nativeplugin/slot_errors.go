package nativeplugin

// slot_errors.go holds the error codes of the slot wiring layer: slot
// cardinality dispatch, per-slot registration options, the store/locale seats,
// and the Cordis service seats.
//
// They live here rather than in ir.go because they are runtime failures, not IR
// document validation failures: ir.go owns the codes a malformed document
// produces while it loads (ir.go:226-268), this file owns the codes a document
// that parses cleanly still produces when its registration cannot be honoured.
const (
	// CodeSlotKindUnsupported reports a document asking for a slot kind the
	// runtime does not implement.
	CodeSlotKindUnsupported = "slot_kind_unsupported"
	// CodeSlotDeclaration reports a registration that conflicts with the slot's
	// declaration: re-declaring an official key as another kind, or registering
	// into a key that has no seat at all.
	CodeSlotDeclaration = "slot_declaration_conflict"
	// CodeSlotOptionInvalid reports an unreadable or contradictory per-slot
	// dispatch option, e.g. a negative cell id or a children table that names a
	// factory.
	CodeSlotOptionInvalid = "slot_option_invalid"
	// CodeSlotKeyMissing reports a keyed-slot registration without a key: every
	// contribution of the name would fall into one keyed cell.
	CodeSlotKeyMissing = "slot_key_missing"
	// CodeSlotSelectMissing reports a chain-slot registration without a select
	// function: the entry could never be elected.
	CodeSlotSelectMissing = "slot_select_missing"
	// CodeSlotStoreInvalid reports a store seat that names no declared store, or
	// a store declaration with no init.
	CodeSlotStoreInvalid = "slot_store_invalid"
	// CodeSlotLocaleMissing reports a `locale:` registration whose namespace has
	// no dictionary installed: rendering it would show raw dictionary keys.
	CodeSlotLocaleMissing = "slot_locale_missing"
	// CodeServiceMissing reports a declared Cordis service the host cannot
	// serve, and an access to a service that is not available.
	CodeServiceMissing = "service_missing"
	// CodeSlotScopeMissing reports a strict `session` scope seat rendered with
	// no session bound: the official renderer throws SlotAssemblyError there,
	// and drawing the content anyway would present session data as root data.
	CodeSlotScopeMissing = "slot_scope_missing"
	// CodeCommandInvalid reports an unusable client command contribution.
	CodeCommandInvalid = "command_invalid"
)
