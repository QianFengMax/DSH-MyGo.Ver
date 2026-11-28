package recommendations

import "strings"

// Namespace is one locale dictionary the recommendation cards read. The three
// official JavaScript packages each ship their own typed dictionary, so the
// same key spelling can read differently per namespace.
type Namespace string

// The dictionaries, named as the official `locale.register` calls name them
// (ui-action-cards/src/client/mount.ts, ui-creation-recommendations/src/client/mount.ts:23,
// ui-plugin-recommendations/src/client/mount.ts:26).
const (
	// NamespaceFrame is the shared card frame, fallback and settings copy.
	NamespaceFrame Namespace = "actionCards"
	// NamespaceCreation is the personalized page card's copy.
	NamespaceCreation Namespace = "creationRecommendations"
	// NamespacePlugin is the official plugin card's copy.
	NamespacePlugin Namespace = "pluginRecommendations"
)

// Key is one dictionary key. The official dictionaries are TypeScript objects
// whose key sets differ per namespace; Keys(Namespace) lists them in the
// official Simplified Chinese order and Text reads one.
type Key string

// Frame keys (ui-action-cards/src/client/locales.ts:18-28). The frame's
// settings-row keys are not card copy and stay out of this package.
const (
	KeyExpandBrief   Key = "expandBrief"
	KeyCollapseBrief Key = "collapseBrief"
	KeyDismiss       Key = "dismiss"
	KeyDismissed     Key = "dismissed"
	KeyUnavailable   Key = "unavailable"
	KeyTransport     Key = "transport"
)

// Creation keys (ui-creation-recommendations/src/client/locales.ts:44-78).
const (
	KeyHeading             Key = "heading"
	KeyLocation            Key = "location"
	KeyCreationInfo        Key = "creationInfo"
	KeyCreationMethod      Key = "creationMethod"
	KeyCreationCost        Key = "creationCost"
	KeyCreationBackground  Key = "creationBackground"
	KeyInitialContent      Key = "initialContent"
	KeyExpandContent       Key = "expandContent"
	KeyCollapseContent     Key = "collapseContent"
	KeySlotRight           Key = "sidebar-right"
	KeySlotPage            Key = "page"
	KeySlotLeft            Key = "sidebar-left"
	KeyCustom              Key = "custom"
	KeySlotRightHint       Key = "sidebar-rightHint"
	KeyPageHint            Key = "pageHint"
	KeySlotLeftHint        Key = "sidebar-leftHint"
	KeyCustomHint          Key = "customHint"
	KeyCustomLabel         Key = "customLabel"
	KeyCustomPlaceholder   Key = "customPlaceholder"
	KeyCreate              Key = "create"
	KeyStarting            Key = "starting"
	KeyRetry               Key = "retry"
	KeyUndo                Key = "undo"
	KeyRestore             Key = "restore"
	KeyRestoring           Key = "restoring"
	KeyCreating            Key = "creating"
	KeyCancel              Key = "cancel"
	KeyCancelling          Key = "cancelling"
	KeyInstalling          Key = "installing"
	KeySourceRetained      Key = "sourceRetained"
	KeyInstalled           Key = "installed"
	KeyKept                Key = "kept"
	KeyRemoved             Key = "removed"
	KeyFailed              Key = "failed"
	KeyInterrupted         Key = "interrupted"
	KeyUnconfirmed         Key = "unconfirmed"
	KeyInvalidLocation     Key = "invalid-location"
	KeyRestartRequired     Key = "restart-required"
	KeyOverridden          Key = "overridden"
	KeyCancelled           Key = "cancelled"
	KeyApplicationFailed   Key = "applicationFailed"
	KeyApplicationCanceled Key = "applicationCancelled"
	KeyUnknown             Key = "unknown"
	KeyAccessDenied        Key = "access-denied"
	KeyNotLiveRoot         Key = "not-live-root"
	KeyClosing             Key = "closing"
	KeyReadOnly            Key = "read-only"
	KeySourceMissing       Key = "source-missing"
)

// Plugin keys (ui-plugin-recommendations/src/client/locales.ts:2-27).
const (
	KeyOfficial        Key = "official"
	KeyDetailsFor      Key = "detailsFor"
	KeyVersionError    Key = "version-error"
	KeyManagementError Key = "management-error"
	KeyEnable          Key = "enable"
	KeyWorking         Key = "working"
	KeyScope           Key = "scope"
	KeyEnabled         Key = "enabled"
	KeyAlreadyEnabled  Key = "already-enabled"
	KeyRetryLookup     Key = "retryLookup"
	KeyLookupFailed    Key = "lookup-failed"
)

// zhFrame is the shared card frame's Simplified Chinese dictionary, the
// namespace's key-set source of truth (ui-action-cards/src/client/locales.ts:19-21).
var zhFrame = map[Key]string{
	KeyExpandBrief:   "展开",
	KeyCollapseBrief: "收起",
	KeyDismiss:       "暂不需要",
	KeyDismissed:     "已忽略",
	KeyUnavailable:   "暂时无法执行，请到插件页面查看",
	KeyTransport:     "暂时无法确认结果，请重新连接并查看卡片状态后再重试",
}

