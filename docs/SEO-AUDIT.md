# SEO-аудит rudadns.online

Срез: **21.12.2026, ~12:34 МСК**. Проверка снаружи, без Search Console.

## Сводка

| Проверка | Результат |
|---|---|
| `https://rudadns.online/` | 200, HTTP/2 |
| `http://rudadns.online/` | 301 → `https://rudadns.online/` |
| `https://www.rudadns.online/` | 200, тот же контент, canonical на apex |
| `http://www.rudadns.online/` | 301 → `https://www.rudadns.online/`, не на apex |
| HSTS | `max-age=31536000; includeSubDomains` |
| CSP | есть, self + inline, connect только `self` и `*.dns.rudadns.online` |
| `robots.txt` | 200, `Allow: /`, sitemap указан |
| `sitemap.xml` | 200, 3 URL, без `lastmod` |
| `llms.txt` | 200 |
| `/privacy`, `/terms` | 200, canonical на свои URL |
| Title | `RUDA DNS — интернет без ограничений на Android и Windows` |
| Description | есть, про DNS, ChatGPT/Claude/Gemini/AI Studio и Supercell |
| Canonical | `https://rudadns.online/` |
| OG/Twitter | есть, `og:image` — `/og.jpg` |
| JSON-LD | `Organization`, `WebSite`, `FAQPage` |
| `meta keywords` | есть; Google игнорирует, не критично |

## Что найдено

### 1. Дубль хоста `www`

`https://www.rudadns.online/` отдаёт 200 и тот же HTML. Canonical указывает на apex, поэтому Google, скорее всего, склеит хосты, но это лишний дубль и лишний обход.

`http://www.rudadns.online/` редиректит на `https://www.rudadns.online/`, а не сразу на apex.

**Исправить:** 301 `www.rudadns.online` → `https://rudadns.online/` с сохранением path/query. Лучше на nginx; если nginx недоступен — в Go-обработчике.

### 2. `robots.txt` пускает API

Сейчас `Allow: /` для всего. JSON-API и APK не должны попадать в индекс.

**Исправить:**

```txt
User-agent: *
Allow: /
Disallow: /api/
Disallow: /download

Sitemap: https://rudadns.online/sitemap.xml
```

Не блокировать `/site.js`, `/three.module.js`, `/logos/`, `/space/` — они нужны для рендера.

### 3. В sitemap нет `lastmod`

Три URL корректны, но без даты изменения. Google `changefreq`/`priority` почти игнорирует; `lastmod` полезнее.

**Исправить:** добавить реальные даты изменения страниц, не генерировать «сегодня» на каждый запрос.

### 4. Старый `legacyPageHTML`

В `cmd/panel/page.go` лежит полноценная старая главная с другим title/description. Она не отдаётся, но:

- путает при правках;
- создаёт риск случайно изменить не тот файл;
- содержит другой набор SEO-текстов.

**Исправить:** удалить `legacyPageHTML` отдельным PR после проверки, что на неё нет ссылок. Сейчас live-страница — `cmd/panel/index.html`.

### 5. `meta keywords`

Присутствует, Google не использует. Можно оставить или убрать; на индексацию не влияет.

### 6. FAQPage

JSON-LD `FAQPage` есть. Нужно сверить вопросы/ответы с видимым FAQ в HTML; если текст расходится — привести к одному виду. Не добавлять вопросы, которых нет на странице.

### 7. Тяжёлые ассеты

- `three.module.js` ~1,3 МБ;
- текстуры Земли ~1,4 МБ;
- `index.html` ~57 КБ;
- `site.js` ~28 КБ.

Для мобильного это заметно. Нужны замеры Lighthouse до/после и оптимизация DPR/текстур, а не слепое удаление сцены.

## Приоритет

1. **P0:** 301 `www` → apex; `robots.txt` с `Disallow: /api/` и `/download`.
2. **P1:** `lastmod` в sitemap; удалить/изолировать `legacyPageHTML`.
3. **P1:** проверить Search Console: подтверждение, sitemap, запрос индексации.
4. **P2:** валидация JSON-LD, сверка FAQ.
5. **P2:** Lighthouse mobile, оптимизация Three.js/текстур.
6. **P2:** `llms.txt` и тексты для AI-поиска.

## Команды проверки

```bash
curl -sI https://rudadns.online/
curl -sI http://rudadns.online/
curl -sI https://www.rudadns.online/
curl -sI http://www.rudadns.online/
curl -s https://rudadns.online/robots.txt
curl -s https://rudadns.online/sitemap.xml
curl -s https://rudadns.online/llms.txt
```

## Что не проверено

- Google Search Console: добавлен ли ресурс, подтверждён ли, отправлен ли sitemap.
- Google index: `site:rudadns.online` и число страниц.
- Яндекс.Вебмастер и Bing Webmaster.
- Lighthouse и Core Web Vitals.
- Точный nginx-конфиг и редиректы на уровне VPS.

Эти пункты требуют доступа к панелям/серверу; без них не выдавать предположения за факт.
