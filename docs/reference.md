# Справочник функций и структур данных

Сигнатуры Go ниже задают имена и типы параметров, получателей и возвращаемых значений. Следующая колонка объясняет назначение. `error == nil` означает успех; HTTP-обработчики пишут ответ в `w` и не возвращают значение. Частные функции включены; анонимные обработчики описаны через контракт владельца и HTTP API. Исторические текстовые исходники не входят в действующее API.

## Серверная часть Go

### `cmd/internal/bootstrap/bootstrap.go`

Runtime объединяет проверенную конфигурацию, манифест и реестр скомпилированных компонентов.

```go
type Runtime struct {
	Config   settings.Config
	Manifest *platform.Manifest
	Registry registry.Registry
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func Load(configPath, manifestPath string) (*Runtime, error)` | Load собирает зависимости по configPath; непустой manifestPath переопределяет путь из конфигурации. Ничего не создаёт на диске; возвращает готовую сборку либо ошибку конфигурации/манифеста. |
| `func (r *Runtime) Prepare() error` | Prepare создаёт рабочие каталоги и начальные данные; отключённый inventory не инициализируется. |

### `cmd/mpctl/main.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func main()` | main передаёт аргументы в run и завершает процесс с кодом 1 при ошибке. |
| `func run(args []string, out io.Writer) error` | run выполняет validate из args и пишет результат в out; возвращает ошибку команды/валидации. |

### `cmd/server/main.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func main()` | main читает флаги, запускает сервер и завершает процесс при ошибке запуска или работы. |
| `func run(configPath, manifestPath, address string) error` | run загружает configPath/manifestPath, регистрирует маршруты и обслуживает address до SIGINT/SIGTERM. Пустые manifestPath/address сохраняют значения конфигурации; возвращает ошибку запуска или остановки. |

### `cmd/worker/main.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func main()` | main загружает флаги конфигурации и выполняет задачи до сигнала остановки; ошибка даёт ненулевой код выхода. |
| `func run(configPath, manifestPath string) error` | run собирает configPath/manifestPath, готовит каталоги и ожидает задачи или SIGINT/SIGTERM. |

### `internal/core/entities/scheme.go`

TreeData представляет дерево меню как словарь папок и списков подписей.

```go
type TreeData map[string]interface{}
```

Scheme хранит узлы Nodes, связи Links и счётчики NextEntityID/NextLinkNo прежнего редактора.

```go
type Scheme struct {
	Nodes        []interface{} `json:"nodes"`
	Links        []interface{} `json:"links"`
	NextEntityID int           `json:"nextEntityId"`
	NextLinkNo   int           `json:"nextLinkNo"`
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewDefaultScheme() Scheme` | NewDefaultScheme создаёт и возвращает пустую схему с начальными счётчиками; параметров нет. |
| `func NormalizeScheme(raw map[string]interface{}) Scheme` | NormalizeScheme нормализует raw и возвращает схему; некорректные поля заменяются значениями по умолчанию. |
| `func parseJSONInt(v interface{}) (int, bool)` | parseJSONInt преобразует v в целое; возвращает число и признак успешного преобразования. |

### `internal/core/platform/http.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewMux(m *Manifest) *http.ServeMux` | NewMux создаёт маршруты здоровья и метаданных включённых модулей; прикладные маршруты добавляет cmd. |
| `func GetOnly(w http.ResponseWriter, r *http.Request) bool` | GetOnly разрешает только GET, иначе отправляет 405 с заголовком Allow и возвращает false. |
| `func Static(root string, m *Manifest) http.Handler` | Static обслуживает только обычные файлы root, без листинга, символьных ссылок и скрытых файлов. Внешние URL оболочки остаются прежними; расширения доступны только при наличии включённого владельца в m. |

### `internal/core/platform/legacy/helpers.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func writeJSON(w http.ResponseWriter, status int, payload interface{})` | writeJSON записывает payload как JSON в w со статусом status; при ошибке кодирования отправляет 500, значения не возвращает. |

### `internal/core/platform/legacy/scheme.go`

SchemeStore задаёт загрузку Load() → схема, ошибка и сохранение Save(схема) → ошибка.

```go
type SchemeStore interface {
	Load() (entities.Scheme, error)
	Save(entities.Scheme) error
}
```

SchemeHandler связывает хранилище схемы с ограничением размера HTTP-запроса.

