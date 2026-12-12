// Package gvaembed connects the pinned OpenIM Chat implementation to a host
// process. The private RPC transport has no TCP listener or external identity.
package gvaembed

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	adminapi "github.com/openimsdk/chat/internal/api/admin"
	chatapi "github.com/openimsdk/chat/internal/api/chat"
	chatmw "github.com/openimsdk/chat/internal/api/mw"
	"github.com/openimsdk/chat/internal/api/util"
	adminrpc "github.com/openimsdk/chat/internal/rpc/admin"
	chatrpc "github.com/openimsdk/chat/internal/rpc/chat"
	cfg "github.com/openimsdk/chat/pkg/common/config"
	"github.com/openimsdk/chat/pkg/common/constant"
	"github.com/openimsdk/chat/pkg/common/imapi"
	a "github.com/openimsdk/chat/pkg/protocol/admin"
	c "github.com/openimsdk/chat/pkg/protocol/chat"
	"github.com/openimsdk/tools/discovery"
	"github.com/openimsdk/tools/log"
	"github.com/openimsdk/tools/mw"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

type Settings = cfg.AllConfig

type Runtime struct {
	User http.Handler
	// Management is an in-process handler. It must only receive authorized host requests.
	Management http.Handler
	IM         imapi.CallerInterface
	server     *grpc.Server
	conn       *grpc.ClientConn
	listener   *bufconn.Listener
}

func (r *Runtime) Close() { r.server.Stop(); r.conn.Close(); r.listener.Close() }

// Upstream constructors only require GetConn for their mutual RPC calls.
type localDiscovery struct {
	discovery.SvcDiscoveryRegistry
	conn        *grpc.ClientConn
	chat, admin string
}

func (d localDiscovery) GetConn(_ context.Context, name string, _ ...grpc.DialOption) (grpc.ClientConnInterface, error) {
	if name != d.chat && name != d.admin {
		return nil, fmt.Errorf("unknown embedded RPC service %q", name)
	}
	return d.conn, nil
}

func Open(ctx context.Context, s Settings) (*Runtime, error) {
	if len(s.Share.ChatAdmin) == 0 || s.Share.OpenIM.Secret == "" || s.Share.OpenIM.AdminUserID == "" || s.Admin.Secret == "" {
		return nil, errors.New("missing IM administrator or signing secret")
	}
	if err := log.InitLoggerFromConfig("chat", "gva-chat", "", "", s.Log.RemainLogLevel, s.Log.IsStdout, s.Log.IsJson, s.Log.StorageLocation, s.Log.RemainRotationCount, s.Log.RotationTime, "v1.8.4-patch.5", s.Log.IsSimplify); err != nil {
		return nil, err
	}
	listener := bufconn.Listen(2 << 20)
	conn, err := grpc.NewClient("passthrough:///embedded-chat", grpc.WithTransportCredentials(insecure.NewCredentials()), mw.GrpcClient(), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		listener.Close()
		return nil, err
	}
	r := &Runtime{conn: conn, listener: listener, server: grpc.NewServer(mw.GrpcServer())}
	d := localDiscovery{conn: conn, chat: s.Discovery.RpcService.Chat, admin: s.Discovery.RpcService.Admin}
	if err := chatrpc.Start(ctx, &chatrpc.Config{RpcConfig: s.Chat, MongodbConfig: s.Mongo, RedisConfig: s.Redis, Discovery: s.Discovery, Share: s.Share}, d, r.server); err != nil {
		r.Close()
		return nil, err
	}
	if err := adminrpc.Start(ctx, &adminrpc.Config{RpcConfig: s.Admin, MongodbConfig: s.Mongo, RedisConfig: s.Redis, Discovery: s.Discovery, Share: s.Share}, d, r.server); err != nil {
		r.Close()
		return nil, err
	}
	go r.server.Serve(listener)
	ac, cc := a.NewAdminClient(conn), c.NewChatClient(conn)
	r.IM = imapi.New(s.Share.OpenIM.ApiURL, s.Share.OpenIM.Secret, s.Share.OpenIM.AdminUserID)
	base := &util.Api{ImUserID: s.Share.OpenIM.AdminUserID, ChatAdminUserID: s.Share.ChatAdmin[0], ProxyHeader: s.Share.ProxyHeader}
	ca, aa := chatapi.New(cc, ac, r.IM, base), adminapi.New(cc, ac, r.IM, base)
	public := gin.New()
	public.Use(gin.Recovery(), mw.CorsHandler(), mw.GinParseOperationID())
	chatapi.SetChatRoute(public, ca, chatmw.New(ac))
	r.User = public
	private := gin.New()
	private.Use(gin.Recovery(), mw.GinParseOperationID(), func(g *gin.Context) { chatmw.SetToken(g, s.Share.OpenIM.AdminUserID, constant.AdminUser) })
	for path, handler := range map[string]gin.HandlerFunc{
		"/user/search/full": ca.SearchUserFullInfo, "/user/update": ca.UpdateUserInfo,
		"/user/import/json": aa.ImportUserByJson, "/user/password/reset": aa.ResetUserPassword,
		"/block/search": aa.SearchBlockUser, "/block/add": aa.BlockUser, "/block/del": aa.UnblockUser,
		"/default/user/search": aa.SearchDefaultFriend, "/default/user/add": aa.AddDefaultFriend, "/default/user/del": aa.DelDefaultFriend,
		"/default/group/search": aa.SearchDefaultGroup, "/default/group/add": aa.AddDefaultGroup, "/default/group/del": aa.DelDefaultGroup,
	} {
		private.POST(path, handler)
	}
	r.Management = private
	return r, nil
}
