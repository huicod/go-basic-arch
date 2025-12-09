package service

import (
	"context"
	"encoding/json"
	"errors"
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
	"gorm.io/gorm"
)

// AddSong 添加歌曲（事务处理）
func AddSong(req *dto.AddSongRequest) *cerror.CodeError {
	// 1. 检查歌曲是否已存在 (SingerId + Name 组合唯一)
	// 这一步读操作不需要放在事务里，提高性能
	var existCount int64
	dao.DB.Model(&model.Song{}).
		Where("singer_id = ? AND name = ?", req.SingerId, req.Name).
		Count(&existCount)
	if existCount > 0 {
		return cerror.NewCodeError(coder.SONG_ALREADY_EXISTS, "该歌手已添加过此歌曲")
	}

	// 2. 开启事务
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		// 2.1 检查歌手是否存在
		var singerCount int64
		if err := tx.Model(&model.Singer{}).Where("id = ?", req.SingerId).Count(&singerCount).Error; err != nil {
			// 返回普通 error，稍后在外部包装
			return err
		}
		if singerCount == 0 {
			// 在事务内部，如果我们要返回业务错误，可以直接返回 CodeError
			return cerror.NewCodeError(coder.SINGER_NOT_FOUND, "歌手不存在")
		}

		// 2.2 创建 Song 对象
		newSong := model.Song{
			SingerId:     req.SingerId,
			Name:         req.Name,
			Introduction: &req.Introduction,
			Pic:          &req.Pic,
			Lyric:        &req.Lyric,
			Url:          req.Url,
			CreateAt:     time.Now(),
			UpdateAt:     time.Now(),
		}

		// 2.3 插入 Song 表
		if err := tx.Create(&newSong).Error; err != nil {
			logger.Error("添加歌曲失败", zap.Error(err))
			return err // 返回原始错误
		}

		// 2.4 初始化 SongStat 表 (使用新生成的 SongId)
		newStat := model.SongStat{
			SongId:       newSong.Id,
			PlayCount:    0,
			CollectCount: 0,
			CommentCount: 0,
			ShareCount:   0,
			CreateAt:     time.Now(),
			UpdateAt:     time.Now(),
		}
		if err := tx.Create(&newStat).Error; err != nil {
			logger.Error("初始化歌曲统计失败", zap.Error(err))
			return err // 返回原始错误，GORM 会自动回滚
		}

		// 2.5 事务成功
		return nil
	})

	// 3. 处理事务返回结果 (修复 Panic 的关键)
	if err != nil {
		// 如果错误本身就是我们自定义的 *cerror.CodeError，直接返回
		if codeErr, ok := err.(*cerror.CodeError); ok {
			return codeErr
		}
		// 如果是其他数据库错误，包装成统一的 DB_INSERT_FAILED
		return cerror.NewCodeError(coder.DB_INSERT_FAILED, "添加歌曲失败: "+err.Error())
	}

	// 4. 清理缓存 (只有事务成功才执行)
	gopool.Submit(clearSongListCache)

	return nil
}

