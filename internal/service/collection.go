package service

import (
	"fmt"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/logger"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AddCollection 添加收藏
func AddCollection(userId uint, req *dto.AddCollectionRequest) *cerror.CodeError {
	// 1. 检查参数逻辑
	if req.Type == 0 && req.SongId == 0 {
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "收藏歌曲时 song_id 不能为空")
	}
	if req.Type == 1 && req.SongListId == 0 {
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "收藏歌单时 song_list_id 不能为空")
	}

	// 2. 检查是否已收藏
	var count int64
	db := dao.DB.Model(&model.Collect{}).Where("user_id = ? AND type = ?", userId, req.Type)
	if req.Type == 0 {
		db = db.Where("song_id = ?", req.SongId)
	} else {
		db = db.Where("song_list_id = ?", req.SongListId)
	}
	db.Count(&count)

	if count > 0 {
		return cerror.NewCodeError(coder.COLLECTION_ALREADY_EXISTS, "已经收藏过了")
	}

	// 3. 创建收藏记录
	collect := model.Collect{
		UserId:   userId,
		Type:     req.Type,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}
	// 处理指针赋值
	if req.Type == 0 {
		sid := req.SongId
		collect.SongId = &sid
	} else {
		slid := req.SongListId
		collect.SongListId = &slid
	}

	// 4. 事务处理：插入记录 + 更新统计表 (可选，如果SongStat/SongList有收藏计数)
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&collect).Error; err != nil {
			return err
		}

		// 同步更新统计数据 (SongStat 或 SongList)
		if req.Type == 0 {
			// 歌曲收藏数 +1
			if err := tx.Model(&model.SongStat{}).Where("song_id = ?", req.SongId).
				UpdateColumn("collect_count", gorm.Expr("collect_count + ?", 1)).Error; err != nil {
				// 容错：如果统计表没记录，可能需要忽略或Log，这里暂且认为必须成功
				logger.Warn("更新歌曲收藏数失败", zap.Uint("songId", req.SongId), zap.Error(err))
			}
		} else {
			// 歌单收藏数 +1 (假设 SongList 表有 CollectCount 字段，目前你的Model SongList 没有定义 Count 字段，暂时跳过)
			// 如果未来 SongList 增加了 collect_count，在这里更新
		}
		return nil
	})

	if err != nil {
		logger.Error("收藏失败", zap.Error(err))
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, "收藏失败")
	}

	return nil
}

// DeleteCollection 取消收藏
func DeleteCollection(userId uint, req *dto.DeleteCollectionRequest) *cerror.CodeError {
	// 1. 事务处理：删除记录 + 减少统计
	fmt.Printf("【调试信息】尝试删除收藏 -> Token用户ID: %d, 目标SongID: %d\n", userId, req.SongId)
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		// --- 修改开始：在事务内部构建查询条件 ---
		db := tx.Where("user_id = ? AND type = ?", userId, req.Type)
		if req.Type == 0 {
			db = db.Where("song_id = ?", req.SongId)
		} else {
			db = db.Where("song_list_id = ?", req.SongListId)
		}
		// --- 修改结束 ---

		// 2. 执行删除 (使用构建好条件的 db 变量)
		result := db.Delete(&model.Collect{})

		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound // 没找到记录
		}

		// 3. 减少统计 (同样要使用 tx 保证事务一致性)
		if req.Type == 0 {
			if err := tx.Model(&model.SongStat{}).Where("song_id = ?", req.SongId).
				UpdateColumn("collect_count", gorm.Expr("collect_count - ?", 1)).Error; err != nil {
				// 即使统计表更新失败，通常也不应该阻断收藏删除，视业务严格程度决定是否 return err
				logger.Warn("更新统计失败", zap.Error(err))
			}
		}
		return nil
	})

	// 4. 错误处理
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return cerror.NewCodeError(coder.COLLECTION_NOT_FOUND, "未找到收藏记录")
		}
		// 这里会把 GORM 的错误信息 (如 WHERE conditions required) 返回给前端
		// 现在的修复应该能解决这个问题
		return cerror.NewCodeError(coder.COLLECTION_NOT_FOUND, err.Error())
	}

	return nil
}

