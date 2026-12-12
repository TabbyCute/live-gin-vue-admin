package im

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/config"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/router"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/service"
	plugins "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
	"github.com/openimsdk/chat/gvaembed"
	"net"
	"net/http"
	"strconv"
	"time"
)

type plugin struct {
	public  *http.Server
	runtime *gvaembed.Runtime
}

func init()                       { plugins.Register(&plugin{}) }
func (plugin) RouterPath() string { return "im" }
func (p *plugin) Register(e *gin.Engine) {
	if !global.GVA_VP.GetBool("im.enabled") {
		return
	}
	s, err := config.Load(global.GVA_VP)
	if err != nil {
		panic(err)
	}
	if len(s.ChatAPI.Api.Ports) != 1 {
		panic("embedded Chat requires one public HTTP port")
	}
	port := s.ChatAPI.Api.Ports[0]
	addr := net.JoinHostPort(s.ChatAPI.Api.ListenIP, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(fmt.Errorf("IM Chat listen: %w", err))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rt, err := gvaembed.Open(ctx, s)
	if err != nil {
		ln.Close()
		panic(fmt.Errorf("embedded Chat initialization failed: %w", err))
	}
	svc := service.New(rt, s.Share.OpenIM.ApiURL)
	if err = svc.Check(ctx); err != nil {
		rt.Close()
		ln.Close()
		panic(err)
	}
	service.ServiceGroupApp = svc
	server := &http.Server{Handler: rt.User, ReadHeaderTimeout: 10 * time.Second}
	p.public, p.runtime = server, rt
	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
	router.RouterGroupApp.Register(e)
}

func (p *plugin) Shutdown(ctx context.Context) error {
	if p.public == nil {
		return nil
	}
	err := p.public.Shutdown(ctx)
	p.runtime.Close()
	return err
}
