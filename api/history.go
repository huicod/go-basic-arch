package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AddHistory 上报播放历史
// @Tags     HistoryModule
// @Summary  上报播放记录 (异步)
// @Description 将播放行为推送到 Kafka 队列，异步处理落库。需校验进度是否有效。
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddHistoryRequest true "播放数据"
// @Success  200  {object} dto.BaseResponse "上报成功"
// @Router   /history/add [post]
func AddHistory(c *gin.Context) {
	req := dto.AddHistoryRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	// 从 Token 获取 UserId
	userId := uint(c.GetInt("userId"))

	// 简单的参数逻辑校验 (例如：进度不能超过总时长)
	if req.Duration > 0 && req.Progress > req.Duration {
		req.Progress = req.Duration
	}

	// 调用 Service 推送消息
	cerr := service.AddPlayHistory(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{
		RequestID: c.GetString("request_id"),
		Code:      coder.SUCCESS,
		Msg:       "上报成功",
	})
}

// GetRecentHistory 获取最近播放记录
// @Tags     HistoryModule
// @Summary  获取最近播放记录
// @Description 优先查询 Redis 热数据，支持降级查询 MySQL
// @Security ApiKeyAuth
// @Param    page     query int false "页码" default(1)
// @Param    pageSize query int false "页数" default(20)
// @Success  200      {object} dto.GetHistoryResponse
// @Router   /history/recent [get]
func GetRecentHistory(c *gin.Context) {
	userId := uint(c.GetInt("userId"))

	var req struct {
		Page     int `form:"page,default=1"`
		PageSize int `form:"pageSize,default=20"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	// list, total, cerr := service.GetRecentHistory(userId, req.Page, req.PageSize)
	list, _, cerr := service.GetRecentHistory(userId, req.Page, req.PageSize)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.GetHistoryResponse{
		BaseResponse: dto.BaseResponse{
			Code:      coder.SUCCESS,
			Msg:       "获取成功",
			RequestID: c.GetString("request_id"),
		},
		Data: list,
	}) // Total 可以放在 header 或者改 response 结构，这里由前端适配
}
