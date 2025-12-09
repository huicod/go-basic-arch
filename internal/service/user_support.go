package service

import (
	"errors"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// InsertUserSupport 点赞
func InsertUserSupport(userId uint, req *dto.UserSupportRequest) *cerror.CodeError {
	userIdStr := strconv.Itoa(int(userId)) // 适配 model 中的 string 类型

	// 1. 检查是否重复点赞
	var count int64
	dao.DB.Model(&model.UserSupport{}).
		Where("comment_id = ? AND user_id = ?", req.CommentId, userIdStr).
		Count(&count)
	if count > 0 {
		return cerror.NewCodeError(coder.SUPPORT_REPEAT, "已经点赞过了")
	}

	// 2. 事务处理：插入记录 + 评论点赞数+1
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		// 插入点赞记录
		support := model.UserSupport{
			CommentId: req.CommentId,
			UserId:    userIdStr,
			CreateAt:  time.Now(),
			UpdateAt:  time.Now(),
		}
		if err := tx.Create(&support).Error; err != nil {
			return err
		}

		// 更新评论表点赞数
		if err := tx.Model(&model.Comment{}).Where("id = ?", req.CommentId).
			UpdateColumn("up", gorm.Expr("up + ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return cerror.NewCodeError(coder.SUPPORT_FAILED, "点赞失败: "+err.Error())
	}

	return nil
}

// DeleteUserSupport 取消点赞
func DeleteUserSupport(userId uint, req *dto.UserSupportRequest) *cerror.CodeError {
	userIdStr := strconv.Itoa(int(userId))

	// 1. 检查是否存在
	var support model.UserSupport
	err := dao.DB.Where("comment_id = ? AND user_id = ?", req.CommentId, userIdStr).First(&support).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return cerror.NewCodeError(coder.SUPPORT_NOT_FOUND, "尚未点赞")
		}
		return cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 2. 事务处理：删除记录 + 评论点赞数-1
	err = dao.DB.Transaction(func(tx *gorm.DB) error {
		// 删除记录
		if err := tx.Delete(&support).Error; err != nil {
			return err
		}

		// 减少点赞数 (需确保不减为负数，虽然理论上不会)
		if err := tx.Model(&model.Comment{}).Where("id = ?", req.CommentId).
			UpdateColumn("up", gorm.Expr("up - ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return cerror.NewCodeError(coder.SUPPORT_FAILED, "取消点赞失败: "+err.Error())
	}

	return nil
}

// IsUserSupport 检测是否已点赞
func IsUserSupport(userId uint, req *dto.UserSupportTestRequest) (bool, *cerror.CodeError) {
	userIdStr := strconv.Itoa(int(userId))
	var count int64

	// 使用 Redis 缓存优化查询 (可选，高频读接口建议加缓存)
	// 这里先直接查库，保持简单一致性
	err := dao.DB.Model(&model.UserSupport{}).
		Where("comment_id = ? AND user_id = ?", req.CommentId, userIdStr).
		Count(&count).Error

	if err != nil {
		return false, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	return count > 0, nil
}
