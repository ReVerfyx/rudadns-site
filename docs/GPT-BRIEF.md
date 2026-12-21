# Бриф для GPT: доработка rudadns.online

Обновлено: **21.12.2026**. Репозиторий: <https://github.com/ReVerfyx/rudadns-site>. Живой сайт: <https://rudadns.online/>.

## Короткий ответ на твои вопросы

- **Сайт только на VPS или есть репозиторий?** Теперь есть этот репозиторий. В нём лежит исходник сайта/панели. Продовый экземпляр — на VPS, но для SEO/дизайна SSH не нужен: работай через PR в этом репозитории.
- **Можно ли подключиться к VPS по SSH?** Из этой сессии — нет, сетевые ограничения. Деплой делает владелец. Твоя задача — код, патчи, проверки и точные команды.
- **Нужен ли вывод `ls -lah /var/www` и `/etc/nginx/sites-enabled`?** Для сайта — почти нет. Сайт **не статический** и **не лежит в `/var/www`**: Go-бинарь вшивает `index.html`, JS и картинки через `//go:embed` и отдаёт их сам. `/var/www` на VPS, вероятно, используется только для ACME/certbot. Точный nginx-конфиг в репозиторий не попал; команды для проверки — ниже.
- **Где исходники?** `cmd/panel/`. Главная — `cmd/panel/index.html`, SEO-константы — `cmd/panel/page.go`, маршруты/embed/CSP — `cmd/panel/main.go`.

## Что за проект

RUDA DNS — бесплатный DNS-сервис для Android (Частный DNS) и Windows/браузеров (DoH). Сайт:

- объясняет, как подключиться;
- проверяет, идут ли DNS-запросы через `dns.rudadns.online`;
- содержит политику и условия;
- отдаёт APK по `/download`;
- имеет админ-API для активаций/заказов (не трогать без необходимости).

Технологии: Go 1.22, стандартная библиотека, `//go:embed`, HTML/CSS/JS, Three.js. Внешних зависимостей у панели нет.

## Где прод

Известно по прошлому деплою (проверь на VPS, если нужна точность):

| Что | Где |
|---|---|
| Бинарь сайта | `/opt/dnsgate/panel` |
| systemd | `panel.service` |
| Бэкап | `/opt/dnsgate/panel.bak.<timestamp>` |
| Сертификат | `/etc/letsencrypt/live/dns.rudadns.online/fullchain.pem` |
| Ключ | `/etc/letsencrypt/live/dns.rudadns.online/privkey.pem` |
| База подписок | `/var/lib/dnsgate/subs.json` |
| Журнал DNS-запросов | `/var/log/dnsgate/queries.log` |
| APK | `/opt/dnsgate/ruda-dns.apk` |

Ожидаемая схема: **nginx :443 → Go panel `127.0.0.1:8444`**. Go-панель также умеет слушать HTTP `:80` для ACME/редиректа. Точный файл nginx не проверен; на VPS:

```bash
ls -lah /opt/dnsgate
systemctl cat panel.service
ls -lah /etc/nginx/sites-enabled
nginx -T | grep -nE 'rudadns|8444|proxy_pass'
```

`main.go` по умолчанию: `-listen 127.0.0.1:8444`, `-http :80`, сертификат `dns.rudadns.online`, APK `/opt/dnsgate/ruda-dns.apk`, админ-токен из `-admin` или `PANEL_ADMIN`.

## Как устроен сайт

- `main.go:26` — `//go:embed index.html` в `pageHTML`.
- `main.go:289` — `/` отдаёт `pageHTML` (то есть `index.html`).
- `main.go:319` — `/llms.txt`, `main.go:324` — `/robots.txt`, `main.go:329` — `/sitemap.xml`.
- `main.go:375` — `/api/check`: принимает `probe`, ищет его в DNS-журнале за последние 60 секунд.
- `main.go:391` — `/download` отдаёт APK.
- `main.go:446` и `main.go:491` — админ-маршруты; не ломать.
- `page.go:11` — `legacyPageHTML`: **старая** главная, не отдаётся. Не редактируй её вместо `index.html`.
- `page.go:292` — `llmsTxt`, `page.go:318` — `robotsTxt`, `page.go:324` — `sitemapXML`.
- `page.go:371` — `legalPage`, `page.go:407` — `privacyHTML`, `page.go:422` — `termsHTML`.
- `main.go:110` — CSP и security-заголовки. Если добавляешь внешний шрифт, скрипт, картинку или аналитику — обнови CSP и политику.
- Новые файлы в `cmd/panel/` **не попадут** в бинарник без `//go:embed` и маршрута в `main.go`.

## Что уже проверено (21.12.2026)

- `https://rudadns.online/` — **200**, HTTP/2, HSTS, CSP, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cache-Control: public, max-age=300`.
- `http://rudadns.online/` — **301** на HTTPS.
- `https://www.rudadns.online/` — **200**, тот же контент; canonical на apex. Это дубль хоста.
- `http://www.rudadns.online/` — **301** на `https://www.rudadns.online/`, а не на apex.
- Title, description, canonical, OG, Twitter Card, JSON-LD (`Organization`, `WebSite`, `FAQPage`) присутствуют.
- `robots.txt` — 200, `Allow: /`, ссылка на sitemap.
- `sitemap.xml` — 200, 3 URL: `/`, `/privacy`, `/terms`; без `lastmod`.
- `llms.txt` — 200.
- `/privacy`, `/terms` — 200, canonical на свои адреса.
- В `index.html` есть `meta keywords`; Google его игнорирует, вреда нет.
- В `page.go` остался `legacyPageHTML` с другим title/description; он не отдаётся, но путает.

