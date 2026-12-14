# Обзор проекта

**ruto** — управляемый API-gateway. Система состоит из двух бэкендов на Go и админ-панели на Vue 3.

- **`core`** — control plane (плоскость управления). Хранит конфигурацию в PostgreSQL, отдаёт admin-API (gRPC + grpc-gateway REST), раздаёт админ-SPA и публикует **snapshot** конфигурации.
- **`gateway`** — data plane (плоскость данных). Не имеет своей БД: периодически тянет snapshot из `core`, на его основе строит маршруты и проксирует входящий HTTP/gRPC трафик на реальные backend-сервисы, применяя auth, CORS, метрики и подстановку переменных.
- **`apps/admin`** — Vue 3 SPA, фронтенд для `core` (через его REST `/api/*`).

```
                 admin SPA  ─────┐
                                 ▼
   ┌──────────────────────────────────────┐        snapshot (poll /10s)
   │  core  (control plane)               │ ──────────────────────────┐
   │  Postgres • admin-API • SPA • snapshot│                           │
   └──────────────────────────────────────┘                           ▼
                                                   ┌──────────────────────────────┐
   внешний клиент  ── HTTP/gRPC ───────────────▶   │  gateway  (data plane / proxy)│
                                                   └──────────────────────────────┘
                                                                   │ proxy
                                                                   ▼
                                                          backend-сервисы
```

## Ключевые понятия

