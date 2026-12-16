# Цель

Реализовать `tasking` в соответствии с `design.txt` и `PLAN.md`: консольную Go-программу для оперативного управления эпиками, историями, задачами, подзадачами и багами, данные которой хранятся рядом с исходным кодом в версионируемых Markdown-файлах.

Итоговый результат должен предоставлять:

- клавиатурный TUI для создания, редактирования, перемещения, поиска, завершения, мягкого удаления и восстановления сущностей;
- зависимости многие-ко-многим, проверку циклов и вычисление состояний `done`, `ready`, `blocked`;
- слоистую конфигурацию с проектными переопределениями пользовательских настроек;
- MCP-сервер через stdio, включая специализированный инструмент `tasking_pick_work`;
- ACP-клиент для запуска внешних агентов, потокового вывода, отмены запросов и управления разрешениями;
- общий прикладной сервис для TUI, MCP и ACP;
- автоматические проверки, суммарное тестовое покрытие не ниже 60% с целевым уровнем около 80%, документацию и релизные сборки.

План считается выполненным после успешного прохождения итогового сквозного сценария и всех стандартных команд проверки из задачи 49.

# Правила ведения файла

- `[ ]` — задача не выполнена, `[x]` — задача выполнена и проверена.
- После выполнения заполнить поле `Выполнено`: перечислить изменённые файлы, ключевые решения и результаты проверок.
- Выполнять задачи в порядке нумерации, соблюдая зависимости между этапами.
- При изменении согласованной архитектуры сначала актуализировать `PLAN.md`, затем соответствующие задачи.
- Каждые 3–5 выполненных задач сверять текущий результат с разделом «Цель».

# Задачи

## Этап 1. Каркас и хранилище

1. [x] **Инициализировать Go module и каркас CLI**
   - Детали: Создать `go.mod`, `cmd/tasking` и пакеты из `PLAN.md`. Добавить команды `init`, `mcp`, `doctor`, `version`, запуск TUI по умолчанию и общий флаг `--root`. Зафиксировать версии зависимостей.
   - Проверка: `go build ./cmd/tasking` успешно; `tasking version` выводит версию программы и схемы хранилища.
   - Выполнено: Создан Go module `github.com/alexript/tasking` для Go 1.24.4, CLI с общим `--root` и всеми командами, пакетные границы `internal/*` и тест `cmd/tasking/main_test.go`. `go test ./...`, сборка и запуск `tasking version` прошли; выведено `tasking dev (storage schema 1)`.

2. [x] **Реализовать определение корня проекта**
   - Детали: Реализовать обход каталогов вверх с приоритетом `.tasking`, затем VCS-маркеров, затем проектных манифестов. Поддержать `.git`-файл worktree и явный `--root`.
   - Проверка: Table-driven тесты покрывают вложенные каталоги, отсутствие маркеров, worktree и приоритеты маркеров.
   - Выполнено: Созданы `internal/storage/root.go` и `root_test.go`: реализованы `DiscoverRoot` и `ResolveRoot`, приоритеты классов маркеров, ближайший маркер внутри класса, VCS и проектные манифесты, worktree и проверка явного каталога. Тесты и `go vet ./internal/storage` прошли.

3. [x] **Реализовать слоистую конфигурацию**
   - Детали: Добавить defaults, `XDG_CONFIG_DIRS`, пользовательский XDG config, `.tasking/config.yaml`, CLI и временный сессионный слой. Сохранять источник каждого эффективного значения и запрещать хранение секретов в проектном файле.
   - Проверка: Тесты подтверждают приоритет слоёв, частичные переопределения, сброс проектного значения и отсутствие записи CLI-флагов в файлы.
   - Выполнено: Добавлены `internal/config/config.go`, YAML-зависимость и тесты. Реализованы шесть слоёв, рекурсивное объединение, источники dotted-path, доступ к значениям, сохранение user/project, сброс проектных ключей и отклонение секретов с разрешением `*_env`. Тесты приоритета, неизменности файлов от CLI/session и `go vet` прошли.

4. [x] **Описать доменную модель и правила иерархии**
   - Детали: Реализовать типы `epic`, `story`, `task`, `subtask`, `bug`, стабильные ID с префиксами, приоритеты, временные метки, родительские связи и допустимые переходы при перемещении.
   - Проверка: Unit-тесты покрывают допустимые и запрещённые связи, границы приоритета и стабильность ID при переименовании и перемещении.
   - Выполнено: Созданы `internal/domain/entity.go` и `entity_test.go`, добавлена зависимость `oklog/ulid/v2`. Реализованы пять типов, префиксные ULID, `Entity`, приоритет `0..MaxInt64`, UTC-метки, зависимости, валидация родителей, rename/move/clone. Тесты всех типов, ошибочных связей, отрицательного приоритета, сохранения ID и независимости копии прошли.

5. [x] **Реализовать Markdown/YAML-сериализацию сущностей**
   - Детали: Добавить строгий разбор front matter, Markdown-тело, версию схемы, детерминированный порядок полей, LF и UTC RFC3339. Обеспечить одну сущность на файл в `.tasking/entities`.
   - Проверка: Round-trip тесты сохраняют данные и описание; дублирующиеся YAML-ключи, неверные типы и неизвестная версия схемы возвращают диагностируемые ошибки.
   - Выполнено: Созданы `internal/storage/markdown.go` и `markdown_test.go`. Реализованы `MarshalEntity`, `ParseEntity`, чтение файла, путь `.tasking/entities/<ID>.md`, канонические LF/UTC и строгий YAML KnownFields. Round-trip, порядок полей, Unicode/Markdown и все заданные ошибочные документы проверены; полный `go test ./...` и vet прошли.

