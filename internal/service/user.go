package service

import (
	"context"
	"errors"
	"fmt"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/logger"
	"time" // 修复：导入 time 包

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// GetUserInfor 根据UUID获取用户信息
func GetUserInfor(uuid string) (*dto.UserInfo, *cerror.CodeError) {
	// 缓存key = user:info:uuid
	ctx := context.Background()
	key := fmt.Sprintf("user:info:%s", uuid)

	// 1. 尝试从缓存获取
	// 修复：使用 RedisClient
	userMap := dao.RedisClient.HGetAll(ctx, key).Val()
	if len(userMap) > 0 {
		logger.Info("缓存命中", zap.String("key", key))
		// 从缓存中获取用户信息
		userInfo := &dto.UserInfo{
			Email:    userMap["email"],
			Username: userMap["username"],
			Nickname: userMap["nickname"],
			Avatar:   userMap["avatar"],
			UUID:     userMap["uuid"],
		}
		return userInfo, nil
	}

	// 2. 缓存不存在，从数据库查询
	logger.Info("缓存不存在，从数据库查询", zap.String("key", key))
	var user model.Users
	err := dao.DB.Table(user.GetTable()).Where("uuid = ?", uuid).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cerror.NewCodeError(coder.USER_NOT_FOUND, coder.GetErrorMessage(coder.USER_NOT_FOUND))
		}
		return nil, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 3. 缓存用户信息
	userMapSave := map[string]interface{}{
		"id":       user.Id,
		"uuid":     user.Uuid,
		"username": user.Username,
		"nickname": user.Nickname,
		"email":    user.Email,
		"avatar":   user.Avatar,
		"status":   user.Status,
	}

	// 设置Hash和过期时间
	// 修复：使用 RedisClient
	dao.RedisClient.HMSet(ctx, key, userMapSave)
	dao.RedisClient.Expire(ctx, key, 30*time.Minute)

	// 构建返回数据
	userInfo := &dto.UserInfo{
		Email:    user.Email,
		Username: user.Username,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		UUID:     user.Uuid,
	}
	return userInfo, nil
}

// UpdateUserInfor 更新用户信息（不包括密码）
func UpdateUserInfor(uuid string, req *dto.UpdateUserReq) *cerror.CodeError {
	// 修复：手动实现延迟双删逻辑，因为 dao.UpdataUserWithDelayDoubleDelete 不存在

	key := fmt.Sprintf("user:info:%s", uuid)
	ctx := context.Background()

	// 1. 第一次删除缓存
	if err := dao.RedisClient.Del(ctx, key).Err(); err != nil {
		logger.Warn("删除Redis缓存失败 (第一次)", zap.String("key", key), zap.Error(err))
	}

	// 2. 更新数据库
	existingUser := model.Users{}
	dbErr := dao.DB.Table(existingUser.GetTable()).Where("uuid = ?", uuid).First(&existingUser).Error
	if dbErr != nil {
		if errors.Is(dbErr, gorm.ErrRecordNotFound) {
			return cerror.NewCodeError(coder.USER_NOT_FOUND, coder.GetErrorMessage(coder.USER_NOT_FOUND))
		}
		return cerror.NewCodeError(coder.DB_QUERY_FAILED, dbErr.Error())
	}

	// 构建更新数据
	updateData := make(map[string]interface{})
	updateData["updated_at"] = time.Now()

	if req.Nickname != "" {
		updateData["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updateData["avatar"] = req.Avatar
	}

	if len(updateData) == 1 { // 只有update_at字段
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "没有要更新的字段")
	}

	// 执行更新
	dbErr = dao.DB.Table(existingUser.GetTable()).Where("uuid = ?", uuid).Updates(updateData).Error
	if dbErr != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, dbErr.Error())
	}

	// 3. 延迟
	time.Sleep(500 * time.Millisecond)

	// 4. 第二次删除缓存
	if err := dao.RedisClient.Del(ctx, key).Err(); err != nil {
		logger.Warn("删除Redis缓存失败 (第二次)", zap.String("key", key), zap.Error(err))
	}

	return nil
}
