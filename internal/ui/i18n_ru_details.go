package ui

import (
	"regexp"
	"strings"
)

// execDetailRUExact maps common classic-engine / runtime pause, verification
// and planner detail strings to Russian. Unknown technical details pass through.
var execDetailRUExact = map[string]string{
	"action submitted to OS without PostVerifier; paused to prevent duplicate execution":          "действие отправлено ОС без PostVerifier; выполнение приостановлено, чтобы избежать повтора",
	"approval wait ended without a terminal broker outcome":                                       "ожидание подтверждения завершилось без итогового ответа брокера",
	"approval wait returned mismatched action ID":                                                 "ожидание подтверждения вернуло несовпадающий ID действия",
	"capture self-exclusion degraded before post-click verification":                              "защита от захвата собственных окон нарушена до проверки клика",
	"capture self-exclusion degraded before post-scroll verification":                             "защита от захвата собственных окон нарушена до проверки прокрутки",
	"capture self-exclusion degraded during post-click verification":                              "защита от захвата собственных окон нарушена во время проверки клика",
	"capture self-exclusion degraded during post-launch verification":                             "защита от захвата собственных окон нарушена во время проверки запуска",
	"capture self-exclusion degraded during post-scroll verification":                             "защита от захвата собственных окон нарушена во время проверки прокрутки",
	"classic: inspect screenshot crop is forbidden in ax_only mode":                               "classic: обрезка скриншота inspect запрещена в режиме ax_only",
	"classic: recall_step screenshot access is forbidden in ax_only mode":                         "classic: доступ к скриншоту recall_step запрещён в режиме ax_only",
	"classic: wait action must not specify element_id":                                            "classic: действие wait не должно указывать element_id",
	"done unverified by reflector (degraded)":                                                     "завершение не подтверждено рефлектором (деградация)",
	"execution epoch revoked after micro-command proposal/approval":                               "сессия выполнения отозвана после предложения/подтверждения микрокоманды",
	"execution epoch revoked after verified step":                                                 "сессия выполнения отозвана после проверенного шага",
	"execution epoch revoked before micro-command observation":                                    "сессия выполнения отозвана до наблюдения микрокоманды",
	"execution epoch revoked before micro-command post-verification":                              "сессия выполнения отозвана до пост-проверки микрокоманды",
	"execution epoch revoked before micro-command proposal":                                       "сессия выполнения отозвана до предложения микрокоманды",
	"execution epoch revoked before observation":                                                  "сессия выполнения отозвана до наблюдения",
	"execution epoch revoked before post-action verification":                                     "сессия выполнения отозвана до проверки действия",
	"execution epoch revoked before post-click verification":                                      "сессия выполнения отозвана до проверки клика",
	"execution epoch revoked before post-scroll verification":                                     "сессия выполнения отозвана до проверки прокрутки",
	"execution epoch revoked before proposal":                                                     "сессия выполнения отозвана до предложения действия",
	"execution epoch revoked before schema repair retry":                                          "сессия выполнения отозвана до повторной попытки исправления схемы",
	"execution epoch revoked during done_gate reflection":                                         "сессия выполнения отозвана во время рефлексии done_gate",
	"execution epoch revoked during micro-batch":                                                  "сессия выполнения отозвана во время микропакета",
	"execution epoch revoked during micro-batch settle":                                           "сессия выполнения отозвана во время стабилизации микропакета",
	"execution epoch revoked during planning":                                                     "сессия выполнения отозвана во время планирования",
	"execution epoch revoked during post-action verification":                                     "сессия выполнения отозвана во время проверки действия",
	"execution epoch revoked during post-click verification":                                      "сессия выполнения отозвана во время проверки клика",
	"execution epoch revoked during post-launch verification":                                     "сессия выполнения отозвана во время проверки запуска",
	"execution epoch revoked during post-scroll verification":                                     "сессия выполнения отозвана во время проверки прокрутки",
	"execution epoch revoked during pre-dispatch visual drift retry":                              "сессия выполнения отозвана во время повторной попытки из-за изменения экрана перед отправкой",
	"execution epoch revoked during reflection":                                                   "сессия выполнения отозвана во время рефлексии",
	"execution epoch revoked during wait":                                                         "сессия выполнения отозвана во время ожидания",
	"no observable UI state change after submitted pointer action":                                "после отправленного действия указателем видимых изменений интерфейса нет",
	"planner requested user clarification before acting":                                          "планировщик запросил уточнение у пользователя перед действием",
	"post-action frame self-polluted":                                                             "кадр после действия содержит собственный интерфейс Dive Makeup",
	"post-action screenshot missing":                                                              "скриншот после действия отсутствует",
	"post-action scroll moved opposite to requested direction":                                    "прокрутка после действия пошла в противоположную сторону",
	"post-action scroll produced no directional content displacement (boundary or static region)": "прокрутка после действия не сдвинула содержимое (граница или статичная область)",
	"post-action verification canceled":                                                           "проверка действия отменена",
	"post-click verification canceled":                                                            "проверка клика отменена",
	"post-scroll verification canceled":                                                           "проверка прокрутки отменена",
	"postcondition verification did not confirm submitted action; paused":                         "проверка условия не подтвердила выполненное действие; пауза",
	"postcondition verification did not confirm submitted micro-command; paused":                  "проверка условия не подтвердила выполненную микрокоманду; пауза",
	"scroll direction inconclusive on low-contrast surface":                                       "направление прокрутки не определено на низкоконтрастной поверхности",
	"classic: self-polluted capture frame blocked from model upload":                              "classic: кадр захвата содержит собственный интерфейс Dive Makeup — отправка на модель запрещена",
	"classic: screen sharing disabled (fail-closed)":                                              "classic: показ экрана отключён (защита fail-closed)",
	"classic: authorized display IDs required for pinned/explicit share mode":                     "classic: для закреплённого/явного режима показа нужен разрешённый монитор",
	"classic: capture self-exclusion unverified (fail-closed)":                                    "classic: не удалось подтвердить исключение окон Dive Makeup из захвата (fail-closed)",
	"classic: capture self-exclusion degraded during frame capture (fail-closed)":                 "classic: защита от захвата собственных окон нарушилась во время захвата кадра (fail-closed)",
	"classic: target window disappeared to desktop during navigation settle":                      "classic: целевое окно исчезло (рабочий стол) во время стабилизации навигации",
	"classic: execution epoch revoked during post-scroll settle guard":                            "classic: сессия выполнения отозвана во время защиты после прокрутки",
	"local target patch drifted":                                                                  "изображение цели изменилось (проверка патча не пройдена)",
	"target point outside verified active window bounds":                                          "целевая точка вне проверенных границ активного окна",
	"target point outside composition layout or frame bounds":                                     "целевая точка вне раскладки или границ кадра",
	"unknown or elevated UIPI window cannot be driven":                                            "неизвестное или привилегированное окно (UIPI) нельзя автоматизировать",
	"active target is OS lockscreen":                                                              "активная цель — экран блокировки ОС",
	"active target is secure input or sensitive app":                                              "активная цель — защищённый ввод или чувствительное приложение",
	"another desktop action is currently executing":                                               "сейчас выполняется другое действие на рабочем столе",
	"human_takeover": "захват управления пользователем",
	"esc_pause":      "пауза клавишей Esc",
	"esc_terminate":  "остановка двойным Esc",
}

