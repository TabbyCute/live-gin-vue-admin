package router

import (
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1/system"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/api"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func grant(op model.Operation) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := utils.GetUserAuthorityId(c)
		q := global.GVA_DB.WithContext(c.Request.Context()).Table("sys_base_menus m").Joins("JOIN sys_authority_menus am ON am.sys_base_menu_id=m.id").Where("m.name=? AND m.deleted_at IS NULL AND am.sys_authority_authority_id=?", op.Menu, role)
		q = q.Joins("JOIN sys_base_menu_btns b ON b.sys_base_menu_id=m.id AND b.deleted_at IS NULL").Joins("JOIN sys_authority_btns ab ON ab.sys_base_menu_btn_id=b.id AND ab.sys_menu_id=m.id").Where("b.name=? AND ab.authority_id=?", op.ID, role)
		var n int64
		if err := q.Count(&n).Error; err != nil || n == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 7, "msg": "缺少 IM 菜单或操作权限", "data": nil})
			return
		}
		c.Next()
	}
}
func (Group) Register(e *gin.Engine) {
	group := e.Group(global.GVA_CONFIG.System.RouterPrefix+"/im", middleware.JWTAuth(), middleware.CasbinHandler())
	if origin := global.GVA_VP.GetString("im.monitor-origin"); origin != "" {
		handler, err := api.Monitor(origin, global.GVA_VP.GetString("im.monitor-password"))
		if err != nil {
			panic(err)
		}
		view := grant(model.Operation{Menu: "imMonitor", ID: "metrics"})
		group.GET("/dashboard/*path", view, handler)
		group.POST("/dashboard/*path", view, handler)
	}
	profile := new(system.BaseApi)
	for _, op := range model.Operations {
		handler := api.ApiGroupApp.Action(op)
		switch op.ID {
		case "self":
			handler = profile.GetUserInfo
		case "updateSelf":
			handler = profile.SetSelfInfo
		case "changePassword":
			handler = profile.ChangePassword
		}
		h := []gin.HandlerFunc{grant(op), func(c *gin.Context) { c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20); c.Next() }}
		if op.List == "" && op.ID != "self" && op.ID != "metrics" {
			h = append(h, middleware.OperationRecord())
		}
		group.POST("/"+op.ID, append(h, handler)...)
	}
}
