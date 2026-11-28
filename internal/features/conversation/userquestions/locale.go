package userquestions

import (
	"sort"
	"strconv"
	"strings"
)

// Namespace is the dictionary namespace this feature owns: the `question`
// locale seat of the composer and the reply node (client/index.ts:47-48).
const Namespace = "question"

// Key is one `question` dictionary key. The set is the zh dictionary's key set,
// which the official module treats as the source of truth
// (locales.ts:3-39).
type Key string

// The `question` namespace keys, in dictionary order.
const (
	KeyErrorIncomplete   Key = "error.incomplete"
	KeyErrorUnanswered   Key = "error.unanswered"
	KeyErrorUnavailable  Key = "error.unavailable"
	KeyErrorResubmit     Key = "error.resubmit"
	KeyStatusSent        Key = "status.sent"
	KeyWaitTakeTime      Key = "wait.takeTime"
	KeyWaitCountdown     Key = "wait.countdown"
	KeyWaitPaused        Key = "wait.paused"
	KeyWaitHeld          Key = "wait.held"
	KeyWaitContinued     Key = "wait.continued"
	KeyReviewStatus      Key = "review.status"
	KeyReviewSkipped     Key = "review.skipped"
	KeyReplyLabel        Key = "reply.label"
	KeyReplyAnswer       Key = "reply.answerLabel"
	KeyReplySkipped      Key = "reply.skipped"
	KeyNavPrev           Key = "nav.prev"
	KeyNavNext           Key = "nav.next"
	KeyNavMinimize       Key = "nav.minimize"
	KeyNavMaximize       Key = "nav.maximize"
	KeyNavCancel         Key = "nav.cancel"
	KeyNavClose          Key = "nav.close"
	KeyTextExpand        Key = "text.expand"
	KeyTextCollapse      Key = "text.collapse"
	KeyOptionRecommended Key = "option.recommended"
	KeyCustomPlaceholder Key = "custom.placeholder"
	KeyActionSkip        Key = "action.skip"
	KeyActionNext        Key = "action.next"
	KeyPlanHeader        Key = "plan.header"
	KeyPlanApprove       Key = "plan.approve"
	KeyPlanDecline       Key = "plan.decline"
	KeyPlanDiscuss       Key = "plan.discuss"
)

// Language names one shipped dictionary. The eight tags are the dictionaries
// the official client registers (client/index.ts:369).
type Language string

// The shipped dictionaries.
const (
	// LangZH is Simplified Chinese, the key-set source of truth.
	LangZH Language = "zh"
	// LangEN is English, checked complete against the zh key set.
	LangEN Language = "en"
	// LangJA is Japanese.
	LangJA Language = "ja"
	// LangES is Spanish.
	LangES Language = "es"
	// LangFR is French.
	LangFR Language = "fr"
	// LangDE is German.
	LangDE Language = "de"
	// LangRU is Russian.
	LangRU Language = "ru"
	// LangPT is Portuguese.
	LangPT Language = "pt"
)

// Dictionary maps every key to its copy in one language.
type Dictionary map[Key]string

// Keys returns the key set in dictionary order; callers that need a stable
// order (tests, diagnostics) should not rely on map iteration.
func Keys() []Key {
	return append([]Key(nil), zhOrder...)
}

// Languages returns the shipped language tags in registration order.
func Languages() []Language {
	return []Language{LangZH, LangEN, LangJA, LangES, LangFR, LangDE, LangRU, LangPT}
}

// DictionaryFor returns the dictionary of lang, or false for an unshipped tag.
func DictionaryFor(lang Language) (Dictionary, bool) {
	dictionary, ok := dictionaries[lang]
	return dictionary, ok
}

// Translate returns the copy of key in lang. An unshipped language, or a key the
// dictionary lacks, falls back to English and then to the key itself, so a
// missing translation never renders as an empty control.
func Translate(lang Language, key Key) string {
	if dictionary, ok := dictionaries[lang]; ok {
		if text, ok := dictionary[key]; ok && text != "" {
			return text
		}
	}
	if text, ok := dictionaries[LangEN][key]; ok && text != "" {
		return text
	}
	return string(key)
}

// TranslateVars returns Translate with every `{name}` placeholder replaced by
// its value. It implements the same substitution the locale seat performs for
// `wait.countdown` and `wait.paused` (locales.ts:11-12).
func TranslateVars(lang Language, key Key, vars map[string]string) string {
	text := Translate(lang, key)
	for name, value := range vars {
		text = strings.ReplaceAll(text, "{"+name+"}", value)
	}
	return text
}

