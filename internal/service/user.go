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
	"go-basic-arch/pkg/gopool"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/logger"
	"time"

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
	key := fmt.Sprintf("user:info:%s", uuid)
	ctx := context.Background() // 注意：在异步中不要使用 gin 的 ctx

	// 1. 第一次删除缓存 (同步)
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

	if len(updateData) == 1 { // 只有updated_at字段
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "没有要更新的字段")
	}

	// 执行更新
	dbErr = dao.DB.Table(existingUser.GetTable()).Where("uuid = ?", uuid).Updates(updateData).Error
	if dbErr != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, dbErr.Error())
	}

	// 3. 异步延迟双删 (关键修改)
	// 使用 context.Background() 避免父 context 取消导致子任务失败
	// 在高并发场景下，建议引入 ants 协程池来管理这些 goroutine，防止泄露
	// Q: 原本的 go func 为什么要key string呢
	// go func(k string) {
	// 	defer func() {
	// 		if err := recover(); err != nil {
	// 			logger.Error("异步延迟删除缓存 Panic", zap.Any("error", err))
	// 		}
	// 	}()

	// 	time.Sleep(500 * time.Millisecond)

	// 	if err := dao.RedisClient.Del(context.Background(), k).Err(); err != nil {
	// 		logger.Warn("删除Redis缓存失败 (第二次)", zap.String("key", k), zap.Error(err))
	// 	}
	// 	logger.Debug("异步延迟删除缓存成功", zap.String("key", k))
	// }(key)
	gopool.Submit(func() {
		// 捕获可能发生的 panic，防止 crash (虽然 gopool 内部也应该有 recover，但双重保险更好)
		defer func() {
			if err := recover(); err != nil {
				logger.Error("异步延迟删除缓存 Panic", zap.Any("error", err))
			}
		}()

		// 延迟 500ms
		time.Sleep(500 * time.Millisecond)

		// 第二次删除
		if err := dao.RedisClient.Del(context.Background(), key).Err(); err != nil {
			logger.Warn("删除Redis缓存失败 (第二次)", zap.String("key", key), zap.Error(err))
		} else {
			logger.Debug("异步延迟删除缓存成功", zap.String("key", key))
		}
	})

	return nil
}

// UpdatePassword修改密码
func UpdatePassword(uuid string, req *dto.UpdatePasswordReq) *cerror.CodeError {
	// 1.查询用户 （需要查询Password 字段）
	user := model.Users{}
	err := dao.DB.Table(user.GetTable()).Where("uuid = ?", uuid).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return cerror.NewCodeError(coder.USER_NOT_FOUND, coder.GetErrorMessage(coder.USER_NOT_FOUND))
		}
		return cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 2.修改旧密码
	if !hash.VerifyPassword(user.Password, req.OldPassword) {
		return cerror.NewCodeError(coder.AUTH_PASSWORD_INCORRECT, coder.GetErrorMessage(coder.AUTH_PASSWORD_INCORRECT))
	}

	// 3.新密码
	newHashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return cerror.NewCodeError(coder.AUTH_PASSWORD_ENCRYPT_FAILED, err.Error())
	}

	//===== !!! ========
	// 此处后面的redis和重新登录逻辑需要大改

	// 4. 更新数据库
	// 注意：密码修改后，通常建议让 Token 失效，或者仅仅是修改密码。
	// 这里简单处理：修改密码 + 更新 update_at
	// 这里留到以后进行修改，修改密码后必须要重新登录
	updateData := map[string]interface{}{
		"password":   newHashedPassword,
		"updated_at": time.Now(),
	}
	err = dao.DB.Table(user.GetTable()).Where("uuid = ?", uuid).Updates(updateData).Error
	if err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}

	// 5. 可选：清除缓存 (虽然缓存里通常不存密码，但为了保险起见可以清理一下 UserInfo 缓存)
	// 因为我们之前的 UserInfo 缓存不包含密码，所以其实不删也行，但为了数据一致性习惯性删除
	key := fmt.Sprintf("user:info:%s", uuid)
	dao.RedisClient.Del(context.Background(), key)

	return nil

}
