package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/config"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"github.com/gin-gonic/gin"
	"github.com/openimsdk/chat/gvaembed"
	"github.com/spf13/viper"
)

// Opt-in against a configured local deployment. No user, group or message is modified.
func TestLocalIMReads(t *testing.T) {
	file := os.Getenv("GVA_IM_READ_TEST_CONFIG")
	if file == "" {
		t.Skip("set GVA_IM_READ_TEST_CONFIG to opt into local IM integration")
	}
	v := viper.New()
	v.SetConfigFile(file)
	if err := v.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(v)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Log.StorageLocation = filepath.Join(t.TempDir(), "logs")
	cfg.Log.IsStdout = false
	gin.SetMode(gin.ReleaseMode)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	rt, err := gvaembed.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	s := New(rt, cfg.Share.OpenIM.ApiURL)
	var userID, groupID string
	for _, op := range model.Operations {
		if op.List == "" && op.ID != "metrics" {
			continue
		}
		t.Run(op.ID, func(t *testing.T) {
			v := object{}
			if op.ID == "friends" {
				if userID == "" {
					t.Skip("no users")
				}
				v["userID"] = userID
			}
			if op.ID == "members" {
				if groupID == "" {
					t.Skip("no groups")
				}
				v["groupID"] = groupID
			}
			data, err := s.Execute(ctx, op, model.Request{Page: 1, PageSize: 10, Values: v})
			if err != nil {
				t.Fatal(err)
			}
			result := data.(object)
			rows, _ := result["list"].([]object)
			if op.ID == "users" && len(rows) > 0 {
				userID = str(rows[len(rows)-1]["userID"])
			}
			if op.ID == "groups" && len(rows) > 0 {
				groupID = str(rows[0]["groupID"])
			}
			t.Logf("total=%v rows=%d", result["total"], len(rows))
		})
	}
}
