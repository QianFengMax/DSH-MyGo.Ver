/**
 * The official slot contract, transcribed for the native host.
 *
 * Source of truth: `.research/upstream/dsh-full/packages/client/ui-slots/src/index.ts`
 * (`SlotKind` :101, `SlotScope` :104, `SlotEntryDef` :116-140, registration
 * `KindOptions` :802-846, `BaseOptions` :864-887), plus every package's
 * `interface SlotMap` declaration. Each entry below cites the declaring
 * `文件:行` it was read from (paths relative to `packages/client/`).
 *
 * Why a table at all: the official declaration decides which registration
 * options are legal (a keyed entry owes a `key`, a chain entry owes a `select`,
 * a hoc entry wraps `children`). A compiler that ignored the declaration would
 * silently accept a registration the official registry would reject, which is
 * exactly the subset behaviour `.research/native-plugin/spec/00-overview.md`
 * forbids. A name that is not listed here is still accepted by the native host
 * (the runtime seats by name), it just cannot be option-checked.
 */
import type { SlotKind, SlotScope } from './ir.ts';

/** The 11 official slot domains of the audit (`ops/plugin-api.md` §1.4). Names
 * follow `<domain>.<entry>.<hole>`; `root` is the only domain-less seat
 * (`ui-renderer/src/client/registry.ts:44`).
 */
export const OFFICIAL_SLOT_DOMAINS = [
  'root', 'main', 'rightbar', 'workspace', 'contextMenu', 'deliverables',
  'conversation', 'sidebar', 'settings', 'plugins', 'shell', 'tool',
] as const;

/**
 * The 8 language codes `ctx.locale.register` accepts (official
 * `packages/client/locale/src/client/index.ts:379-421`).
 */
export const OFFICIAL_LOCALES = ['zh', 'en', 'ja', 'es', 'fr', 'de', 'ru', 'pt'] as const;
export type OfficialLocale = (typeof OFFICIAL_LOCALES)[number];

/** One official slot declaration. */
export interface SlotDeclaration {
  kind: SlotKind;
  scope: SlotScope;
  /** `inline: true` renders inline content (span anchor) instead of a block. */
  inline?: true;
  /** Declaring file, relative to `packages/client/`. */
  file: string;
  /** 1-based line of the `interface SlotMap` entry. */
  line: number;
}

/**
 * Official `interface SlotMap` entries the native host knows the shape of.
 * A missing name is not a rejection: it is an official name whose declaration
 * block has not been transcribed yet, and the registration is accepted without
 * option checking.
 */