6. [x] **Добавить атомарную запись и межпроцессную блокировку**
   - Детали: Реализовать временный файл, `fsync`, атомарный `rename`, пропуск записи без изменений, блокировку `.tasking` и проверку исходной версии файла перед перезаписью.
   - Проверка: Тесты подтверждают отсутствие частичных файлов, обнаружение конфликта версий и взаимное исключение конкурентных писателей.
   - Выполнено: Добавлены `atomic.go`, `lock.go` и `atomic_test.go`, зависимость `gofrs/flock`. Реализованы SHA-256 `Version`, `ErrVersionConflict`, temp-write-sync-rename с синхронизацией каталога, no-op без смены mtime, `WriteEntityAtomic` и контекстная блокировка `.tasking/.lock`. Полный тест, race detector storage и vet прошли.

7. [x] **Реализовать мягкое удаление и восстановление**
   - Детали: Использовать `deleted_at` без удаления файлов. Скрывать ветвь удалённого предка, не перезаписывая потомков; восстанавливать доступность неудалённых потомков при восстановлении предка.
   - Проверка: Тесты подтверждают сохранение файлов, скрытие ветви, независимое удаление потомка и восстановление без физического purge.
   - Выполнено: Добавлены `internal/domain/lifecycle.go`, `internal/storage/lifecycle.go` и тесты. `SoftDelete`/`Restore` меняют только выбранную сущность; `IsHidden` учитывает предков и циклы, `VisibleEntities` фильтрует ветви. Файловые операции используют lock/version/atomic write. Проверены сохранение файла, восстановление и независимый маркер потомка; полный тест и vet прошли.

8. [x] **Реализовать загрузку проекта и валидацию хранилища**
   - Детали: Загружать все сущности, обнаруживать повторяющиеся ID, неверные типы, отсутствующих родителей, битые ссылки и циклы. Подготовить интерфейс миграций схемы.
   - Проверка: Интеграционные тесты во временном каталоге покрывают валидный проект и каждый класс повреждения.
   - Выполнено: Созданы `internal/storage/project.go`, `migration.go`, `project_test.go`. `LoadProject` собирает сущности, версии и стабильно сортированные `Issue`; реализованы коды parse/duplicate_id/missing_parent/invalid_parent/missing_dependency/invalid_dependency/dependency_cycle. Добавлены `Migration`, `MigrationFunc`, `Migrator`. Интеграционные тесты всех классов повреждений и мигратора прошли вместе с полным набором и vet.

9. [x] **Реализовать команды `tasking init` и `tasking doctor`**
   - Детали: `init` создаёт минимальное хранилище в найденном корне; обычный запуск без хранилища предлагает инициализацию. `doctor` выводит структурированную диагностику и ненулевой код при ошибках.
   - Проверка: End-to-end проверка во временном Git-проекте подтверждает повторный безопасный `init`, диагностику ошибок и корректные exit codes.
   - Выполнено: Добавлены `internal/storage/init.go`, рабочие CLI init/doctor и JSON `doctorReport`. `execute` возвращает коды 0/1; повторный init сохраняет конфигурацию, doctor возвращает issues и код 1 при повреждении или отсутствии хранилища, TUI предлагает init. Unit/CLI-тесты, vet и реальный сценарий собранного бинарника во временном Git-проекте прошли.

10. [x] **Проверить готовность первого этапа**
    - Детали: Создать проект, записать сущности, изменить Markdown внешним редактором и повторно загрузить проект. Проверить проектные переопределения настроек и приоритет CLI.
    - Проверка: Данные и ручные изменения сохраняются; `go test ./...`, `go vet ./...` и `go build ./cmd/tasking` проходят.
    - Выполнено: Добавлен внешний интеграционный тест `internal/storage/stage1_test.go`: init → user/project config → atomic entity write → внешняя правка title/Markdown → reload → project и CLI overrides. Ручные изменения и источники настроек подтверждены. Полные `go test ./...`, `go vet ./...` и `go build ./cmd/tasking` прошли.

## Этап 2. Доменная логика и поиск

11. [x] **Реализовать зависимости и обнаружение циклов**
    - Детали: Добавить `depends_on` для задач, подзадач и багов, вычисляемые обратные связи `blocks`, запрет самоссылок и циклов, ограничение одним проектом.
    - Проверка: Тесты покрывают множественные зависимости, прямые и транзитивные циклы, удалённые и отсутствующие цели; отклонённая операция не меняет файлы.
    - Выполнено: Добавлены `internal/domain/dependencies.go`, `internal/storage/dependencies.go` и тесты. Реализованы Set/Add/Remove, каноническая сортировка и дедупликация, `Blocks`, типы и существование внутри карты проекта, self/transitive cycle detection до мутации. Удалённые зависимости допустимы. Тесты включая байтовую неизменность файла при отклонённом цикле прошли вместе с полным набором и vet.

