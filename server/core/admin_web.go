package core

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// serveAdminWeb hosts the production Vue build and its same-origin API.
func serveAdminWeb(api http.Handler) func() {
	address := global.GVA_VP.GetString("admin-web.address")
	if override := os.Getenv("GVA_ADMIN_WEB_ADDR"); override != "" {
		address = override
	}
	if address == "" {
		return func() {}
	}
	dist, err := os.OpenRoot(global.GVA_VP.GetString("admin-web.dist"))
	if err != nil {
		panic(err)
	}
	files := dist.FS()
	if _, err := fs.Stat(files, "index.html"); err != nil {
		panic("build the admin frontend before starting the local server")
	}
	static := http.FileServerFS(files)
	apiHandler := http.StripPrefix("/api", api)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "method not allowed", 405)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, e := fs.Stat(files, name); e == nil && info.Mode().IsRegular() {
				static.ServeHTTP(w, r)
				return
			}
		}
		if path.Ext(name) != "" || strings.HasPrefix(name, "assets/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, files, "index.html")
	})
	ln, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if e := server.Serve(ln); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Printf("admin web: %v", e)
		}
	}()
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		dist.Close()
	}
}