// CountdownText renders the running or paused countdown copy for remaining.
// It rounds up to whole seconds, as the composer does with
// Math.ceil(remainingMs / 1000) (QuestionComposer.tsx:483-486).
func CountdownText(lang Language, remainingMillis int64, running bool) string {
	seconds := remainingMillis / 1000
	if remainingMillis%1000 != 0 {
		seconds++
	}
	key := KeyWaitPaused
	if running {
		key = KeyWaitCountdown
	}
	return TranslateVars(lang, key, map[string]string{"seconds": strconv.FormatInt(seconds, 10)})
}

// Missing returns the keys of lang that are absent or blank, sorted. An
// unshipped language reports every key.
func Missing(lang Language) []Key {
	dictionary, ok := dictionaries[lang]
	missing := make([]Key, 0, len(zhOrder))
	for _, key := range zhOrder {
		if !ok || strings.TrimSpace(dictionary[key]) == "" {
			missing = append(missing, key)
		}
	}
	sort.SliceStable(missing, func(i, j int) bool { return missing[i] < missing[j] })
	return missing
}

// zhOrder is the key order the zh dictionary declares; every other dictionary
// is checked against it.
var zhOrder = []Key{
	KeyErrorIncomplete, KeyErrorUnanswered, KeyErrorUnavailable, KeyErrorResubmit,
	KeyStatusSent,
	KeyWaitTakeTime, KeyWaitCountdown, KeyWaitPaused, KeyWaitHeld, KeyWaitContinued,
	KeyReviewStatus, KeyReviewSkipped,
	KeyReplyLabel, KeyReplyAnswer, KeyReplySkipped,
	KeyNavPrev, KeyNavNext, KeyNavMinimize, KeyNavMaximize, KeyNavCancel, KeyNavClose,
	KeyTextExpand, KeyTextCollapse, KeyOptionRecommended, KeyCustomPlaceholder,
	KeyActionSkip, KeyActionNext,
	KeyPlanHeader, KeyPlanApprove, KeyPlanDecline, KeyPlanDiscuss,
}

// zh is the Simplified Chinese dictionary (locales.ts:4-36).
var zh = Dictionary{
	KeyErrorIncomplete:   "请先完成这道问题。",
	KeyErrorUnanswered:   "请选择一个选项或填写自定义答案。",
	KeyErrorUnavailable:  "当前无法提交，请稍候再试。",
	KeyErrorResubmit:     "回答未送达，工作已继续，请再提交一次。",
	KeyStatusSent:        "回答已发送；面板未能关闭。",
	KeyWaitTakeTime:      "慢慢回答",
	KeyWaitCountdown:     "{seconds} 秒后继续工作",
	KeyWaitPaused:        "已暂停 · 剩余 {seconds} 秒",
	KeyWaitHeld:          "会一直等你回答",
	KeyWaitContinued:     "已继续工作，仍可回答",
	KeyReviewStatus:      "已回答",
	KeyReviewSkipped:     "这道问题当时被跳过。",
	KeyReplyLabel:        "问题与回答",
	KeyReplyAnswer:       "回答：",
	KeyReplySkipped:      "已跳过",
	KeyNavPrev:           "上一题",
	KeyNavNext:           "下一题",
	KeyNavMinimize:       "收起问题卡片",
	KeyNavMaximize:       "展开问题卡片",
	KeyNavCancel:         "放弃整组问题",
	KeyNavClose:          "收起问题面板，可从工具调用重新打开",
	KeyTextExpand:        "展开",
	KeyTextCollapse:      "收起",
	KeyOptionRecommended: "推荐",
	KeyCustomPlaceholder: "输入你的答案",
	KeyActionSkip:        "跳过",
	KeyActionNext:        "下一题",
	KeyPlanHeader:        "计划待审",
	KeyPlanApprove:       "同意执行",
	KeyPlanDecline:       "拒绝",
	KeyPlanDiscuss:       "要求修改",
}