```go
type SchemeHandler struct {
	store        SchemeStore
	maxBodyBytes int64
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewSchemeHandler(store SchemeStore, maxBodyBytes int64) *SchemeHandler` | NewSchemeHandler возвращает обработчик схемы с хранилищем store и лимитом maxBodyBytes; неположительный лимит заменяется на 1 МиБ. |
| `func (h *SchemeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)` | ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405. |
| `func (h *SchemeHandler) handleGet(w http.ResponseWriter)` | handleGet записывает текущую схему в w, при отсутствии файла — пустую схему; значения не возвращает. |
| `func (h *SchemeHandler) handlePost(w http.ResponseWriter, r *http.Request)` | handlePost проверяет JSON запроса r, сохраняет схему и пишет статус в w; значения не возвращает. |

### `internal/core/platform/legacy/tree.go`

TreeReader задаёт чтение дерева: Load() → дерево, ошибка.

```go
type TreeReader interface {
	Load() (entities.TreeData, error)
}
```

TreeHandler содержит источник дерева для HTTP-обработчика.

```go
type TreeHandler struct {
	treeReader TreeReader
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewTreeHandler(treeReader TreeReader) *TreeHandler` | NewTreeHandler возвращает HTTP-обработчик меню с источником treeReader. |
| `func (h *TreeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)` | ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405. |

### `internal/core/platform/manifest.go`

Manifest содержит версию формата и декларации модулей в порядке файла.

```go
type Manifest struct {
	Version int      `yaml:"version"`
	Modules []Module `yaml:"modules"`
}
```

Module задаёт стабильный ID, состояние, ресурс интерфейса, компоненты и обязательные зависимости.

```go
type Module struct {
	ID       string   `yaml:"id" json:"id"`
	Enabled  bool     `yaml:"enabled" json:"-"`
	Frontend string   `yaml:"frontend,omitempty" json:"frontend,omitempty"`
	Backend  Backend  `yaml:"backend,omitempty" json:"-"`
	Requires []string `yaml:"requires" json:"-"`
}
```

Backend содержит идентификаторы скомпилированных компонентов server и worker.

```go
type Backend struct {
	Server string `yaml:"server,omitempty"`
	Worker string `yaml:"worker,omitempty"`
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func Load(filename string) (*Manifest, error)` | Load читает YAML по filename; возвращает проверенный манифест или ошибку чтения/валидации. |
| `func (m *Manifest) Validate() error` | Validate проверяет ID, зависимости всех деклараций, циклы и включённость обязательных модулей. Возвращает первую диагностированную ошибку, nil означает корректный граф. |
| `func (m *Manifest) Enabled() []Module` | Enabled возвращает только включённые модули в порядке зависимостей перед потребителями. Вызывается после Validate; результат не изменяет исходный манифест. |
| `func (m *Manifest) CheckFrontend(frontendRoot string) error` | CheckFrontend проверяет наличие точек входа включённых модулей относительно frontendRoot. |

### `internal/core/registry/registry.go`

HTTPComponent содержит владельца и функцию регистрации маршрутов на переданном mux.

```go
type HTTPComponent struct {
	ModuleID string
	Register func(*http.ServeMux)
}
```

Job содержит владельца и фоновую задачу, завершающуюся при отмене контекста.

```go
type Job struct {
	ModuleID string
	Run      func(context.Context) error
}
```

Registry хранит идентификаторы HTTP-компонентов и задач; заполняется только в cmd.

```go
type Registry struct {
	HTTP map[string]HTTPComponent
	Jobs map[string]Job
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func (r Registry) Validate(m *platform.Manifest) error` | Validate проверяет привязки всех объявленных компонентов к владельцам и функциям реализации. m должен пройти platform.Validate; неизвестный компонент возвращается как понятная ошибка запуска. |
| `func (r Registry) RegisterHTTP(m *platform.Manifest, mux *http.ServeMux)` | RegisterHTTP добавляет маршруты только включённых модулей в mux после успешного Validate. |
| `func (r Registry) Run(ctx context.Context, m *platform.Manifest) error` | Run запускает задачи включённых модулей параллельно; при ошибке отменяет остальные и ожидает завершения. Возвращает первую ошибку задачи либо nil после штатной отмены родительского ctx. |

### `internal/core/settings/config.go`

Paths задаёт отдельные корни изменяемых данных, кеша, временных файлов и журналов.

```go
type Paths struct {
	Data  string `yaml:"data"`
	Cache string `yaml:"cache"`
	Tmp   string `yaml:"tmp"`
	Logs  string `yaml:"logs"`
}
```

