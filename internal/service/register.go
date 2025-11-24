package service

import (
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/logger"
	"go-basic-arch/pkg/token"
	"time"

	"go.uber.org/zap"
)

func Register(req *dto.RegisterRequest) *cerror.CodeError {
	searchUser := model.Users{}
	dao.DB.Table("users").Where("username = ? or email = ?", req.Username, req.Email).First(&searchUser)
	if searchUser.Id != 0 {
		return cerror.NewCodeError(coder.AUTH_USERNAME_EXISTS, coder.GetErrorMessage(coder.AUTH_USERNAME_EXISTS))
	}

	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return cerror.NewCodeError(coder.AUTH_PASSWORD_ENCRYPT_FAILED, err.Error())
	}

	newUser := model.Users{
		Username: req.Username,
		Nickname: req.Nickname,
		Password: hashedPassword,
		Email:    req.Email,
		Uuid:     token.GenUUID(req.Username), // 使用 uuid.go 中的 V3 UUID
		Status:   0,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
		DeleteAt: nil,
	}

	// 使用事务确保用户创建和角色分配同时成功
	tx := dao.DB.Begin()

	err = tx.Table("users").Create(&newUser).Error
	if err != nil {
		tx.Rollback()
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, err.Error())
	}

	// <-- 新增：为新用户分配 'user' 角色
	// Casbin 的 Subject (sub) 我们约定为 UserUUID
	role := "user"
	added, err := dao.Enforcer.AddRoleForUser(newUser.Uuid, role)
	if err != nil {
		tx.Rollback()
		logger.Error("为用户分配角色失败", zap.Error(err), zap.String("uuid", newUser.Uuid), zap.String("role", role))
		return cerror.NewCodeError(coder.CASBIN_ROLE_ASSIGN_FAILED, "分配角色失败") // 假设 2305 是内部错误
	}

	if added {
		logger.Info("Casbin 角色分配成功", zap.String("uuid", newUser.Uuid), zap.String("role", role))
	}

	tx.Commit()
	return nil
}
