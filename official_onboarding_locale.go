package main

import "github.com/egoist/mygo/ui"

// First-run and native welcome copy in the two languages the release ships.
// The four-step entries follow ui-settings-account/src/client/locales/onboarding.ts,
// including its "→" path punctuation and ellipsis characters. Welcome credential
// failures use owned copy so Host diagnostics cannot disclose a secret.
//
// The official client resolves these through its package locale namespace. MyGo's
// window renders in the locale the desktop stores (official_locale.go's
// officialText), so the introduction resolves the same key against the adjacent
// table instead of passing Chinese copy through the global dictionary: the tables
// are keyed, which keeps two pages that share a word ("继续" is the purpose
// action, "下一步" the credit one) on their own entries.
var (
	onboardingZh = map[string]string{
		"onboardingArtworkLocale":          "zh",
		"welcomeKeyTitle":                  "添加一个 API Key 开始使用",
		"welcomeKeyDescription":            "配置 DeepSeek 官方模型，即可开始使用",
		"welcomeKeyPlaceholder":            "输入 API 密钥",
		"welcomeKeySave":                   "保存并继续",
		"welcomeKeySaving":                 "保存中…",
		"welcomeKeyLater":                  "稍后配置",
		"welcomeKeyBack":                   "返回登录",
		"welcomeKeyBlank":                  "请输入 API 密钥。",
		"welcomeKeyInvalid":                "请仅输入 API 密钥，不要包含引号、空格或环境变量赋值。",
		"welcomeKeyFailed":                 "无法保存 API 密钥，请重试。",
		"welcomeKeyUnavailable":            "当前 Host 未提供 DeepSeek API 配置，请稍后在模型设置中检查。",
		"welcomeKeyReadOnly":               "当前凭据来源不可写，请在模型设置中检查。",
		"onboardingWelcome":                "欢迎使用",
		"onboardingBrand":                  "DeepSeek Harness",
		"onboardingIntroduction":           "DeepSeek Harness 会以本地文件夹作为工作区，通过调用各种工具，读写本机文件，完成搜索整理资料、制作文档表格、编写代码、排查问题等各种任务。",
		"onboardingStart":                  "开始设置",
		"onboardingCredit":                 "准备可用额度",
		"onboardingCreditDescription":      "DeepSeek Harness 执行任务时，会根据模型与工具使用的 token 量扣除额度。请提前添加额度，避免任务在执行过程中被迫中断。你的余额只会在 Agent 实际执行任务时消耗。",
		"onboardingTopUp":                  "去充值",
		"onboardingLater":                  "下一步",
		"onboardingFundedTopUp":            "去充值",
		"onboardingPurposePrefix":          "你希望",
		"onboardingPurposeSuffix":          "帮你做什么？",
		"onboardingPurposeDescription":     "我们会根据你的选择调整界面和工具，以更适合你的工作方式。",
		"onboardingOffice":                 "办公与创作",
		"onboardingOfficeDescription":      "编辑文档、整理数据和制作演示文稿等",
		"onboardingDevelopment":            "代码与开发",
		"onboardingDevelopmentDescription": "修改代码、调试问题、运行命令和管理项目文件等",
		"onboardingContinue":               "继续",
		"onboardingProcess":                "你希望看到多少工作过程？",
		"onboardingProcessDescription":     "这只会影响工作过程的展示方式，不会影响 DeepSeek Harness 的工作能力。",
		"onboardingCompact":                "聚焦结果",
		"onboardingCompactDescription":     "只看结果，保持界面简洁明了",
		"onboardingStandard":               "关键细节",
		"onboardingStandardDescription":    "结果优先，仅展示重要步骤和关键操作",
		"onboardingDetailed":               "完整过程",
		"onboardingDetailedDescription":    "查看完整工作过程，方便调试和排查问题",
		"onboardingEnter":                  "进入应用",
		"onboardingBack":                   "上一步",
		"onboardingSkip":                   "跳过",
		"onboardingSkipTitle":              "跳过设置？",
		"onboardingSkipDescription":        "你可以随时前往 设置 → 通用设置 中调整工作过程、性能与用量展示方式或开启代码工作工具。",
		"onboardingKeepSetting":            "继续设置",
		"onboardingNoCreditTitle":          "暂时跳过充值？",
		"onboardingNoCreditDescription":    "没有可用额度时，DeepSeek Harness 将无法开始新的任务。你可以稍后前往 设置 → 账号与余额 进行充值。",
		"onboardingUnderstood":             "我知道了",
		"onboardingGoTopUp":                "前往充值",
		"onboardingSaveFailed":             "未能保存设置，请重试。",
		"onboardingRetry":                  "重试",
		"onboardingLoading":                "正在加载设置…",
	}
	onboardingEn = map[string]string{
		"onboardingArtworkLocale":          "en",
		"welcomeKeyTitle":                  "Add an API key to get started",
		"welcomeKeyDescription":            "Configure official DeepSeek models to start using Harness",
		"welcomeKeyPlaceholder":            "Enter API key",
		"welcomeKeySave":                   "Save and continue",
		"welcomeKeySaving":                 "Saving…",
		"welcomeKeyLater":                  "Set up later",
		"welcomeKeyBack":                   "Back to sign in",
		"welcomeKeyBlank":                  "Enter an API key.",
		"welcomeKeyInvalid":                "Enter the API key itself, without quotes, spaces, or an environment-variable assignment.",
		"welcomeKeyFailed":                 "Could not save the API key. Please try again.",
		"welcomeKeyUnavailable":            "This Host has no official DeepSeek API configuration. Check Models in Settings.",
		"welcomeKeyReadOnly":               "This credential source is read-only. Check Models in Settings.",
		"onboardingWelcome":                "Welcome to",
		"onboardingBrand":                  "DeepSeek Harness",
		"onboardingIntroduction":           "DeepSeek Harness works in a local folder and uses tools to read and write files on your computer. It can help you research and organize information, create documents and spreadsheets, write code, troubleshoot issues, and more.",
		"onboardingStart":                  "Get started",
		"onboardingCredit":                 "Add credits",
		"onboardingCreditDescription":      "DeepSeek Harness charges credits based on the tokens used by models and tools. Add credits in advance to keep your tasks running without interruption. Your balance is only used while the agent is working on a task.",
		"onboardingTopUp":                  "Add credits",
		"onboardingLater":                  "Next",
		"onboardingFundedTopUp":            "Add credits",
		"onboardingPurposePrefix":          "What would you like",
		"onboardingPurposeSuffix":          "to help with?",
		"onboardingPurposeDescription":     "We’ll tailor the interface and tools to fit the way you work.",
		"onboardingOffice":                 "Office & creative work",
		"onboardingOfficeDescription":      "Edit documents, organize data, create presentations, and more",
		"onboardingDevelopment":            "Coding & development",
		"onboardingDevelopmentDescription": "Edit code, debug issues, run commands, manage project files, and more",
		"onboardingContinue":               "Continue",
		"onboardingProcess":                "How much detail would you like to see?",
		"onboardingProcessDescription":     "This only changes how progress is shown, not what DeepSeek Harness can do.",
		"onboardingCompact":                "Results only",
		"onboardingCompactDescription":     "See just the results in a clean, simple interface",
		"onboardingStandard":               "Key details",
		"onboardingStandardDescription":    "Focus on results, with only the most important steps and actions shown",
		"onboardingDetailed":               "Full details",
		"onboardingDetailedDescription":    "See the full process for easier debugging and troubleshooting",
		"onboardingEnter":                  "Open app",
		"onboardingBack":                   "Back",
		"onboardingSkip":                   "Skip",
		"onboardingSkipTitle":              "Skip setup?",
		"onboardingSkipDescription":        "You can change how progress, performance, and usage are displayed, or enable Coding Tools, anytime in Settings → General.",
		"onboardingKeepSetting":            "Continue setup",
		"onboardingNoCreditTitle":          "Skip adding credits?",
		"onboardingNoCreditDescription":    "DeepSeek Harness can’t start new tasks without credits. You can add them later in Settings → Account.",
		"onboardingUnderstood":             "Got it",
		"onboardingGoTopUp":                "Add credits",
		"onboardingSaveFailed":             "Could not save settings. Try again.",
		"onboardingRetry":                  "Retry",
		"onboardingLoading":                "Loading settings…",
	}
)

// onboardingText resolves one key of the introduction's dictionary, as the
// official components call t('onboardingWelcome') and its siblings.
func onboardingText(c *ui.Context, key string) string {
	if onboardingEnglish(c) {
		if text, ok := onboardingEn[key]; ok {
			return text
		}
	}
	return onboardingZh[key]
}

// onboardingEnglish reports whether the window draws in English: the desktop
// applies the stored locale to the root (view.go), and the official desktop
// switches artwork, fonts and copy on the same value.
func onboardingEnglish(c *ui.Context) bool {
	if c != nil {
		if id := officialLanguageID(c.Locale()); id != "" {
			return id == "en"
		}
	}
	return false
}

// onboardingCopyFont is the brand family the English page sets on its copy and
// navigation (DesktopOnboarding.module.css lines 50-57, 327-329): the Chinese
// pages keep the theme's text family.
func onboardingCopyFont(c *ui.Context, element ui.Element) ui.Element {
	if onboardingEnglish(c) {
		return element.Font(onboardingBrandFamily)
	}
	return element
}
