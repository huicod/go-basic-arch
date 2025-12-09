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

// AddSongList 添加歌单
func AddSongList(req *dto.AddSongListRequest) *cerror.CodeError {
	// 1. 检查同名歌单 (可选，视业务需求而定)
	var count int64
	dao.DB.Model(&model.SongList{}).Where("title = ?", req.Title).Count(&count)
	if count > 0 {
		// 这里虽然不是严格错误，但提示一下更好，或者允许重名
		// return cerror.NewCodeError(coder.INVALID_PARAMETER, "歌单标题已存在")
	}

	// 2. 创建模型
	sheet := model.SongList{
		Title:        req.Title,
		Pic:          &req.Pic,
		Introduction: &req.Introduction,
		Style:        &req.Style,
		CreateAt:     time.Now(),
		UpdateAt:     time.Now(),
	}

	// 3. 写入数据库
	if err := dao.DB.Create(&sheet).Error; err != nil {
		logger.Error("添加歌单失败", zap.Error(err))
		return cerror.NewCodeError(coder.SONGLIST_CREATE_FAILED, err.Error())
	}

	// 4. 清理缓存
	gopool.Submit(clearSheetCache)

	return nil
}

// GetSongSheets 获取歌单列表 (支持分页、标题、风格)
func GetSongSheets(req *dto.GetSongListRequest) ([]dto.SongSheetInfo, int64, *cerror.CodeError) {
	ctx := context.Background()

	// 1. 缓存策略：仅当查询第一页且无搜索条件时走缓存
	useCache := req.Page == 1 && req.Title == "" && req.Style == ""
	cacheKey := fmt.Sprintf("sheet:list:%d:%d", req.Page, req.PageSize)

	if useCache {
		val, err := dao.RedisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var cacheData struct {
				List  []dto.SongSheetInfo `json:"list"`
				Total int64               `json:"total"`
			}
			if json.Unmarshal([]byte(val), &cacheData) == nil {
				return cacheData.List, cacheData.Total, nil
			}
		}
	}

	// 2. 数据库查询
	db := dao.DB.Model(&model.SongList{})

	if req.Title != "" {
		db = db.Where("title LIKE ?", "%"+req.Title+"%")
	}
	if req.Style != "" {
		db = db.Where("style LIKE ?", "%"+req.Style+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	var sheets []model.SongList
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&sheets).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 3. 转换 DTO
	infos := make([]dto.SongSheetInfo, 0, len(sheets))
	for _, s := range sheets {
		// 处理指针
		pic := ""
		if s.Pic != nil {
			pic = *s.Pic
		}
		intro := ""
		if s.Introduction != nil {
			intro = *s.Introduction
		}
		style := ""
		if s.Style != nil {
			style = *s.Style
		}

		infos = append(infos, dto.SongSheetInfo{
			Id:           s.Id,
			Title:        s.Title,
			Pic:          pic,
			Introduction: intro,
			Style:        style,
			CreateAt:     s.CreateAt,
		})
	}

	// 4. 写回缓存
	if useCache {
		gopool.Submit(func() {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("Cache panic", zap.Any("error", err))
				}
			}()
			cacheData := map[string]interface{}{
				"list":  infos,
				"total": total,
			}
			data, _ := json.Marshal(cacheData)
			dao.RedisClient.Set(context.Background(), cacheKey, data, 30*time.Minute)
		})
	}

	return infos, total, nil
}

// UpdateSongList 更新歌单信息
func UpdateSongList(req *dto.UpdateSongListRequest) *cerror.CodeError {
	updates := make(map[string]interface{})
	updates["updated_at"] = time.Now()

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Introduction != "" {
		updates["introduction"] = req.Introduction
	}
	if req.Style != "" {
		updates["style"] = req.Style
	}

	if len(updates) == 1 {
		return nil
	}

	if err := dao.DB.Model(&model.SongList{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}

	gopool.Submit(clearSheetCache)
	return nil
}

// DeleteSongList 删除歌单
func DeleteSongList(id uint) *cerror.CodeError {
	// TODO: 这里未来应该检查歌单内是否还有歌曲 (ListSong表)，如果有建议禁止删除或级联删除
	if err := dao.DB.Delete(&model.SongList{}, id).Error; err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}
	gopool.Submit(clearSheetCache)
	return nil
}

// UpdateSongListPic 更新歌单封面
func UpdateSongListPic(id uint, url string) *cerror.CodeError {
	if err := dao.DB.Model(&model.SongList{}).Where("id = ?", id).Updates(map[string]interface{}{
		"pic":        url,
		"updated_at": time.Now(),
	}).Error; err != nil {
		return cerror.NewCodeError(coder.DB_UPDATE_FAILED, err.Error())
	}
	gopool.Submit(clearSheetCache)
	return nil
}

// clearSheetCache 清理歌单缓存
// 命名特意避开 clearSongListCache
func clearSheetCache() {
	// 简单策略：清除第一页。生产环境建议用 Scan 匹配所有 "sheet:list:*"
	key := fmt.Sprintf("sheet:list:%d:%d", 1, 20)
	dao.RedisClient.Del(context.Background(), key)
}
