# Перенос прототипа

Исходные файлы были проверены до изменений. Рабочая пользовательская правка `AGENTS.md` оставлена без изменения. Существующих тестов и манифеста в прототипе не было.

| Прежнее расположение | Новое расположение |
| --- | --- |
| `main.go` | Логика сборки распределена между `cmd/server`, `cmd/internal/bootstrap` и inventory; исходный файл сохранён в `docs/legacy/main.go.txt` |
| `internal/httpapi/router.go` | Маршрутизация перенесена в `core/platform`, `cmd/server` и inventory; исходник сохранён в `docs/legacy/router.go.txt` |
| `internal/httpapi/handlers/{tree,scheme,helpers}.go` | `internal/core/platform/legacy/` |
| `internal/httpapi/handlers/discovery*.go` | `internal/modules/inventory/handlers/` |
| `internal/discovery/facts_collector.go` | `internal/modules/inventory/discovery/facts_collector.go` |
| `internal/model/scheme.go` | `internal/core/entities/scheme.go` |
| `internal/model/discovery.go` | `internal/modules/inventory/model/discovery.go` |
| `internal/storage/filejson/{json,tree_repo,scheme_repo}.go` | `internal/infrastructure/filestore/` |
| `internal/storage/filejson/discovery_hosts_repo.go` | `internal/modules/inventory/hosts_repo.go` |
| `front/index.html` | `frontend/shell/index.html`; исходная разметка сохранена, обновлены пути ресурсов и добавлена загрузка метаданных модулей |
| `front/app/` | `frontend/shell/app/` |
| `front/inc/style.css` | `frontend/shared/style.css`, содержимое сохранено |
| `front/inc/fallback.js` | `frontend/shell/fallback.js` |
| `front/tools/scheme_editor/` | `frontend/modules/core/entities/scheme_editor/` |
| `front/tools/discovery/` | `frontend/modules/extensions/inventory/discovery/` |
| `data/` | Полный исходный снимок в `configs/seeds/legacy/`; полная локальная копия в игнорируемом `var/legacy-import/` |
| `data/front/mainmenu.js` | Рабочий `var/data/core/mainmenu.json`; формат JSON сохранён |
| `data/front/tools/scheme_editor/current_scheme.json` | Рабочий `var/data/core/current_scheme.json` |
| `data/discovery/{hosts,discovery_config}.json` | Рабочий `var/data/modules/inventory/` |
| `doc/` | `docs/legacy/doc/` |
| `readme.md` | Исходник в `docs/legacy/readme.md`, актуальное описание в корневом `README.md` |
| Прежние `structure.md` и `todo.md` | Снимки в `docs/legacy/`, актуальные файлы остаются в корне |
| `features.md`, `changelist.md`, `.codeassistant/` | Оставлены на месте; история дополнена отдельной записью |

Ни старые данные, ни инструменты не удалены. При изменении пакетов обновлены импорты и добавлены описания контрактов. Сборщик SSH теперь проверяет доверенные ключи; файловое сохранение стало атомарным. Старые публичные пути API редактора и Discovery сохранены; пути статических инструментов обновлены в обоих маршрутизаторах интерфейса.

Архивные `README`, архитектура, задачи и файлы входа описывают прежний прототип и не являются актуальными инструкциями запуска. Они не компилируются и не раздаются HTTP-сервером. Начальные данные в `configs/seeds/legacy` включают все отслеживаемые файлы прежнего `data`, включая неиспользуемые черновики и описания. Рабочая инициализация копирует только меню, схему и файлы inventory; полный локальный снимок сохраняет остальные материалы отдельно. Повторный запуск не перезаписывает рабочие файлы.
