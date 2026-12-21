package main

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#25e67b"/><stop offset="1" stop-color="#0e9d52"/></linearGradient></defs>
<rect width="64" height="64" rx="15" fill="#050607"/>
<rect x="5" y="5" width="54" height="54" rx="12" fill="url(#g)"/>
<text x="32" y="44" font-family="Inter,Arial,sans-serif" font-size="36" font-weight="800" text-anchor="middle" fill="#04150b">R</text>
<circle cx="53" cy="11" r="6" fill="#ff7a18"/>
</svg>`

const legacyPageHTML = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>RUDA DNS — бесплатный DNS для ИИ, игр и браузера</title>
<meta name="description" content="Бесплатный DNS для Android и Windows: доступ к ChatGPT, Claude и Gemini, YouTube, TikTok и Brawl Stars, блокировка рекламы. Подключение за минуту: dns.rudadns.online.">
<link rel="canonical" href="https://rudadns.online/">
<meta name="robots" content="index, follow">
<meta name="theme-color" content="#000000">
<meta property="og:type" content="website">
<meta property="og:site_name" content="RUDA DNS">
<meta property="og:url" content="https://rudadns.online/">
<meta property="og:title" content="RUDA DNS — бесплатный DNS для ИИ, игр и браузера">
<meta property="og:description" content="ChatGPT, Claude, Gemini, YouTube, TikTok и Brawl Stars через один DNS. Реклама блокируется. Бесплатно.">
<meta property="og:locale" content="ru_RU">
<meta property="og:image" content="https://rudadns.online/og.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="RUDA DNS — интернет без рекламы. Настройка за 2 минуты, QR-код на rudadns.online">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="RUDA DNS — бесплатный DNS для ИИ, игр и браузера">
<meta name="twitter:description" content="ChatGPT, Claude, Gemini, YouTube, TikTok и Brawl Stars через один DNS. Реклама блокируется. Бесплатно.">
<meta name="twitter:image" content="https://rudadns.online/og.jpg">
<meta name="color-scheme" content="dark">
<link rel="icon" href="/logo.svg" type="image/svg+xml">
<script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"Organization","@id":"https://rudadns.online/#org","name":"RUDA DNS","url":"https://rudadns.online/","logo":"https://rudadns.online/logo.svg","description":"Бесплатный DNS для Android и Windows: доступ к ChatGPT, Claude и Gemini, YouTube, TikTok и Brawl Stars, блокировка рекламы."},{"@type":"WebSite","@id":"https://rudadns.online/#website","url":"https://rudadns.online/","name":"RUDA DNS","inLanguage":"ru","publisher":{"@id":"https://rudadns.online/#org"}},{"@type":"FAQPage","@id":"https://rudadns.online/#faq","mainEntity":[{"@type":"Question","name":"RUDA DNS правда бесплатный?","acceptedAnswer":{"@type":"Answer","text":"Да, сейчас сервис работает бесплатно."}},{"@type":"Question","name":"Нужно ли что-то устанавливать?","acceptedAnswer":{"@type":"Answer","text":"Нет. На Android достаточно ввести адрес в настройках частного DNS, на Windows и в браузере — включить защищённый DNS."}},{"@type":"Question","name":"Что открывается через RUDA DNS?","acceptedAnswer":{"@type":"Answer","text":"ChatGPT, Claude, Gemini и AI Studio, YouTube, TikTok, а также Brawl Stars. Реклама и трекеры блокируются."}},{"@type":"Question","name":"Какие устройства поддерживаются?","acceptedAnswer":{"@type":"Answer","text":"Android и Windows, включая браузеры Chrome, Edge и Firefox."}}]}]}</script>
<style>
:root{--bg:#000;--card:#0b0b0b;--card2:#060606;--line:#1a1a1a;--line2:#282828;--txt:#f3f3f3;--mut:#9a9a9a;--dim:#6a6a6a;--grn:#1dd66f;--grn2:#129a50;--org:#ff7a18;--warn:#ffb020}
*{box-sizing:border-box;-webkit-user-select:none;user-select:none;-webkit-touch-callout:none;-webkit-tap-highlight-color:transparent}
html{scroll-behavior:smooth}
body{margin:0;background:var(--bg);color:var(--txt);font:16px/1.5 -apple-system,BlinkMacSystemFont,Segoe UI,Roboto,Inter,Arial,sans-serif;-webkit-font-smoothing:antialiased}
a{color:inherit;text-decoration:none;-webkit-user-drag:none}
code{font:13.5px/1.45 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;color:var(--grn);background:#030303;border:1px solid var(--line2);border-radius:8px;padding:2px 7px;word-break:break-all}
::selection{background:transparent;color:inherit}
a:focus-visible,button:focus-visible,summary:focus-visible{outline:2px solid var(--grn);outline-offset:3px;border-radius:8px}
@media (prefers-reduced-motion:reduce){html{scroll-behavior:auto}*{transition:none!important;animation:none!important}}
.nav{position:sticky;top:0;z-index:20;background:rgba(0,0,0,.82);backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px);border-bottom:1px solid var(--line)}
.nav-in{max-width:1040px;margin:0 auto;padding:13px 18px;display:flex;align-items:center;gap:20px}
.brand{font-size:19px;font-weight:800;letter-spacing:1.2px;white-space:nowrap}
.brand b{color:var(--grn)}
.links{display:flex;gap:20px;margin-left:auto;font-size:14px;color:var(--mut)}
.links a{transition:color .15s}
.links a:hover{color:var(--txt)}
.pill{font-size:12px;font-weight:750;color:#001a0c;background:var(--grn);border-radius:999px;padding:4px 11px;white-space:nowrap}
.wrap{max-width:1040px;margin:0 auto;padding:0 18px 64px}
.hero{position:relative;padding:62px 0 22px;text-align:center}
.hero:before{content:"";position:absolute;left:50%;top:-130px;transform:translateX(-50%);width:760px;max-width:120vw;height:430px;background:radial-gradient(closest-side,rgba(29,214,111,.15),rgba(255,122,24,.06) 55%,transparent 78%);filter:blur(8px);pointer-events:none;z-index:-1}
.kicker{display:inline-flex;align-items:center;gap:8px;font-size:12px;font-weight:750;letter-spacing:.6px;text-transform:uppercase;color:var(--org);border:1px solid #3a2408;background:#0d0802;border-radius:999px;padding:5px 13px;margin-bottom:18px}
.kicker i{width:7px;height:7px;border-radius:50%;background:var(--grn);display:inline-block;box-shadow:0 0 10px var(--grn)}
h1{margin:0 auto 16px;max-width:840px;font-size:clamp(31px,5.3vw,54px);line-height:1.07;letter-spacing:-1px;font-weight:850}
h1 span{color:var(--grn)}
h1 em{font-style:normal;color:var(--org)}
.lead{margin:0 auto;max-width:660px;color:var(--mut);font-size:clamp(15px,2vw,17.5px)}
.cta{display:flex;gap:10px;justify-content:center;flex-wrap:wrap;margin:28px 0 6px}
.btn{display:inline-flex;align-items:center;justify-content:center;gap:8px;background:var(--grn);color:#001a0c;border:0;border-radius:12px;padding:13px 22px;font-size:15px;font-weight:800;cursor:pointer;transition:transform .12s,filter .15s,border-color .15s;font-family:inherit}
.btn:hover{filter:brightness(1.07)}
.btn:active{transform:scale(.98)}
.btn:disabled{opacity:.6;cursor:default}
.btn.alt{background:#0a0a0a;color:var(--txt);border:1px solid var(--line2)}
.btn.alt:hover{border-color:#3d3d3d;filter:none}
.btn.small{padding:10px 16px;font-size:14px;border-radius:10px}
.check{margin:34px auto 0;max-width:720px;background:linear-gradient(180deg,#0d0d0d,#070707);border:1px solid var(--line);border-radius:20px;padding:16px;text-align:left;scroll-margin-top:80px}
.banner{border-radius:12px;padding:13px 16px;font-weight:750;font-size:15px;text-align:center;border:1px solid var(--line2);background:var(--card2);color:var(--mut);transition:background .2s,color .2s,border-color .2s}
.banner.wait{color:var(--warn);border-color:#3b2b05;background:#0d0900}
.banner.ok{color:var(--grn);border-color:#0f3d24;background:rgba(29,214,111,.09)}
.banner.bad{color:var(--org);border-color:#4a2608;background:rgba(255,122,24,.09)}
.check-row{display:flex;align-items:center;gap:14px;flex-wrap:wrap;margin-top:14px}
.hint{color:var(--mut);font-size:13.5px;flex:1;min-width:200px}
.section{padding-top:56px;scroll-margin-top:64px}
.section h2{margin:0 0 8px;font-size:clamp(24px,3.4vw,31px);letter-spacing:-.4px;font-weight:820}
.sec-sub{margin:0 0 20px;color:var(--mut);font-size:15px}
.grid{display:grid;gap:12px}
.addr-grid{grid-template-columns:repeat(2,1fr)}
.card{background:var(--card);border:1px solid var(--line);border-radius:16px;padding:18px}
.addr{display:flex;flex-direction:column;gap:12px;align-items:flex-start;transition:border-color .15s,transform .15s}
.addr:hover{border-color:#262626;transform:translateY(-2px)}
.tag{display:inline-flex;align-items:center;gap:8px;font-size:12.5px;font-weight:750;letter-spacing:.2px;color:var(--mut)}
.tag svg{width:16px;height:16px;flex:0 0 auto;color:var(--grn)}
.addr .val{display:block;width:100%;font-size:14px;padding:10px 12px;background:#030303;border:1px solid var(--line2);border-radius:10px;color:var(--grn)}
.copy{background:transparent;border:1px solid var(--line2);color:var(--txt);border-radius:10px;padding:8px 13px;font-size:13px;font-weight:700;cursor:pointer;font-family:inherit;transition:border-color .15s,color .15s}
.copy:hover{border-color:var(--grn2);color:var(--grn)}
.tabs{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:14px}
.tab{display:inline-flex;align-items:center;gap:8px;background:#070707;border:1px solid var(--line);color:var(--mut);border-radius:999px;padding:9px 16px;font-size:13.5px;font-weight:750;cursor:pointer;font-family:inherit;transition:all .15s}
.tab svg{width:17px;height:17px}
.tab:hover{color:var(--txt)}
.tab.active{background:var(--grn);color:#001a0c;border-color:var(--grn)}
.tabpane{display:none}
.tabpane.active{display:block}
.steps{margin:0;padding-left:22px;display:flex;flex-direction:column;gap:10px;color:#dcdcdc;font-size:15px}
.steps li::marker{color:var(--grn);font-weight:800}
.steps b{color:var(--txt)}
.note{margin:12px 0 0;color:var(--dim);font-size:13px}
.feat-grid{grid-template-columns:repeat(4,1fr)}
.feat{display:flex;flex-direction:column;gap:9px;transition:border-color .15s,transform .15s}
.feat:hover{border-color:#242424;transform:translateY(-2px)}
.ico{width:38px;height:38px;border-radius:11px;display:flex;align-items:center;justify-content:center;background:rgba(29,214,111,.09);border:1px solid #10361f;color:var(--grn)}
.ico svg{width:19px;height:19px}
.feat h3{margin:0;font-size:16.5px}
.feat p{margin:0;color:var(--mut);font-size:14px}
.faq{display:flex;flex-direction:column;gap:10px}
.faq details{background:var(--card);border:1px solid var(--line);border-radius:14px;overflow:hidden}
.faq summary{list-style:none;cursor:pointer;padding:16px 46px 16px 18px;font-weight:750;font-size:15.5px;position:relative}
.faq summary::-webkit-details-marker{display:none}
.faq summary:after{content:"+";position:absolute;right:18px;top:50%;transform:translateY(-50%);color:var(--org);font-size:22px;font-weight:500;line-height:1}
.faq details[open] summary:after{content:"–"}
.faq details p{margin:0;padding:0 18px 16px;color:var(--mut);font-size:14.5px}
.foot{margin-top:56px;padding-top:22px;border-top:1px solid var(--line);display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;color:var(--dim);font-size:13px}
.foot-links{display:flex;gap:16px;flex-wrap:wrap}
.foot a{color:var(--mut)}
.foot a:hover{color:var(--grn)}
@media(max-width:820px){.feat-grid{grid-template-columns:repeat(2,1fr)}.links{display:none}}
@media(max-width:620px){.addr-grid{grid-template-columns:1fr}.feat-grid{grid-template-columns:1fr}.hero{padding-top:42px}.nav-in{padding:11px 16px}.wrap{padding:0 16px 52px}.cta .btn{flex:1 1 auto}.section{padding-top:42px}}
@media(prefers-reduced-motion:reduce){*{transition:none!important;scroll-behavior:auto!important}}
</style>
</head>
<body>
<header class="nav">
  <div class="nav-in">
    <a class="brand" href="/">RUDA <b>DNS</b></a>
    <nav class="links">
      <a href="#setup">Настройка</a>
      <a href="#features">Возможности</a>
      <a href="#faq">Вопросы</a>
    </nav>
    <span class="pill">Бесплатно</span>
  </div>
</header>

<main class="wrap">
  <section class="hero">
    <div class="kicker"><i></i>Android · Windows · Бесплатно</div>
    <h1>Один DNS — <span>ИИ</span>, игры и интернет <em>без рекламы</em></h1>
    <p class="lead">Подключите <b style="color:var(--txt);font-weight:700">dns.rudadns.online</b> на Android или Windows. ChatGPT, Claude, Gemini, YouTube, TikTok и Brawl Stars открываются, реклама блокируется.</p>
    <div class="cta">
      <a class="btn" href="#setup">Как подключить</a>
      <a class="btn alt" href="#check">Проверить подключение</a>
    </div>
    <div class="check" id="check">
      <div class="banner wait" id="banner" role="status" aria-live="polite">Проверяем подключение…</div>
      <div class="check-row">
        <button class="btn small" id="checkBtn" type="button">Проверить подключение</button>
        <span class="hint" id="sthint">Проверим, идут ли запросы через dns.rudadns.online</span>
      </div>
    </div>
  </section>

  <section id="servers" class="section">
    <h2>Адреса для подключения</h2>
    <p class="sec-sub">Выберите своё устройство. Нажмите «Скопировать» и вставьте адрес в настройках.</p>
    <div class="grid addr-grid">
      <div class="card addr">
        <div class="tag"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="2" width="12" height="20" rx="2"/><path d="M11 18h2"/></svg>Android · Частный DNS</div>
        <code class="val">dns.rudadns.online</code>
        <button class="copy" data-copy="dns.rudadns.online" type="button">Скопировать</button>
      </div>
      <div class="card addr">
        <div class="tag"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="4" width="20" height="14" rx="2"/><path d="M8 22h8M12 18v4"/></svg>Windows и браузеры · Защищённый DNS</div>
        <code class="val">https://dns.rudadns.online/dns-query</code>
        <button class="copy" data-copy="https://dns.rudadns.online/dns-query" type="button">Скопировать</button>
      </div>
    </div>
  </section>

  <section id="setup" class="section">
    <h2>Как настроить</h2>
    <p class="sec-sub">Подключение занимает меньше минуты — выберите свою платформу.</p>
    <div class="tabs" role="tablist" aria-label="Платформа">
      <button class="tab active" id="tabbtn-android" data-tab="android" type="button" role="tab" aria-selected="true" aria-controls="tab-android" tabindex="0"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="2" width="12" height="20" rx="2"/><path d="M11 18h2"/></svg>Android</button>
      <button class="tab" id="tabbtn-win" data-tab="win" type="button" role="tab" aria-selected="false" aria-controls="tab-win" tabindex="-1"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="4" width="20" height="14" rx="2"/><path d="M8 22h8M12 18v4"/></svg>Windows и браузеры</button>
    </div>
    <div class="card tabpane active" id="tab-android" role="tabpanel" aria-labelledby="tabbtn-android" tabindex="0">
      <ol class="steps">
        <li>Откройте <b>Настройки → Сеть и интернет → Частный DNS</b> (на некоторых прошивках: <b>Подключения → Другие настройки → Частный DNS</b>).</li>
        <li>Выберите <b>Имя хоста провайдера</b> и введите <code>dns.rudadns.online</code>.</li>
        <li>Нажмите <b>Сохранить</b>.</li>
        <li>Вернитесь на эту страницу и нажмите <b>Проверить подключение</b> — статус станет зелёным.</li>
      </ol>
    </div>
    <div class="card tabpane" id="tab-win" role="tabpanel" aria-labelledby="tabbtn-win" tabindex="0">
      <ol class="steps">
        <li><b>Chrome / Edge:</b> Настройки → Конфиденциальность и безопасность → Безопасный DNS → выберите «Свой» (или «Пользовательский»).</li>
        <li>Вставьте <code>https://dns.rudadns.online/dns-query</code> и нажмите <b>Сохранить</b>.</li>
        <li><b>Firefox:</b> Настройки → Основные → Настройки сети → Включить DNS через HTTPS → «Свой» → укажите тот же адрес.</li>
        <li>Готово — проверьте подключение на этой странице.</li>
      </ol>
    </div>
  </section>

  <section id="features" class="section">
    <h2>Что даёт RUDA DNS</h2>
    <p class="sec-sub">Один адрес — и больше возможностей каждый день.</p>
    <div class="grid feat-grid">
      <div class="card feat">
        <div class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3z"/><path d="M19 16l.8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8L19 16z"/></svg></div>
        <h3>Доступ к ИИ</h3>
        <p>ChatGPT, Claude, Gemini и AI Studio открываются через наш сервер.</p>
      </div>
      <div class="card feat">
        <div class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6l8-3z"/><path d="M9 12l2 2 4-4"/></svg></div>
        <h3>Без рекламы</h3>
        <p>Рекламные и трекерные домены блокируются на уровне DNS.</p>
      </div>
      <div class="card feat">
        <div class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7 11l10-5v12L7 13H4v-2h3z"/><path d="M9 13v6H7"/></svg></div>
        <h3>Brawl Stars</h3>
        <p>Игровой трафик Brawl Stars проходит через наш сервер.</p>
      </div>
      <div class="card feat">
        <div class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="5" width="20" height="14" rx="3"/><path d="M10 9l5 3-5 3V9z"/></svg></div>
        <h3>YouTube и TikTok</h3>
        <p>Видео и лента открываются через наше подключение.</p>
      </div>
    </div>
  </section>

  <section id="faq" class="section">
    <h2>Частые вопросы</h2>
    <div class="faq">
      <details><summary>RUDA DNS правда бесплатный?</summary><p>Да, сейчас сервис работает бесплатно.</p></details>
      <details><summary>Нужно ли что-то устанавливать?</summary><p>Нет. На Android достаточно ввести адрес в настройках частного DNS, на Windows и в браузере — включить защищённый DNS.</p></details>
      <details><summary>Что открывается через RUDA DNS?</summary><p>ChatGPT, Claude, Gemini и AI Studio, YouTube, TikTok, а также Brawl Stars. Реклама и трекеры блокируются.</p></details>
      <details><summary>Какие устройства поддерживаются?</summary><p>Android и Windows, включая браузеры Chrome, Edge и Firefox.</p></details>
    </div>
  </section>

  <div class="foot">
    <div>RUDA DNS · rudadns.online · 2026</div>
    <div class="foot-links">
      <a href="/privacy">Политика конфиденциальности</a>
      <a href="/terms">Условия использования</a>
    </div>
  </div>
</main>
<script>
const $=s=>document.querySelector(s);
const $$=s=>Array.from(document.querySelectorAll(s));
function rh(n){let s='';crypto.getRandomValues(new Uint8Array(n)).forEach(b=>s+=b.toString(16).padStart(2,'0'));return s}
let checking=false;
async function checkConn(){
  if(checking) return; checking=true;
  const banner=$('#banner'), hint=$('#sthint'), btn=$('#checkBtn');
  banner.className='banner wait'; banner.textContent='Проверяем подключение…';
  btn.disabled=true;
  const t=rh(4);
  try{fetch('https://'+t+'.dns.rudadns.online/',{mode:'no-cors',cache:'no-store'}).catch(()=>{})}catch(e){}
  await new Promise(r=>setTimeout(r,1400));
  try{
    const j=await (await fetch('/api/check?probe='+t,{cache:'no-store'})).json();
    if(j.dns){banner.className='banner ok'; banner.textContent='DNS настроен — запросы идут через RUDA DNS'; hint.textContent='Доступ к ИИ, YouTube, TikTok и Brawl Stars активен, реклама блокируется.'}
    else{banner.className='banner bad'; banner.textContent='DNS пока не настроен'; hint.textContent='Включите Частный DNS → dns.rudadns.online и повторите проверку.'}
  }catch(e){banner.className='banner bad'; banner.textContent='Не удалось проверить подключение'; hint.textContent='Проверьте интернет и попробуйте ещё раз.'}
  btn.disabled=false; checking=false;
}
$('#checkBtn').onclick=checkConn;
checkConn();
$$('.copy').forEach(b=>b.onclick=async()=>{
  const v=b.dataset.copy, old=b.textContent;
  try{ await navigator.clipboard.writeText(v); b.textContent='Скопировано'; }
  catch(e){ const ta=document.createElement('textarea'); ta.value=v; ta.style.cssText='position:fixed;left:-9999px;top:0;opacity:0'; document.body.appendChild(ta); ta.select(); try{document.execCommand('copy'); b.textContent='Скопировано';}catch(_){} ta.remove(); }
  setTimeout(()=>b.textContent=old,1400);
});
function selectTab(t){
  $$('.tab').forEach(x=>{const on=x===t;x.classList.toggle('active',on);x.setAttribute('aria-selected',on?'true':'false');x.tabIndex=on?0:-1;});
  $$('.tabpane').forEach(p=>p.classList.toggle('active',p.id==='tab-'+t.dataset.tab));
}
$$('.tab').forEach(t=>{
  t.addEventListener('click',()=>selectTab(t));
  t.addEventListener('keydown',e=>{
    if(e.key!=='ArrowLeft'&&e.key!=='ArrowRight')return;
    e.preventDefault();
    const tabs=$$('.tab'), i=tabs.indexOf(t), n=tabs[(i+(e.key==='ArrowRight'?1:tabs.length-1))%tabs.length];
    selectTab(n); n.focus();
  });
});
document.addEventListener('contextmenu',e=>e.preventDefault());
document.addEventListener('selectstart',e=>e.preventDefault());
</script>
</body>
</html>`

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

Sitemap: https://rudadns.online/sitemap.xml
`

const sitemapXML = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://rudadns.online/</loc>
    <changefreq>weekly</changefreq>
    <priority>1.0</priority>
  </url>
  <url>
    <loc>https://rudadns.online/privacy</loc>
    <changefreq>monthly</changefreq>
    <priority>0.3</priority>
  </url>
  <url>
    <loc>https://rudadns.online/terms</loc>
    <changefreq>monthly</changefreq>
    <priority>0.3</priority>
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