Config содержит адрес HTTP, пути манифеста, фронтенда, исходных данных и рабочих каталогов.

```go
type Config struct {
	Address      string `yaml:"address"`
	Manifest     string `yaml:"manifest"`
	FrontendRoot string `yaml:"frontend_root"`
	SeedRoot     string `yaml:"seed_root"`
	Paths        Paths  `yaml:"paths"`
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func ReadYAML(filename string, out any) error` | ReadYAML декодирует единственный документ filename в out; неизвестные поля и лишние документы запрещены. |
| `func Load(filename string) (Config, error)` | Load читает filename, разрешая относительные пути от каталога конфигурации; возвращает настройки или ошибку. |
| `func contains(parent, target string) bool` | contains сообщает, находится ли target внутри parent (включая сам parent). |
| `func resolvePath(filename string) (string, error)` | resolvePath раскрывает символические ссылки существующей части filename, сохраняя ещё не созданный хвост. |

### `internal/infrastructure/filestore/json.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func ReadJSON(path string, out interface{}) error` | ReadJSON читает JSON из path в out; поддерживает BOM и возвращает ошибку чтения или декодирования. |
| `func WriteJSON(path string, payload interface{}) error` | WriteJSON атомарно заменяет path сериализованным payload; возвращает ошибку, сохраняя прежний файл. |

### `internal/infrastructure/filestore/paths.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func Prepare(c settings.Config) error` | Prepare создаёт приватные рабочие каталоги c и копирует начальные файлы без перезаписи существующих данных. При пустом SeedRoot создаются только каталоги; ошибка останавливает запуск до открытия HTTP-порта. |
| `func Seed(source, destination string) error` | Seed копирует source в destination с правами 0600 только при отсутствии назначения. Существующий файл сохраняется побайтно; отсутствие источника и ошибки ввода-вывода возвращаются вызывающему коду. |

### `internal/infrastructure/filestore/scheme_repo.go`

SchemeRepository загружает и атомарно сохраняет прежнюю схему в файле path.

```go
type SchemeRepository struct {
	path string
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewSchemeRepository(path string) *SchemeRepository` | NewSchemeRepository возвращает файловый репозиторий схемы по path без чтения файла. |
| `func (r *SchemeRepository) Load() (entities.Scheme, error)` | Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет. |
| `func (r *SchemeRepository) Save(scheme entities.Scheme) error` | Save атомарно сохраняет scheme в файле репозитория; возвращает ошибку записи либо nil. |

### `internal/infrastructure/filestore/tree_repo.go`

TreeRepository читает дерево навигации из JSON-файла path.

```go
type TreeRepository struct {
	path string
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewTreeRepository(path string) *TreeRepository` | NewTreeRepository возвращает файловый репозиторий меню по path без чтения файла. |
| `func (r *TreeRepository) Load() (entities.TreeData, error)` | Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет. |

### `internal/modules/inventory/discovery/facts_collector.go`

SSHAuth содержит имя Login, пароль Password и путь к ключу Key для SSH.

```go
type SSHAuth struct {
	Login    string
	Password string
	Key      string
}
```

FactsCollector задаёт контракт сбора фактов: контекст, IP, SSHAuth → текст, путь журнала, ошибка.

```go
type FactsCollector interface {
	CollectFacts(ctx context.Context, ip string, auth SSHAuth) (facts string, logFile string, err error)
}
```

SSHFactsCollector хранит порт, таймаут, каталог журналов, файл доверенных ключей и источник времени.

```go
type SSHFactsCollector struct {
	port       int
	timeout    time.Duration
	logDir     string
	knownHosts string
	now        func() time.Time
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewSSHFactsCollector(port int, timeout time.Duration, logDir, knownHosts string) *SSHFactsCollector` | NewSSHFactsCollector возвращает SSH-сборщик с port, timeout, каталогом logDir и доверенными ключами knownHosts; сеть не открывает. |
| `func (c *SSHFactsCollector) CollectFacts(ctx context.Context, ip string, auth SSHAuth) (string, string, error)` | CollectFacts получает факты хоста ip с auth в контексте ctx; возвращает текст, путь журнала и ошибку. |
| `func (c *SSHFactsCollector) buildSSHClientConfig(auth SSHAuth) (*ssh.ClientConfig, error)` | buildSSHClientConfig строит SSH-конфигурацию по auth и доверенным ключам; возвращает конфигурацию либо ошибку. |
| `func (c *SSHFactsCollector) dialSSH(ctx context.Context, address string, config *ssh.ClientConfig) (*ssh.Client, error)` | dialSSH подключается к address с config и ограничениями ctx; возвращает SSH-клиент либо ошибку. |
| `func (c *SSHFactsCollector) openLog() (string, *log.Logger, func(), error)` | openLog создаёт журнал; возвращает его путь, логгер, функцию закрытия и ошибку; параметров нет. |
| `func loadPrivateKeySigner(path string) (ssh.Signer, error)` | loadPrivateKeySigner читает закрытый ключ из path; возвращает SSH-подписант либо ошибку. |

