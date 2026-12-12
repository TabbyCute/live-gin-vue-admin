package api

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/service"
	"github.com/gin-gonic/gin"
	"time"
)

// Action executes one registered operation. Its route and permission are fixed at startup.
// @Summary 执行授权的 IM 管理操作
// @Tags IM管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param operation path string true "已注册的操作"
// @Param request body model.Request true "操作字段及分页"
// @Success 200 {object} response.Response
// @Router /im/{operation} [post]
func (Group) Action(op model.Operation) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.Request
		if err := c.ShouldBindJSON(&req); err != nil {
			response.FailWithMessage("操作参数格式错误", c)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Minute)
		defer cancel()
		data, err := service.ServiceGroupApp.Execute(ctx, op, req)
		if err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		response.OkWithData(data, c)
	}
}