12. [x] **Реализовать вычисление `done`, `ready` и `blocked`**
    - Детали: Добавить ручное завершение листьев, автоматическое завершение родителей, правила пустых эпиков и историй, повторное открытие и исключение удалённых связей.
    - Проверка: Сценарий «задача зависит от двух задач и бага» проходит `blocked → ready → done`; повторное открытие потомка обновляет всех предков.
    - Выполнено: Созданы `internal/domain/status.go` и `status_test.go`. Добавлены State, `EntityState`, рекурсивный `IsDone`, `ActiveChildren`, `BlockedDependencies`, `Complete`, `Reopen` и ошибки завершения. Проверены заданный сценарий зависимостей, автоматические предки, reopen, пустые контейнеры, удалённые дети/зависимости и missing dependency blocking. Полный тест и vet прошли.

13. [x] **Создать общий прикладной сервис**
    - Детали: Реализовать `Create`, `Get`, `Update`, `Move`, `AddDependencies`, `RemoveDependencies`, `Complete`, `Reopen`, `Delete`, `Restore`, `Tree`, `Ready` и `Validate` с единой валидацией и записью.
    - Проверка: Сервисные тесты подтверждают одинаковые правила для всех операций и отсутствие прямого доступа интерфейсных пакетов к файлам.
    - Выполнено: Созданы `internal/service/service.go` и `service_test.go`. Реализованы все перечисленные операции, DTO Create/Update, Version, Entities snapshots, clone-on-write, reload под project lock, optimistic conflict, запрет записи повреждённого проекта и сортированные Tree/Ready. Сервисные lifecycle, ошибочные связи, внешнее повреждение и клонирование проверены; полный тест, race service и vet прошли.

14. [x] **Реализовать индексы в памяти**
    - Детали: Построить индексы по ID, родителю, типу, зависимостям, обратным ссылкам, состояниям и нормализованному тексту. Обновлять только затронутые индексы после изменений.
    - Проверка: Тесты сравнивают инкрементально обновлённые индексы с полной перестройкой после каждой сервисной операции.
    - Выполнено: Созданы `internal/query/index.go` и `index_test.go`. `Index` содержит ByID/ByParent/ByKind/ByDependency/Blocks/ByState/NormalizedText, RWMutex, Rebuild/Apply/Remove и сортированные lookup-методы. Apply обновляет связи одной сущности и состояния, без перестройки остальных индексов. После rename, move, dependencies, complete, delete и remove тесты сравнили все индексы с полной перестройкой; полный набор, race query и vet прошли.

15. [x] **Подключить `sahilm/fuzzy` и создать поисковый адаптер**
    - Детали: Зафиксировать версию библиотеки. Реализовать поиск по ID, названию и описанию, вес названия, приоритет точного ID, релевантность и позиции совпадений.
    - Проверка: Тесты подтверждают Unicode, русские и английские запросы, ранжирование и корректные позиции подсветки.
    - Выполнено: Зафиксирован `sahilm/fuzzy v0.1.1`; созданы `internal/query/fuzzy.go` и `fuzzy_test.go`. Адаптер возвращает `Result` с Entity/Score/Highlights, использует веса title > ID > description, точный ID override и ID tie-breaker. Русский, английский case-fold, пустой запрос, отсутствие совпадений и позиции рун проверены; полный тест и vet прошли.

16. [x] **Реализовать фильтрацию сущностей**
    - Детали: Добавить фильтры по типу, родителю, ветви предка, состоянию, приоритету, зависимостям, блокируемым сущностям и датам. Применять фильтры до fuzzy-ранжирования; скрывать удалённые по умолчанию.
    - Проверка: Table-driven тесты покрывают одиночные и составные фильтры, границы диапазонов и явный режим `deleted`.
    - Выполнено: Созданы `internal/query/filter.go` и `filter_test.go`. Реализованы `Filter`, `DateRange`, `FilterEntities` и `Search` с фильтрацией перед Fuzzy; включены kinds, parent, ancestor, states, inclusive priority/dates, dependency presence/target/blocks, IncludeDeleted и StateDeleted. Table-driven одиночные/составные фильтры, границы timestamps и порядок filter→fuzzy проверены; полный набор и vet прошли.

17. [x] **Реализовать группировку и стабильную сортировку**
    - Детали: Добавить группировку по родителю, типу, состоянию и приоритетным диапазонам; сортировку по релевантности, приоритету, названию, ID, датам и числу зависимостей с ID как tie-breaker.
    - Проверка: Тесты подтверждают порядок групп, направления сортировки и воспроизводимость при равных значениях.
    - Выполнено: Созданы `internal/query/sort.go` и `sort_test.go`. Добавлены SortField/SortSpec, копирующая стабильная сортировка всех полей с ascending ID tie-breaker, GroupField/GroupOptions/Group, default priority bands и детерминированный порядок групп. Тесты relevance, priority, title, created, dependencies, descending, неизменности входа и parent/kind/state/priority групп прошли вместе с полным набором и vet.

18. [x] **Реализовать сервис `PickWork`**
    - Детали: Отбирать готовые задачи без активных потомков, подзадачи и баги. Поддержать `ancestor_id`, типы, `limit`, исключения, альтернативы, причины выбора и заблокированных кандидатов.
    - Проверка: Тесты проверяют приоритет, транзитивную и прямую разблокировку, дату создания, ID tie-breaker, пустой результат и неизменность хранилища.
    - Выполнено: Созданы `internal/service/work.go` и `work_test.go`. Реализованы чистая функция и метод Service, DTO с JSON tags, готовность и доступные предки, фильтры, ranking по пяти правилам, alternatives, WorkReason и BlockedCandidate. Проверены приоритет, 3 transitive/2 direct unblock, filters, empty/blocked results, creation/ID tie-breakers и байтовая неизменность файла. Полный тест, race service и vet прошли.