// GetCollectionStatus 查询是否已收藏
func GetCollectionStatus(userId uint, req *dto.CollectionStatusRequest) (bool, *cerror.CodeError) {
	var count int64
	db := dao.DB.Model(&model.Collect{}).Where("user_id = ? AND type = ?", userId, req.Type)
	if req.Type == 0 {
		db = db.Where("song_id = ?", req.SongId)
	} else {
		db = db.Where("song_list_id = ?", req.SongListId)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}
	return count > 0, nil
}

// GetUserCollectionList 获取用户收藏列表
// 根据 Type 返回 []SongDetailInfo 或 []SongSheetInfo
func GetUserCollectionList(req *dto.GetCollectionListRequest) (interface{}, int64, *cerror.CodeError) {
	// 1. 查询 Collect 表获取 ID 列表
	var collects []model.Collect
	var total int64

	db := dao.DB.Model(&model.Collect{}).Where("user_id = ? AND type = ?", req.UserId, req.Type)
	db.Count(&total)

	offset := (req.Page - 1) * req.PageSize
	// 按收藏时间倒序
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&collects).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(collects) == 0 {
		return []interface{}{}, 0, nil
	}

	// 2. 根据 Type 分别处理
	if req.Type == 0 {
		// --- 处理歌曲 ---
		songIds := make([]uint, 0, len(collects))
		for _, c := range collects {
			if c.SongId != nil {
				songIds = append(songIds, *c.SongId)
			}
		}
		// 复用 song 模块的逻辑 (或直接查库)
		// 这里为了保持独立性，直接查库组装
		var songs []model.Song
		dao.DB.Where("id IN ?", songIds).Find(&songs)

		// 查统计
		var stats []model.SongStat
		statMap := make(map[uint]model.SongStat)
		dao.DB.Where("song_id IN ?", songIds).Find(&stats)
		for _, s := range stats {
			statMap[s.SongId] = s
		}

		// 保持顺序
		songMap := make(map[uint]model.Song)
		for _, s := range songs {
			songMap[s.Id] = s
		}

		list := make([]dto.SongDetailInfo, 0)
		for _, id := range songIds {
			if song, ok := songMap[id]; ok {
				stat := statMap[id]
				// 简单的指针处理
				pic, intro, lyric := "", "", ""
				if song.Pic != nil {
					pic = *song.Pic
				}
				if song.Introduction != nil {
					intro = *song.Introduction
				}
				if song.Lyric != nil {
					lyric = *song.Lyric
				}

				list = append(list, dto.SongDetailInfo{
					Id:           song.Id,
					SingerId:     song.SingerId,
					Name:         song.Name,
					Introduction: intro,
					Pic:          pic,
					Lyric:        lyric,
					Url:          song.Url,
					CreateAt:     song.CreateAt,
					PlayCount:    stat.PlayCount,
					CollectCount: stat.CollectCount,
					CommentCount: stat.CommentCount,
					ShareCount:   stat.ShareCount,
				})
			}
		}
		return list, total, nil

	} else {
		// --- 处理歌单 ---
		sheetIds := make([]uint, 0, len(collects))
		for _, c := range collects {
			if c.SongListId != nil {
				sheetIds = append(sheetIds, *c.SongListId)
			}
		}

		var sheets []model.SongList
		dao.DB.Where("id IN ?", sheetIds).Find(&sheets)

		sheetMap := make(map[uint]model.SongList)
		for _, s := range sheets {
			sheetMap[s.Id] = s
		}

		list := make([]dto.SongSheetInfo, 0)
		for _, id := range sheetIds {
			if s, ok := sheetMap[id]; ok {
				pic, intro, style := "", "", ""
				if s.Pic != nil {
					pic = *s.Pic
				}
				if s.Introduction != nil {
					intro = *s.Introduction
				}
				if s.Style != nil {
					style = *s.Style
				}
				list = append(list, dto.SongSheetInfo{
					Id:           s.Id,
					Title:        s.Title,
					Pic:          pic,
					Introduction: intro,
					Style:        style,
					CreateAt:     s.CreateAt,
				})
			}
		}
		return list, total, nil
	}
}
