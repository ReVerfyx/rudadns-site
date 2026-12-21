# Деплой сайта RUDA DNS

Сайт — Go-бинарь `panel`, который вшивает HTML/JS/картинки через `//go:embed`. Статики в `/var/www` нет.

## 1. Сборка

Нужен Go 1.22+.

```bash
go vet ./...
go build -trimpath -ldflags "-s -w" -o build/panel ./cmd/panel
```

Проверить, что бинарник собрался:

```bash
ls -lh build/panel
```

## 2. Что известно про прод

| Что | Где |
|---|---|
| Бинарь | `/opt/dnsgate/panel` |
| systemd | `panel.service` |
| Сертификат | `/etc/letsencrypt/live/dns.rudadns.online/fullchain.pem` |
| Ключ | `/etc/letsencrypt/live/dns.rudadns.online/privkey.pem` |
| База подписок | `/var/lib/dnsgate/subs.json` |
| Журнал DNS | `/var/log/dnsgate/queries.log` |
| APK | `/opt/dnsgate/ruda-dns.apk` |

Ожидаемая схема: nginx принимает 443 и проксирует на Go-панель `127.0.0.1:8444`. Go-панель также слушает HTTP `:80` для ACME/редиректа.

Перед деплоем снять фактическое состояние:

```bash
systemctl cat panel.service
systemctl status panel.service --no-pager
ls -lah /opt/dnsgate
ls -lah /etc/nginx/sites-enabled
nginx -T | grep -nE 'rudadns|8444|proxy_pass'
```

Если `panel.service` отсутствует или называется иначе — не угадывать, а найти фактический юнит:

```bash
systemctl list-units --type=service | grep -i panel
```

## 3. Деплой

Выполнять на VPS от root. Сначала бэкап, потом замена, потом рестарт.

```bash
TS=$(date +%s)
install -m 0755 build/panel /opt/dnsgate/panel.new
cp -a /opt/dnsgate/panel "/opt/dnsgate/panel.bak.$TS"
mv /opt/dnsgate/panel.new /opt/dnsgate/panel
systemctl restart panel.service
sleep 1
systemctl is-active panel.service
```

Проверить логи:

```bash
journalctl -u panel.service -n 80 --no-pager
```

## 4. Проверка после деплоя

```bash
curl -sI https://rudadns.online/
curl -sI http://rudadns.online/
curl -sI https://www.rudadns.online/
curl -s https://rudadns.online/robots.txt
curl -s https://rudadns.online/sitemap.xml
curl -s https://rudadns.online/llms.txt
curl -s https://rudadns.online/privacy
curl -s https://rudadns.online/terms
curl -s 'https://rudadns.online/api/check?probe=test'
```

Ожидаемо:

- главная — 200;
- HTTP — 301 на HTTPS;
- `www` — 301 на apex (после исправления);
- robots/sitemap/llms — 200;
- `/api/check` — JSON, не HTML;
- в логах нет `panic`, `tls`, `permission denied`.

## 5. Откат

```bash
systemctl stop panel.service
cp -a /opt/dnsgate/panel.bak.<timestamp> /opt/dnsgate/panel
systemctl start panel.service
systemctl is-active panel.service
```

Не удалять бэкапы, пока не проверены HTTPS, `/api/check` и `/download`.

## 6. Ограничения

- Из этой сессии SSH к VPS недоступен; команды выше выполняет владелец.
- Точный nginx-конфиг в репозитории отсутствует. Не утверждать, что редирект `www` уже настроен, без `curl -I`.
- Не коммитить `config.yaml`, APK, keystore, сертификаты и ключи.
- Не менять DNS-демон `dnsgate` при деплое сайта.