19. [x] **Проверить готовность второго этапа**
    - Детали: Прогнать сценарии зависимостей, циклов, fuzzy-поиска, фильтров, сортировки и `PickWork` на едином наборе данных, включая повреждённые связи.
    - Проверка: Все сервисные и поисковые тесты проходят; рекомендация `PickWork` воспроизводима и содержит объяснение.
    - Выполнено: Добавлены `internal/service/search.go` и `stage2_test.go`. Service.Search объединяет Filter/Fuzzy/Sort/Group. Единый сценарий проверил русскую fuzzy-подсветку, blocked index, цикл, priority grouping, повторяемый PickWork с reason, blocked→ready→done и внешнюю missing dependency диагностику. Полные `go test ./...` и `go vet ./...` прошли.

## Этап 3. Основной TUI

20. [x] **Создать основу TUI и главный экран**
    - Детали: Подключить `tcell`, `tview`, `tvxwidgets`. Реализовать заголовок, дерево иерархии, панель деталей, зависимости, статусную строку и признаки состояния и приоритета.
    - Проверка: Тесты через `tcell.SimulationScreen` проверяют первичный рендер, дерево и отображение выбранной сущности.
    - Выполнено: Зафиксированы tcell v2.13.10, tview v0.42.0, tvxwidgets v0.14.0 и Go 1.25.6. Созданы `internal/tui/app.go`, `app_test.go`; главный экран содержит header, иерархический TreeView, Details, Depends on/Blocks, status и Spinner. CLI запускает рабочий TUI. SimulationScreen-тест проверил видимые заголовки, дерево, state и детали ID; полный тест, vet и build прошли.

21. [x] **Реализовать навигацию и единый реестр действий**
    - Детали: Добавить клавиатурную навигацию по дереву и связям, переходы к родителю, потомку и зависимости, регистрацию действий, bindings и подсказок.
    - Проверка: SimulationScreen-тесты покрывают клавиши, изменение выбора и отсутствие конфликтов bindings.
    - Выполнено: Добавлены `internal/tui/actions.go`, `navigation.go`, `actions_test.go`. `ActionRegistry` проверяет duplicate ID/keys, обрабатывает KeyBinding и генерирует отсортированные hints. Реализованы u/n/d/b/q, переходы parent/child/dependency/blocked, focus gating для будущих форм и Ctrl-C. SimulationScreen-тест прошёл цепочки навигации и обновление выбора; конфликты bindings проверены, полный тест и vet прошли.

22. [x] **Добавить формы создания, редактирования и перемещения**
    - Детали: Реализовать формы допустимых типов, названия, описания, приоритета и родителя. Редактировать копию, поддерживать отмену и проверять конфликт внешней версии.
    - Проверка: Тесты подтверждают сохранение через сервис, отмену без записи, валидацию и сообщение о конфликте.
    - Выполнено: Добавлены `internal/tui/forms.go`, `forms_test.go`, Pages/modal lifecycle и клавиши c/e/m. EntityForm поддерживает kind/title/description/priority/parent, Save/Cancel/Esc, фильтрацию допустимых родителей, ExpectedVersion и ошибки без закрытия формы. Тесты create/edit/move/cancel, невалидных полей и внешнего конфликта прошли. Дополнительно service после записи перечитывает каноническую сущность, устраняя расхождение Markdown newlines с памятью; полный набор и vet прошли.

23. [x] **Добавить редактор зависимостей**
    - Детали: Реализовать fuzzy-выбор задач, подзадач и багов, добавление и удаление связей, отображение входных и исходящих зависимостей и причин отказа.
    - Проверка: Тесты покрывают выбор, сохранение, самоссылку, цикл и повторное добавление без повреждения данных.
    - Выполнено: Добавлены `internal/tui/dependencies.go`, `dependencies_test.go` и действие D. DependencyEditor содержит fuzzy candidates, current depends_on, Blocks summary, Enter/a/r/Esc управление и service-backed add/remove. Ошибки self/cycle выводятся через Status без закрытия. Тесты выбора, add/remove, повторного добавления и байтовой неизменности файлов при duplicate/self/cycle прошли вместе с полным набором и vet.

24. [x] **Добавить операции жизненного цикла в TUI**
    - Детали: Реализовать завершение, повторное открытие, мягкое удаление, восстановление и режим просмотра удалённых сущностей с подтверждающими диалогами.
    - Проверка: SimulationScreen-тесты подтверждают обновление состояний дерева и деталей после каждой операции.
    - Выполнено: Добавлены `internal/tui/lifecycle.go`, `lifecycle_test.go`, клавиши x/Delete/t. Реализованы toggle Complete/Reopen, Modal с подтверждением и Cancel, finishDelete, отдельный TrashView с деталями/restore и сохранением Markdown-файла. SimulationScreen-тест прошёл complete/reopen, отмену и подтверждение удаления, скрытие дерева, корзину и восстановление; полный набор и vet прошли.

