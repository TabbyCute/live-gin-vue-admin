package config

import (
	"fmt"

	"github.com/openimsdk/chat/gvaembed"
	"github.com/spf13/viper"
)

func Load(v *viper.Viper) (gvaembed.Settings, error) {
	var s gvaembed.Settings
	for k, dst := range map[string]any{"chat-api-chat": &s.ChatAPI, "chat-rpc-chat": &s.Chat, "chat-rpc-admin": &s.Admin, "mongodb": &s.Mongo, "redis": &s.Redis, "discovery": &s.Discovery, "log": &s.Log} {
		if err := v.UnmarshalKey("im."+k, dst); err != nil {
			return s, fmt.Errorf("im.%s: %w", k, err)
		}
	}
	s.Share.ChatAdmin = v.GetStringSlice("im.chat-admins")
	s.Share.ProxyHeader = v.GetString("im.proxy-header")
	s.Share.OpenIM.ApiURL = v.GetString("im.server-api-url")
	s.Share.OpenIM.AdminUserID = v.GetString("im.server-admin-user-id")
	s.Share.OpenIM.Secret = v.GetString("im.server-secret")
	return s, nil
}
