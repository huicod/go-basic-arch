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

func AddSinger(req *dto.AddSingerRequest) *cerror.CodeError {
	// 1.检查歌手是否存在
	var count int64
	dao.DB.Model(&model.Singer{}).Where("name = ?", req.Name).Count(&count)

	if count > 0 {
		return cerror.NewCodeError(coder.SINGER_ALREADY_EXISTS, "歌手已存在")
	}

	//2.处理日期格式
	birth, _ := time.Parse("2006-01-02", req.Birth)

	//3.创建对象
	newSinger := model.Singer{
		Name:         req.Name,
		Sex:          req.Sex,
		Pic:          req.Pic,
		Birth:        birth,
		Location:     req.Location,
		Introduction: req.Introduction,
		CreateAt:     time.Now(),
		UpdateAt:     time.Now(),
	}

	//4.插入数据库

	err := dao.DB.Create(&newSinger).Error

	if err != nil {
		// 记录错误日志，返回给前端，同时也要存log
		logger.Error("添加歌手数据库插入失败", zap.Error(err), zap.String("name", req.Name))
		return cerror.NewCodeError(coder.SINGER_CREATE_FAILED, err.Error())
	}
	// 5.记录业务日志
	logger.Info("添加歌手成功", zap.String("name", req.Name))

	// Q:AddSinger也要清除缓存？
	// 数据变动，清除列表缓存（简单策略：直接删除首页缓存，或依赖过期时间）
	// 实际生产中可能需要更精细的缓存失效策略
	// clearSingerListCache()

	return nil
}

// GetSingerList 获取所有歌手
// （带简单的redis示例）
// Q:需不需要更新呢,有点怪这个实现的。。。
// GetSingerList 获取歌手列表 (带 Redis 缓存)
// GetSingerList 统一获取歌手列表 (支持分页 + 名字模糊 + 性别筛选)
func GetSingerList(req *dto.SingerListRequest) ([]dto.SingerInfo, int64, *cerror.CodeError) {
	ctx := context.Background()

	// 1. 缓存策略判断
	// 只有在 "没有搜索条件" 且 "查询的是第一页" 时，才使用 Redis 缓存
	// 这是一个经典的“热点缓存”策略，防止因为搜索组合过多导致 Redis Key 爆炸
	useCache := req.Name == "" && req.Sex == nil && req.Page == 1
	cacheKey := fmt.Sprintf("singer:list:%d:%d", req.Page, req.PageSize)

	if useCache {
		val, err := dao.RedisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var cacheData struct {
				List  []dto.SingerInfo `json:"list"`
				Total int64            `json:"total"`
			}
			if json.Unmarshal([]byte(val), &cacheData) == nil {
				logger.Debug("歌手列表缓存命中 (热点)", zap.String("key", cacheKey))
				return cacheData.List, cacheData.Total, nil
			}
		}
	}

	// 2. 构建数据库查询 (动态 SQL)
	db := dao.DB.Model(&model.Singer{})

	// 动态添加筛选条件
	if req.Name != "" {
		db = db.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Sex != nil {
		db = db.Where("sex = ?", *req.Sex)
	}

	// 3. 计算总数 (基于筛选后的条件)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.SINGER_COUNT_FAILED, err.Error())
	}

	// 4. 查询数据 (分页)
	var singers []model.Singer
	offset := (req.Page - 1) * req.PageSize

	// 注意：这里需要按创建时间倒序，或者按 ID 排序，保证分页稳定性
	if err := db.Order("id DESC").Offset(offset).Limit(req.PageSize).Find(&singers).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.SINGER_LIST_FAILED, err.Error())
	}

	// 5. 模型转换 Model -> DTO
	infos := make([]dto.SingerInfo, 0, len(singers))
	for _, s := range singers {
		infos = append(infos, dto.SingerInfo{
			Id:           s.Id,
			Name:         s.Name,
			Sex:          s.Sex,
			Pic:          s.Pic,
			Birth:        s.Birth.Format("2006-01-02"),
			Location:     s.Location,
			Introduction: s.Introduction,
		})
	}

	// 6. 写回缓存 (仅针对热点查询)
	if useCache {
		gopool.Submit(func() {
			// 必须的 Panic 捕获
			defer func() {
				if err := recover(); err != nil {
					logger.Error("SingerList Cache Panic", zap.Any("error", err))
				}
			}()

			cacheData := map[string]interface{}{
				"list":  infos,
				"total": total,
			}
			data, _ := json.Marshal(cacheData)
			// 使用 Background context
			dao.RedisClient.Set(context.Background(), cacheKey, data, 10*time.Minute)
			logger.Debug("SingerList Cache Set Success (Async)")
		})
	}

	return infos, total, nil
}