### `internal/modules/inventory/handlers/discovery.go`

DiscoveryFactsCollector задаёт используемый обработчиком контракт CollectFacts(ctx, ip, auth) → факты, журнал, ошибка.

```go
type DiscoveryFactsCollector interface {
	CollectFacts(ctx context.Context, ip string, auth discovery.SSHAuth) (facts string, logFile string, err error)
}
```

DiscoveryHandler хранит зависимости сбора фактов, лимит тела и таймаут запроса.

```go
type DiscoveryHandler struct {
	collector    DiscoveryFactsCollector
	hostsReader  DiscoveryHostsReader
	maxBodyBytes int64
	timeout      time.Duration
}
```

discoveryFactsRequest содержит IP хоста из входящего JSON-запроса.

```go
type discoveryFactsRequest struct {
	IP string `json:"ip"`
}
```

discoveryFactsResponse содержит IP, текст Facts и путь LogFile успешного сбора.

```go
type discoveryFactsResponse struct {
	IP      string `json:"ip"`
	Facts   string `json:"facts"`
	LogFile string `json:"logFile"`
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewDiscoveryHandler( collector DiscoveryFactsCollector, hostsReader DiscoveryHostsReader, maxBodyBytes int64, timeout time.Duration, ) *DiscoveryHandler` | NewDiscoveryHandler возвращает обработчик сбора фактов с collector, hostsReader, лимитом maxBodyBytes и таймаутом timeout. |
| `func (h *DiscoveryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)` | ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405. |
| `func (h *DiscoveryHandler) findHostByIP(ip string) (*model.DiscoveryHost, error)` | findHostByIP ищет точное совпадение ip в файловом списке; возвращает хост с учётными данными либо ошибку. |

### `internal/modules/inventory/handlers/discovery_hosts.go`

DiscoveryHostsReader задаёт чтение списка хостов: Load() → хосты, ошибка.

```go
type DiscoveryHostsReader interface {
	Load() ([]model.DiscoveryHost, error)
}
```

DiscoveryHostsHandler хранит источник списка хостов для публичного HTTP-ответа.

```go
type DiscoveryHostsHandler struct {
	reader DiscoveryHostsReader
}
```

discoveryHostPublic содержит только ID, FQDN, IP и Status без учётных данных.

```go
type discoveryHostPublic struct {
	ID     int    `json:"id"`
	FQDN   string `json:"fqdn"`
	IP     string `json:"ip"`
	Status string `json:"status"`
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewDiscoveryHostsHandler(reader DiscoveryHostsReader) *DiscoveryHostsHandler` | NewDiscoveryHostsHandler возвращает обработчик публичного списка хостов с источником reader. |
| `func (h *DiscoveryHostsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)` | ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405. |

### `internal/modules/inventory/handlers/helpers.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func writeJSON(w http.ResponseWriter, status int, payload interface{})` | writeJSON записывает payload как JSON в w со статусом status; при ошибке кодирования отправляет 500, значения не возвращает. |

### `internal/modules/inventory/hosts_repo.go`

DiscoveryHostsRepository читает список хостов из приватного JSON-файла path.