| Термин | Смысл |
| --- | --- |
| **Root** | Корневая конфигурация: общий auth, CORS (`allow_origins`: точный origin `https://app.example.com`, поддомены `https://*.example.com`, либо `*`; с `allow_credentials` звёздочка в origins, methods и headers отдаётся браузеру как то, что он запросил, потому что буквальную `*` с куками браузер не принимает; `max_age` — секунды или длительность вида `24h`, хранится как написано, в заголовок `Access-Control-Max-Age` уходит в секундах), JWT-провайдеры, глобальные переменные. Провайдер — имя и адрес JWK (`jwk_url`); вместо адреса можно указать `issuer`, тогда адрес ключей берётся из его OpenID discovery (`jwks_uri`), а `internal_url` — тот же issuer изнутри кластера, через который шлюз читает discovery и ключи. Хранится как одна строка `root` (jsonb). |
| **App** | Приложение/backend: `path_prefix`, backend URL, gRPC-порт, свой auth, переменные, набор endpoint'ов. Необязательное поле `group` — произвольная текстовая метка, по которой админка группирует приложения в боковой панели (на маршрутизацию не влияет). |
| **Endpoint** | Конкретный маршрут внутри App: HTTP (метод + путь) или gRPC (service/method/path), auth, переопределение backend-пути и заголовков. Путь может заканчиваться на `/*`, если у App включён `allow_wildcard`. |
| **Snapshot** | Денормализованный, «запечённый» слепок `root + apps + endpoints` с хэшем-версией. Именно его потребляет `gateway`. |
| **Auth** | Набор методов проверки: `basic`, `api_key`, `jwt`, `ip_validation`. Наследуется Root → App → Endpoint в режиме `extend`/`replace`. Метод `jwt` ссылается на провайдера из Root по имени (`provider`) и принимает любой его ключ; `kid` — необязательная привязка к одному ключу. Без `provider` подходит ключ любого провайдера. В `ip_validation` разрешённые адреса задаются по одному (`203.0.113.7`) или подсетью (`203.0.113.0/24`, `2001:db8::/64`); строка, которая не адрес и не подсеть, не сохраняется. Токен берётся из `Authorization: Bearer` или query-параметра `auth_token`; шлюз проверяет подпись ключом провайдера, срок и роли и передаёт запрос backend'у как есть. Входом пользователей шлюз не занимается: фронт сам входит в Keycloak/auth своим SDK и клиентом и шлёт полученный токен. Роль `клиент:роль` ищется только среди ролей этого клиента (`resource_access.<клиент>.roles`), `клиент:*` — любая роль этого клиента, роль без клиента — в `roles`, `role`, `realm_access.roles` и у любого клиента. |
| **Vars (переменные)** | Пары ключ-значение, наследуются вниз и подставляются (`interpolate`) в backend-заголовки, query-параметры и auth. |
| **Compression (сжатие)** | Что просить у backend'а (без сжатия или как просит клиент) и как сжимать ответ клиенту: алгоритмы по приоритету (`br`, `zstd`, `gzip`), порог размера, типы содержимого. Наследуется Root → App → Endpoint: пустое поле берётся у родителя, у Root пустое заполняется значениями по умолчанию. |
| **Rate limit (лимит запросов)** | Сколько запросов в заданный период (`period`) клиент может прислать: список правил `{name, key, requests, period}`, где `key` — по чему считать (`ip` — адрес клиента, `token` — токен из `Authorization` (у Basic — имя пользователя), `all` — все запросы вместе). Наследуется Root → App → Endpoint: `extend` (по умолчанию) добавляет правила уровня к унаследованным, `replace` оставляет только свои (пустой список — лимиты выше отключены). Правило считает запросы на том уровне, где записано: правило Root — по всему шлюзу, App — по приложению, Endpoint — по этому маршруту; запрос проходит, только если разрешили все правила. Сверх лимита клиент получает 429 (gRPC — `RESOURCE_EXHAUSTED`). У Root по умолчанию правил нет. |
| **Trusted clients / blocked clients (белый и чёрный списки)** | `trusted_clients` в Root — адреса и сети (CIDR), которые шлюз никогда не блокирует и не ограничивает лимитами; часть конфигурации, меняется как root (агент — только заявкой). Чёрный список (`blocked_client`) — вне конфигурации: блокировка действует сразу, без заявки и публикации, клиент получает 403 на всех маршрутах. Блокируют администратор в админке, MCP-агент (`block_client`) и сервисы с ключом API (pulse, `POST /api/blocked_client`) — агенты в узких рамках: сеть не шире /24 (/48), без частных сетей, срок до 7 суток. См. [architecture.md](architecture.md#чёрный-и-белый-списки-клиентов). |
| **Client stats (страница Security)** | Кто ходит в шлюз: шлюзы считают запросы по каждому клиенту (заблокированные, отказы по лимитам, доверенные по имени) и раз в 30 с отдают их в core в heartbeat; core хранит таблицу `client_stat` по 5-минутным отрезкам 7 дней и отдаёт графики и топы (`/api/client_stat/*`, только администраторам). Prometheus не нужен. См. [monitoring.md](monitoring.md#client-stats). |
| **Session** | Админ-сессия (JWT, секрет `ADMIN_JWT_SECRET`, живёт 12 ч; права берутся из живой записи пользователя, смена пароля завершает все сессии), прокидывается через `context`; на ней строится авторизация в usecase-слое. Админка держит токен в HttpOnly-куке `ruto_session` (`POST /api/session` — вход, `DELETE` — выход): скрипты страницы его не видят. Скрипты и ключи API шлют токен в `Authorization: Bearer` (JWT — из `POST /api/usr/login`). |

## Иерархия конфигурации

`Root` владеет списком `App`, каждый `App` владеет списком `Endpoint`. Auth, логирование, сжатие, лимиты запросов и переменные **наследуются сверху вниз** при сборке snapshot:

```
Root ──(inherit)──▶ App ──(inherit)──▶ Endpoint
 auth, logging,      auth, logging,      auth, logging,
 compression, vars,  compression, vars,  compression, vars,
 rate_limit          rate_limit          rate_limit
```

В БД `app` и `endpoint` хранятся отдельными таблицами (jsonb `data`), но в snapshot они вложены в дерево `Root.Apps[].Endpoints[]`.

## Карта репозитория

```
cmd/                  entrypoints: core/main.go, gateway/main.go
internal/
  app/                composition root + lifecycle (Init/Start/Wait/Stop/Exit)
    core/             сборка core: pgpool, миграции, сервисы, grpc, grpc-gateway, SPA, system-сервер (healthcheck, pulse)
    gateway/          сборка gateway: gw-сервис + system-сервер (healthcheck, metrics)
    common/           logger, перехват сигналов
  config/             разбор env (caarlos0/env) — core/ и gateway/
  constant/           константы (имя сервиса, режимы auth, JWT-алгоритмы)
  errs/               sentinel-ошибки (тип Err string) + ErrFull
  domain/             доменный слой: <entity>/{model,service,repo}
    root, app, endpoint, usr, snapshot, session, auth, vars, common,
    apikey, changerequest, secretref (маскирование секретов для MCP),
    blockedclient (чёрный список адресов клиентов)
  usecase/            прикладной слой: оркестрация + авторизация
    root, app, endpoint, usr, snapshot, stats, gateway, apikey, changerequest, blockedclient,
    system (состояние ruto для служебного порта, без проверки входа)
  handler/grpc/       транспорт core: gRPC-хендлеры + dto (encode/decode proto↔domain)
  handler/mcp/        встроенный MCP-сервер для AI-агентов (см. mcp-server.md)
  handler/system/     служебный порт core: манифест pulse, маршруты для pulse (см. pulse.md)
  service/            вспомогательные сервисы
    cache/            кэш (redis | mem) за общим интерфейсом
    swagger/          парсинг swagger backend'ов
    grpcreflect/      gRPC reflection
    gw/               ВЕСЬ data plane gateway (см. architecture.md)
  infra/httpx/        фабрика http-клиентов с таймаутами и лимитами (все исходящие клиенты — через неё)
  infra/metrics/      prometheus-метрики
  infra/pulsekit/     стандарт манифеста pulse (копия из репозитория pulse, не правится)
api/proto/ruto_v1/    ИСХОДНЫЕ .proto (редактировать здесь)
pkg/proto/ruto_v1/    СГЕНЕРИРОВАННЫЙ код (не редактировать вручную)
migrations/           SQL-миграции (golang-migrate)
config/               *.env.example шаблоны
docker/               Dockerfile'ы для core и gateway
docs/                 эта документация
apps/admin/           Vue 3 SPA
```

## Технологический стек

- **Go 1.26**, gRPC + [grpc-gateway](https://github.com/grpc-ecosystem/grpc-gateway) (REST поверх gRPC).
- **PostgreSQL** через `pgx/v5` (pgxpool), query-builder `squirrel`, тонкая ORM-обёртка [`mobone`](https://github.com/rendau/mobone).
- **Redis** (`go-redis`) опционально для кэша; иначе in-memory.
- HTTP-роутинг gateway — `go-chi`, gRPC-прокси — `mwitkow/grpc-proxy`.
- JWT — `golang-jwt/jwt/v5`; миграции — `golang-migrate`; метрики — `prometheus`.
- Утилиты — `samber/lo`; конфиг — `caarlos0/env`; тесты — `stretchr/testify`.
- Фронтенд — Vue 3, Pinia, Vue Router, naive-ui, Vite, pnpm.

Подробнее: [architecture.md](architecture.md) · [code-style.md](code-style.md) · [onboarding.md](onboarding.md).
