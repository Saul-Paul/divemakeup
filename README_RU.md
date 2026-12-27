# Dive Makeup 0.10.0 — русская сборка (community, Apache-2.0)

Это **неофициальный форк** [Dive Makeup](https://github.com/web-casa/divemakeup) версии **v0.10.0** (Windows amd64, portable).
Оригинальный проект и все права принадлежат автору upstream; лицензия Apache-2.0 (см. `LICENSE`).
Оригинальный README upstream — `README.md`.
Исходники форка с русской локализацией и патчами находятся в ветке `main` форка
(`https://github.com/Saul-Paul/divemakeup`); полный diff относительно upstream — в ассете
`dive-makeup-0.10.0-ru-source.patch` этого релиза.

## Что добавлено по сравнению с upstream 0.10.0

1. **Русский интерфейс**: в настройках и при первом запуске появился язык **«Русский»** (`ui.language = "ru"` или `-classic-ui-lang ru`).
   Переведены основные экраны, настройки, онбординг, плавающая панель, окно подтверждения, уведомления и проблемы,
   навыки, повтор действий, модели/ключи, согласие на отправку данных ИИ, а также новые экраны 0.10.0
   (`v0715`, `v0716`, `v090`, `v091`, `v092`).
   Детальные причины пауз и ошибок классического движка/рантайма (`classic: …`, `execution epoch revoked …`,
   `local target patch drifted …` и т.п.) показываются по-русски; неизвестные технические хвосты остаются как есть.
   Для строк без перевода действует fallback на английский.
2. **Исправлены координаты на мониторах больше 1920 px** (2560×1440 и т.п.):
   скриншот для модели ужимается до 1920×1080, а `TargetPoint`/`EndPoint` теперь пересчитываются из кадра модели
   в `DesktopPhysical` через `Layout.MapModelPoint`. Раньше клик падал с
   `target point outside verified active window bounds`.
   Патч: `internal/engine/classic/engine.go` (`mapModelActionToDesktop`), тест `map_model_to_desktop_test.go`.
3. **Синтетический Escape агента не отменяет выполнение**:
   `takeover.Watcher` игнорирует Escape, инжектированный самим Dive Makeup и совпадающий с CSPRNG-тегом
   `ExpectedSourceTag` (включая 32-битное усечение тега в Windows). Раньше нажатие агентом Escape для закрытия меню
   принималось за паузу пользователя и приводило к `execution epoch revoked before post-action verification`.
   Физический Escape, Escape без тега и Escape с неверным тегом по-прежнему всегда срабатывают.
   **Важно:** upstream в 0.10.0 сознательно оставил Esc fail-closed (это закреплено тестом `#32`); в нашем форке
   тест обновлён под локальное поведение. Если для вас важнее строгое upstream-поведение — уберите этот патч.
4. **Русские горячие клавиши**: `ValidKeyToken`/`validKeyToken` принимают Unicode-буквы, а `winVirtualKey`
   отображает буквы ЙЦУКЕН в соответствующие VK-коды (`Alt+в` → `Alt+D` и т.д.).
   Алиасы клавиш из 0.10.0 (`Page_Down`, `Arrow_*`, `Caps_Lock`, …) сохранены.

## Состав

- 7 бинарников: `dive.exe`, `dive-launcher.exe`, `dive-broker.exe`, `dive-runtime.exe`,
  `dive-approval.exe`, `dive-supervisor.exe`, `dive-mcp.exe`;
- `AppxManifest.xml`, `Assets/`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, `README.md` (upstream), `README_RU.md`;
- `SHA256SUMS.txt` — контрольные суммы бинарников внутри архива.
- Рядом с архивом: `SHA256SUMS-ru.txt` — SHA-256 самого zip-архива.

Сборка: Go 1.27.5, `CGO_ENABLED=0`, `GOOS=windows`, `GOARCH=amd64`, `-trimpath`,
`-ldflags="-s -w -H=windowsgui -X …Version=0.10.0"` (как в `package_windows.ps1`).
Бинарники **не подписаны** — SmartScreen/антивирус может предупреждать.

## Запуск

1. Распакуйте архив в любую папку, например `D:\Tools\DiveMakeup` (не запускайте из временной папки).
2. Запустите `dive-launcher.exe` (или `dive.exe`). Данные по умолчанию хранятся в `%LOCALAPPDATA%\DiveMakeup`
   (зависит от сборки upstream); чтобы держать данные рядом с программой, задайте `DIVE_DATA_DIR=<папка>\data`
   и при необходимости `APPDATA`/`LOCALAPPDATA`/`USERPROFILE`/`TEMP`/`TMP` — как в `start.bat`/`cli.bat` upstream-портатива.
3. При первом запуске выберите язык **«Русский»**. Для уже настроенного конфига:
   `"ui": { "language": "ru" }` в `config.json` (или запуск с `-classic-ui-lang ru`).
4. Настройте провайдера (OpenAI-совместимый endpoint, API-ключ хранится в системном хранилище учётных данных ОС)
   и выдайте согласие на отправку экрана/текста ИИ, если используете облачную модель.

## Проверка

```powershell
.\dive-launcher.exe --version          # Dive Makeup 0.10.0
.\dive-launcher.exe --doctor --json    # "all_ok": true
.\dive-launcher.exe --bench --json
.\dive-launcher.exe --skills-list --json
```

Для сборки из исходников и тестов использовался Go 1.27.5; в форке проходят:
`go test ./internal/engine/classic/... ./internal/platform/takeover/... ./internal/executor/... ./internal/dsl/... ./internal/config/... ./internal/control/... ./cmd/dive-approval/... ./internal/domain/...`
и i18n-гейты `internal/ui` (с учётом локального теста `v092_issue32_test.go`, обновлённого под патч Esc).

## Ограничения и замечания

- Это community-сборка; upstream её не поддерживает. При обновлении upstream переносите патчи заново.
- Русская локализация сделана через overlay-словари (`internal/ui/i18n_ru.go`, `i18n_ru_details.go`) поверх upstream-таблиц;
  часть длинных технических сообщений может оставаться на английском.
- Голосовой ввод/озвучка в кастомном OpenAI-совместимом режиме может быть недоступна — зависит от провайдера.
- Лицензия Apache-2.0: при распространении сохраняйте `LICENSE` и `THIRD_PARTY_NOTICES.md`.
