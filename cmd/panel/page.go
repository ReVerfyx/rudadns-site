package main

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#25e67b"/><stop offset="1" stop-color="#0e9d52"/></linearGradient></defs>
<rect width="64" height="64" rx="15" fill="#050607"/>
<rect x="5" y="5" width="54" height="54" rx="12" fill="url(#g)"/>
<text x="32" y="44" font-family="Inter,Arial,sans-serif" font-size="36" font-weight="800" text-anchor="middle" fill="#04150b">R</text>
<circle cx="53" cy="11" r="6" fill="#ff7a18"/>
</svg>`

const llmsTxt = `# RUDA DNS

> Бесплатный DNS для Android и Windows: доступ к ChatGPT, Claude и Gemini, YouTube, TikTok и Brawl Stars, блокировка рекламы.

Сайт: https://rudadns.online/

## Подключение

- Android, Частный DNS: dns.rudadns.online
- Windows и браузеры, защищённый DNS: https://dns.rudadns.online/dns-query

## Возможности

- Доступ к ChatGPT, Claude, Gemini и AI Studio
- YouTube и TikTok
- Brawl Stars
- Блокировка рекламы и трекеров
- Бесплатно

## Ссылки

- [Настройка и проверка подключения](https://rudadns.online/)
- [Политика конфиденциальности](https://rudadns.online/privacy)
- [Условия использования](https://rudadns.online/terms)
`

const robotsTxt = `User-agent: *
Allow: /
Disallow: /api/admin/

Sitemap: https://rudadns.online/sitemap.xml
`

const sitemapXML = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://rudadns.online/</loc>
    <lastmod>2026-12-21</lastmod>
  </url>
  <url>
    <loc>https://rudadns.online/privacy</loc>
  </url>
  <url>
    <loc>https://rudadns.online/terms</loc>
  </url>
</urlset>
`

const legalCSS = `:root{--bg:#000;--card:#0b0b0b;--line:#1a1a1a;--line2:#282828;--txt:#f3f3f3;--mut:#9a9a9a;--dim:#6a6a6a;--grn:#1dd66f;--org:#ff7a18}
*{box-sizing:border-box;-webkit-user-select:none;user-select:none;-webkit-touch-callout:none;-webkit-tap-highlight-color:transparent}
body{margin:0;background:var(--bg);color:var(--txt);font:16px/1.65 -apple-system,BlinkMacSystemFont,Segoe UI,Roboto,Inter,Arial,sans-serif}
a{color:inherit;text-decoration:none}
.nav{border-bottom:1px solid var(--line);background:rgba(0,0,0,.82);position:sticky;top:0;z-index:5}
.nav-in{max-width:860px;margin:0 auto;padding:13px 18px;display:flex;align-items:center}
.brand{font-size:19px;font-weight:800;letter-spacing:1.2px}
.brand b{color:var(--grn)}
.back{margin-left:auto;color:var(--mut);font-size:14px}
.back:hover{color:var(--txt)}
.wrap{max-width:860px;margin:0 auto;padding:38px 18px 64px}
h1{margin:0 0 6px;font-size:clamp(26px,4vw,36px);letter-spacing:-.5px;line-height:1.15}
.date{margin:0 0 24px;color:var(--dim);font-size:13px}
.card{background:var(--card);border:1px solid var(--line);border-radius:16px;padding:22px}
h2{margin:22px 0 8px;font-size:19px;letter-spacing:-.2px}
h2:first-child{margin-top:0}
p{margin:0 0 10px;color:#cfcfcf}
ul{margin:6px 0 12px;padding-left:22px;color:#cfcfcf}
li{margin:4px 0}
b{color:var(--txt)}
.foot{margin-top:28px;padding-top:18px;border-top:1px solid var(--line);display:flex;gap:16px;flex-wrap:wrap;color:var(--dim);font-size:13px}
.foot a{color:var(--mut)}
.foot a:hover{color:var(--grn)}
a:focus-visible{outline:2px solid var(--grn);outline-offset:3px;border-radius:6px}
@media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important}}
@media(max-width:620px){.wrap{padding:26px 16px 48px}.card{padding:18px}}`

func legalPage(title, path, body string) string {
	return `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + ` — RUDA DNS</title>
<meta name="robots" content="index, follow">
<meta name="theme-color" content="#000000">
<meta property="og:type" content="website">
<meta property="og:site_name" content="RUDA DNS">
<meta property="og:locale" content="ru_RU">
<meta property="og:title" content="` + title + ` — RUDA DNS">
<meta property="og:description" content="Бесплатный DNS для Android и Windows: ИИ, видео, игры и блокировка рекламы.">
<meta property="og:image" content="https://rudadns.online/og.jpg">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:image" content="https://rudadns.online/og.jpg">
<link rel="canonical" href="https://rudadns.online` + path + `">
<link rel="icon" href="/logo.svg" type="image/svg+xml">
<style>` + legalCSS + `</style>
</head>
<body>
<header class="nav"><div class="nav-in"><a class="brand" href="/">RUDA <b>DNS</b></a><a class="back" href="/">← На главную</a></div></header>
<main class="wrap">
<h1>` + title + `</h1>
<p class="date">Обновлено 16 декабря 2026 г.</p>
<div class="card">
` + body + `
</div>
<div class="foot"><span>RUDA DNS · rudadns.online</span><a href="/privacy">Политика конфиденциальности</a><a href="/terms">Условия использования</a></div>
</main>
<script>document.addEventListener('contextmenu',e=>e.preventDefault());document.addEventListener('selectstart',e=>e.preventDefault());</script>
</body>
</html>`
}

var privacyHTML = legalPage("Политика конфиденциальности", "/privacy", `
<h2>Общие положения</h2>
<p>Сервис RUDA DNS (далее — Сервис) работает на сайте <b>rudadns.online</b> и уважает приватность пользователей. Мы не запрашиваем имя, телефон, паспортные или платёжные данные.</p>
<h2>Какие данные обрабатываются</h2>
<ul>
<li><b>Технический журнал запросов:</b> IP-адрес устройства, запрошенное доменное имя, тип DNS-записи и время запроса. Эти данные используются только для работы Сервиса, диагностики и защиты от злоупотреблений.</li>
<li><b>Технические журналы веб-сервера:</b> IP-адрес, время обращения и запрошенная страница.</li>
</ul>
<p>Журналы хранятся не более 7 суток, после чего автоматически удаляются. Мы не продаём и не передаём данные рекламным сетям.</p>
<h2>Сайт</h2>
<p>Сайт не использует файлы cookie, аналитику и сторонние скрипты. Для разрешения доменных имён Сервис обращается к публичному резолверу Cloudflare (1.1.1.1). Трафик к отдельным сервисам может проходить через наш сервер как релей.</p>
<h2>Изменения</h2>
<p>Актуальная версия политики всегда опубликована на этой странице. Продолжая пользоваться Сервисом, вы соглашаетесь с политикой конфиденциальности и условиями использования.</p>
`)

var termsHTML = legalPage("Условия использования", "/terms", `
<h2>1. Сервис</h2>
<p>RUDA DNS (rudadns.online) предоставляет бесплатный DNS-сервис для доступа к сайтам и игровым сервисам. Услуга оказывается «как есть»: мы не гарантируем бесперебойную работу, скорость и доступность сторонних сайтов.</p>
<h2>2. Допустимое использование</h2>
<p>Запрещено использовать Сервис для незаконной деятельности, рассылки спама, вредоносной активности, атак на другие системы и создания чрезмерной нагрузки.</p>
<h2>3. Ограничение доступа</h2>
<p>Мы можем изменить, приостановить работу Сервиса или ограничить доступ при злоупотреблениях без предварительного уведомления.</p>
<h2>4. Ответственность</h2>
<p>Администрация Сервиса не несёт ответственности за действия пользователей и содержание сторонних сайтов и сервисов, доступ к которым осуществляется через DNS.</p>
<h2>5. Изменения условий</h2>
<p>Условия могут обновляться. Актуальная версия всегда опубликована на этой странице. Используя Сервис, вы соглашаетесь с условиями и <a href="/privacy" style="color:var(--grn)">политикой конфиденциальности</a>.</p>
`)