```go
type DiscoveryHostsRepository struct {
	path string
}
```

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func NewDiscoveryHostsRepository(path string) *DiscoveryHostsRepository` | NewDiscoveryHostsRepository возвращает файловый репозиторий хостов по path без чтения файла. |
| `func (r *DiscoveryHostsRepository) Load() ([]model.DiscoveryHost, error)` | Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет. |

### `internal/modules/inventory/model/discovery.go`

DiscoveryHost хранит стабильный ID хоста, FQDN, IP, статус и локальные учётные данные SSH; секреты не входят в публичный ответ.

```go
type DiscoveryHost struct {
	ID       int    `json:"id"`
	FQDN     string `json:"fqdn"`
	IP       string `json:"ip"`
	Status   string `json:"status"`
	Login    string `json:"login"`
	Key      string `json:"key"`
	Password string `json:"password"`
}
```

### `internal/modules/inventory/module.go`

| Сигнатура: параметры → результат | Назначение |
| --- | --- |
| `func Prepare(c settings.Config) error` | Prepare создаёт каталог стабильного ID inventory и переносит начальные данные без перезаписи. |
| `func RegisterHTTP(c settings.Config) func(*http.ServeMux)` | RegisterHTTP возвращает функцию регистрации статуса и прежних маршрутов Discovery с путями из c. Создание обработчиков отложено до вызова функции реестром для включённого модуля. |
| `func Heartbeat(ctx context.Context) error` | Heartbeat выполняет демонстрационный такт раз в минуту до отмены ctx; возвращает nil при остановке. Задача не читает прикладные данные и не выполняет SSH-запросы. |

## Клиентские функции JavaScript

`void` означает отсутствие полезного возвращаемого значения. DOM-функции меняют переданные контейнеры либо состояние своего инструмента; сетевые функции используют тот же origin. Имена параметров приведены в сигнатурах, семантика и результат — в соседних колонках.

### `frontend/modules/core/entities/scheme_editor/data.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `isValidSchemeData(parsed)` | parsed — декодированная схема; проверяет объект и массивы nodes/links. | `boolean` |
| `mergeSchemeData(target, source)` | target — изменяемая схема, source — загруженная; сохраняет ссылки на массивы. | `void` |
| `loadSchemeDataFromServer()` | Параметров нет; загружает текущую схему в window.schemeData. | `Promise<void>` |

