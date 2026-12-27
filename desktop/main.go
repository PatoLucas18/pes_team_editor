// PESTeamEditor como programa de escritorio (Go + WebView2), igual que EditorOPD.exe.
// Este archivo es el servidor local; hace lo mismo que PESTeamEditor-Servidor.ps1 (mismas rutas /api).
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed PESTeamEditor.html
var embeddedPage []byte

//go:embed FAQ.html
var embeddedFAQ []byte

//go:embed FAQ_en.html
var embeddedFAQen []byte

const appTitle = "PES Team Editor"

// baseDir es la carpeta del exe (PESTeamEditor, dentro de la carpeta del juego).
var baseDir string

func main() {
	exe, err := os.Executable()
	if err != nil {
		showError(tr(!spanishUI(), "No pude ubicar PESTeamEditor.exe:", "Could not locate PESTeamEditor.exe:") + "\r\n" + err.Error())
		return
	}
	baseDir = filepath.Dir(exe)
	if f, e := os.OpenFile(filepath.Join(baseDir, "PESTeamEditor.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600); e == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	var listener net.Listener
	for port := 8791; port < 8800; port++ {
		if listener, err = net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
			break
		}
	}
	if listener == nil {
		showError(tr(!spanishUI(), "Los puertos locales 8791-8799 están ocupados.", "Local ports 8791-8799 are busy."))
		return
	}
	addr := listener.Addr().String()
	server := &http.Server{Handler: handler(addr), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if e := server.Serve(listener); e != nil && e != http.ErrServerClosed {
			log.Printf("servidor local: %v", e)
		}
	}()
	defer server.Close()
	log.Printf("iniciado: http://%s/", addr)
	runWindow("http://" + addr + "/")
}

// page usa el archivo que esté junto al exe (así se actualiza sin recompilar) o la copia incrustada.
func page(name string, fallback []byte) []byte {
	if b, e := os.ReadFile(filepath.Join(baseDir, name)); e == nil && len(b) > 0 {
		return b
	}
	return fallback
}

/* ---------- archivos permitidos: los elegidos en un diálogo y los que se detectan solos ---------- */
var (
	mu      sync.Mutex
	allowed = map[string]bool{}
)

func norm(p string) string { return strings.ToLower(filepath.Clean(p)) }
func allow(p string)       { mu.Lock(); allowed[norm(p)] = true; mu.Unlock() }
func isAllowed(p string) bool {
	mu.Lock()
	defer mu.Unlock()
	return p != "" && filepath.IsAbs(p) && allowed[norm(p)]
}
func exists(p string) bool { st, e := os.Stat(p); return e == nil && !st.IsDir() }

/* ---------- a partir del pes6.exe: AFS en su carpeta dat y Option File en Documentos ---------- */
func exeName(b []byte, at int, def string) string {
	if len(b) <= at+64 {
		return def
	}
	n := bytes.IndexByte(b[at:at+64], 0)
	if n < 0 {
		n = 64
	}
	s := string(b[at : at+n])
	if s == "" || strings.HasPrefix(s, ".") || strings.ContainsAny(s, `\/:*?"<>|`) {
		return def
	}
	for _, c := range []byte(s) {
		if c < 32 || c > 126 {
			return def
		}
	}
	return s
}

func findOption(game, name string) string {
	docs := documentsDir()
	if docs == "" {
		return ""
	}
	for n := 1; n <= 8; n++ {
		p := filepath.Join(docs, "KONAMI", game, "save", "folder"+strconv.Itoa(n), name)
		if exists(p) {
			return p
		}
	}
	return ""
}

// findPS2 busca un archivo del juego junto al SLES o en su carpeta dat.
func findPS2(exeFile, name string) string {
	dir := filepath.Dir(exeFile)
	for _, p := range []string{filepath.Join(dir, name), filepath.Join(dir, "dat", name)} {
		if exists(p) {
			return p
		}
	}
	return ""
}

func isELF(b []byte) bool { return len(b) > 4 && string(b[:4]) == "\x7fELF" }

func findRelated(exeFile string) (afs, of string) {
	b, _ := os.ReadFile(exeFile)
	if isELF(b) {
		return findPS2(exeFile, "0_TEXT.AFS"), ""
	}
	game := exeName(b, 0x77DCD0, "Pro Evolution Soccer 6")
	afsName := exeName(b, 0x77E18C, "0_text.afs")
	if !strings.HasSuffix(strings.ToLower(afsName), ".afs") {
		afsName = "0_text.afs"
	}
	ofName := exeName(b, 0xA88120, "KONAMI-WIN32PES6OPT")
	if !strings.HasPrefix(ofName, "KONAMI") {
		ofName = "KONAMI-WIN32PES6OPT"
	}
	return filepath.Join(filepath.Dir(exeFile), "dat", afsName), findOption(game, ofName)
}

// addRelated autoriza y agrega las rutas que existen.
func addRelated(out map[string]string, afs, of string) {
	for k, p := range map[string]string{"afs": afs, "of": of} {
		if p != "" && exists(p) {
			allow(p)
			out[k] = p
		}
	}
}

/* ---------- rutas ---------- */
func sendJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

// backupOnce copia el original a archivo.editor.bak la primera vez que se guarda.
func backupOnce(p string) error {
	if !exists(p) || exists(p+".editor.bak") {
		return nil
	}
	return copyFile(p, p+".editor.bak")
}

func handler(addr string) http.Handler {
	_, port, _ := net.SplitHostPort(addr)
	mux := http.NewServeMux()
	html := func(w http.ResponseWriter, b []byte) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/index.html", "/PESTeamEditor.html":
			html(w, page("PESTeamEditor.html", embeddedPage))
		case "/FAQ_en.html":
			html(w, page("FAQ_en.html", embeddedFAQen))
		case "/FAQ.html":
			html(w, page("FAQ.html", embeddedFAQ))
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "pesteameditor") })
	mux.HandleFunc("/api/auto", func(w http.ResponseWriter, r *http.Request) {
		game := filepath.Dir(baseDir)
		out := map[string]string{}
		if exe := filepath.Join(game, "pes6.exe"); exists(exe) {
			allow(exe)
			out["exe"] = exe
			afs, of := findRelated(exe)
			addRelated(out, afs, of)
		} else {
			addRelated(out, filepath.Join(game, "dat", "0_text.afs"), findOption("Pro Evolution Soccer 6", "KONAMI-WIN32PES6OPT"))
		}
		sendJSON(w, out)
	})
	mux.HandleFunc("/api/pick", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "método no permitido", 405)
			return
		}
		kind := r.URL.Query().Get("kind")
		dlgKind := kind
		if kind == "exe" && r.URL.Query().Get("plat") == "ps2" {
			dlgKind = "sles"
		}
		if kind == "of" && r.URL.Query().Get("plat") == "ps2" {
			dlgKind = "of2"
		}
		chosen := pickFile(dlgKind, r.URL.Query().Get("lang") == "en")
		if chosen == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		allow(chosen)
		out := map[string]string{"path": chosen}
		if kind == "exe" {
			afs, of := findRelated(chosen)
			addRelated(out, afs, of)
			if b, _ := os.ReadFile(chosen); isELF(b) {
				if p := findPS2(chosen, "OVER.AFS"); p != "" {
					allow(p)
					out["over"] = p
				}
			}
		}
		sendJSON(w, out)
	})
	// trozos de archivos grandes (0_text.afs)
	afsArg := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		p := r.URL.Query().Get("p")
		if !isAllowed(p) || !strings.EqualFold(filepath.Ext(p), ".afs") {
			http.Error(w, "archivo no permitido", 403)
			return "", false
		}
		if !exists(p) {
			http.Error(w, "no existe", 404)
			return "", false
		}
		return p, true
	}
	mux.HandleFunc("/api/size", func(w http.ResponseWriter, r *http.Request) {
		if p, ok := afsArg(w, r); ok {
			st, err := os.Stat(p)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			fmt.Fprint(w, st.Size())
		}
	})
	mux.HandleFunc("/api/range", func(w http.ResponseWriter, r *http.Request) {
		p, ok := afsArg(w, r)
		if !ok {
			return
		}
		off, e1 := strconv.ParseInt(r.URL.Query().Get("off"), 10, 64)
		n, e2 := strconv.Atoi(r.URL.Query().Get("len"))
		if e1 != nil || e2 != nil || off < 0 || n < 0 || n > 256<<20 {
			http.Error(w, "pedido no válido", 400)
			return
		}
		f, err := os.Open(p)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer f.Close()
		data := make([]byte, n)
		if got, _ := f.ReadAt(data, off); got != n {
			http.Error(w, "fuera del archivo", 416)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/api/patch", func(w http.ResponseWriter, r *http.Request) {
		p, ok := afsArg(w, r)
		if !ok {
			return
		}
		off, e1 := strconv.ParseInt(r.URL.Query().Get("off"), 10, 64)
		if r.Method != http.MethodPost || e1 != nil || off < 0 {
			http.Error(w, "pedido no válido", 400)
			return
		}
		data, err := io.ReadAll(r.Body)
		if err == nil {
			err = backupOnce(p)
		}
		if err == nil {
			var f *os.File
			if f, err = os.OpenFile(p, os.O_RDWR, 0644); err == nil {
				_, err = f.WriteAt(data, off)
				if e := f.Close(); err == nil {
					err = e
				}
			}
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/read", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		if !isAllowed(p) {
			http.Error(w, "archivo no permitido", 403)
			return
		}
		data, err := os.ReadFile(p)
		if err != nil {
			http.Error(w, "no existe", 404)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/api/write", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		if r.Method != http.MethodPost {
			http.Error(w, "método no permitido", 405)
			return
		}
		if !isAllowed(p) {
			http.Error(w, "archivo no permitido", 403)
			return
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 512<<20))
		if err == nil {
			err = backupOnce(p)
		}
		if err == nil {
			if st, e := os.Stat(p); e == nil && st.Size() < 2<<20 {
				err = copyFile(p, p+"."+time.Now().Format("20060102-150405")+".bak")
				if os.IsExist(err) {
					err = nil
				}
			}
		}
		if err == nil {
			err = os.WriteFile(p, data, 0644)
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// solo pedidos desde esta PC y desde la propia página
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		o, s := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		okHost := r.Host == "127.0.0.1:"+port || r.Host == "localhost:"+port
		if ip == nil || !ip.IsLoopback() || !okHost || (o != "" && o != "http://"+r.Host) || (s != "" && s != "same-origin" && s != "none") {
			http.Error(w, "acceso local solamente", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}