// en is the English dictionary (locales.ts:42-74).
var en = Dictionary{
	KeyErrorIncomplete:   "Please complete this question first.",
	KeyErrorUnanswered:   "Please select an option or enter a custom answer.",
	KeyErrorUnavailable:  "Cannot submit right now; try again in a moment.",
	KeyErrorResubmit:     "The answer did not arrive before work continued; submit it again.",
	KeyStatusSent:        "Reply sent; the panel could not close.",
	KeyWaitTakeTime:      "Take time",
	KeyWaitCountdown:     "Continuing in {seconds}s",
	KeyWaitPaused:        "Paused · {seconds}s remaining",
	KeyWaitHeld:          "Waiting until you answer",
	KeyWaitContinued:     "Work continued — you can still answer",
	KeyReviewStatus:      "Answered",
	KeyReviewSkipped:     "This question was skipped.",
	KeyReplyLabel:        "Questions and answers",
	KeyReplyAnswer:       "Answer: ",
	KeyReplySkipped:      "Skipped",
	KeyNavPrev:           "Previous question",
	KeyNavNext:           "Next question",
	KeyNavMinimize:       "Collapse the question card",
	KeyNavMaximize:       "Expand the question card",
	KeyNavCancel:         "Dismiss all questions",
	KeyNavClose:          "Close the panel — reopen it from the tool call",
	KeyTextExpand:        "Expand",
	KeyTextCollapse:      "Collapse",
	KeyOptionRecommended: "Recommended",
	KeyCustomPlaceholder: "Type your answer",
	KeyActionSkip:        "Skip",
	KeyActionNext:        "Next",
	KeyPlanHeader:        "Plan review",
	KeyPlanApprove:       "Approve",
	KeyPlanDecline:       "Refuse",
	KeyPlanDiscuss:       "Request changes",
}

// ja is the Japanese dictionary (locales.ts:77-109).
var ja = Dictionary{
	KeyErrorIncomplete:   "先にこの質問に回答してください。",
	KeyErrorUnanswered:   "オプションを選択するか、カスタム回答を入力してください。",
	KeyErrorUnavailable:  "現在送信できません。しばらくしてからもう一度お試しください。",
	KeyErrorResubmit:     "作業が続行される前に回答が届きませんでした。もう一度送信してください。",
	KeyStatusSent:        "返信は送信されましたが、パネルを閉じられませんでした。",
	KeyWaitTakeTime:      "時間をかける",
	KeyWaitCountdown:     "{seconds}秒後に続行",
	KeyWaitPaused:        "一時停止中 · 残り{seconds}秒",
	KeyWaitHeld:          "回答するまで待機中",
	KeyWaitContinued:     "作業は続行されました — まだ回答できます",
	KeyReviewStatus:      "回答済み",
	KeyReviewSkipped:     "この質問はスキップされました。",
	KeyReplyLabel:        "質問と回答",
	KeyReplyAnswer:       "回答: ",
	KeyReplySkipped:      "スキップ済み",
	KeyNavPrev:           "前の質問",
	KeyNavNext:           "次の質問",
	KeyNavMinimize:       "質問カードを折りたたむ",
	KeyNavMaximize:       "質問カードを展開",
	KeyNavCancel:         "すべての質問を閉じる",
	KeyNavClose:          "パネルを閉じる — ツール呼び出しから再度開けます",
	KeyTextExpand:        "展開",
	KeyTextCollapse:      "折りたたむ",
	KeyOptionRecommended: "推奨",
	KeyCustomPlaceholder: "回答を入力",
	KeyActionSkip:        "スキップ",
	KeyActionNext:        "次へ",
	KeyPlanHeader:        "計画のレビュー",
	KeyPlanApprove:       "承認",
	KeyPlanDecline:       "拒否",
	KeyPlanDiscuss:       "変更を依頼",
}

