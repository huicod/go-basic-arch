package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"net/http"
	"path/filepath"

	"go-basic-arch/pkg/fileutil"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GetUserInfo 获取当前用户信息
// @Tags     ProfileModule
// @Summary  获取当前用户信息
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} dto.GetUserInfoResponse{UserInfo=dto.UserInfo} "获取成功"
// @Failure  401  {object} dto.GetUserInfoResponse "Token无效"
// @Failure  500  {object} dto.GetUserInfoResponse "内部错误"
// @Router   /profile/info [get]
func GetUserInfo(c *gin.Context) {
	uuid := c.GetString("userUuid")
	reqID := c.GetString("request_id")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.GetUserInfoResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: reqID,
				Code:      coder.AUTH_TOKEN_INVALID,
				Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
			},
		})
		return
	}

	userInfo, cerr := service.GetUserInfor(uuid)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.GetUserInfoResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: reqID,
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.GetUserInfoResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "获取用户信息成功",
		},
		UserInfo: *userInfo,
	})
}

// UpdateUserInfo 更新当前用户信息
// @Tags     ProfileModule
// @Summary  更新当前用户信息
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdateUserReq true "要更新的用户信息"
// @Success  200  {object} dto.UpdateUserResponse "更新成功"
// @Failure  400  {object} dto.UpdateUserResponse "请求参数错误"
// @Failure  401  {object} dto.UpdateUserResponse "Token无效"
// @Failure  500  {object} dto.UpdateUserResponse "内部错误"
// @Router   /profile/update [post]
func UpdateUserInfo(c *gin.Context) {
	uuid := c.GetString("userUuid")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.UpdateUserResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      coder.AUTH_TOKEN_INVALID,
				Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
			},
		})
		return
	}

	req := dto.UpdateUserReq{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	cerr := service.UpdateUserInfor(uuid, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.UpdateUserResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.UpdateUserResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "用户信息更新成功",
		},
	})
}

// UpdatePassword 修改密码
// @Tags     UserModule
// @Summary  修改用户密码
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdatePasswordReq true "密码信息"
// @Success  200  {object} dto.BaseResponse "修改成功"
// @Failure  400  {object} dto.BaseResponse "请求参数错误"
// @Router   /user/updatePassword [post]
func UpdatePassword(c *gin.Context) {
	uuid := c.GetString("userUuid")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.AUTH_TOKEN_INVALID,
			Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
		})
		return
	}

	req := dto.UpdatePasswordReq{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.UpdatePassword(uuid, &req)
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
		Msg:       "密码修改成功",
	})
}

// UpdateAvatar 上传并更新用户头像
// @Tags     UserModule
// @Summary  上传用户头像
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    file formData file true "头像文件"
// @Success  200  {object} dto.UploadAvatarResponse "上传成功"
// @Router   /user/avatar/update [post]
func UpdateAvatar(c *gin.Context) {
	uuid := c.GetString("userUuid")
	reqID := c.GetString("request_id")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.AUTH_TOKEN_INVALID,
			Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
		})
		return
	}

	// 1. 获取上传文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.INVALID_PARAMETER,
			Msg:       "请上传有效的文件",
		})
		return
	}

	// 2. 检查文件类型 (只允许图片)
	if !fileutil.IsImage(file.Filename) {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.FILE_TYPE_NOT_SUPPORT,
			Msg:       "只支持图片格式 (jpg, png, gif, webp)",
		})
		return
	}

	// 3. 保存文件 (复用第一阶段逻辑)
	// 保存路径: static/uploads/avatar
	// URL前缀: /img/avatorImages (根据 demands.md 里的 GetUserAvatar 路由)
	saveDir := filepath.Join(config.AppConfig.Upload.SavePath, "avatar")
	urlPrefix := "/img/avatorImages"

	fileUrl, err := fileutil.SaveUploadedFile(c, file, saveDir, urlPrefix)
	if err != nil {
		logger.Error("头像文件保存失败", zap.String("user_uuid", uuid), zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.FILE_UPLOAD_FAILED,
			Msg:       "文件保存失败: " + err.Error(),
		})
		return
	}

	// 4. 调用 Service 更新数据库中的 avatar 字段
	// 我们复用 UpdateUserInfor，构造一个 UpdateUserReq
	updateReq := &dto.UpdateUserReq{
		Avatar: fileUrl,
	}
	cerr := service.UpdateUserInfor(uuid, updateReq)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: reqID,
			Code:      int(cerr.Code),
			Msg:       "头像保存成功但更新用户信息失败: " + cerr.Msg,
		})
		return
	}

	// 5. 返回成功及图片地址
	c.JSON(http.StatusOK, dto.UploadAvatarResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "头像更新成功",
		},
		AvatarUrl: fileUrl,
	})
}