### `frontend/modules/core/entities/scheme_editor/index.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `saveSchemeData()` | Параметров нет; сохраняет изменённую схему, последовательно обрабатывая отложенные изменения. | `Promise<void>` |
| `requestSchemeSave()` | Параметров нет; помечает схему изменённой и планирует сохранение через 120 мс. | `void` |
| `toWorld(x, y)` | x/y — экранные координаты; применяет обратное преобразование камеры. | `{x:number,y:number}` |
| `toScreen(x, y)` | x/y — мировые координаты; применяет преобразование камеры. | `{x:number,y:number}` |
| `clampScale(v)` | v — масштаб; ограничивает диапазоном MIN_SCALE..MAX_SCALE. | `number` |
| `resize()` | Параметров нет; подгоняет canvas под окно и панель свойств. | `void` |
| `setActiveToolButton(tool)` | tool — ID инструмента; выделяет кнопку панели. | `void` |
| `setTool(tool)` | tool — ID инструмента; обновляет состояние и активную кнопку. | `void` |
| `initToolPanel()` | Параметров нет; регистрирует обработчики кнопок панели. | `void` |
| `openHelp()` | Параметров нет; показывает справку. | `void` |
| `closeHelp()` | Параметров нет; закрывает справку. | `void` |
| `setSelectedNode(node)` | node — узел либо null; обновляет выбор и свойства. | `void` |
| `renderProperties()` | Параметров нет; отображает свойства выбранного узла. | `void` |
| `escapeHtml(v)` | v — значение; экранирует для безопасного включения в HTML. | `string` |
| `clearPropsError()` | Параметров нет; очищает ошибку панели свойств. | `void` |
| `setPropsError(msg)` | msg — сообщение ошибки панели свойств. | `void` |
| `makeDotPattern()` | Параметров нет; строит повторяемый фон точечной сетки. | `CanvasPattern или null` |
| `drawBackgroundDots()` | Параметров нет; рисует сетку с учётом камеры. | `void` |
| `hitNode(x, y)` | x/y — мировые координаты; находит верхний узел под указателем. | `Node или null` |
| `center(n)` | n — прямоугольный узел; вычисляет центр. | `{x:number,y:number}` |
| `calcNodeHeight(n)` | n — узел; вычисляет высоту по полям и транзитивным ссылкам. | `number` |
| `intersection(rect, target)` | rect — прямоугольник, target — точка; находит пересечение направления с границей. | `{x:number,y:number}` |
| `distPointToSegment(px, py, x1, y1, x2, y2)` | px/py — точка, x1/y1 и x2/y2 — концы отрезка; считает расстояние. | `number` |
| `drawCrowFoot(x, y, angle)` | x/y — точка, angle — угол; рисует обозначение кратности «много». | `void` |
| `drawOne(x, y, angle)` | x/y — точка, angle — угол; рисует обозначение «один». | `void` |
| `drawZero(x, y)` | x/y — точка; рисует обозначение «ноль». | `void` |
| `drawCardinality(type, x, y, angle)` | type — кратность, x/y — точка, angle — угол; выбирает обозначение. | `void` |
| `buildAdjacency()` | Параметров нет; строит ориентированный граф по текущим связям. | `Map<ID, Set<ID>>` |
| `collectReachable(adj, startId)` | adj — граф, startId — начальный ID; обходит достижимые узлы. | `Set<ID>` |
| `updateRefsCache()` | Параметров нет; пересчитывает кеш транзитивных ссылок состояния. | `void` |
| `ensureEntityIds()` | Параметров нет; восстанавливает ID узлов и счётчик nextEntityId. | `boolean: были ли изменения` |
| `ensureLinkNumbers()` | Параметров нет; восстанавливает номера связей и nextLinkNo. | `boolean: были ли изменения` |
| `hitReference(x, y)` | x/y — мировые координаты; ищет подпись ссылки внутри узла. | `{nodeId,targetTitle} или null` |
| `findNodeByTitle(title)` | title — подпись; ищет узел по нормализованному названию. | `Node или null` |
| `findFirstLinkIdOnPath(fromId, toId)` | fromId/toId — ID узлов; ищет первую связь на ориентированном пути. | `ID или null` |
| `findPathLinkIds(fromId, toId)` | fromId/toId — ID узлов; ищет путь обходом в ширину. | `ID[], пустой массив при отсутствии` |
| `findLinkIdFromNodeToTitle(fromNode, title)` | fromNode — исходный узел, title — подпись цели; ищет прямую или первую транзитивную связь. | `ID или null` |
| `normalizeTitle(v)` | v — заголовок; обрезает пробелы и приводит к нижнему регистру. | `string` |
| `getLinkLabel(link)` | link — связь; строит подпись из заголовков её концов. | `string` |
| `normalizeLabel(v)` | v/label — произвольная подпись; нормализует пробелы, регистр и обозначение стрелки. | `string` |
| `findLinkById(id)` | id — ID связи; ищет в текущем состоянии. | `Link или null` |
| `findLinkByTitles(fromTitle, toTitle)` | fromTitle/toTitle — подписи узлов; находит ориентированную связь. | `Link или null` |
| `findLinkByLabel(label)` | label — строка вида «источник -> цель»; ищет связь. | `Link или null` |
| `selectLink(link)` | link — связь либо null; заменяет набор выделения. | `void` |
| `clearLinkSelection()` | Параметров нет; очищает выделенные связи. | `void` |
| `selectLinkIds(ids)` | ids — массив ID; заменяет набор выделения. | `void` |
| `handleExternalLinkSelect(data)` | data — сообщение выбора по id, from/to или label; применяет поддерживаемое действие. | `void` |
| `isMessageFromParent(e)` | e — MessageEvent; проверяет источник родительского окна. | `boolean` |
| `linkEndpoints(link)` | link — связь; вычисляет точки на границах и направления. | `{a,b,p1,p2,startDir,endDir} или null` |
| `hitLink(x, y)` | x/y — мировые координаты; ищет верхнюю связь с допуском по масштабу. | `Link или null` |
| `roundRectPath(ctx, x, y, w, h, r)` | ctx — контекст canvas, x/y/w/h — прямоугольник, r — радиус; строит скруглённый путь. | `void` |
| `roundTopRectPath(ctx, x, y, w, h, r)` | ctx — контекст canvas, x/y/w/h — прямоугольник, r — радиус; скругляет верхние углы. | `void` |
| `drawNode(n)` | n — узел; рисует карточку, поля, ссылки и выделение. | `void` |
| `drawLink(l)` | l — связь; рисует линию, кратности и номер. | `void` |
| `startEditorDrag(e)` | e — MouseEvent; начинает перенос окна редактора сущности. | `void` |
| `onEditorDrag(e)` | e — MouseEvent; переносит окно редактора при активном перетаскивании. | `void` |
| `stopEditorDrag()` | Параметров нет; завершает перенос окна. | `void` |
| `openEntityEditor(node)` | node — узел; заполняет и показывает редактор. | `void` |
| `closeEntityEditor()` | Параметров нет; скрывает редактор и очищает выбор редактирования. | `void` |
| `applyEntityEditor()` | Параметров нет; проверяет поля формы, применяет изменения и планирует сохранение. | `void` |
| `stringifyFields(fields)` | fields — массив полей; сериализует построчно name:type [meta]. | `string` |
| `parseFieldsText(text)` | text — строки полей; проверяет формат и добавляет поле id при пустом списке. | `{ok:true,fields} либо {ok:false,error}` |
| `editSingleField(node, index)` | node — узел, index — индекс поля; редактирует через диалог и планирует сохранение. | `void` |
| `loop()` | Параметров нет; рисует очередной кадр и планирует requestAnimationFrame. | `void` |

