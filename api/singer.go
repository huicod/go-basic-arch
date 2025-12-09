package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/fileutil"
	"go-basic-arch/pkg/logger"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AddSinger 添加歌手
// @Tags     SingerModule
// @Summary  添加一位新歌手
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddSingerRequest true "歌手信息"
// @Success  200  {object} dto.AddSingerResponse "添加成功"
// @Failure  400  {object} dto.AddSingerResponse "请求参数错误"
// @Router   /singer/add [post]
func AddSinger(c *gin.Context) {
	req := dto.AddSingerRequest{}

	// 1. 参数绑定与校验 (中间件技术的体现)
	// BindAndValidate 会自动根据 DTO 的 binding 标签校验，如果不通过会自动返回 400
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	// 2. 调用 Service
	cerr := service.AddSinger(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.AddSingerResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	// 3. 返回成功
	c.JSON(http.StatusOK, dto.AddSingerResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "添加歌手成功",
		},
	})
}

// DeleteSinger 删除歌手
// @Tags     SingerModule
// @Summary  删除歌手
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.DeleteSingerRequest true "歌手ID"
// @Success  200  {object} dto.BaseResponse "删除成功"
// @Router   /singer/delete [delete]
func DeleteSinger(c *gin.Context) {
	req := dto.DeleteSingerRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}
	cerr := service.DeleteSinger(uint(req.ID))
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
		Msg:       "删除歌手成功",
	})

}

// UpdateSinger 更新歌手信息
// @Tags     SingerModule
// @Summary  更新歌手信息
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdateSingerRequest true "歌手更新信息"
// @Success  200  {object} dto.BaseResponse "更新成功"
// @Router   /singer/update [post]
func UpdateSinger(c *gin.Context) {
	req := dto.UpdateSingerRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.UpdateSinger(&req)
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
		Msg:       "更新歌手信息成功",
	})
}

// GetAllSingers 获取歌手列表 (统一查询接口)
// @Tags     SingerModule
// @Summary  获取歌手列表 (支持分页、按名字搜索、按性别筛选)
// @accept   application/json
// @Produce  application/json
// @Param    page     query int    false "页码" default(1)
// @Param    pageSize query int    false "每页数量" default(20)
// @Param    name     query string false "歌手名(模糊查询)"
// @Param    sex      query int    false "性别(0女1男2组合3不明)"
// @Success  200      {object} dto.SingerListResponse "获取成功"
// @Router   /singer [get]
func GetAllSingers(c *gin.Context) {
	var req dto.SingerListRequest
	// ShouldBindQuery 会自动绑定 url 中的 ?name=xx&sex=1&page=1
	if err := c.ShouldBindQuery(&req); err != nil {
		// 使用 ginutil 的翻译功能返回友好错误
		// 注意：ginutil.BindAndValidate 是针对 JSON 的，这里我们手动处理 Query 绑定错误
		// 简单起见，这里直接返回无效参数
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.INVALID_PARAMETER,
			Msg:       "参数解析失败: " + err.Error(),
		})
		return
	}

	// 默认值兜底 (虽然 DTO tag 有 default，但显式处理更安全)
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, cerr := service.GetSingerList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.SingerListResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "获取成功",
		},
		Data:  list,
		Total: total,
	})
}

// UpdateSingerAvatar 更新歌手头像
// @Tags     SingerModule
// @Summary  更新歌手头像
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    id formData int true "歌手ID"
// @Param    file formData file true "头像文件"
// @Success  200  {object} dto.UploadAvatarResponse "上传成功"
// @Router   /singer/avatar/update [post]
func UpdateSingerAvatar(c *gin.Context) {
	reqID := c.GetString("request_id")

	// 1. 获取 ID
	idStr := c.PostForm("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.INVALID_PARAMETER,
			Msg:       "无效的歌手ID",
		})
		return
	}

	// 2. 获取文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.INVALID_PARAMETER,
			Msg:       "请上传文件",
		})
		return
	}

	// 3. 校验图片
	if !fileutil.IsImage(file.Filename) {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.FILE_TYPE_NOT_SUPPORT,
			Msg:       "不支持的文件类型",
		})
		return
	}

	// 4. 保存文件 (复用 fileutil)
	// 路径: static/uploads/singer
	// URL前缀: /user01/singer/img (参考 minio.go 中的 GetSingerImg 路由)
	saveDir := filepath.Join(config.AppConfig.Upload.SavePath, "singer")
	urlPrefix := "/user01/singer/img"

	fileUrl, err := fileutil.SaveUploadedFile(c, file, saveDir, urlPrefix)
	if err != nil {
		logger.Error("歌手头像保存失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.FILE_SAVE_FAILED,
			Msg:       "文件保存失败",
		})
		return
	}

	// 5. 更新数据库
	cerr := service.UpdateSingerPic(uint(id), fileUrl)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: reqID,
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.UploadAvatarResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "歌手头像更新成功",
		},
		AvatarUrl: fileUrl,
	})
}

// GetSingerByName 根据歌手名查找
// @Tags     SingerModule
// @Summary  根据歌手名模糊查询
// @Param    name query string true "歌手名"
// @Success  200 {object} dto.SingerListResponse
// @Router   /singer/name/detail [get]
func GetSingerByName(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "名字不能为空"})
		return
	}
	// 复用通用 Service
	req := dto.SingerListRequest{Page: 1, PageSize: 100, Name: name}
	list, total, cerr := service.GetSingerList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.SingerListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}

// GetSingerBySex 根据性别查找
// @Tags     SingerModule
// @Summary  根据性别查找歌手
// @Param    sex query int true "性别(0女1男2组合3不明)"
// @Success  200 {object} dto.SingerListResponse
// @Router   /singer/sex/detail [get]
func GetSingerBySex(c *gin.Context) {
	sexStr := c.Query("sex")
	sex, err := strconv.Atoi(sexStr)
	if err != nil || sex < 0 || sex > 3 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "性别参数错误"})
		return
	}
	// 复用通用 Service
	req := dto.SingerListRequest{Page: 1, PageSize: 100, Sex: &sex}
	list, total, cerr := service.GetSingerList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.SingerListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}
