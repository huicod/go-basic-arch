package service

import (
	"context"
	"encoding/json"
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

// AddSongToList 给歌单添加歌曲
func AddSongToList(req *dto.AddListSongRequest) *cerror.CodeError {
	// 1. 检查歌单是否存在
	var sheetCount int64
	if err := dao.DB.Model(&model.SongList{}).Where("id = ?", req.SongListId).Count(&sheetCount).Error; err != nil {
		return cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}
	if sheetCount == 0 {
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "歌单不存在")
	}

	// 2. 检查歌曲是否存在
	var songCount int64
	if err := dao.DB.Model(&model.Song{}).Where("id = ?", req.SongId).Count(&songCount).Error; err != nil {
		return cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}
	if songCount == 0 {
		return cerror.NewCodeError(coder.SONG_NOT_FOUND, "歌曲不存在")
	}

	// 3. 检查是否已存在关联
	var existCount int64
	dao.DB.Model(&model.ListSong{}).
		Where("song_list_id = ? AND song_id = ?", req.SongListId, req.SongId).
		Count(&existCount)
	if existCount > 0 {
		return cerror.NewCodeError(coder.INVALID_PARAMETER, "歌曲已在歌单中")
	}

	// 4. 插入关联记录
	relation := model.ListSong{
		SongListId: req.SongListId,
		SongId:     req.SongId,
		CreateAt:   time.Now(),
		UpdateAt:   time.Now(),
	}

	if err := dao.DB.Create(&relation).Error; err != nil {
		logger.Error("添加歌单歌曲失败", zap.Error(err))
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, err.Error())
	}

	// 5. 清理该歌单的详情缓存
	gopool.Submit(func() {
		clearListSongCache(req.SongListId)
	})

	return nil
}

// DeleteSongFromList 从歌单删除歌曲
func DeleteSongFromList(req *dto.DeleteListSongRequest) *cerror.CodeError {
	// 直接删除，如果不存在也不会报错 (GORM Delete 默认行为)
	// 使用 Unscoped 硬删除或者软删除取决于 model 定义，这里 ListSong 有 DeletedAt 支持软删除
	err := dao.DB.Where("song_list_id = ? AND song_id = ?", req.SongListId, req.SongId).
		Delete(&model.ListSong{}).Error

	if err != nil {
		return cerror.NewCodeError(coder.SONGLIST_DELETE_FAILED, err.Error())
	}

	// 清理缓存
	gopool.Submit(func() {
		clearListSongCache(req.SongListId)
	})

	return nil
}

// GetListSongDetail 获取歌单内的歌曲列表
func GetListSongDetail(req *dto.ListSongDetailRequest) ([]dto.SongDetailInfo, int64, *cerror.CodeError) {
	ctx := context.Background()

	// 1. 缓存策略 (Key: listsong:detail:{list_id}:{page}:{size})
	useCache := true // 列表详情可以完全缓存
	cacheKey := fmt.Sprintf("listsong:detail:%d:%d:%d", req.SongListId, req.Page, req.PageSize)

	if useCache {
		val, err := dao.RedisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var cacheData struct {
				List  []dto.SongDetailInfo `json:"list"`
				Total int64                `json:"total"`
			}
			if json.Unmarshal([]byte(val), &cacheData) == nil {
				return cacheData.List, cacheData.Total, nil
			}
		}
	}

	// 2. 查询 ListSong 表获取 SongIDs
	var listSongs []model.ListSong
	var total int64

	db := dao.DB.Model(&model.ListSong{}).Where("song_list_id = ?", req.SongListId)
	db.Count(&total)

	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&listSongs).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(listSongs) == 0 {
		return []dto.SongDetailInfo{}, 0, nil
	}

	// 提取 SongIDs
	songIds := make([]uint, 0, len(listSongs))
	for _, ls := range listSongs {
		songIds = append(songIds, ls.SongId)
	}

	// 3. 批量查询 Song 表详情
	var songs []model.Song
	// 使用 Find IN 查询
	if err := dao.DB.Where("id IN ?", songIds).Find(&songs).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 4. 批量查询 SongStat
	var stats []model.SongStat
	statMap := make(map[uint]model.SongStat)
	dao.DB.Where("song_id IN ?", songIds).Find(&stats)
	for _, st := range stats {
		statMap[st.SongId] = st
	}

	// 5. 组装结果 (保持 ListSong 的顺序，虽然 SQL IN 不保证顺序，但通常我们希望按添加时间倒序)
	// 为了保持顺序，我们用 Map 映射 song 数据
	songMap := make(map[uint]model.Song)
	for _, s := range songs {
		songMap[s.Id] = s
	}

	result := make([]dto.SongDetailInfo, 0, len(listSongs))
	for _, ls := range listSongs {
		song, ok := songMap[ls.SongId]
		if !ok {
			continue // 歌曲可能已被物理删除
		}
		stat := statMap[song.Id]

		// 处理指针
		intro, pic, lyric := "", "", ""
		if song.Introduction != nil {
			intro = *song.Introduction
		}
		if song.Pic != nil {
			pic = *song.Pic
		}
		if song.Lyric != nil {
			lyric = *song.Lyric
		}

		result = append(result, dto.SongDetailInfo{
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

	// 6. 写回缓存
	if useCache {
		gopool.Submit(func() {
			cacheData := map[string]interface{}{
				"list":  result,
				"total": total,
			}
			data, _ := json.Marshal(cacheData)
			dao.RedisClient.Set(context.Background(), cacheKey, data, 10*time.Minute)
		})
	}

	return result, total, nil
}

// clearListSongCache 清理指定歌单的缓存
// 简单粗暴：删除该歌单第1页的缓存。生产环境应用 Scan 匹配 keys
func clearListSongCache(songListId uint) {
	key := fmt.Sprintf("listsong:detail:%d:%d:%d", songListId, 1, 20)
	dao.RedisClient.Del(context.Background(), key)
}