// GetSongList 获取歌曲列表 (支持多种筛选 + 协程池缓存)
func GetSongList(req *dto.SongListRequest) ([]dto.SongDetailInfo, int64, *cerror.CodeError) {

	// Q: 为什么这里需要ctx
	ctx := context.Background()

	// 1. 缓存策略: 仅无筛选的第一页缓存
	// Q: 没懂这部分
	useCache := req.Page == 1 && req.Name == "" && req.SingerId == 0 && req.SingerName == ""
	cacheKey := fmt.Sprintf("song:list:%d:%d", req.Page, req.PageSize)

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

	//2.构建查询
	db := dao.DB.Model(&model.Song{})
	if req.Name != "" {
		db = db.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.SingerId != 0 {
		db = db.Where("singer_id = ?", req.SingerId)
	}
	// 特殊：按歌手名模糊搜索
	if req.SingerName != "" {
		// 子查询：先查匹配名字的歌手ID
		subQuery := dao.DB.Model(&model.Singer{}).Select("id").Where("name LIKE ?", "%"+req.SingerName+"%")
		db = db.Where("singer_id IN (?)", subQuery)
	}

	var total int64
	db.Count(&total)

	var songs []model.Song
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&songs).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 3. 批量查询关联的 SongStat 和 SingerName (如果需要)
	// 这里演示如何组装 DetailDTO
	result := make([]dto.SongDetailInfo, 0, len(songs))
	if len(songs) > 0 {
		songIds := make([]uint, 0, len(songs))
		for _, s := range songs {
			songIds = append(songIds, s.Id)
		}

		// 批量查 Stat
		var stats []model.SongStat
		statMap := make(map[uint]model.SongStat)
		dao.DB.Where("song_id IN ?", songIds).Find(&stats)
		for _, st := range stats {
			statMap[st.SongId] = st
		}

		for _, s := range songs {
			stat := statMap[s.Id]

			// 处理指针转字符串
			intro := ""
			if s.Introduction != nil {
				intro = *s.Introduction
			}
			pic := ""
			if s.Pic != nil {
				pic = *s.Pic
			}
			lyric := ""
			if s.Lyric != nil {
				lyric = *s.Lyric
			}

			result = append(result, dto.SongDetailInfo{
				Id:           s.Id,
				SingerId:     s.SingerId,
				Name:         s.Name,
				Introduction: intro,
				Pic:          pic,
				Lyric:        lyric,
				Url:          s.Url,
				CreateAt:     s.CreateAt,
				PlayCount:    stat.PlayCount,
				CollectCount: stat.CollectCount,
				CommentCount: stat.CommentCount,
				ShareCount:   stat.ShareCount,
			})
		}
	}

	// 4. [协程池] 异步写入缓存
	if useCache {
		// 使用 gopool.Submit 提交任务
		gopool.Submit(func() {
			// 在协程中需要捕获 panic，尽管 gopool 内部有 recover，但业务层兜底是个好习惯
			defer func() {
				if err := recover(); err != nil {
					logger.Error("Cache set panic", zap.Any("err", err))
				}
			}()

			cacheData := map[string]interface{}{
				"list":  result,
				"total": total,
			}
			data, _ := json.Marshal(cacheData)
			// 只有这里我们创建新的 context 或者使用 background，不要用 gin 的 context
			dao.RedisClient.Set(context.Background(), cacheKey, data, 10*time.Minute)
			logger.Debug("SongList Cache updated async", zap.String("key", cacheKey))
		})
	}

	return result, total, nil
}

// UpdateSongInfo 更新歌曲基本信息
func UpdateSongInfo(req *dto.UpdateSongRequest) *cerror.CodeError {
	var song model.Song
	if err := dao.DB.First(&song, req.ID).Error; err != nil {
		return cerror.NewCodeError(coder.SONG_NOT_FOUND, "歌曲不存在")
	}
	updates := make(map[string]interface{})
	updates["updated_at"] = time.Now()

	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Introduction != "" {
		updates["introduction"] = req.Introduction
	}
	if req.Lyric != "" {
		updates["lyric"] = req.Lyric
	}
	if len(updates) == 1 {
		return nil // 或者返回一个提示 "没有数据变更"
	}
	if err := dao.DB.Model(&song).Updates(updates).Error; err != nil {
		return cerror.NewCodeError(coder.SONG_UPDATE_FAILED, err.Error())
	}
	// 4. 清除相关缓存 (列表缓存最难维护，粗暴点可以直接删，或者等过期)
	// Q:这里待完善
	// gopool.Submit(func() {
	// 	clearSongListCache()
	// })
	// dao.RedisClient.Del(context.Background(), fmt.Sprintf("song:info:%d", req.ID))
	return nil
}

// UpdateSongPic 更新歌曲封面图片
func UpdateSongPic(id uint, picPath string) *cerror.CodeError {
	// 直接更新字段
	err := dao.DB.Model(&model.Song{}).Where("id = ?", id).Updates(map[string]interface{}{
		"pic":        picPath,
		"updated_at": time.Now(),
	}).Error

	if err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}

	gopool.Submit(clearSongListCache)
	return nil
}

// UpdateSongUrl 更新歌曲文件链接 (MP3/Flac)
func UpdateSongUrl(id uint, songUrl string) *cerror.CodeError {
	err := dao.DB.Model(&model.Song{}).Where("id = ?", id).Updates(map[string]interface{}{
		"url":        songUrl,
		"updated_at": time.Now(),
	}).Error

	if err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}

	gopool.Submit(clearSongListCache)
	return nil
}

// UpdateSongLrcUrl 更新歌词文件链接 (如果是上传lrc文件模式)
func UpdateSongLrcUrl(id uint, lrcUrl string) *cerror.CodeError {
	// 注意：如果是直接存文本，用 UpdateSongInfo；如果是存文件路径，用这个
	err := dao.DB.Model(&model.Song{}).Where("id = ?", id).Updates(map[string]interface{}{
		"lyric":      lrcUrl,
		"updated_at": time.Now(),
	}).Error

	if err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}

	gopool.Submit(clearSongListCache)
	return nil
}