type execDetailRURule struct {
	re   *regexp.Regexp
	repl string
}

var execDetailRURules = []execDetailRURule{
	{regexp.MustCompile(`^click produced no visible UI change across (\d+) consecutive attempts \((.+)\)$`),
		"клик не изменил интерфейс за $1 попыток подряд ($2)"},
	{regexp.MustCompile(`^coordinate \(([-0-9.]+),([-0-9.]+)\) is blocked because the previous click there produced no UI change$`),
		"координата ($1,$2) заблокирована: предыдущий клик там не изменил интерфейс"},
	{regexp.MustCompile(`^execution epoch changed during approval wait \((\d+) -> (\d+)\)$`),
		"сессия выполнения изменилась во время ожидания подтверждения ($1 → $2)"},
	{regexp.MustCompile(`^planner refused (\d+) consecutive turns without submitting an OS action$`),
		"планировщик отказался $1 ходов подряд, не отправив действие в ОС"},
	{regexp.MustCompile(`^planner returned invalid action schema after (\d+) repair retries: (.*)$`),
		"планировщик вернул недопустимую схему действия после $1 попыток исправления: $2"},
	{regexp.MustCompile(`^reached max step limit \((\d+)\)$`),
		"достигнут лимит шагов ($1)"},
	{regexp.MustCompile(`^repeated action oscillation detected across (\d+) consecutive turns; paused safely$`),
		"обнаружено повторяющееся колебание действий $1 ходов подряд; безопасная пауза"},
	{regexp.MustCompile(`^screen unchanged across (\d+) consecutive soft-unchanged steps \((.+)\)$`),
		"экран не менялся $1 шагов подряд без изменений ($2)"},
	{regexp.MustCompile(`^screen unchanged after (\d+) consecutive wait steps \(unchanged count (\d+)\)$`),
		"экран не изменился после $1 шагов ожидания (счётчик без изменений: $2)"},
	{regexp.MustCompile(`^finalize approval pause failed: (.*)$`),
		"не удалось зафиксировать паузу подтверждения: $1"},
	{regexp.MustCompile(`^finalize missing-app micro-command failed: (.*)$`),
		"не удалось зафиксировать микрокоманду с отсутствующим приложением: $1"},
	{regexp.MustCompile(`^finalize pre-dispatch drift rejection failed: (.*)$`),
		"не удалось зафиксировать отклонение из-за изменения экрана перед отправкой: $1"},
	{regexp.MustCompile(`^finalize rejected/failed micro-command failed: (.*)$`),
		"не удалось зафиксировать отклонённую/неудачную микрокоманду: $1"},
	{regexp.MustCompile(`^finalize rejected/failed step failed: (.*)$`),
		"не удалось зафиксировать отклонённый/неудачный шаг: $1"},
	{regexp.MustCompile(`^finalize soft-unchanged step failed: (.*)$`),
		"не удалось зафиксировать шаг без видимых изменений: $1"},
	{regexp.MustCompile(`^finalize submitted micro-command failed: (.*)$`),
		"не удалось зафиксировать отправленную микрокоманду: $1"},
	{regexp.MustCompile(`^finalize submitted step failed: (.*)$`),
		"не удалось зафиксировать отправленный шаг: $1"},
	{regexp.MustCompile(`^finalize verified micro-command failed: (.*)$`),
		"не удалось зафиксировать проверенную микрокоманду: $1"},
	{regexp.MustCompile(`^finalize verified step failed: (.*)$`),
		"не удалось зафиксировать проверенный шаг: $1"},
	{regexp.MustCompile(`^persist pending micro-command failed \(aborted before dispatch\): (.*)$`),
		"не удалось сохранить ожидающую микрокоманду (отменено до отправки): $1"},
	{regexp.MustCompile(`^persist pending step failed \(aborted before dispatch\): (.*)$`),
		"не удалось сохранить ожидающий шаг (отменено до отправки): $1"},
	{regexp.MustCompile(`^post-action observation failed: (.*)$`),
		"наблюдение после действия не удалось: $1"},
	{regexp.MustCompile(`^classic: map inspect crop coordinates to full frame failed: (.*)$`),
		"classic: не удалось пересчитать координаты inspect в полный кадр: $1"},
	{regexp.MustCompile(`^local target patch drifted \(([0-9.]+)% changed\)$`),
		"изображение цели изменилось на $1% (проверка патча не пройдена)"},
	{regexp.MustCompile(`^target point outside declared display "([^"]*)" bounds$`),
		"целевая точка вне границ указанного монитора \"$1\""},
	{regexp.MustCompile(`^invalid key token "([^"]*)"$`),
		"недопустимый токен клавиши \"$1\""},
}