25. [x] **Реализовать экран поиска**
    - Детали: Добавить строку fuzzy-запроса, фильтры, группировку, сортировку, таблицу результатов, подсветку совпадений, предпросмотр и переход к дереву.
    - Проверка: Тесты проверяют ввод запроса, применение фильтров, навигацию по результатам и переход к выбранной сущности.
    - Выполнено: Добавлены `internal/tui/search.go`, `search_test.go` и действие `/`. SearchScreen содержит fuzzy query, kind/state/parent/priority/deleted фильтры, group/sort/descending controls, Table с групповыми строками и цветной подсветкой рун, Preview и Enter/Esc. Использует общий Service.Search. SimulationScreen-тесты ввода, фильтров, группировки, навигации, deleted-only и перехода к дереву прошли вместе с полным набором и vet.

26. [x] **Реализовать экран настроек и области сохранения**
    - Детали: Показывать эффективные значения и источники, редактировать пользовательский или проектный слой, сбрасывать переопределения и настраивать поиск и ACP.
    - Проверка: Тесты подтверждают запись в выбранный слой, наследование остальных ключей и восстановление значения после сброса.
    - Выполнено: Добавлены `internal/tui/settings.go`, `settings_test.go`, действие s и `config.Default`. App загружает эффективную конфигурацию; SettingsScreen редактирует scope/theme/nerdfont/scrollbars/search/agents YAML, показывает value/source и сбрасывает выбранный project key. Сохранение пишет явный patch, затем reload. Тесты user/project, наследования, sources, reset с сохранением соседних ключей и ошибочного YAML прошли вместе с полным набором и vet.

27. [x] **Добавить темы, помощь, Nerd Font и пользовательское состояние**
    - Детали: Реализовать темы, интерактивную помощь по bindings, настройку клавиш и Nerd Font. Сохранять раскрытую ветвь, выбор и размеры панелей в XDG state.
    - Проверка: После перезапуска восстанавливаются настройки и состояние; проектный Markdown не изменяется от сохранения сессии.
    - Выполнено: Добавлены `internal/state/session.go`, TUI presentation/bindings/session и тесты. Реализованы default/dark/light темы, Help по действиям и активным клавишам, YAML keys override с конфликт-проверкой, Nerd Font auto/never/always и типовые символы. Session сохраняет selected/expanded/proportions по SHA-256 проекта в XDG state и восстанавливает их. Тесты повторного открытия, неизменности Markdown, тем, bindings и race прошли. XDG во всех TUI-тестах изолирован.

28. [x] **Реализовать отслеживание внешних изменений**
    - Детали: Добавить watcher с debounce, повторную загрузку затронутых файлов, инкрементальное обновление индексов и безопасное обновление TUI через `QueueUpdateDraw`.
    - Проверка: Тест подтверждает отображение внешнего изменения без потери текущей несохранённой формы и без data race.
    - Выполнено: Добавлены `internal/storage/watch.go`, `internal/service/external.go`, TUI watch и тест. fsnotify watcher фильтрует .md, объединяет Write/Create/Rename/Remove по debounce, читает затронутый файл и Version. Service.ApplyExternal и query.Index Apply/Remove обновляют память; UI проходит QueueUpdateDraw. Реальный watcher-тест внешнего Update подтвердил Details/Index reload и сохранение Unsaved local title в форме. Полный набор, race TUI/storage и vet прошли.

29. [x] **Проверить готовность третьего этапа**
    - Детали: Выполнить основной сценарий только с клавиатуры: создать иерархию, редактировать, связать, найти, завершить, удалить, восстановить и настроить проект.
    - Проверка: Данные и настройки сохраняются после перезапуска; TUI-тесты и `go test -race ./...` проходят.
    - Выполнено: Добавлен `internal/tui/stage3_test.go`; через handleKey пройдены e/c/m/D///x/Delete/t/s и формы: edit → create → move → dependency → search → complete → delete → trash restore → project settings. Повторное открытие подтвердило title/parent/dependency/deleted, project theme и session selection. Добавлены active screen references для корректного lifecycle. Полные `go test ./...`, `go test -race ./...` и `go vet ./...` прошли.

## Этап 4. MCP

30. [x] **Создать MCP-сервер через stdio**
    - Детали: Подключить официальный `modelcontextprotocol/go-sdk`, реализовать команду `tasking mcp`, lifecycle initialize/shutdown и запуск без инициализации TUI.
    - Проверка: Реальный MCP-клиент подключается через stdin/stdout, получает capabilities и корректно завершает сессию.
    - Выполнено: Зафиксирован official go-sdk v1.9.1; добавлены `internal/mcpserver/server.go`, `server_test.go` и рабочая команда `tasking mcp`. Server использует общий Service и StdioTransport, TUI не инициализируется. Тест собрал реальный бинарник, подключил mcp.Client через CommandTransport, проверил ServerInfo tasking/dev, ListTools roundtrip, Close и Wait. Полный набор и vet прошли.

31. [x] **Реализовать MCP resources**
    - Детали: Добавить `tasking://project`, `tasking://tree`, `tasking://ready`, `tasking://entities/{id}` с метаданными, Markdown, состояниями и связями.
    - Проверка: MCP integration-тесты выполняют list/read resources и проверяют содержимое и ошибку неизвестного ID.
    - Выполнено: Добавлены `internal/mcpserver/resources.go`, `resources_test.go`. Зарегистрированы project/tree/ready, текущие entity resources и URI template для ID. EntityView/NodeView содержат state/depends_on/blocks/timestamps/Markdown; ответы JSON application/json, unknown URI возвращает ResourceNotFoundError. Реальный MCP client проверил list resources/templates, чтение всех ресурсов и ошибку неизвестного ID; полный набор и vet прошли.