// zhCreation is the personalized page card's Simplified Chinese dictionary,
// the namespace's key-set source of truth
// (ui-creation-recommendations/src/client/locales.ts:44-78). Keys and order
// match the official object.
var zhCreation = map[Key]string{
	KeyHeading:             "个性化页面",
	KeyLocation:            "添加到",
	KeyCreationInfo:        "创建方式与 token 消耗",
	KeyCreationMethod:      "用创造模式制作新页面，可随时移除",
	KeyCreationCost:        "创建可能耗时较长，并消耗大量 token",
	KeyCreationBackground:  "点击「创建」后在后台运行，你可以继续聊天",
	KeyInitialContent:      "预填内容",
	KeyExpandContent:       "展开内容",
	KeyCollapseContent:     "收起内容",
	KeySlotRight:           "右侧栏",
	KeySlotPage:            "会话 Tab",
	KeySlotLeft:            "全局页面",
	KeyCustom:              "自行撰写",
	KeySlotRightHint:       "在当前会话旁查看",
	KeyPageHint:            "与「对话」「轨迹」并列",
	KeySlotLeftHint:        "从左侧入口打开",
	KeyCustomHint:          "描述你希望放在哪里",
	KeyCustomLabel:         "你希望放在哪里？",
	KeyCustomPlaceholder:   "例如：在左侧加一个入口，打开全屏日历",
	KeyCreate:              "创建",
	KeyStarting:            "开始创建…",
	KeyDismiss:             "暂不需要",
	KeyRetry:               "重新创建",
	KeyUndo:                "撤销",
	KeyRestore:             "恢复",
	KeyRestoring:           "恢复中…",
	KeyDismissed:           "已忽略",
	KeyCreating:            "正在后台创建",
	KeyCancel:              "取消创建",
	KeyCancelling:          "正在取消…",
	KeyInstalling:          "正在安装…",
	KeySourceRetained:      "撤销后，源码仍保留在原工作区的 .dsh-created-plugins/ 文件夹中",
	KeyInstalled:           "已安装",
	KeyKept:                "已保留",
	KeyRemoved:             "已移除",
	KeyFailed:              "创建失败，可重试",
	KeyInterrupted:         "创建中断，可重试",
	KeyUnconfirmed:         "结果待确认，请重试",
	KeyInvalidLocation:     "请选择位置，或填写不超过 1,000 字的位置说明",
	KeyRestartRequired:     "变更已保存，重启 DSH 后生效",
	KeyOverridden:          "其他配置覆盖了本次变更",
	KeyCancelled:           "已取消",
	KeyApplicationFailed:   "上一步更改未生效，请到插件页查看",
	KeyApplicationCanceled: "上一步更改已取消",
	KeyTransport:           "暂时无法确认结果，请重新连接并查看卡片状态后再重试",
	KeyUnknown:             "这条推荐已不可用",
	KeyUnavailable:         "暂时无法执行，请到插件页面查看",
	KeyAccessDenied:        "当前连接没有修改插件的权限",
	KeyNotLiveRoot:         "请打开原会话后使用这张卡片",
	KeyClosing:             "创建插件正在停止，请等待重新加载后再试",
	KeyReadOnly:            "当前会话为只读模式，创建页面需要切换权限预设",
	KeySourceMissing:       "页面文件已不在，需要重新提案",
}

// zhPlugin is the official plugin card's Simplified Chinese dictionary, the
// namespace's key-set source of truth
// (ui-plugin-recommendations/src/client/locales.ts:2-27). Keys and order match
// the official object.
var zhPlugin = map[Key]string{
	KeyHeading:         "推荐插件",
	KeyOfficial:        "官方",
	KeyDetailsFor:      "查看详情：{title}",
	KeyVersionError:    "插件与当前 DSH 版本不兼容，请更新 DSH 后重试。",
	KeyManagementError: "无法启用插件，请打开详情检查错误后重试。",
	KeyEnable:          "启用",
	KeyDismiss:         "暂不需要",
	KeyWorking:         "正在处理…",
	KeyScope:           "启用后可在所有会话中使用",
	KeyEnabled:         "已启用",
	KeyAlreadyEnabled:  "已在插件页开启，可查看详情了解运行状态",
	KeyDismissed:       "已忽略",
	KeyRestartRequired: "已保存，重启 DSH 后生效",
	KeyFailed:          "启用失败。可重试或在插件页检查。",
	KeyRetry:           "重试启用",
	KeyUnconfirmed:     "无法确认插件是否已启用，可重试确认。",
	KeyLookupFailed:    "无法读取插件信息，请重试。",
	KeyRetryLookup:     "重试",
	KeyUnavailable:     "这个插件当前无法启用，请在插件页检查。",
	KeyUnknown:         "找不到这条推荐，请重新打开会话。",
	KeyAccessDenied:    "没有修改此配置的权限。",
	KeyNotLiveRoot:     "请在原会话中操作这条推荐。",
	KeyClosing:         "服务正在重载，请稍后重试。",
	KeyTransport:       "无法确认操作结果，请刷新后重试。",
}