// localizeExecDetail translates common classic engine / runtime pause and
// verification details into Russian. Unknown technical details are returned as-is.
func localizeExecDetail(lang Language, detail string) string {
	if lang != LangRU {
		return detail
	}
	s := strings.TrimSpace(detail)
	if s == "" {
		return ""
	}
	if v, ok := execDetailRUExact[s]; ok {
		return v
	}
	for _, r := range execDetailRURules {
		if r.re.MatchString(s) {
			return r.re.ReplaceAllString(s, r.repl)
		}
	}
	out := s
	// Classic engine surface blockers carry a technical parenthetical suffix.
	if strings.HasPrefix(out, "classic: unknown or elevated UIPI target blocked from model upload") {
		out = strings.Replace(out, "classic: unknown or elevated UIPI target blocked from model upload",
			"classic: цель — неизвестное окно или окно с повышенными правами (UIPI); отправка на модель запрещена", 1)
		if strings.Contains(out, "window=off-display") {
			out += " — активное окно находится вне выбранного для показа монитора (переключите окно на этот монитор или включите режим «следовать за активным монитором»)"
		}
		return out
	}
	if strings.HasPrefix(out, "classic: sensitive app or secure input blocked from model upload") {
		return strings.Replace(out, "classic: sensitive app or secure input blocked from model upload",
			"classic: чувствительное приложение или защищённый ввод; отправка на модель запрещена", 1)
	}
	// Nested error chains: translate known fragments while keeping unknown trailers.
	replacements := [][2]string{
		{"classic: unknown or elevated UIPI target blocked from model upload", "classic: цель — неизвестное окно или окно с повышенными правами (UIPI); отправка на модель запрещена"},
		{"classic: sensitive app or secure input blocked from model upload", "classic: чувствительное приложение или защищённый ввод; отправка на модель запрещена"},
		{"classic: self-polluted capture frame blocked from model upload", "classic: кадр содержит собственный интерфейс Dive Makeup; отправка на модель запрещена"},
		{"local target patch drifted", "изображение цели изменилось (проверка патча не пройдена)"},
		{"target point outside verified active window bounds", "целевая точка вне проверенных границ активного окна"},
		{"unknown or elevated UIPI window cannot be driven", "неизвестное или привилегированное окно (UIPI) нельзя автоматизировать"},
		{"window=off-display", "window=вне-выбранного-монитора"},
	}
	for _, kv := range replacements {
		out = strings.ReplaceAll(out, kv[0], kv[1])
	}
	return out
}