32. [x] **Реализовать MCP tools только для чтения**
    - Детали: Добавить `tasking_search`, `tasking_get`, `tasking_tree`, `tasking_ready`, `tasking_validate` и типизированные JSON Schema входа и выхода.
    - Проверка: Реальный клиент вызывает каждый tool; ответы соответствуют сервисным результатам и схемам.
    - Выполнено: Добавлены `internal/mcpserver/read_tools.go`, `read_tools_test.go`. Реализованы SearchInput с фильтрами, SearchMatch/GroupView, get/tree/ready/validate DTO и handlers через mcp.AddTool с inferred schemas. Для рекурсивного NodeView добавлена явная JSON Schema с `$defs/node`. Реальный клиент проверил schemas, fuzzy search/group, get Markdown, tree depth, ready и validate; полный набор и vet прошли.

33. [x] **Реализовать изменяющие MCP tools**
    - Детали: Добавить create, update, move, set dependencies, complete, reopen, delete и restore через общий сервис без прямого доступа к хранилищу.
    - Проверка: End-to-end тест создаёт и изменяет сущность через MCP, затем проверяет Markdown и чтение через сервис.
    - Выполнено: Добавлены `internal/mcpserver/write_tools.go`, `write_tools_test.go`, Service.SetDependencies и JSON tags Version. Восемь tools используют только Service и возвращают MutationOutput/EntityView; update принимает expected_version, create регистрирует resource. Реальный stdio сценарий прошёл create/update/move/set dependencies/complete/reopen/delete/restore, проверил фактический Markdown и повторное service.Open чтение. Полный набор и vet прошли.

34. [x] **Реализовать `tasking_pick_work`**
    - Детали: Добавить JSON Schema для фильтров, основной результат, альтернативы, объяснение ранжирования и заблокированных кандидатов с блокирующими зависимостями.
    - Проверка: MCP-тесты подтверждают детерминированный выбор, фильтры, пустой результат и отсутствие скрытого fuzzy-ранжирования.
    - Выполнено: Добавлены `internal/mcpserver/work.go`, `work_test.go`. Tool использует Service.PickWork и строгие PickWorkInput filters, возвращает EntityView selected/alternatives, WorkReason и BlockedWorkView. Никакого fuzzy входа или скрытого текстового ranking нет. Реальный клиент подтвердил priority/unblock reason, ancestor/kinds/limit, alternatives, DeepEqual повторного вызова, empty selected с blocked candidate и schemas. Полный набор и vet прошли.

35. [x] **Добавить структурированные ошибки и безопасное журналирование MCP**
    - Детали: Возвращать код, сообщение, ID и нарушенные правила. Зарезервировать stdout для JSON-RPC; направлять журналы в stderr или файл.
    - Проверка: Тесты ошибок валидации и записи подтверждают структуру ответа и отсутствие посторонних байтов в stdout.
    - Выполнено: Добавлены `internal/mcpserver/errors.go`, `errors_test.go`; все tools зарегистрированы через общий generic addTool wrapper. ErrorOutput содержит code/message/entity_id/violations, Content и StructuredContent JSON; классифицируются not_found/cycle/invalid dependency/conflict/blocked/parent/project. SDK slog направлен в os.Stderr. Реальный клиент проверил ошибки get/update/dependencies/create и успешный validate после них, подтвердив целостность stdout JSON-RPC. Полный набор и vet прошли.

36. [x] **Проверить совместную работу MCP и TUI**
    - Детали: Запустить оба интерфейса на одном проекте, выполнить изменения через MCP и наблюдать обновление TUI; проверить блокировки и конфликты.
    - Проверка: Рекомендация и изменения MCP видны в TUI; конкурентные тесты и полный MCP stdio-сценарий проходят.
    - Выполнено: Добавлен `internal/mcpserver/integration_test.go`. Реальный TUI event loop на SimulationScreen и MCP stdio-процесс работали на одном root: pick_work выбрал task, MCP update появился в Service/Details через watcher, 5 MCP и 5 независимых service updates выполнились параллельно без повреждений, LoadProject и validate подтвердили валидность. Чтение Details в тесте выполнено через QueueUpdateDraw; race integration, полный набор и vet прошли.

## Этап 5. ACP

37. [x] **Реализовать конфигурацию и запуск ACP-агентов**
    - Детали: Подключить совместимый `coder/acp-go-sdk`. Добавить пользовательскую и проектную конфигурацию по имени агента, команду, аргументы, cwd, env и жизненный цикл процесса.
    - Проверка: Тестовый агент запускается, инициализируется и завершается без оставшихся процессов; проектные настройки переопределяют пользовательские.
    - Выполнено: Зафиксирован coder/acp-go-sdk v0.20.0. Добавлены AgentConfig/AgentsFromConfig, base Handler, Start/Close процесса и тестовый ACP agent. Поддержаны command/args/cwd/env с `${VAR}`, permission flags и ClientSideConnection.Initialize. Close закрывает stdin, ждёт и kill-ит зависший процесс, идемпотентен. Тест user→project override, env expansion, initialize AgentInfo, WorkingDir и ProcessState.Exited прошёл вместе с полным набором и vet.