// DeleteSong 删除歌曲 (事务：删 Song + 删 Stat + 删文件(可选))
func DeleteSong(id uint) *cerror.CodeError {
	// 1. 开启事务
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		// 1.1 删统计 (song_stat)
		if err := tx.Delete(&model.SongStat{}, "song_id = ?", id).Error; err != nil {
			return cerror.NewCodeError(coder.SONG_DELETE_FAILED, "删除统计数据失败: "+err.Error())
		}
		// 1.2 删本体 (song)
		if err := tx.Delete(&model.Song{}, id).Error; err != nil {
			return cerror.NewCodeError(coder.SONG_DELETE_FAILED, "删除歌曲失败: "+err.Error())
		}

		// 1.3 TODO: 可以在这里查出文件路径，使用 fileutil 删除本地文件
		// 既然是删文件，建议先查出来路径，等事务提交成功后再异步删除文件，避免事务回滚了但文件却被删了的情况。

		return nil
	})
	if err != nil {
		// 如果错误本身就是我们自定义的 *cerror.CodeError，直接返回
		if codeErr, ok := err.(*cerror.CodeError); ok {
			return codeErr
		}
		// 如果是其他数据库错误，包装一下
		return cerror.NewCodeError(coder.SONG_DELETE_FAILED, err.Error())
	}

	// 3. 事务成功后，清理缓存
	gopool.Submit(func() {
		clearSongListCache()
		// 顺便把详情页缓存也删了
		dao.RedisClient.Del(context.Background(), fmt.Sprintf("song:info:%d", id))
	})

	return nil

}

// GetSongDetail 获取歌曲详情 (带 Redis 缓存)
// 缓存策略：Key = song:info:{id}
// 这里不用 go func或者协程吗
func GetSongDetail(req *dto.SongDetailRequest) (*dto.SongDetailInfo, *cerror.CodeError) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("song:info:%d", req.ID)

	// 1. 尝试查缓存
	val, err := dao.RedisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var info dto.SongDetailInfo
		if json.Unmarshal([]byte(val), &info) == nil {
			// 缓存命中
			return &info, nil
		}
	}

	// 2. 查数据库 (关联查询)
	var song model.Song
	if err := dao.DB.First(&song, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cerror.NewCodeError(coder.SONG_NOT_FOUND, "歌曲不存在")
		}
		return nil, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 查统计数据
	var stat model.SongStat
	// 如果没有统计数据，应该容错，默认全0
	if err := dao.DB.Where("song_id = ?", song.Id).First(&stat).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn("获取歌曲统计失败", zap.Uint("song_id", song.Id), zap.Error(err))
	}

	// 组装数据
	intro := ""
	if song.Introduction != nil {
		intro = *song.Introduction
	}
	pic := ""
	if song.Pic != nil {
		pic = *song.Pic
	}
	lyric := ""
	if song.Lyric != nil {
		lyric = *song.Lyric
	}

	info := dto.SongDetailInfo{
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
	}

	// 3. 回写缓存 (TTL 1小时)
	// 使用 json.Marshal 序列化
	if data, err := json.Marshal(info); err == nil {
		dao.RedisClient.Set(ctx, cacheKey, data, 1*time.Hour)
	}

	return &info, nil
}

// GetSongStat 仅获取歌曲统计数据 (高频接口，适合短缓存或实时)
func GetSongStat(req *dto.SongStatRequest) (*dto.SongStatInfo, *cerror.CodeError) {
	// 统计数据变化频繁，缓存时间设短一点，例如 1 分钟，或者直接查库(song_stat表很小且只有ID索引，非常快)
	// 这里演示不做缓存，保证实时性

	var stat model.SongStat
	if err := dao.DB.Where("song_id = ?", req.ID).First(&stat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cerror.NewCodeError(coder.RESOURCE_NOT_FOUND, "统计数据未找到")
		}
		return nil, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	return &dto.SongStatInfo{
		PlayCount:    stat.PlayCount,
		CollectCount: stat.CollectCount,
		CommentCount: stat.CommentCount,
		ShareCount:   stat.ShareCount,
	}, nil
}

func clearSongListCache() {
	key := fmt.Sprintf("song:list:%d:%d", 1, 20)
	dao.RedisClient.Del(context.Background(), key)
}