// UpdateSinger 更新歌手
func UpdateSinger(req *dto.UpdateSingerRequest) *cerror.CodeError {
	//1.检查存在
	var singer model.Singer
	if err := dao.DB.First(&singer, req.ID).Error; err != nil {
		return cerror.NewCodeError(coder.SINGER_NOT_FOUND, "歌手不存在")
	}

	// 2. 更新字段 (GORM Updates 默认忽略零值，需注意)
	updates := make(map[string]interface{})
	updates["updated_at"] = time.Now()

	// Q:这里可能需要重新处理
	if req.Name != "" {
		updates["name"] = req.Name
	}
	// int类型如果为0会被GORM忽略，如果确实要更新为0，需特殊处理，这里简单处理
	if req.Sex >= 0 {
		updates["sex"] = req.Sex
	}
	if req.Birth != "" {
		birth, _ := time.Parse("2006-01-02", req.Birth)
		if !birth.IsZero() {
			updates["birth"] = birth
		}
	}
	if req.Location != "" {
		updates["location"] = req.Location
	}
	if req.Introduction != "" {
		updates["introduction"] = req.Introduction
	}

	if err := dao.DB.Model(&singer).Updates(updates).Error; err != nil {
		return cerror.NewCodeError(coder.SINGER_UPDATE_FAILED, err.Error())
	}

	// 4. 清除相关缓存 (列表缓存最难维护，粗暴点可以直接删，或者等过期)
	// Q:这里待完善
	// dao.RedisClient.Del(...)

	return nil

}

// DeleteSinger 删除歌手
func DeleteSinger(id uint) *cerror.CodeError {
	// TODO: 后续在 Song 模块完成后，这里需要检查该歌手下是否还有歌曲，如果有则禁止删除
	// 最佳实践：先检查该歌手下是否有歌曲
	// var songCount int64
	// dao.DB.Model(&model.Song{}).Where("singer_id = ?", id).Count(&songCount)
	// if songCount > 0 {
	//     return cerror.NewCodeError(coder.SINGER_DELETE_FAILED, "该歌手下仍有歌曲，无法删除")
	// }

	if err := dao.DB.Delete(&model.Singer{}, id).Error; err != nil {
		logger.Error("删除歌手失败", zap.Error(err), zap.Uint("id", id))
		return cerror.NewCodeError(coder.SINGER_DELETE_FAILED, err.Error())
	}
	// Q:这里需要clear吗
	// clearSingerListCache()
	return nil
}

// UpdateSingerPic 单独更新头像 (供 API 层调用)
func UpdateSingerPic(id uint, picUrl string) *cerror.CodeError {
	if err := dao.DB.Model(&model.Singer{}).Where("id = ?", id).Update("pic", picUrl).Error; err != nil {
		return cerror.NewCodeError(coder.SINGER_UPDATE_FAILED, err.Error())
	}
	clearSingerListCache()
	return nil
}

// 辅助函数：清理歌手列表缓存 (简单粗暴版：清理第一页，或使用 pattern 删除)
// 生产环境建议使用 Redis Scan 或特定的 Tag 清理，这里为了演示简单处理
func clearSingerListCache() {
	// 实际项目中，建议只删第一页或者热点页，或者让其自然过期
	// 这里演示删除默认第一页
	key := fmt.Sprintf("singer:list:%d:%d", 1, 20)
	dao.RedisClient.Del(context.Background(), key)
}
