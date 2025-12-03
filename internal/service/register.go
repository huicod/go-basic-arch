package service

import (
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/token"
	"time"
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
		Uuid:     token.GenUUID(req.Username),
		Status:   0,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
		DeleteAt: nil,
	}

	err = dao.DB.Table("users").Create(&newUser).Error
	if err != nil {
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, err.Error())
	}

	// [已删除] Casbin 角色分配代码
	// 角色现在是隐式的，普通用户登录时默认为 "user" 角色

	return nil
}