38. [x] **Реализовать ACP-сессии и обмен сообщениями**
    - Детали: Добавить initialize, new session, prompt, cancel, обработку ответов, ошибок протокола и повторное подключение.
    - Проверка: Protocol integration-тесты покрывают успешный prompt, cancel, disconnect и повторное подключение.
    - Выполнено: Добавлены `internal/acpclient/session.go`, `session_test.go`; расширен тестовый агент. Реализованы Session/NewSession с cwd/McpServers, Prompt TextBlock, Cancel и Manager Connect/Reconnect/Close. Реальные ACP-кадры проверили streaming SessionNotification, `end_turn`, ожидание wait-prompt и `cancelled`, управляемый disconnect и новую успешную сессию после Reconnect. Полный набор и vet прошли.

39. [x] **Добавить ACP-экран с потоковым выводом в TUI**
    - Детали: Реализовать открытие проекта или сущности, ввод prompt, streaming messages и tool calls, отмену и закрытие сессии вне UI-потока.
    - Проверка: SimulationScreen-тесты проверяют потоковое обновление, отмену и отсутствие блокировки интерфейса.
    - Выполнено: Добавлены `internal/tui/agent.go`, `agent_test.go`, действие A. AgentScreen асинхронно открывает Manager/Session, принимает prompt, отображает agent/thought/tool updates и stop reasons, Ctrl-X cancel и Esc cleanup в фоне. Все append проходят UI queue. SimulationScreen fake-session тест проверил streaming, end_turn, wait/cancelled и Close; race test с сериализованным UI queue, полный набор и vet прошли.

40. [x] **Реализовать ACP permissions и ограничение рабочего каталога**
    - Детали: Добавить диалоги разрешений для чтения, записи и терминала, ограничить файловые операции корнем проекта и связывать отмену с выполняемыми операциями.
    - Проверка: Тесты покрывают разрешение, отказ, попытку выхода за корень и отмену во время операции.
    - Выполнено: Добавлены `internal/acpclient/security.go`, `security_test.go`, StartSecure и TUI authorizeAgent Modal. SecureHandler реализует read/write с line/limit, lexical+symlink root checks, allow/deny authorizer, RequestPermission и terminal create/output/wait/kill/release с bounded UTF-8 output. StartSecure advertises fs/terminal capabilities. Тесты allow, default deny, ../ escape, read/write, terminal output/exit, timeout cancellation и kill прошли; полный набор, race ACP/TUI и vet прошли.

41. [x] **Передать агенту контекст сущности и MCP `tasking`**
    - Детали: Включать описание, предков, непосредственных потомков и зависимости; полный проект добавлять явно. Настроить команду `tasking mcp --root` и выбор сущности через `tasking_pick_work`.
    - Проверка: Тестовый агент подбирает готовую сущность через MCP, получает правильный контекст и создаёт подзадачу через MCP.
    - Выполнено: Добавлены `internal/acpclient/context.go`, `context_test.go`; TUI передаёт TaskingMCPServers и contextPromptSession. EntityContext включает root-first предков, выбранную сущность, детей и зависимости; fullProject добавляет отсортированный проект. Тестовый агент через NewSession McpServers вызвал tasking_pick_work и tasking_create, создав Agent subtask у выбранной готовой задачи. Контекст и Markdown подтверждены; полный набор, race ACP/TUI и vet прошли.

42. [x] **Проверить устойчивость ACP-интеграции**
    - Детали: Обработать зависание, таймаут, неожиданный exit, отмену prompt и ошибки записи в процесс. Освобождать pipes, процессы и goroutines.
    - Проверка: End-to-end тесты отказов проходят под race detector; после сценариев не остаются процессы и заблокированные операции.
    - Выполнено: Добавлены `internal/acpclient/failure_test.go` и fault modes тестового агента. Проверены initialize deadline с cleanup, процесс игнорирующий stdin с принудительным kill после 2s, ProcessState reaping и Connection.Done, prompt deadline/cancelled и последующий успешный prompt на живой сессии. Disconnect/reconnect и write errors проверены ранее. Полный `go test -race ./internal/acpclient`, общий набор и vet прошли.

## Этап 6. Стабилизация и выпуск

43. [x] **Завершить обработку ошибок и миграций схемы**
    - Детали: Проверить некорректный YAML, неизвестные версии, конфликты записи, битые ссылки и миграции. Обеспечить понятные ошибки во всех режимах запуска.
    - Проверка: Тесты каждого класса ошибок проходят; сбой не оставляет частично записанные сущности.
    - Выполнено: Расширены `internal/storage/migration.go` и тесты: `MigrateFileAtomic` определяет schema из front matter, применяет зарегистрированные миграции и пишет через Version/atomic rename; `entitySchema` диагностирует повреждённые документы. Тест failed migration подтвердил байтовую неизменность. Ранее добавленные наборы покрывают malformed/duplicate/unknown schema YAML, conflicts, missing/cyclic links и CLI/MCP/ACP ошибки. Полный набор и vet прошли.

44. [x] **Проверить производительность и добавить benchmarks**
    - Детали: Сформировать репрезентативный большой проект, измерить загрузку, индексацию, обновление и fuzzy-поиск. Добавить benchmark для `sahilm/fuzzy` и `PickWork`.
    - Проверка: Результаты benchmarks зафиксированы в поле `Выполнено`; интерактивный поиск не блокирует UI-поток.
    - Выполнено: Добавлен `internal/service/benchmark_test.go` для 1000 задач и 200 Markdown-файлов. Linux/Xeon Gold 6240, benchtime=100ms: IndexBuild 25.11ms, IndexApply 25.61ms, FuzzySearch 2.08ms, PickWork 279.99ms, ProjectLoad 21.66ms. Fuzzy ввод остаётся в интерактивном диапазоне; более тяжёлый PickWork вызывается отдельно, а ACP/загрузка выполняются фоново. Benchmark завершился PASS.