// es is the Spanish dictionary (locales.ts:112-144).
var es = Dictionary{
	KeyErrorIncomplete:   "Por favor complete esta pregunta primero.",
	KeyErrorUnanswered:   "Seleccione una opción o ingrese una respuesta personalizada.",
	KeyErrorUnavailable:  "No se puede enviar en este momento; Inténtalo de nuevo en un momento.",
	KeyErrorResubmit:     "La respuesta no llegó antes de que continuara el trabajo; enviarlo de nuevo.",
	KeyStatusSent:        "Respuesta enviada; el panel no pudo cerrarse.",
	KeyWaitTakeTime:      "tómate el tiempo",
	KeyWaitCountdown:     "Continuando en {seconds}s",
	KeyWaitPaused:        "En pausa · {seconds} restantes",
	KeyWaitHeld:          "Esperando hasta que respondas",
	KeyWaitContinued:     "El trabajo continúa; aún puedes responder",
	KeyReviewStatus:      "Respondido",
	KeyReviewSkipped:     "Esta pregunta fue omitida.",
	KeyReplyLabel:        "Preguntas y respuestas",
	KeyReplyAnswer:       "Respuesta: ",
	KeyReplySkipped:      "Saltado",
	KeyNavPrev:           "Pregunta anterior",
	KeyNavNext:           "Siguiente pregunta",
	KeyNavMinimize:       "Contraer la tarjeta de preguntas",
	KeyNavMaximize:       "Ampliar la tarjeta de preguntas",
	KeyNavCancel:         "Descartar todas las preguntas",
	KeyNavClose:          "Cierre el panel; vuelva a abrirlo desde la llamada de la herramienta",
	KeyTextExpand:        "Expandir",
	KeyTextCollapse:      "Contraer",
	KeyOptionRecommended: "Recomendado",
	KeyCustomPlaceholder: "Escribe tu respuesta",
	KeyActionSkip:        "Saltar",
	KeyActionNext:        "Siguiente",
	KeyPlanHeader:        "Revisión del plan",
	KeyPlanApprove:       "Aprobar",
	KeyPlanDecline:       "Rechazar",
	KeyPlanDiscuss:       "Solicitar cambios",
}

// fr is the French dictionary (locales.ts:147-179).
var fr = Dictionary{
	KeyErrorIncomplete:   "Veuillez d'abord répondre à cette question.",
	KeyErrorUnanswered:   "Veuillez sélectionner une option ou saisir une réponse personnalisée.",
	KeyErrorUnavailable:  "Impossible de soumettre pour le moment ; réessayez dans un instant.",
	KeyErrorResubmit:     "La réponse n’est pas arrivée avant la poursuite des travaux ; soumettez-le à nouveau.",
	KeyStatusSent:        "Réponse envoyée ; le panneau n'a pas pu se fermer.",
	KeyWaitTakeTime:      "Prends le temps",
	KeyWaitCountdown:     "Poursuite dans {seconds} s",
	KeyWaitPaused:        "En pause · {seconds} restants",
	KeyWaitHeld:          "En attente de votre réponse",
	KeyWaitContinued:     "Le travail s'est poursuivi — vous pouvez toujours répondre",
	KeyReviewStatus:      "Répondu",
	KeyReviewSkipped:     "Cette question a été ignorée.",
	KeyReplyLabel:        "Questions et réponses",
	KeyReplyAnswer:       "Réponse : ",
	KeyReplySkipped:      "Skipped",
	KeyNavPrev:           "Question précédente",
	KeyNavNext:           "Question suivante",
	KeyNavMinimize:       "Réduire la fiche de questions",
	KeyNavMaximize:       "Développer la carte de question",
	KeyNavCancel:         "Ignorer toutes les questions",
	KeyNavClose:          "Fermez le panneau - rouvrez-le à partir de l'appel de l'outil",
	KeyTextExpand:        "Développer",
	KeyTextCollapse:      "Réduire",
	KeyOptionRecommended: "Recommandé",
	KeyCustomPlaceholder: "Saisissez votre réponse",
	KeyActionSkip:        "Sauter",
	KeyActionNext:        "Suivant",
	KeyPlanHeader:        "Révision des plans",
	KeyPlanApprove:       "Approuver",
	KeyPlanDecline:       "Refuser",
	KeyPlanDiscuss:       "Demander des modifications",
}

