package api

import (
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// Grafana uses a read-only service user. Only GVA receives the browser's JWT.
func Monitor(origin, password string) (gin.HandlerFunc, error) {
	endpoint, err := url.Parse(origin)
	if err != nil || endpoint.Host == "" || endpoint.User != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") {
		return nil, errors.New("invalid IM monitoring origin")
	}
	if password == "" {
		return nil, errors.New("missing Grafana viewer password")
	}
	proxy := httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(endpoint)
		p.Out.URL.Path = "/api" + p.In.URL.Path
		p.Out.URL.RawPath = ""
		p.Out.Header = http.Header{}
		p.Out.Header.Set("Content-Type", p.In.Header.Get("Content-Type"))
		p.Out.Header.Set("Accept", p.In.Header.Get("Accept"))
		p.Out.SetBasicAuth("im-viewer", password)
	}, ModifyResponse: func(res *http.Response) error {
		res.Header.Del("Set-Cookie")
		res.Header.Del("WWW-Authenticate")
		return nil
	}}
	return func(c *gin.Context) {
		path := c.Param("path")
		if strings.Contains(path, "..") || (c.Request.Method == http.MethodPost && path != "/api/ds/query" && path != "/api/frontend-metrics") {
			c.AbortWithStatus(403)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		proxy.ServeHTTP(c.Writer, c.Request)
	}, nil
}