45. [x] **Провести полную проверку конфигурации**
    - Детали: Проверить все слои, источники значений, проектные ACP-переопределения, сброс настроек, XDG state и отсутствие секретов в проектных файлах.
    - Проверка: Интеграционные тесты конфигурации проходят в изолированных XDG-каталогах и не зависят от настроек машины разработчика.
    - Выполнено: Добавлен внешний `internal/config/integration_test.go`: system → user → project ACP merge → CLI → session, source tracking, inherited scrollbars, args/allow_read, точечный reset agents.test.command с сохранением allow_read, XDG state path и отклонение api_token. Все XDG каталоги временные; полный набор и vet прошли.

46. [x] **Настроить CI и норматив тестового покрытия**
    - Детали: Добавить запуск тестов, race detector, vet, build и coverprofile. Настроить автоматический минимум 60% и отчёт покрытия с целевым уровнем около 80%.
    - Проверка: CI проходит на полном наборе; контрольная проверка порога падает при покрытии ниже 60%; coverage-артефакты не попадают в Git.
    - Выполнено: Добавлены `.github/workflows/ci.yml` и `scripts/check-coverage.sh`. GitHub Actions использует Go из `go.mod`, запускает test/race/vet/build/coverage, проверяет минимум 60% и публикует `coverage.out` как CI-артефакт. Фактическое суммарное покрытие 74,0%; обычный порог прошёл, контрольный `COVERAGE_MIN=100` ожидаемо завершился кодом 1. Полные test/race/vet/build прошли; coverage.out и бинарник исключены через `.gitignore`.

47. [x] **Обновить пользовательскую и разработческую документацию**
    - Детали: Актуализировать README, формат хранилища, команды, горячие клавиши, настройки, MCP resources/tools, `tasking_pick_work`, ACP-конфигурацию и AGENTS.md при изменении workflow.
    - Проверка: Все документированные команды и примеры конфигурации проверены на фактической сборке; `PLAN.md` и `TASKS.md` соответствуют реализации.
    - Выполнено: Полностью обновлён английский `README.md`: сборка и CLI, модель и состояния, Markdown/YAML-формат, клавиши, XDG/project settings, MCP resources/tools и PickWork, ACP YAML/permissions, разработка и CI. В `AGENTS.md` добавлены `scripts/check-coverage.sh`, `COVERAGE_MIN` и описание GitHub Actions. На собранном бинарнике проверены version/init/doctor; примеры README Markdown, project YAML, MCP JSON, ACP и key overrides успешно разобраны и применены штатными пакетами. Полные `go test ./...` и `go vet ./...` прошли; архитектура не менялась, поэтому `PLAN.md` остаётся актуальным.

48. [x] **Настроить воспроизводимые релизные сборки**
    - Детали: Добавить версионирование, сборку бинарных файлов для согласованных платформ, контрольные суммы и публикацию лицензии в артефактах.
    - Проверка: Сборки создаются из чистого рабочего дерева; `tasking version` содержит правильную версию, контрольные суммы совпадают.
    - Выполнено: Добавлен исполняемый `scripts/release.sh`: обязательная чистота Git-дерева, CGO_ENABLED=0, trimpath, отключённые VCS/build ID, версия через `-X main.version`, платформы linux/darwin/windows на amd64/arm64, LICENSE и SHA256SUMS; поддержаны PLATFORMS/DIST_DIR. README и AGENTS описывают выпуск и проверку. В чистом временном Git-репозитории выполнены две независимые полные сборки 6 бинарников; SHA256SUMS совпали побайтно, `sha256sum -c` подтвердил все 7 файлов, linux/amd64 вывел `tasking v0.1.0-test (storage schema 1)`. Защита от грязного дерева проверена кодом отказа 1.

49. [x] **Выполнить итоговый сквозной сценарий и проверки выпуска**
    - Детали: Пройти сценарий: инициализация Git-проекта → проектное переопределение настройки → иерархия → зависимости → fuzzy-поиск → MCP `tasking_pick_work` → завершение блокеров → удаление и восстановление → операции MCP → ACP-агент.
    - Проверка: Успешно выполнены `go test ./...`, `go test -race ./...`, coverprofile с порогом не ниже 60%, `go vet ./...`, `go build ./cmd/tasking`; все критерии раздела «Цель» подтверждены.
    - Выполнено: Добавлен `cmd/tasking/release_test.go` с единым сценарием на одном Git-проекте: CLI init, user→project theme override, Epic→Story→Task/Bug, зависимости и blocked→ready, fuzzy, реальный MCP stdio pick_work/complete/delete/restore/update/get/validate, сохранение Markdown при удалении и внешний ACP-агент, выбравший готовую задачу и создавший подзадачу через MCP; финальный doctor подтвердил 6 валидных сущностей. Тест прошёл отдельно и в общем/race-наборе. Успешно выполнены `go test ./...`, `go test -race ./...`, atomic coverprofile, `scripts/check-coverage.sh`, `go vet ./...` и `go build ./cmd/tasking`; итоговое покрытие 74,0% при минимуме 60%. Все интерфейсы используют общий сервис, мягкое удаление и версионируемое Markdown-хранилище; критерии цели подтверждены.