// de is the German dictionary (locales.ts:182-214).
var de = Dictionary{
	KeyErrorIncomplete:   "Bitte füllen Sie zunächst diese Frage aus.",
	KeyErrorUnanswered:   "Bitte wählen Sie eine Option aus oder geben Sie eine benutzerdefinierte Antwort ein.",
	KeyErrorUnavailable:  "Kann momentan nicht eingereicht werden; Versuchen Sie es gleich noch einmal.",
	KeyErrorResubmit:     "Die Antwort kam erst, als die Arbeiten weitergingen; reichen Sie es erneut ein.",
	KeyStatusSent:        "Antwort gesendet; Das Panel konnte nicht geschlossen werden.",
	KeyWaitTakeTime:      "Nehmen Sie sich Zeit",
	KeyWaitCountdown:     "Fortsetzung in {seconds}s",
	KeyWaitPaused:        "Angehalten · Verbleibende {seconds}s",
	KeyWaitHeld:          "Ich warte, bis du antwortest",
	KeyWaitContinued:     "Die Arbeit ging weiter – Sie können immer noch antworten",
	KeyReviewStatus:      "Beantwortet",
	KeyReviewSkipped:     "Diese Frage wurde übersprungen.",
	KeyReplyLabel:        "Fragen und Antworten",
	KeyReplyAnswer:       "Antwort: ",
	KeyReplySkipped:      "Übersprungen",
	KeyNavPrev:           "Vorherige Frage",
	KeyNavNext:           "Nächste Frage",
	KeyNavMinimize:       "Reduzieren Sie die Fragenkarte",
	KeyNavMaximize:       "Erweitern Sie die Fragenkarte",
	KeyNavCancel:         "Alle Fragen ablehnen",
	KeyNavClose:          "Schließen Sie das Panel – öffnen Sie es erneut über den Tool-Aufruf",
	KeyTextExpand:        "Ausklappen",
	KeyTextCollapse:      "Einklappen",
	KeyOptionRecommended: "Empfohlen",
	KeyCustomPlaceholder: "Geben Sie Ihre Antwort ein",
	KeyActionSkip:        "Überspringen",
	KeyActionNext:        "Weiter",
	KeyPlanHeader:        "Planüberprüfung",
	KeyPlanApprove:       "Genehmigen",
	KeyPlanDecline:       "Ablehnen",
	KeyPlanDiscuss:       "Fordern Sie Änderungen an",
}

// ru is the Russian dictionary (locales.ts:217-249).
var ru = Dictionary{
	KeyErrorIncomplete:   "Пожалуйста, сначала ответьте на этот вопрос.",
	KeyErrorUnanswered:   "Пожалуйста, выберите вариант или введите собственный ответ.",
	KeyErrorUnavailable:  "Невозможно отправить прямо сейчас; попробуйте еще раз через минуту.",
	KeyErrorResubmit:     "Ответ не пришел до продолжения работы; отправьте его еще раз.",
	KeyStatusSent:        "Ответ отправлен; панель не могла закрыться.",
	KeyWaitTakeTime:      "Найдите время",
	KeyWaitCountdown:     "Продолжение в {seconds}s",
	KeyWaitPaused:        "Приостановлено · Осталось {seconds}",
	KeyWaitHeld:          "Жду, пока ты ответишь",
	KeyWaitContinued:     "Работа продолжается — вы еще можете ответить",
	KeyReviewStatus:      "Ответил",
	KeyReviewSkipped:     "Этот вопрос был пропущен.",
	KeyReplyLabel:        "Вопросы и ответы",
	KeyReplyAnswer:       "Ответ: ",
	KeyReplySkipped:      "Пропущено",
	KeyNavPrev:           "Предыдущий вопрос",
	KeyNavNext:           "Следующий вопрос",
	KeyNavMinimize:       "Свернуть карточку с вопросом",
	KeyNavMaximize:       "Развернуть карточку с вопросом",
	KeyNavCancel:         "Отклонить все вопросы",
	KeyNavClose:          "Закрыть панель — открыть ее снова из вызова инструмента",
	KeyTextExpand:        "Развернуть",
	KeyTextCollapse:      "Свернуть",
	KeyOptionRecommended: "Рекомендуется",
	KeyCustomPlaceholder: "Введите ответ",
	KeyActionSkip:        "Пропустить",
	KeyActionNext:        "Далее",
	KeyPlanHeader:        "Обзор плана",
	KeyPlanApprove:       "Утвердить",
	KeyPlanDecline:       "Отказаться",
	KeyPlanDiscuss:       "Запросить изменения",
}