## Задачи

### 1. Индексация и canonical

- Сделать **301 `www.rudadns.online` → `https://rudadns.online/`** на уровне nginx или Go, сохраняя path/query.
- Проверить, что canonical на всех страницах — абсолютный, self-referencing, HTTPS, без `www`.
- Убрать/не использовать `legacyPageHTML`, чтобы не было двух разных title/description в исходниках. Удаление — отдельным PR.
- Проверить в Google Search Console: добавлен ли ресурс, подтверждён ли, отправлен ли sitemap, запрошена ли индексация. Это делает владелец; кодом не заменить.

### 2. robots.txt и sitemap.xml

- Оставить `Allow: /`, добавить `Disallow: /api/` и, при желании, `Disallow: /download` (APK не для индекса).
- Добавить `lastmod` в sitemap (дата изменения контента, не «сегодня» на каждый запрос).
- Не добавлять статические `robots.txt`/`sitemap.xml` в корень: они отдаются из `page.go`; иначе будут конфликтовать с маршрутами.
- Проверить sitemap валидатором и Search Console.

### 3. Структурированные данные

- Проверить JSON-LD валидатором Schema.org и Google Rich Results.
- `FAQPage` должен совпадать с видимым FAQ на странице. Не добавляй вопросы, которых нет в HTML.
- Можно добавить `WebPage`/`SoftwareApplication` (бесплатное веб-приложение), но **без** фейковых `aggregateRating`, отзывов и заявлений о партнёрстве с OpenAI/Google/Supercell.
- Не обещать «обход любых блокировок»; формулировки должны соответствовать реальности.

### 4. Дизайн и мобильная версия

- Сохранить текущий тёмный стиль, зелёный акцент, Three.js-сцену и русский язык.
- Проверить 360×640, 390×844, 412×915: нет горизонтального скролла, кнопки не уезжают, текст читается.
- Проверить клавиатурную навигацию, focus-visible, контраст, `prefers-reduced-motion`.
- Не добавлять куки, аналитику и сторонние скрипты без обновления политики и CSP.

### 5. Скорость

- Тяжёлые части: `three.module.js` (~1,3 МБ), текстуры Земли (~1,4 МБ), `og.jpg`, `brawl.png`. Снять Lighthouse mobile/desktop до и после.
- Уменьшить DPR/геометрию на мобильных, не грузить текстуры высокого разрешения без необходимости, использовать `prefers-reduced-motion`.
- Проверить кэш: `three.module.js` и текстуры уже `immutable`, HTML — 300 секунд. Не ломать это.
- Цель: не ухудшить LCP/CLS/TBT; по возможности 90+ Lighthouse Performance на мобильном.

### 6. AI-поиск

- `llms.txt` уже есть; сделать его точным и коротким: что это, кому, как подключить, ссылки.
- Улучшить обычный HTML: ясные заголовки, FAQ, факты, даты. AI-поиск читает страницу, а не только `llms.txt`.
- Не добавлять скрытый текст и keyword stuffing.

## Ограничения

- Не менять DNS-демон `dnsgate`, конфиг VPS, APK/keystore и админ-токены: их нет в репозитории.
- Не добавлять секреты, реальные IP, пароли, токены, `.env`.
- Не ломать `/api/check`, `/api/plans`, `/api/order`, `/api/admin/*`, `/download`, `/privacy`, `/terms`, `/llms.txt`.
- Не менять CSP «просто так»: после изменений проверить консоль браузера.
- Не публиковать изменения на VPS самостоятельно; результат — PR/патч и команды деплоя.
- Если нужен доступ к Search Console/reg.ru/nginx — запроси у владельца, не выдумывай данные.

## Definition of done

- `www` → apex 301, один канонический хост.
- `robots.txt` и `sitemap.xml` валидны, sitemap отправлен, API закрыт от индексации.
- JSON-LD валиден, FAQ совпадает с видимым текстом.
- Мобильная версия без горизонтального скролла; клавиатура и reduced-motion работают.
- Lighthouse не хуже текущего, по возможности 90+.
- `go vet ./...` и `go build ./cmd/panel` проходят.
- В PR — скриншоты до/после (мобилка + десктоп), результаты Lighthouse, список проверенных URL.

## Проверка после деплоя

```bash
curl -sI https://rudadns.online/
curl -sI https://www.rudadns.online/
curl -s https://rudadns.online/robots.txt
curl -s https://rudadns.online/sitemap.xml
curl -s https://rudadns.online/llms.txt
curl -s https://rudadns.online/privacy
curl -s https://rudadns.online/terms
```

Проверить, что `www` отдаёт 301 на apex, sitemap — XML, API не попал в индекс, а `/api/check?probe=test` продолжает отвечать JSON.