### `frontend/modules/extensions/inventory/discovery/discovery.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `renderPlaceholder(message)` | message — текст; показывает строку состояния таблицы хостов. | `void` |
| `createTextCell(value)` | value — значение; создаёт безопасную текстовую ячейку. | `HTMLTableCellElement` |
| `createStatusCell(status, ip)` | status — статус, ip — адрес; создаёт ячейку и кнопку фактов. | `HTMLTableCellElement` |
| `createHostRow(host)` | host — публичная модель хоста; создаёт строку таблицы. | `HTMLTableRowElement` |
| `isHostList(payload)` | payload — JSON-ответ; проверяет массив объектов. | `boolean` |
| `requestHosts()` | Параметров нет; загружает публичный список хостов. | `Promise<PublicHost[]>; отклоняется при ошибке` |
| `renderHosts(hosts)` | hosts — массив публичных хостов; обновляет таблицу. | `void` |
| `setButtonLoading(button, isLoading)` | button — DOM-кнопка, isLoading — состояние запроса; меняет подпись и доступность. | `void` |
| `showFacts(ip, payload)` | ip — адрес, payload — ответ фактов; обновляет панель результата. | `void` |
| `showError(ip, errorMessage)` | ip — адрес, errorMessage — текст ошибки; обновляет панель результата. | `void` |
| `requestFacts(ip)` | ip — адрес из списка; отправляет запрос сбора фактов. | `Promise<{ip,facts,logFile}>; отклоняется при ошибке` |
| `loadHosts()` | Параметров нет; показывает загрузку, затем список или ошибку. | `Promise<void>` |

### `frontend/modules/extensions/inventory/status.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `checkStatus()` | Параметров нет; запрашивает статус inventory и обновляет DOM, управляет состоянием кнопки. | `Promise<void>` |

### `frontend/shared/platform.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `navigation(data, modules)` | data — исходное дерево, modules — включённые модули; строит копию с модульными пунктами. | `TreeData` |
| `visible(label)` | label — подпись; проверяет видимость с учётом включённого inventory. | `boolean` |
| `copy(value)` | value — ветвь меню; копирует объекты/массивы с фильтрацией модульных пунктов. | `ветвь TreeData` |
| `entry(label, modules)` | label — подпись, modules — метаданные; находит URL точки входа. | `string, пустая строка при отсутствии` |

### `frontend/shell/app/contentRouter.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `renderDefault(contentRoot)` | contentRoot — DOM-контейнер; показывает исходную приветственную карточку. | `void` |
| `renderTextContent(contentRoot, { label, path })` | contentRoot — контейнер; label/path — подпись и путь узла; выводит их как текст. | `void` |
| `renderEmbeddedTool(contentRoot, { title, src, frameTitle })` | contentRoot — контейнер; title/src/frameTitle — подписи и URL iframe. | `void` |
| `normalizeLabel(label)` | label — подпись; обрезает пробелы и приводит к нижнему регистру. | `string` |
| `createContentRouter(contentRoot, modules = [])` | contentRoot — контейнер, modules — метаданные расширений; создаёт маршрутизатор содержимого. | `{showNode(node): void}` |
| `showNode(node)` | node — {label,path}; выбирает прежний инструмент, модульный iframe или текстовую карточку. | `void` |

### `frontend/shell/app/main.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `bootstrap()` | Запускает загрузку метаданных, меню и связывает дерево с маршрутизатором; параметров нет. | `Promise<void>` |

### `frontend/shell/app/treeData.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `isTreeObject(value)` | value — ответ API меню; проверяет непустой объект без массива. | `boolean` |
| `loadTreeData()` | Параметров нет; загружает /api/tree либо возвращает встроенное дерево. | `Promise<TreeData>` |