// pt is the Portuguese dictionary (locales.ts:252-284).
var pt = Dictionary{
	KeyErrorIncomplete:   "Por favor, responda esta pergunta primeiro.",
	KeyErrorUnanswered:   "Selecione uma opção ou insira uma resposta personalizada.",
	KeyErrorUnavailable:  "Não é possível enviar agora; tente novamente em um momento.",
	KeyErrorResubmit:     "A resposta não chegou antes da continuação do trabalho; envie-o novamente.",
	KeyStatusSent:        "Resposta enviada; o painel não pôde fechar.",
	KeyWaitTakeTime:      "Reserve um tempo",
	KeyWaitCountdown:     "Continuando em {seconds}s",
	KeyWaitPaused:        "Pausado · {seconds}s restantes",
	KeyWaitHeld:          "Esperando até você responder",
	KeyWaitContinued:     "O trabalho continuou – você ainda pode responder",
	KeyReviewStatus:      "Respondido",
	KeyReviewSkipped:     "Esta questão foi ignorada.",
	KeyReplyLabel:        "Perguntas e respostas",
	KeyReplyAnswer:       "Resposta: ",
	KeyReplySkipped:      "Ignorado",
	KeyNavPrev:           "Pergunta anterior",
	KeyNavNext:           "Próxima pergunta",
	KeyNavMinimize:       "Recolher o cartão de perguntas",
	KeyNavMaximize:       "Expanda o cartão de perguntas",
	KeyNavCancel:         "Dispense todas as perguntas",
	KeyNavClose:          "Feche o painel – reabra-o na chamada da ferramenta",
	KeyTextExpand:        "Expandir",
	KeyTextCollapse:      "Recolher",
	KeyOptionRecommended: "Recomendado",
	KeyCustomPlaceholder: "Digite sua resposta",
	KeyActionSkip:        "Pular",
	KeyActionNext:        "Próximo",
	KeyPlanHeader:        "Revisão do plano",
	KeyPlanApprove:       "Aprovar",
	KeyPlanDecline:       "Recusar",
	KeyPlanDiscuss:       "Solicitar alterações",
}

// dictionaries is every registered language, keyed by tag.
var dictionaries = map[Language]Dictionary{
	LangZH: zh,
	LangEN: en,
	LangJA: ja,
	LangES: es,
	LangFR: fr,
	LangDE: de,
	LangRU: ru,
	LangPT: pt,
}

// SharedKey is copy the question surfaces borrow from the shared client
// dictionary rather than from the `question` namespace
// (packages/client/locale/src/locales/zh.ts:6-22). The composer's submit action
// and the reply bubble's copy action are shared keys upstream too.
type SharedKey string

const (
	// SharedSubmit labels the composer's submit action (`submit`).
	SharedSubmit SharedKey = "submit"
	// SharedSubmitting labels a submission in flight (`submitting`).
	SharedSubmitting SharedKey = "submitting"
	// SharedCopy labels the copy action (`copy`).
	SharedCopy SharedKey = "copy"
	// SharedCopied labels the copy action after it succeeded (`copied`).
	SharedCopied SharedKey = "copied"
)

// sharedCopy is the borrowed copy per language.
var sharedCopy = map[Language]map[SharedKey]string{
	LangZH: {SharedSubmit: "提交", SharedSubmitting: "正在提交…", SharedCopy: "复制", SharedCopied: "复制成功"},
	LangEN: {SharedSubmit: "Submit", SharedSubmitting: "Submitting…", SharedCopy: "Copy", SharedCopied: "Copied"},
	LangJA: {SharedSubmit: "送信", SharedSubmitting: "送信中…", SharedCopy: "コピー", SharedCopied: "コピーしました"},
	LangES: {SharedSubmit: "Enviar", SharedSubmitting: "Enviando…", SharedCopy: "Copiar", SharedCopied: "Copiado"},
	LangFR: {SharedSubmit: "Soumettre", SharedSubmitting: "Envoi…", SharedCopy: "Copier", SharedCopied: "Copié"},
	LangDE: {SharedSubmit: "Senden", SharedSubmitting: "Wird gesendet…", SharedCopy: "Kopieren", SharedCopied: "Kopiert"},
	LangRU: {SharedSubmit: "Отправить", SharedSubmitting: "Отправка…", SharedCopy: "Копировать", SharedCopied: "Скопировано"},
	LangPT: {SharedSubmit: "Enviar", SharedSubmitting: "Enviando…", SharedCopy: "Copiar", SharedCopied: "Copiado"},
}

// Shared returns the borrowed copy of key in lang, falling back to English and
// then to the key itself.
func Shared(lang Language, key SharedKey) string {
	if language, ok := sharedCopy[lang]; ok {
		if text, ok := language[key]; ok && text != "" {
			return text
		}
	}
	if text, ok := sharedCopy[LangEN][key]; ok && text != "" {
		return text
	}
	return string(key)
}
