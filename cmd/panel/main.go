package main

import (
	"bufio"
	"compress/gzip"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed og.jpg
var ogJPG []byte

//go:embed index.html
var pageHTML string

//go:embed site.js
var siteJS []byte

//go:embed three.module.js
var threeJS []byte

//go:embed brawl.png
var brawlPNG []byte

//go:embed logos
var logosFS embed.FS

//go:embed space
var spaceFS embed.FS

func compressible(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	switch {
	case strings.HasPrefix(ct, "text/"):
		return true
	case ct == "application/json", ct == "application/xml", ct == "application/javascript", ct == "image/svg+xml":
		return true
	}
	return false
}

type gzipWriter struct {
	http.ResponseWriter
	gz         *gzip.Writer
	decided    bool
	header     bool
	compressed bool
}

func (g *gzipWriter) decide() {
	if g.decided {
		return
	}
	g.decided = true
	if g.Header().Get("Content-Encoding") != "" || !compressible(g.Header().Get("Content-Type")) {
		return
	}
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Del("Content-Length")
	g.Header().Add("Vary", "Accept-Encoding")
	g.gz = gzip.NewWriter(g.ResponseWriter)
	g.compressed = true
}

func (g *gzipWriter) WriteHeader(code int) {
	if !g.header {
		g.header = true
		g.decide()
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Write(p []byte) (int, error) {
	if !g.header {
		g.WriteHeader(http.StatusOK)
	}
	if g.compressed {
		return g.gz.Write(p)
	}
	return g.ResponseWriter.Write(p)
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		next.ServeHTTP(gw, r)
		if gw.gz != nil {
			gw.gz.Close()
		}
	})
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self' https://*.dns.rudadns.online; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if strings.EqualFold(host, "www.rudadns.online") &&
			(r.Method == http.MethodGet || r.Method == http.MethodHead) &&
			!strings.HasPrefix(r.URL.Path, "/.well-known/acme-challenge/") {
			http.Redirect(w, r, "https://rudadns.online"+r.URL.RequestURI(), http.StatusMovedPermanently)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("X-Robots-Tag", "noindex")
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

type Plan struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
	Price int    `json:"price"`
	Days  int    `json:"days"`
	Beta  bool   `json:"beta,omitempty"`
}

var plans = []Plan{
	{ID: "chatgpt", Title: "ChatGPT", Desc: "Доступ к chatgpt.com через финский IP", Price: 0, Days: 30},
	{ID: "claude", Title: "Claude", Desc: "Доступ к claude.ai и anthropic.com", Price: 0, Days: 30},
	{ID: "gemini", Title: "Gemini", Desc: "Доступ к gemini.google.com и AI Studio", Price: 0, Days: 30},
	{ID: "combo", Title: "ChatGPT + Claude + Gemini", Desc: "Все ИИ одним подключением", Price: 0, Days: 30},
	{ID: "brawl_priority", Title: "Приоритет пинга Brawl Stars", Desc: "Игровой трафик в приоритете очереди", Price: 0, Days: 30, Beta: true},
}

func planByID(id string) (Plan, bool) {
	for _, p := range plans {
		if p.ID == id {
			return p, true
		}
	}
	return Plan{}, false
}

type Sub struct {
	HWID    string    `json:"hwid"`
	Plan    string    `json:"plan"`
	Expires time.Time `json:"expires"`
	Created time.Time `json:"created"`
}

type Order struct {
	ID      string    `json:"id"`
	HWID    string    `json:"hwid"`
	Plan    string    `json:"plan"`
	Contact string    `json:"contact"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}

type DB struct {
	Subs   map[string]Sub   `json:"subs"`
	Orders map[string]Order `json:"orders"`
}

type store struct {
	mu   sync.Mutex
	path string
	db   DB
}

func newStore(path string) *store {
	s := &store{path: path, db: DB{Subs: map[string]Sub{}, Orders: map[string]Order{}}}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &s.db)
		if s.db.Subs == nil {
			s.db.Subs = map[string]Sub{}
		}
		if s.db.Orders == nil {
			s.db.Orders = map[string]Order{}
		}
	}
	return s
}

func (s *store) saveLocked() {
	os.MkdirAll(filepath.Dir(s.path), 0o755)
	b, _ := json.MarshalIndent(s.db, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err == nil {
		os.Rename(tmp, s.path)
	}
}

type qline struct {
	ts   time.Time
	ip   string
	name string
	dec  string
}

func recentLines(path string, since time.Time) []qline {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > 4<<20 {
		f.Seek(st.Size()-4<<20, io.SeekStart)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	var out []qline
	first := true
	if st, err := f.Stat(); err == nil && st.Size() > 4<<20 {
		// skip possibly broken first line after seek
		first = false
	}
	for sc.Scan() {
		line := sc.Text()
		if first {
			first = false
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		ts, err := time.Parse(time.RFC3339, parts[0])
		if err != nil || ts.Before(since) {
			continue
		}
		out = append(out, qline{ts: ts, ip: parts[1], name: strings.ToLower(strings.TrimSuffix(parts[2], ".")), dec: parts[4]})
	}
	return out
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8444", "TLS listen addr")
	httpAddr := flag.String("http", ":80", "HTTP redirect listen addr (empty disables)")
	acmeDir := flag.String("acme", "/var/www/acme", "ACME webroot dir")
	cert := flag.String("cert", "/etc/letsencrypt/live/dns.rudadns.online/fullchain.pem", "cert")
	key := flag.String("key", "/etc/letsencrypt/live/dns.rudadns.online/privkey.pem", "key")
	qlog := flag.String("qlog", "/var/log/dnsgate/queries.log", "dns query log")
	dbPath := flag.String("db", "/var/lib/dnsgate/subs.json", "subs db")
	apkPath := flag.String("apk", "/opt/dnsgate/ruda-dns.apk", "apk file to serve at /download")
	admin := flag.String("admin", "", "admin token")
	contact := flag.String("contact", "", "buy contact shown to clients")
	flag.Parse()
	if *admin == "" {
		*admin = os.Getenv("PANEL_ADMIN")
	}
	st := newStore(*dbPath)

	acmeHandler := func(w http.ResponseWriter, r *http.Request) bool {
		const prefix = "/.well-known/acme-challenge/"
		if !strings.HasPrefix(r.URL.Path, prefix) {
			return false
		}
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
			http.NotFound(w, r)
			return true
		}
		http.ServeFile(w, r, filepath.Join(*acmeDir, ".well-known", "acme-challenge", name))
		return true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if acmeHandler(w, r) {
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/privacy", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/privacy" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		io.WriteString(w, privacyHTML)
	})
	mux.HandleFunc("/terms", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/terms" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		io.WriteString(w, termsHTML)
	})
	mux.HandleFunc("/llms.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		io.WriteString(w, llmsTxt)
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		io.WriteString(w, robotsTxt)
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		io.WriteString(w, sitemapXML)
	})
	mux.HandleFunc("/logo.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		io.WriteString(w, logoSVG)
	})
	mux.HandleFunc("/og.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(ogJPG)
	})
	mux.HandleFunc("/site.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		w.Write(siteJS)
	})
	mux.HandleFunc("/three.module.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Write(threeJS)
	})
	mux.HandleFunc("/brawl.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Write(brawlPNG)
	})
	logoSub, err := fs.Sub(logosFS, "logos")
	if err != nil {
		log.Fatalf("logos: %v", err)
	}
	mux.Handle("/logos/", http.StripPrefix("/logos/", http.FileServer(http.FS(logoSub))))
	spaceSub, err := fs.Sub(spaceFS, "space")
	if err != nil {
		log.Fatalf("space: %v", err)
	}
	mux.Handle("/space/", http.StripPrefix("/space/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.FileServer(http.FS(spaceSub)).ServeHTTP(w, r)
	})))
	mux.HandleFunc("/api/plans", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, plans)
	})
	mux.HandleFunc("/api/check", func(w http.ResponseWriter, r *http.Request) {
		probe := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.URL.Query().Get("probe")), "."))
		now := time.Now().UTC()
		lines := recentLines(*qlog, now.Add(-24*time.Hour))
		dnsOK := false
		for _, l := range lines {
			if probe != "" && time.Since(l.ts) < 60*time.Second && (l.name == probe || strings.HasPrefix(l.name, probe+".")) {
				dnsOK = true
				break
			}
		}
		writeJSON(w, 200, map[string]any{
			"dns":  dnsOK,
			"time": now,
		})
	})
	mux.HandleFunc("/download", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(*apkPath); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		w.Header().Set("Content-Disposition", `attachment; filename="ruda-dns.apk"`)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFile(w, r, *apkPath)
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		hwid := strings.TrimSpace(r.URL.Query().Get("hwid"))
		st.mu.Lock()
		sub, ok := st.db.Subs[hwid]
		st.mu.Unlock()
		if hwid == "" || !ok {
			writeJSON(w, 200, map[string]any{"active": false})
			return
		}
		writeJSON(w, 200, map[string]any{
			"active":  sub.Expires.After(time.Now()),
			"plan":    sub.Plan,
			"expires": sub.Expires,
		})
	})
	mux.HandleFunc("/api/order", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			HWID    string `json:"hwid"`
			Plan    string `json:"plan"`
			Contact string `json:"contact"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad json"})
			return
		}
		req.HWID = strings.TrimSpace(req.HWID)
		if len(req.HWID) < 6 {
			writeJSON(w, 400, map[string]string{"error": "нужен HWID (мин. 6 символов)"})
			return
		}
		if _, ok := planByID(req.Plan); !ok {
			writeJSON(w, 400, map[string]string{"error": "unknown plan"})
			return
		}
		ord := Order{ID: randHex(4), HWID: req.HWID, Plan: req.Plan, Contact: req.Contact, Status: "pending", Created: time.Now().UTC()}
		st.mu.Lock()
		st.db.Orders[ord.ID] = ord
		st.saveLocked()
		st.mu.Unlock()
		writeJSON(w, 200, map[string]any{"order": ord, "contact": *contact})
	})
	mux.HandleFunc("/api/admin/activate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Token string `json:"token"`
			HWID  string `json:"hwid"`
			Plan  string `json:"plan"`
			Days  int    `json:"days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad json"})
			return
		}
		if *admin == "" || req.Token != *admin {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		p, ok := planByID(req.Plan)
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "unknown plan"})
			return
		}
		days := req.Days
		if days <= 0 {
			days = p.Days
		}
		req.HWID = strings.TrimSpace(req.HWID)
		if req.HWID == "" {
			writeJSON(w, 400, map[string]string{"error": "hwid required"})
			return
		}
		now := time.Now().UTC()
		st.mu.Lock()
		exp := now.Add(time.Duration(days) * 24 * time.Hour)
		if old, ok := st.db.Subs[req.HWID]; ok && old.Expires.After(now) {
			exp = old.Expires.Add(time.Duration(days) * 24 * time.Hour)
		}
		sub := Sub{HWID: req.HWID, Plan: req.Plan, Expires: exp, Created: now}
		st.db.Subs[req.HWID] = sub
		st.saveLocked()
		st.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true, "sub": sub})
	})
	mux.HandleFunc("/api/admin/order", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Token string `json:"token"`
			ID    string `json:"id"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if *admin == "" || req.Token != *admin {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		st.mu.Lock()
		ord, ok := st.db.Orders[req.ID]
		if !ok {
			st.mu.Unlock()
			writeJSON(w, 404, map[string]string{"error": "order not found"})
			return
		}
		p, _ := planByID(ord.Plan)
		now := time.Now().UTC()
		exp := now.Add(time.Duration(p.Days) * 24 * time.Hour)
		if old, ok := st.db.Subs[ord.HWID]; ok && old.Expires.After(now) {
			exp = old.Expires.Add(time.Duration(p.Days) * 24 * time.Hour)
		}
		st.db.Subs[ord.HWID] = Sub{HWID: ord.HWID, Plan: ord.Plan, Expires: exp, Created: now}
		ord.Status = "paid"
		st.db.Orders[ord.ID] = ord
		st.saveLocked()
		st.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true, "order": ord})
	})

	if *httpAddr != "" {
		go func() {
			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if acmeHandler(w, r) {
					return
				}
				host := r.Host
				if hh, _, err := net.SplitHostPort(host); err == nil {
					host = hh
				}
				host = strings.ToLower(host)
				switch host {
				case "rudadns.online", "www.rudadns.online", "dns.rudadns.online":
				default:
					http.NotFound(w, r)
					return
				}
				http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusMovedPermanently)
			})
			log.Printf("http redirect listening on %s", *httpAddr)
			if err := http.ListenAndServe(*httpAddr, secureHeaders(h)); err != nil {
				log.Printf("http redirect: %v", err)
			}
		}()
	}
	log.Printf("panel listening on https://%s (admin=%v contact=%q)", *listen, *admin != "", *contact)
	err = http.ListenAndServeTLS(*listen, *cert, *key, secureHeaders(gzipMiddleware(mux)))
	if err != nil {
		log.Fatalf("serve: %v", err)
	}
}
