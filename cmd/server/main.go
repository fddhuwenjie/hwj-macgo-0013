package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"keyrotation/application"
	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/query"
	"keyrotation/recovery"
	"keyrotation/repository"
	"keyrotation/scheduler"
)

func main() {
	selfCheck := flag.Bool("self-check", false, "run self-check and exit")
	flag.Parse()

	if *selfCheck {
		if err := runSelfCheck(); err != nil {
			fmt.Fprintf(os.Stderr, "self-check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("self-check passed")
		os.Exit(0)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 初始化持久化存储
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	os.MkdirAll(dataDir, 0755)

	store, err := repository.NewFileStore(dataDir)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	rec := recovery.NewRecovery(store)
	if err := rec.Recover(context.Background()); err != nil {
		log.Fatalf("recover: %v", err)
	}

	auditLog := audit.NewFileAuditLog(dataDir)
	sched := scheduler.NewScheduler(store, auditLog, time.Minute)
	go sched.Run(context.Background())

	app := application.NewService(store, auditLog, sched)
	qsvc := query.NewService(store)

	handler := newHTTPHandler(app, qsvc, store, auditLog)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	go func() {
		log.Printf("listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

func runSelfCheck() error {
	// 使用临时目录进行真实运行自检
	tmpDir, err := os.MkdirTemp("", "keyrotation-selfcheck-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	store, err := repository.NewFileStore(tmpDir)
	if err != nil {
		return err
	}
	rec := recovery.NewRecovery(store)
	if err := rec.Recover(context.Background()); err != nil {
		return err
	}
	auditLog := audit.NewFileAuditLog(tmpDir)
	sched := scheduler.NewScheduler(store, auditLog, time.Millisecond*100)
	app := application.NewService(store, auditLog, sched)

	// 创建范围、密钥、版本，执行完整状态链
	scopeID := domain.ScopeID("scope-self")
	if err := app.RegisterScope(context.Background(), scopeID, "self"); err != nil {
		return err
	}
	keyID := domain.KeyID("key-self")
	if err := app.RegisterKey(context.Background(), scopeID, keyID, "AES", "encryption"); err != nil {
		return err
	}
	verID := domain.VersionID("ver-self-1")
	if err := app.RegisterVersion(context.Background(), scopeID, keyID, verID); err != nil {
		return err
	}
	if err := app.PreEnableVersion(context.Background(), scopeID, verID, time.Now().Add(-time.Hour), time.Now().Add(time.Hour)); err != nil {
		return err
	}
	if err := app.PromoteToCandidate(context.Background(), scopeID, verID); err != nil {
		return err
	}
	if err := app.SwitchPrimary(context.Background(), scopeID, verID); err != nil {
		return err
	}
	if err := app.EnterGrace(context.Background(), scopeID, verID); err != nil {
		return err
	}
	if err := app.RevokeVersion(context.Background(), scopeID, verID, "self-check"); err != nil {
		return err
	}
	if err := app.ArchiveVersion(context.Background(), scopeID, verID, "self-check"); err != nil {
		return err
	}
	return nil
}

func newHTTPHandler(app *application.Service, qsvc *query.Service, store *repository.FileStore, auditLog *audit.FileAuditLog) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", serveFrontend)
	mux.HandleFunc("/api/scopes", handleScopes(app, qsvc))
	mux.HandleFunc("/api/keys", handleKeys(app, qsvc))
	mux.HandleFunc("/api/versions", handleVersions(app, qsvc))
	mux.HandleFunc("/api/todos", handleTodos(qsvc))
	mux.HandleFunc("/api/audit", handleAudit(auditLog))
	return mux
}

func serveFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func handleScopes(app *application.Service, qsvc *query.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			list, _ := qsvc.ListScopes(r.Context())
			writeJSON(w, list)
		case http.MethodPost:
			// 简化处理，从表单读取
			id := r.FormValue("id")
			name := r.FormValue("name")
			if err := app.RegisterScope(r.Context(), domain.ScopeID(id), name); err != nil {
				writeJSONError(w, err)
				return
			}
			writeJSON(w, map[string]string{"status": "ok"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func handleKeys(app *application.Service, qsvc *query.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			list, _ := qsvc.ListKeys(r.Context())
			writeJSON(w, list)
		case http.MethodPost:
			scopeID := r.FormValue("scope_id")
			keyID := r.FormValue("key_id")
			algorithm := r.FormValue("algorithm")
			purpose := r.FormValue("purpose")
			if err := app.RegisterKey(r.Context(), domain.ScopeID(scopeID), domain.KeyID(keyID), algorithm, purpose); err != nil {
				writeJSONError(w, err)
				return
			}
			writeJSON(w, map[string]string{"status": "ok"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func handleVersions(app *application.Service, qsvc *query.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			list, _ := qsvc.ListVersions(r.Context())
			writeJSON(w, list)
		case http.MethodPost:
			action := r.FormValue("action")
			scopeID := r.FormValue("scope_id")
			versionID := r.FormValue("version_id")
			ctx := r.Context()
			var err error
			switch action {
			case "register":
				keyID := r.FormValue("key_id")
				err = app.RegisterVersion(ctx, domain.ScopeID(scopeID), domain.KeyID(keyID), domain.VersionID(versionID))
			case "preenable":
				start, _ := time.Parse(time.RFC3339, r.FormValue("start"))
				end, _ := time.Parse(time.RFC3339, r.FormValue("end"))
				err = app.PreEnableVersion(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID), start, end)
			case "candidate":
				err = app.PromoteToCandidate(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID))
			case "switch":
				err = app.SwitchPrimary(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID))
			case "grace":
				err = app.EnterGrace(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID))
			case "revoke":
				reason := r.FormValue("reason")
				err = app.RevokeVersion(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID), reason)
			case "archive":
				reason := r.FormValue("reason")
				err = app.ArchiveVersion(ctx, domain.ScopeID(scopeID), domain.VersionID(versionID), reason)
			default:
				err = domain.ErrInvalidAction
			}
			if err != nil {
				writeJSONError(w, err)
				return
			}
			writeJSON(w, map[string]string{"status": "ok"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func handleTodos(qsvc *query.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		todos, err := qsvc.TodoSummary(r.Context())
		if err != nil {
			writeJSONError(w, err)
			return
		}
		writeJSON(w, todos)
	}
}

func handleAudit(auditLog *audit.FileAuditLog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		records, err := auditLog.Read(r.Context(), 100)
		if err != nil {
			writeJSONError(w, err)
			return
		}
		writeJSON(w, records)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(v)
	w.Write(b)
}

func writeJSONError(w http.ResponseWriter, err error) {
	w.WriteHeader(http.StatusBadRequest)
	writeJSON(w, map[string]string{"error": err.Error()})
}

const indexHTML = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>密钥轮换元数据引擎</title>
<style>
body { font-family: sans-serif; margin: 2rem; background: #f5f5f5; color: #333; }
h1 { color: #1a1a2e; }
.section { background: #fff; padding: 1rem 1.5rem; margin-bottom: 1.5rem; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,.1); }
table { border-collapse: collapse; width: 100%; margin-top: .5rem; }
th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
th { background: #f0f0f0; }
button { background: #1a1a2e; color: #fff; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; }
button:hover { background: #333; }
input, select { padding: 6px; margin-right: 6px; border: 1px solid #ccc; border-radius: 4px; }
.error { color: #c00; }
</style>
</head>
<body>
<h1>密钥轮换元数据引擎</h1>
<div class="section" id="scopes">
  <h2>使用范围</h2>
  <form id="scope-form">
    <input type="text" name="id" placeholder="范围ID" required>
    <input type="text" name="name" placeholder="名称" required>
    <button type="submit">注册范围</button>
  </form>
  <div id="scope-list"></div>
</div>
<div class="section" id="keys">
  <h2>密钥元数据</h2>
  <form id="key-form">
    <input type="text" name="scope_id" placeholder="范围ID" required>
    <input type="text" name="key_id" placeholder="密钥ID" required>
    <input type="text" name="algorithm" placeholder="算法" value="AES">
    <input type="text" name="purpose" placeholder="用途" value="encryption">
    <button type="submit">注册密钥</button>
  </form>
  <div id="key-list"></div>
</div>
<div class="section" id="versions">
  <h2>版本操作</h2>
  <form id="version-form">
    <input type="text" name="scope_id" placeholder="范围ID" required>
    <input type="text" name="version_id" placeholder="版本ID" required>
    <input type="text" name="key_id" placeholder="密钥ID" (注册时必填)>
    <input type="datetime-local" name="start" placeholder="启用开始">
    <input type="datetime-local" name="end" placeholder="启用结束">
    <select name="action">
      <option value="register">登记</option>
      <option value="preenable">预启用</option>
      <option value="candidate">候选</option>
      <option value="switch">切换主版本</option>
      <option value="grace">进入宽限</option>
      <option value="revoke">撤销</option>
      <option value="archive">归档</option>
    </select>
    <input type="text" name="reason" placeholder="原因">
    <button type="submit">执行</button>
  </form>
  <div id="version-list"></div>
</div>
<div class="section" id="todos">
  <h2>待办摘要</h2>
  <button onclick="loadTodos()">刷新</button>
  <div id="todo-list"></div>
</div>
<div class="section" id="audit">
  <h2>审计链</h2>
  <button onclick="loadAudit()">加载审计</button>
  <div id="audit-list"></div>
</div>
<script>
async function api(url, opts) { const r = await fetch(url, opts); if (!r.ok) { const e = await r.json(); throw new Error(e.error||r.statusText); } return r.json(); }
async function loadScopes() { const data = await api('/api/scopes'); document.getElementById('scope-list').innerHTML = renderList(data); }
async function loadKeys() { const data = await api('/api/keys'); document.getElementById('key-list').innerHTML = renderList(data); }
async function loadVersions() { const data = await api('/api/versions'); document.getElementById('version-list').innerHTML = renderList(data); }
async function loadTodos() { const data = await api('/api/todos'); document.getElementById('todo-list').innerHTML = renderList(data); }
async function loadAudit() { const data = await api('/api/audit'); document.getElementById('audit-list').innerHTML = renderList(data); }
function renderList(data) { if (!Array.isArray(data) || data.length===0) return '<p>无数据</p>'; const keys = Object.keys(data[0]); let html = '<table><tr>' + keys.map(k=>'<th>'+k+'</th>').join('') + '</tr>'; data.forEach(item=>{ html += '<tr>' + keys.map(k=>'<td>'+(item[k]??'')+'</td>').join('') + '</tr>'; }); html += '</table>'; return html; }
document.getElementById('scope-form').addEventListener('submit', async(e)=>{ e.preventDefault(); const fd = new FormData(e.target); await api('/api/scopes', {method:'POST', body:fd}); e.target.reset(); loadScopes(); });
document.getElementById('key-form').addEventListener('submit', async(e)=>{ e.preventDefault(); const fd = new FormData(e.target); await api('/api/keys', {method:'POST', body:fd}); e.target.reset(); loadKeys(); });
document.getElementById('version-form').addEventListener('submit', async(e)=>{ e.preventDefault(); const fd = new FormData(e.target); await api('/api/versions', {method:'POST', body:fd}); e.target.reset(); loadVersions(); loadTodos(); });
loadScopes(); loadKeys(); loadVersions(); loadTodos(); loadAudit();
</script>
</body>
</html>`