export const SLOT_DECLARATIONS: Record<string, SlotDeclaration> = {
  // ui-renderer: the only a-priori seat.
  'root': { kind: 'single', scope: 'root', file: 'ui-renderer/src/client/registry.ts', line: 44 },

  // ui-layout (declares sidebar / main / rightbar / shell.*): `ui-layout/src/client/index.ts:70-107`.
  'sidebar': { kind: 'single', scope: 'root', file: 'ui-layout/src/client/index.ts', line: 70 },
  'main': { kind: 'keyed', scope: 'root', file: 'ui-layout/src/client/index.ts', line: 75 },
  'rightbar': { kind: 'single', scope: 'root', file: 'ui-layout/src/client/index.ts', line: 89 },
  'shell.overlay': { kind: 'list', scope: 'root', file: 'ui-layout/src/client/index.ts', line: 107 },

  // ui-conversation: main.conversation, composer chain, home hero hoc frame.
  'main.conversation': { kind: 'single', scope: 'session-maybe', file: 'ui-conversation/src/client/contract/slots.ts', line: 229 },
  'conversation.composer': { kind: 'chain', scope: 'session', file: 'ui-conversation/src/client/contract/slots.ts', line: 290 },
  'conversation.hero.frame': { kind: 'hoc', scope: 'root', file: 'ui-conversation/src/client/contract/slots.ts', line: 294 },

  // ui-chat: turn tail list + markdown fence hoc layer.
  'conversation.chat.markdown.fence': { kind: 'hoc', scope: 'session', file: 'ui-chat/src/client/contract/slots.ts', line: 433 },
  'conversation.chat.turnTail': { kind: 'list', scope: 'session', file: 'ui-chat/src/client/contract/slots.ts', line: 506 },

  // ui-session-panel: the Session panel section list and its inline indicator.
  'conversation.session.panel.section': { kind: 'list', scope: 'session', file: 'ui-session-panel/src/client/slots.ts', line: 24 },
  'conversation.session.panel.indicator': { kind: 'list', scope: 'session', inline: true, file: 'ui-session-panel/src/client/slots.ts', line: 44 },

  // ui-sidebar: the official brand artwork seats.
  'sidebar.brand.mark': { kind: 'single', scope: 'root', file: 'ui-sidebar/src/client/contract/slots.ts', line: 43 },
  'sidebar.brand.name': { kind: 'single', scope: 'root', file: 'ui-sidebar/src/client/contract/slots.ts', line: 48 },

  // ui-sidebar-right: the Session-bound right column and its keyed tab seats.
  'rightbar.session': { kind: 'single', scope: 'session', file: 'ui-sidebar-right/src/client/contract/slots.ts', line: 43 },
  'sidebar.right.pane.tab': { kind: 'keyed', scope: 'session', file: 'ui-sidebar-right/src/client/contract/slots.ts', line: 59 },
  'sidebar.right.pane.tab.title': { kind: 'keyed', scope: 'session', file: 'ui-sidebar-right/src/client/contract/slots.ts', line: 73 },

  // ui-context-menu: the two keyed menu row seats (icon is inline).
  'contextMenu.icon': { kind: 'keyed', scope: 'root', inline: true, file: 'ui-context-menu/src/client/index.ts', line: 41 },
  'contextMenu.content': { kind: 'keyed', scope: 'root', file: 'ui-context-menu/src/client/index.ts', line: 43 },

  // ui-deliverables: the file-action rows of a delivery card and of a review tab.
  'deliverables.file.actions': { kind: 'list', scope: 'session', file: 'ui-deliverables/src/client/file-actions.ts', line: 8 },
  'deliverables.review.file.actions': { kind: 'list', scope: 'session', file: 'ui-deliverables/src/client/file-actions.ts', line: 19 },

  // ui-workspace: keyed notice dispatch + the directory-flow seat of the picker.
  'workspace.toast': { kind: 'keyed', scope: 'root', file: 'ui-workspace/src/client/contract/toast.ts', line: 53 },
  'workspace.picker.directoryFlow': { kind: 'single', scope: 'root', file: 'ui-workspace/src/client/contract/slots.ts', line: 157 },

  // ui-settings + ui-settings-models.
  'settings.section': { kind: 'list', scope: 'root', file: 'ui-settings/src/client/contract/slots.ts', line: 81 },
  'settings.onboarding': { kind: 'list', scope: 'root', file: 'ui-settings/src/client/contract/slots.ts', line: 100 },
  'settings.general.item': { kind: 'list', scope: 'root', file: 'ui-settings/src/client/contract/slots.ts', line: 115 },
  'settings.models.provider-card': { kind: 'keyed', scope: 'root', file: 'ui-settings-models/src/client/slot-contract.ts', line: 33 },
  'settings.models.footer': { kind: 'list', scope: 'root', file: 'ui-settings-models/src/client/slot-contract.ts', line: 40 },

  // ui-plugin-manager: one row per plugin/config page.
  'plugins.item': { kind: 'list', scope: 'root', file: 'ui-plugin-manager/src/client/slot-contract.ts', line: 153 },

  // ui-tool: the per-tool body seat, dispatched by the tool name.
  'tool.call.toolview': { kind: 'keyed', scope: 'session', file: 'ui-tool/src/client/contract/slots.ts', line: 21 },
};

/** The declaration of one slot, when the host knows it. */
export function slotDeclaration(name: string): SlotDeclaration | undefined {
  return SLOT_DECLARATIONS[name];
}

/** The domain of a slot name (`main.conversation` -> `main`). */
export function slotDomainOf(name: string): string {
  const index = name.indexOf('.');
  return index < 0 ? name : name.slice(0, index);
}

/** Whether a slot name belongs to one of the 11 official domains. */
export function isOfficialSlotDomain(domain: string): boolean {
  return (OFFICIAL_SLOT_DOMAINS as readonly string[]).includes(domain);
}

/** Official `renderSlot`/`register` option names, for one declaration. */
export function registrationOptionNames(declaration: SlotDeclaration | undefined): string[] {
  const common = ['name', 'id', 'children', 'store', 'locale', 'registrant', 'priority', 'inject', 'label'];
  if (declaration === undefined) return [...common, 'order', 'key', 'select'];
  switch (declaration.kind) {
    case 'keyed': return [...common, 'key'];
    case 'list': return [...common, 'order'];
    case 'chain': return [...common, 'select'];
    case 'hoc': return [...common, 'key', 'order'];
    default: return [...common];
  }
}

/** `renderSlot` option names for one declaration (`HocRenderOpts` / `RenderOpts`). */
export function renderSlotOptionNames(declaration: SlotDeclaration | undefined): string[] {
  if (declaration === undefined) return ['children', 'entryKey', 'fallback'];
  if (declaration.kind === 'hoc') return ['children', 'entryKey'];
  if (declaration.kind === 'chain') return ['fallback'];
  return ['entryKey'];
}
