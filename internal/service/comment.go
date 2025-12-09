package service

import (
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"time"

	"gorm.io/gorm"
)

// AddComment 发布评论
func AddComment(userId uint, req *dto.AddCommentRequest) *cerror.CodeError {
	// 1. 基础校验
	if req.Type == 0 {
		if req.SongId == nil || *req.SongId == 0 {
			return cerror.NewCodeError(coder.INVALID_PARAMETER, "歌曲ID不能为空")
		}
	} else {
		if req.SongListId == nil || *req.SongListId == 0 {
			return cerror.NewCodeError(coder.INVALID_PARAMETER, "歌单ID不能为空")
		}
	}

	// 2. 组装模型
	// 注意：如果 req.ParentId 是 nil，GORM 会插入 NULL，这是正确的
	comment := model.Comment{
		UserId:      userId,
		Type:        req.Type,
		SongId:      req.SongId,
		SongListId:  req.SongListId,
		ParentId:    req.ParentId,
		ReplyUserId: req.ReplyUserId,
		Content:     &req.Content,
		Up:          0,
		CreateAt:    time.Now(),
		UpdateAt:    time.Now(),
	}

	// 3. 事务：插入 + 统计
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&comment).Error; err != nil {
			return err
		}
		// 更新 SongStat 评论数
		if req.Type == 0 && req.SongId != nil {
			tx.Model(&model.SongStat{}).Where("song_id = ?", *req.SongId).
				UpdateColumn("comment_count", gorm.Expr("comment_count + ?", 1))
		}
		return nil
	})

	if err != nil {
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, err.Error())
	}
	return nil
}

// DeleteComment 删除评论
func DeleteComment(userId uint, role string, commentId uint) *cerror.CodeError {
	var comment model.Comment
	if err := dao.DB.First(&comment, commentId).Error; err != nil {
		return cerror.NewCodeError(coder.COMMENT_NOT_FOUND, "评论不存在")
	}

	// 权限：作者或管理员
	if comment.UserId != userId && role != "admin" && role != "superadmin" {
		return cerror.NewCodeError(coder.COMMENT_FORBIDDEN, "无权删除")
	}

	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&comment).Error; err != nil {
			return err
		}
		if comment.Type == 0 && comment.SongId != nil {
			tx.Model(&model.SongStat{}).Where("song_id = ?", *comment.SongId).
				UpdateColumn("comment_count", gorm.Expr("comment_count - ?", 1))
		}
		return nil
	})

	if err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}
	return nil
}

// LikeComment 评论点赞 (简单计数)
func LikeComment(commentId uint) *cerror.CodeError {
	if err := dao.DB.Model(&model.Comment{}).Where("id = ?", commentId).
		UpdateColumn("up", gorm.Expr("up + ?", 1)).Error; err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}
	return nil
}

// GetCommentList 获取评论列表 (修复了可能查不到数据的问题)
func GetCommentList(req *dto.CommentListRequest, currentUserId uint) ([]dto.CommentInfo, int64, *cerror.CodeError) {
	// var comments []model.Comment
	var total int64

	db := dao.DB.Model(&model.Comment{})

	// 1. 筛选目标
	if req.SongId != nil && *req.SongId > 0 {
		db = db.Where("type = 0 AND song_id = ?", *req.SongId)
	} else if req.SongListId != nil && *req.SongListId > 0 {
		db = db.Where("type = 1 AND song_list_id = ?", *req.SongListId)
	} else {
		return nil, 0, cerror.NewCodeError(coder.INVALID_PARAMETER, "参数错误")
	}

	// 2. 统计根评论总数
	// 修复：兼容 parent_id 为 0 的情况 (虽然推荐用 NULL)
	rootDb := db.Session(&gorm.Session{})
	if err := rootDb.Where("parent_id IS NULL OR parent_id = 0").Count(&total).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 3. 查询分页的根评论
	var rootComments []model.Comment
	offset := (req.Page - 1) * req.PageSize
	if err := db.Where("parent_id IS NULL OR parent_id = 0").
		Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&rootComments).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(rootComments) == 0 {
		return []dto.CommentInfo{}, 0, nil
	}

	// 4. 获取子评论 (二级)
	var rootIds []uint
	for _, c := range rootComments {
		rootIds = append(rootIds, c.Id)
	}
	var childComments []model.Comment
	dao.DB.Model(&model.Comment{}).Where("parent_id IN ?", rootIds).Order("created_at ASC").Find(&childComments)

	// 5. 聚合用户信息 (避免N+1)
	userIds := make(map[uint]bool)
	for _, c := range rootComments {
		userIds[c.UserId] = true
	}
	for _, c := range childComments {
		userIds[c.UserId] = true
		if c.ReplyUserId != nil {
			userIds[*c.ReplyUserId] = true
		}
	}
	var uIds []uint
	for id := range userIds {
		uIds = append(uIds, id)
	}

	userMap := make(map[uint]dto.CommentUserInfo)
	if len(uIds) > 0 {
		var users []model.Users
		dao.DB.Model(&model.Users{}).Where("id IN ?", uIds).Find(&users)
		for _, u := range users {
			userMap[u.Id] = dto.CommentUserInfo{Id: u.Id, Nickname: u.Nickname, Avatar: u.Avatar}
		}
	}

	// 6. 组装树状结构
	convertToDto := func(m model.Comment) dto.CommentInfo {
		content := ""
		if m.Content != nil {
			content = *m.Content
		}
		info := dto.CommentInfo{
			Id: m.Id, Content: content, Up: m.Up,
			CreateAt: m.CreateAt.Format("2006-01-02 15:04:05"),
			IsOwner:  currentUserId > 0 && m.UserId == currentUserId,
			Children: []dto.CommentInfo{},
		}
		if u, ok := userMap[m.UserId]; ok {
			info.UserInfo = u
		}
		if m.ReplyUserId != nil {
			if u, ok := userMap[*m.ReplyUserId]; ok {
				info.ReplyUser = &u
			}
		}
		return info
	}

	childrenMap := make(map[uint][]dto.CommentInfo)
	for _, child := range childComments {
		if child.ParentId == nil {
			continue
		}
		pId := *child.ParentId
		childrenMap[pId] = append(childrenMap[pId], convertToDto(child))
	}

	result := make([]dto.CommentInfo, 0, len(rootComments))
	for _, root := range rootComments {
		rootDto := convertToDto(root)
		if children, ok := childrenMap[root.Id]; ok {
			rootDto.Children = children
		}
		result = append(result, rootDto)
	}

	return result, total, nil
}
