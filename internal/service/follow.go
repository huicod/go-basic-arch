package service

import (
	"context"
	"fmt"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/gopool"
	"go-basic-arch/pkg/logger"
	"time"

	"go.uber.org/zap"
)

// AddFollow 添加关注
func AddFollow(userId uint, req *dto.FollowRequest) *cerror.CodeError {
	// 1. 不能关注自己 (仅针对关注用户)
	if req.Type == 0 && userId == req.ID {
		return cerror.NewCodeError(coder.FOLLOW_SELF_FORBIDDEN, "不能关注自己")
	}

	// 2. 检查目标是否存在
	if req.Type == 0 {
		var count int64
		dao.DB.Model(&model.Users{}).Where("id = ?", req.ID).Count(&count)
		if count == 0 {
			return cerror.NewCodeError(coder.FOLLOW_TARGET_NOT_FOUND, "用户不存在")
		}
	} else {
		var count int64
		dao.DB.Model(&model.Singer{}).Where("id = ?", req.ID).Count(&count)
		if count == 0 {
			return cerror.NewCodeError(coder.FOLLOW_TARGET_NOT_FOUND, "歌手不存在")
		}
	}

	// 3. 检查是否已关注
	var exist int64
	dao.DB.Model(&model.UserFollow{}).
		Where("user_id = ? AND follow_id = ? AND type = ?", userId, req.ID, req.Type).
		Count(&exist)
	if exist > 0 {
		return cerror.NewCodeError(coder.FOLLOW_ALREADY_EXISTS, "已关注")
	}

	// 4. 插入记录
	follow := model.UserFollow{
		UserId:   userId,
		FollowId: req.ID,
		Type:     req.Type,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}

	if err := dao.DB.Create(&follow).Error; err != nil {
		logger.Error("关注失败", zap.Error(err))
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, err.Error())
	}

	// 5. 清理缓存 (我的关注列表)
	gopool.Submit(func() {
		clearFollowCache(userId)
	})

	return nil
}

// UnFollow 取消关注
func UnFollow(userId uint, req *dto.FollowRequest) *cerror.CodeError {
	res := dao.DB.Where("user_id = ? AND follow_id = ? AND type = ?", userId, req.ID, req.Type).
		Delete(&model.UserFollow{})

	if res.Error != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return cerror.NewCodeError(coder.FOLLOW_NOT_FOUND, "未关注该对象")
	}

	// 清理缓存
	gopool.Submit(func() {
		clearFollowCache(userId)
	})

	return nil
}

// GetFollowStatus 查询关注状态
func GetFollowStatus(userId uint, req *dto.FollowRequest) (bool, *cerror.CodeError) {
	var count int64
	dao.DB.Model(&model.UserFollow{}).
		Where("user_id = ? AND follow_id = ? AND type = ?", userId, req.ID, req.Type).
		Count(&count)
	return count > 0, nil
}

// GetFollowList 获取我的关注列表 (混合了用户和歌手)
func GetFollowList(userId uint, req *dto.FollowListRequest) ([]dto.FollowItem, int64, *cerror.CodeError) {
	// 缓存策略: follow:list:{userId}:{type}:{page}
	// 这里简化处理，暂不上缓存，因为关注列表变动相对频繁且个性化强

	db := dao.DB.Model(&model.UserFollow{}).Where("user_id = ?", userId)
	if req.Type != nil {
		db = db.Where("type = ?", *req.Type)
	}

	var total int64
	db.Count(&total)

	var follows []model.UserFollow
	offset := (req.Page - 1) * req.PageSize
	// 按关注时间倒序
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&follows).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(follows) == 0 {
		return []dto.FollowItem{}, 0, nil
	}

	// 收集 ID
	var userIds []uint
	var singerIds []uint

	// 为了保持分页顺序，我们用 Map 暂存详情
	// 结构: Key = "type_id", Value = Item
	// type=0 -> "0_101", type=1 -> "1_202"

	for _, f := range follows {
		if f.Type == 0 {
			userIds = append(userIds, f.FollowId)
		} else {
			singerIds = append(singerIds, f.FollowId)
		}
	}

	// 批量查询详情
	userMap := make(map[uint]model.Users)
	singerMap := make(map[uint]model.Singer)

	if len(userIds) > 0 {
		var users []model.Users
		dao.DB.Where("id IN ?", userIds).Find(&users)
		for _, u := range users {
			userMap[u.Id] = u
		}
	}
	if len(singerIds) > 0 {
		var singers []model.Singer
		dao.DB.Where("id IN ?", singerIds).Find(&singers)
		for _, s := range singers {
			singerMap[s.Id] = s
		}
	}

	// 组装最终结果
	result := make([]dto.FollowItem, 0, len(follows))
	for _, f := range follows {
		item := dto.FollowItem{
			ID:   f.FollowId,
			Type: f.Type,
		}

		if f.Type == 0 {
			// 用户
			if u, ok := userMap[f.FollowId]; ok {
				item.Name = u.Nickname
				item.Avatar = u.Avatar
				// item.Introduction = u.Signature // 假设 User 模型有 Signature，目前没有，暂空
			} else {
				item.Name = "用户已注销"
			}
		} else {
			// 歌手
			if s, ok := singerMap[f.FollowId]; ok {
				item.Name = s.Name
				item.Avatar = s.Pic
				item.Introduction = s.Introduction
			} else {
				item.Name = "歌手已下架"
			}
		}
		result = append(result, item)
	}

	return result, total, nil
}

// GetFansList 获取我的粉丝列表 (我是被关注者)
// 粉丝只能是 User
func GetFansList(userId uint, req *dto.FollowListRequest) ([]dto.FollowItem, int64, *cerror.CodeError) {
	// 查询 user_follow 表，follow_id = me AND type = 0 (关注我这个用户的人)
	// 注意：UserFollow 定义是：type=0 表示 follow_id 是用户。所以查谁关注了我（用户），条件是 follow_id=me AND type=0

	db := dao.DB.Model(&model.UserFollow{}).Where("follow_id = ? AND type = 0", userId)

	var total int64
	db.Count(&total)

	var fans []model.UserFollow
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&fans).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(fans) == 0 {
		return []dto.FollowItem{}, 0, nil
	}

	// 收集发起关注的用户ID (UserId)
	var fanUserIds []uint
	for _, f := range fans {
		fanUserIds = append(fanUserIds, f.UserId)
	}

	// 批量查用户信息
	var users []model.Users
	dao.DB.Where("id IN ?", fanUserIds).Find(&users)

	userMap := make(map[uint]model.Users)
	for _, u := range users {
		userMap[u.Id] = u
	}

	result := make([]dto.FollowItem, 0, len(fans))
	for _, f := range fans {
		if u, ok := userMap[f.UserId]; ok {
			result = append(result, dto.FollowItem{
				ID:     u.Id,
				Type:   0, // 粉丝肯定是用户
				Name:   u.Nickname,
				Avatar: u.Avatar,
			})
		}
	}

	return result, total, nil
}

func clearFollowCache(userId uint) {
	ctx := context.Background()
	// 清理关注列表缓存 (如果有)
	key := fmt.Sprintf("follow:list:%d", userId)
	dao.RedisClient.Del(ctx, key)
}