// dictionaries indexes the shipped dictionaries by namespace.
var dictionaries = map[Namespace]map[Key]string{
	NamespaceFrame:    zhFrame,
	NamespaceCreation: zhCreation,
	NamespacePlugin:   zhPlugin,
}

// Text resolves one key of a namespace in Simplified Chinese. An unknown
// namespace or key reads as the key's own spelling, as the client locale falls
// back to the key when a namespace is unregistered
// (ui-creation-recommendations/tests/mount.client.spec.tsx:37).
func Text(ns Namespace, key Key) string {
	if text, ok := dictionaries[ns][key]; ok {
		return text
	}
	return string(key)
}

// Format resolves one key and fills its `{name}` placeholders; the plugin
// card's details label interpolates the plugin title
// (ui-plugin-recommendations/src/client/Card.tsx:133).
func Format(ns Namespace, key Key, values map[string]string) string {
	text := Text(ns, key)
	for name, value := range values {
		text = strings.ReplaceAll(text, "{"+name+"}", value)
	}
	return text
}

// Keys returns the namespace's keys in the official Simplified Chinese
// dictionary's order; callers may use it to check that every locale stays
// aligned. An unknown namespace has no keys.
func Keys(ns Namespace) []Key {
	switch ns {
	case NamespaceFrame:
		return []Key{KeyExpandBrief, KeyCollapseBrief, KeyDismiss, KeyDismissed, KeyUnavailable, KeyTransport}
	case NamespaceCreation:
		return []Key{
			KeyHeading, KeyLocation, KeyCreationInfo, KeyCreationMethod, KeyCreationCost, KeyCreationBackground,
			KeyInitialContent, KeyExpandContent, KeyCollapseContent,
			KeySlotRight, KeySlotPage, KeySlotLeft, KeyCustom,
			KeySlotRightHint, KeyPageHint, KeySlotLeftHint, KeyCustomHint, KeyCustomLabel, KeyCustomPlaceholder,
			KeyCreate, KeyStarting, KeyDismiss, KeyRetry, KeyUndo, KeyRestore, KeyRestoring,
			KeyDismissed, KeyCreating, KeyCancel, KeyCancelling, KeyInstalling, KeySourceRetained,
			KeyInstalled, KeyKept, KeyRemoved, KeyFailed, KeyInterrupted, KeyUnconfirmed,
			KeyInvalidLocation, KeyRestartRequired, KeyOverridden, KeyCancelled,
			KeyApplicationFailed, KeyApplicationCanceled, KeyTransport,
			KeyUnknown, KeyUnavailable, KeyAccessDenied, KeyNotLiveRoot, KeyClosing, KeyReadOnly, KeySourceMissing,
		}
	case NamespacePlugin:
		return []Key{
			KeyHeading, KeyOfficial, KeyDetailsFor, KeyVersionError, KeyManagementError,
			KeyEnable, KeyDismiss, KeyWorking, KeyScope, KeyEnabled, KeyAlreadyEnabled,
			KeyDismissed, KeyRestartRequired, KeyFailed, KeyRetry, KeyUnconfirmed,
			KeyLookupFailed, KeyRetryLookup, KeyUnavailable, KeyUnknown, KeyAccessDenied,
			KeyNotLiveRoot, KeyClosing, KeyTransport,
		}
	}
	return nil
}

// slotKey is the dictionary key naming one placement
// (ui-creation-recommendations/src/client/Card.tsx:54).
func slotKey(slot Slot) Key {
	switch slot {
	case SlotRight:
		return KeySlotRight
	case SlotPage:
		return KeySlotPage
	case SlotLeft:
		return KeySlotLeft
	}
	return Key("")
}

// choiceKey is the dictionary key naming one picker entry.
func choiceKey(choice Choice) Key {
	if choice == ChoiceCustom {
		return KeyCustom
	}
	return slotKey(Slot(choice))
}

// phaseKey is the dictionary key carrying a recorded phase's copy: the
// creation card's phase list (ui-creation-recommendations/src/client/Card.tsx:26-28)
// and the plugin card's status switch (ui-plugin-recommendations/src/client/Card.tsx:53-60)
// share the spellings.
func phaseKey(phase Phase) Key {
	return Key(phase)
}

// applicationKey is the copy of the latest profile change's outcome
// (ui-creation-recommendations/src/client/Card.tsx:35-37).
func applicationKey(application Application) Key {
	switch application {
	case ApplicationRestartRequired:
		return KeyRestartRequired
	case ApplicationOverridden:
		return KeyOverridden
	case ApplicationFailed:
		return KeyApplicationFailed
	case ApplicationCancelled:
		return KeyApplicationCanceled
	}
	return Key("")
}
