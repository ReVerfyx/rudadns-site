# RUDA DNS — сайт и панель

Публичный исходник сайта [rudadns.online](https://rudadns.online/): Go-панель, встроенные ассеты, Three.js-сцена, SEO-файлы и документация для доработки.

## Живой сайт

- Сайт: <https://rudadns.online/>
- Android, Частный DNS: `dns.rudadns.online`
- Windows и браузеры, DoH: `https://dns.rudadns.online/dns-query`

## Что внутри

| Путь | Назначение |
|---|---|
| `cmd/panel/main.go` | HTTP-сервер, `//go:embed` ассетов, маршруты, CSP, `/api/*`, `/download`, TLS |
| `cmd/panel/index.html` | Главная страница: разметка, стили, meta/OG/JSON-LD, Three.js-контейнер |
| `cmd/panel/site.js` | Клиентская логика: сцена, копирование, проверка DNS, табы |
| `cmd/panel/page.go` | `robots.txt`, `sitemap.xml`, `llms.txt`, `/privacy`, `/terms`, логотип |
| `cmd/panel/logos/` | Логотипы сервисов |
| `cmd/panel/space/` | Текстуры Земли для Three.js |
| `cmd/panel/three.module.js` | Three.js (вендор) |
| `cmd/panel/og.jpg`, `brawl.png` | OG-картинка и игровой ассет |
| `docs/GPT-BRIEF.md` | Подробный бриф для GPT/следующего инженера |
| `docs/SEO-AUDIT.md` | Фактический SEO-аудит на 21.12.2026 |
| `docs/DEPLOY.md` | Сборка, деплой, проверка, откат |
| `docs/GOOGLE_SEO.md` | Историческая инструкция по Search Console |
| `docs/PROMO.md` | Принципы и тексты для продвижения |

## Быстрый старт

Нужен Go 1.22+.

```bash
go build -trimpath -ldflags "-s -w" -o build/panel ./cmd/panel
```

Локальный запуск требует TLS-сертификат и ключ:

```bash
./build/panel \
  -listen 127.0.0.1:8444 \
  -http "" \
  -cert /path/to/fullchain.pem \
  -key /path/to/privkey.pem \
  -db /tmp/rudadns-subs.json
```

Открыть: `https://127.0.0.1:8444/`.

## Где что менять

- **Главная страница и дизайн:** `cmd/panel/index.html`, `cmd/panel/site.js`.
- **SEO-константы:** `cmd/panel/page.go` — `robotsTxt`, `sitemapXML`, `llmsTxt`, `legalPage`.
- **Маршруты, заголовки, CSP, кэш:** `cmd/panel/main.go`.
- **Новые ассеты:** добавить файл в `cmd/panel/`, добавить `//go:embed` и маршрут в `main.go`; иначе файл не попадёт в бинарник.
- **Правая страница:** `cmd/panel/page.go`, функция `legalPage` и переменные `privacyHTML`, `termsHTML`.

## Важно

- Сайт **не лежит в `/var/www`**: Go-бинарь вшивает ассеты через `//go:embed` и отдаёт их сам. `/var/www` на VPS, скорее всего, используется только для ACME/certbot.
- В `cmd/panel/page.go` есть `legacyPageHTML` — старый вариант главной. Он **не отдаётся** (`main.go` использует `pageHTML` из `index.html`). Не редактируй его по ошибке; лучше удалить отдельным PR после проверки.
- `/api/check` завязан на случайный поддомен и журнал DNS-запросов; не меняй семантику `probe` без теста.
- `/download` отдаёт APK; `/api/admin/*` — админ-маршруты. Не ломать.
- В репозитории нет APK, keystore, production-конфига и DNS-демона `dnsgate`: это отдельные части проекта и потенциально чувствительные данные.

## Сборка и проверка

```bash
go vet ./...
go build -trimpath -ldflags "-s -w" -o build/panel ./cmd/panel
```

Проверка живого сайта:

```bash
curl -sI https://rudadns.online/
curl -s https://rudadns.online/robots.txt
curl -s https://rudadns.online/sitemap.xml
```

## Деплой

Кратко: собрать бинарник, заменить `/opt/dnsgate/panel`, перезапустить `panel.service`. Полные команды, проверки и откат — в [`docs/DEPLOY.md`](docs/DEPLOY.md).

## Для GPT

Начни с [`docs/GPT-BRIEF.md`](docs/GPT-BRIEF.md). Там ответы на вопросы про VPS/репозиторий, карта файлов, ограничения и критерии готовности. Фактический срез SEO — в [`docs/SEO-AUDIT.md`](docs/SEO-AUDIT.md).
