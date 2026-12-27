# Русификация Dive Makeup 0.10.0 — чек-лист

Язык: `ru`, отображается как «Русский» в настройках и при первом запуске.
Механизм: `LangRU` + `copyRU()` (переопределения поверх `copyEN()`) + overlay-словари в `internal/ui/i18n_ru.go`;
строки без перевода падают в английский. Оригинальные таблицы локалей upstream не переписывались,
добавлены только точки подключения (`ruLookup`, поле `ru` в `locale8`, `applyRU070`, `v076For`, `v078For`).

## Готово

- [x] `internal/config/config.go` — `NormalizeLanguageCode`: `ru` / `ru-*`; allowlist языка в `config.go`.
- [x] `internal/ui/diagnostics.go` — allowlist `sanitizeSupportEnum` с `ru`.
- [x] `internal/ui/i18n.go` — `LangRU`, «Русский» в списке языков, `copyRU()` (280 полей; технические
      `AppTitle`, `SwitchLang`, `OverlayMarker`, `TranscriptPrefix` оставлены как есть).
- [x] `internal/ui/models_i18n_v050.go` — поле `ru` в `locale8`, fallback на английский; `v050Label` → `ruV050` (204).
- [x] `internal/ui/i18n_v070.go` — `TutorLanguageDirective` для `ru`; `v070For` с `applyRU070` (210 + 6 новых полей 0.10.0:
      `OnbPlatformMOSS`, `QSCardDeepSeekSub`, `QSStyleBalancedHint`, `QSStyleFastHint`, `QSStyleNextSession`, `QSStyleThoroughHint`).
- [x] `internal/ui/v076_i18n.go` — `v076For` с русским блоком (32).
- [x] `internal/ui/i18n_v078.go` — `v078For` с русским блоком (46).
- [x] `internal/ui/i18n_v071.go` — `v071Label` → `ruV071` (44).
- [x] `internal/ui/i18n_v0710.go` — `v0710Label` → `ruV0710` (98).
- [x] `internal/ui/i18n_v0711.go` — `v0711Label` → `ruV0711` (5).
- [x] `internal/ui/i18n_v0712.go` — `v0712Label` → `ruV0712` (15).
- [x] `internal/ui/i18n_first_run.go` — `firstRunLabel` → `ruFirstRun` (24).
- [x] `internal/ui/skills_i18n.go` / `skills_catalog_i18n.go` — `ruSkills` (74), `ruSkillsCatalog` (13 навыков).
- [x] `internal/ui/replay.go` — `ruReplay` (34) для статусов задач, типов действий, исходов, пустого списка.
- [x] `internal/ui/ai_consent.go` — `ruStore` (30).
- [x] `internal/ui/local_commands.go` — подтверждения (17) и шпаргалка команд (категории/описания на русском,
      фразы-триггеры оставлены английскими для распознавания).
- [x] `internal/control/issues_i18n.go` — `"ru"` для всех `IssueCode` и Action-кнопок.
- [x] `cmd/dive-approval/main.go` — русская таблица окна подтверждения.
- [x] Новый слой 0.10.0:
  - [x] `i18n_v090.go` → `ruV090` (37): плавающий остров, меню задач, вкладки Control Center, онбординг-примеры;
  - [x] `i18n_v091.go` → `ruV091` (15): self-check, LAN HTTP, личные инструкции `instructions.md`;
  - [x] `i18n_v092.go` → `ruV092` (37): стадии planning/verifying, «Продолжить (+15 шагов)»,
        очистка локальных данных, проверка горячих клавиш, голосовые таймауты, автопауза при тишине;
  - [x] `i18n_v0715.go` → `ruV0715` (43): микрофон, тест зрения, копирование сводки, тренировка подтверждения,
        сброс разрешений macOS, отмена действия, наведение/уточнения;
  - [x] `i18n_v0716.go` → `ruV0716` (18): загрузка моделей, бейджи возможностей, MOSS-голоса.
- [x] Оставшиеся switch/if-ветки вне таблиц:
  - [x] `settings_models_v030.go`: `profileLabel` (6 профилей), `v030Label` → `v030RU` (9);
  - [x] `settings.go`: `staleDisplaysNoticeText`;
  - [x] `settings_v041.go`: `v041Text` → `v041RU` (12);
  - [x] `livebar.go`: `liveBarLangNativeLabel` («Русский»);
  - [x] `app.go`: `emptyVoiceHintLabel`;
  - [x] `quickinput.go`: перенос длинных подписей для `ru`.
- [x] Причины пауз/ошибок: `internal/ui/i18n_ru_details.go` (`localizeExecDetail`) — точный словарь + regex
      для деталей классического движка/рантайма (UIPI/sensitive/self-pollution, `window=off-display`,
      `execution epoch revoked …`, `local target patch drifted`, post-action проверки, лимиты шагов,
      finalize/persist ошибки и т.п.); подключено в `formatExecTaskStage` для paused/denied/failed.

## Проверка

- [x] `go build ./...` — ok.
- [x] `go vet ./internal/ui/` — ok.
- [x] `go test ./internal/engine/classic/... ./internal/platform/takeover/... ./internal/executor/... ./internal/dsl/...` — ok.
- [x] `go test ./internal/config/... ./internal/control/... ./cmd/dive-approval/... ./internal/domain/...` — ok.
- [x] `go test ./internal/ui/ -run 'TestI18nGate_|TestNoCJKLeakInNonZHLocales|TestV025AllEightLanguagesCompleteAndSystemLocaleResolution|TestV075_All8LocalesExecTaskStringsAndFormatStages|TestV090_All8LocalesDictionaryCompleteAndNoEnglishLeaks'` — ok.
- [x] `cli.bat --version` → `Dive Makeup 0.10.0`; `cli.bat --doctor --json` → `"all_ok": true`.
- [x] Визуально: панель «ИИ Авто · Скажите, что сделать», кириллица рендерится корректно.

## Известные ограничения

- Часть длинных технических сообщений движка (вне словаря `localizeExecDetail`) может оставаться на английском.
- Голосовые подсказки/озвучка зависят от провайдера; для кастомного OpenAI-совместимого endpoint голос может быть недоступен.
- В `TestV075_All8Locales…` проверка количества локалей ослаблена до `>= 8` (в форке их 9).
- `v092_issue32_test.go` обновлён под локальное поведение Esc (см. `fix-injected-escape.patch`).