### `frontend/shell/app/treeView.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `createFileNode(label, path)` | label — подпись, path — массив сегментов; создаёт лист навигации. | `HTMLLIElement` |
| `createFolderNode(label, path)` | label — подпись, path — массив сегментов; создаёт свёрнутую папку. | `{li: HTMLLIElement, ul: HTMLUListElement}` |
| `buildTree(data, parentElement, path = [])` | data — дерево, parentElement/parent — DOM-родитель, path — путь; рекурсивно строит узлы. | `void` |
| `setSelectedFile(treeContainer, fileElement)` | treeContainer — дерево, fileElement — выбранный лист; обновляет выделение. | `void` |
| `toggleFolder(folderElement)` | folderElement — DOM-папка; переключает раскрытие. | `void` |
| `renderTree(treeContainer, data, { onFileClick } = {})` | treeContainer — контейнер, data — дерево, onFileClick — обработчик выбора с {label,path}. | `void` |

### `frontend/shell/fallback.js`

| Функция и параметры | Назначение и входные данные | Возвращаемое значение |
| --- | --- | --- |
| `renderFallbackTree(treeContainer, contentRoot, modules)` | treeContainer/contentRoot — контейнеры, modules — список включённых расширений; резервная навигация. | `void` |
| `buildTree(data, parent)` | data — дерево, parentElement/parent — DOM-родитель, path — путь; рекурсивно строит узлы. | `void` |
| `showContent(label)` | label — выбранная подпись; показывает резервную карточку или iframe инструмента. | `void` |

## Объекты состояния интерфейса

| Структура | Поля и назначение |
| --- | --- |
| `TreeData` | Объект папок; значения — вложенные объекты или массивы подписей листьев. |
| `MP01Platform` | `ready: Promise<Module[]>`, `navigation(data,modules)`, `entry(label,modules)`; общий контракт основной и резервной навигации. |
| `window.schemeData` | `nodes`, `links`, `nextEntityId`, `nextLinkNo`; массивы сохраняются по ссылке при загрузке. |
| `Node` | `id`, `title`, `x`, `y`, `width`, `height`, `fields`; карточка редактора схем. |
| `Field` | `name`, `type`, необязательное `meta`; поле карточки сущности. |
| `Link` | `id`, `from`, `to`, `num`, `fromCardinality`, `toCardinality`; ориентированная связь и кратности концов. |
| `state` редактора | `nodes`, `links`, `tool`, выбранные/наведённые ID, режимы dragging/panning, координаты начала и смещения, linkDraft, editingNode, refsCache, hoveredRef. |
| `view` | `x`, `y`, `scale`; камера canvas. |
| Состояние сохранения | lastSaved, schemeLoaded, saveInFlight, saveQueued, saveTimer, schemeDirty; последовательная отправка и задержка автосохранения. |
| `window.schemeEditor` | `selectLinkById(id)`, `selectLinkByTitles(fromTitle,toTitle)`, `selectLinkByLabel(label)`, `clearLinkSelection()`; все возвращают void и изменяют выделение. |
| Внешнее сообщение | `type/action`: select-link, link-select, clear-link-selection; выбор по `id`, паре `from/to` или `label`. Принимается от родительского окна. |
| `PublicHost` | `id`, `fqdn`, `ip`, `status`; содержит только публичные поля хоста. |
| Ответ фактов | `ip`, `facts`, `logFile`; текст результата и локальный путь журнала. |

Анонимные DOM-обработчики получают Event/MouseEvent/MessageEvent своего элемента, не возвращают полезного значения и вызывают описанные функции. Обработчики canvas создают и выбирают узлы/связи, переносят их, масштабируют/панорамируют и планируют сохранение. Обработчики формы обновляют свойства с проверкой формата полей. Обработчик beforeunload пробует отправить изменённую схему через sendBeacon. Инициализационные IIFE не имеют параметров и регистрируют обработчики своего инструмента.

## Проверочные сценарии

Тестовые функции Go принимают `t *testing.T`, ничего не возвращают и описаны комментариями у тестов. `tests/http_smoke.py`: `request(base,path,method)` возвращает `(status,bytes)`; `scenario(binary,enabled)` создаёт временную конфигурацию, проверяет реальные HTTP и остановку, результата не возвращает. Ошибка проверки вызывает исключение. `tests/frontend_navigation.cjs`: `checkNavigation(modules,enabled)` возвращает Promise<void> и проверяет дерево; `checkSyntax(directory)` проверяет файлы рекурсивно и ничего не возвращает.
