package handlers

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"good_mood_collector/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var db *gorm.DB

// InitHandlers 初始化handlers
func InitHandlers(database *gorm.DB) {
	db = database
}

// recordCheckIn 记录打卡
func recordCheckIn(checkTime time.Time) {
	// 只取日期部分
	dateOnly := time.Date(checkTime.Year(), checkTime.Month(), checkTime.Day(), 0, 0, 0, 0, checkTime.Location())
	
	var checkIn models.CheckIn
	result := db.Where("date = ?", dateOnly).First(&checkIn)
	
	if result.Error != nil {
		// 不存在，创建新记录
		checkIn = models.CheckIn{
			Date:  dateOnly,
			Count: 1,
		}
		db.Create(&checkIn)
	} else {
		// 存在，增加计数
		checkIn.Count++
		db.Save(&checkIn)
	}
}

// checkAndUnlockBadges 检查并解锁勋章，返回新解锁的勋章和弹出的愿望
func checkAndUnlockBadges(totalPoints int) ([]models.Badge, *models.Wish) {
	var unlockedBadges []models.Badge
	var revealedWish *models.Wish

	// 查找所有未解锁且达到积分要求的勋章
	var badges []models.Badge
	db.Where("unlocked = ? AND points_required <= ?", false, totalPoints).Find(&badges)

	now := time.Now()
	for _, badge := range badges {
		badge.Unlocked = true
		badge.UnlockedAt = &now
		db.Save(&badge)
		unlockedBadges = append(unlockedBadges, badge)
	}

	// 如果有新解锁的勋章，随机弹出一个待实现的愿望
	if len(unlockedBadges) > 0 {
		var pendingWishes []models.Wish
		db.Where("type = ?", "pending").Find(&pendingWishes)

		if len(pendingWishes) > 0 {
			// 随机选择一个愿望
			rand.Seed(time.Now().UnixNano())
			selectedIndex := rand.Intn(len(pendingWishes))
			selectedWish := pendingWishes[selectedIndex]

			// 将愿望状态改为已弹出
			selectedWish.Type = "revealed"
			selectedWish.RevealedAt = &now
			db.Save(&selectedWish)

			revealedWish = &selectedWish
		}
	}

	return unlockedBadges, revealedWish
}

// AddHappyItem 添加美好事物
func AddHappyItem(c *gin.Context) {
	var item models.HappyItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建记录
	if err := db.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 奖励机制：添加新事物获得积分
	points := 10
	reward := models.Reward{
		ItemID:      item.ID,
		Points:      points,
		RewardType:  "add_item",
		Description: "添加了新的美好事物！",
	}
	db.Create(&reward)

	// 更新用户统计
	var stats models.UserStats
	db.First(&stats, 1)
	stats.TotalItems++
	stats.TotalPoints += points
	
	// 检查连续天数
	now := time.Now()
	lastDate := stats.LastActiveDate
	
	// 格式化日期为 YYYY-MM-DD 进行比较
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	lastDateOnly := time.Date(lastDate.Year(), lastDate.Month(), lastDate.Day(), 0, 0, 0, 0, lastDate.Location())
	
	if nowDate.Equal(lastDateOnly) {
		// 同一天，不增加连续天数
	} else if nowDate.Sub(lastDateOnly) == 24*time.Hour {
		// 连续的一天
		stats.StreakDays++
	} else {
		// 不连续，重置为1
		stats.StreakDays = 1
	}
	
	stats.LastActiveDate = now
	db.Save(&stats)

	// 记录打卡
	recordCheckIn(now)

	// 检查并解锁勋章
	unlockedBadges, revealedWish := checkAndUnlockBadges(stats.TotalPoints)

	c.JSON(http.StatusOK, gin.H{
		"message":        "添加成功！",
		"item":           item,
		"reward":         reward,
		"stats":          stats,
		"unlocked_badges": unlockedBadges,
		"revealed_wish":   revealedWish,
	})
}

// GetHappyItems 获取所有美好事物
func GetHappyItems(c *gin.Context) {
	var items []models.HappyItem
	category := c.Query("category")
	
	query := db.Order("created_at DESC")
	if category != "" {
		query = query.Where("category = ?", category)
	}
	
	if err := query.Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

// GetHappyItem 获取单个美好事物
func GetHappyItem(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.HappyItem
	
	if err := db.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// DeleteHappyItem 删除美好事物
func DeleteHappyItem(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	
	if err := db.Delete(&models.HappyItem{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 更新统计
	var stats models.UserStats
	db.First(&stats, 1)
	if stats.TotalItems > 0 {
		stats.TotalItems--
	}
	db.Save(&stats)

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// LikeItem 点赞美好事物（增加心情值）
func LikeItem(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.HappyItem
	
	if err := db.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}

	// 增加心情值
	item.MoodPoints += 5
	db.Save(&item)

	// 奖励
	points := 2
	reward := models.Reward{
		ItemID:      item.ID,
		Points:      points,
		RewardType:  "like",
		Description: "点赞了美好事物！",
	}
	db.Create(&reward)

	// 更新统计
	var stats models.UserStats
	db.First(&stats, 1)
	stats.TotalPoints += points
	db.Save(&stats)

	// 检查并解锁勋章
	unlockedBadges, revealedWish := checkAndUnlockBadges(stats.TotalPoints)

	c.JSON(http.StatusOK, gin.H{
		"message":         "点赞成功！",
		"item":            item,
		"reward":          reward,
		"unlocked_badges": unlockedBadges,
		"revealed_wish":   revealedWish,
	})
}

// GetStats 获取用户统计
func GetStats(c *gin.Context) {
	var stats models.UserStats
	if err := db.First(&stats, 1).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetRewards 获取奖励记录
func GetRewards(c *gin.Context) {
	var rewards []models.Reward
	limit := c.DefaultQuery("limit", "20")
	limitInt, _ := strconv.Atoi(limit)
	
	if err := db.Order("created_at DESC").Limit(limitInt).Find(&rewards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rewards": rewards})
}

// GetCategories 获取所有分类
func GetCategories(c *gin.Context) {
	var categories []string
	db.Model(&models.HappyItem{}).Distinct("category").Pluck("category", &categories)
	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

// UploadImage 上传图片
func UploadImage(c *gin.Context) {
	// 获取上传的文件
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到图片文件"})
		return
	}

	// 检查文件大小（限制为10MB）
	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片大小不能超过10MB"})
		return
	}

	// 检查文件类型
	ext := filepath.Ext(file.Filename)
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	isAllowed := false
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			isAllowed = true
			break
		}
	}
	if !isAllowed {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的图片格式，仅支持 jpg, jpeg, png, gif, webp"})
		return
	}

	// 创建uploads目录（如果不存在）
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建上传目录失败"})
		return
	}

	// 生成唯一文件名
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%d_%s", timestamp, file.Filename)
	fullPath := filepath.Join(uploadDir, filename)

	// 先保存到临时文件以验证
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法打开文件"})
		return
	}
	defer src.Close()

	// 验证图片是否有效
	_, format, err := image.DecodeConfig(src)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图片文件，请上传有效的图片格式"})
		return
	}

	// 检查格式是否支持
	supportedFormats := []string{"jpeg", "jpg", "png", "gif"}
	isSupported := false
	for _, f := range supportedFormats {
		if format == f {
			isSupported = true
			break
		}
	}
	if !isSupported {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的图片格式: " + format})
		return
	}

	// 重新打开文件以保存
	src.Close()
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败: " + err.Error()})
		return
	}

	// 返回文件URL
	imageURL := fmt.Sprintf("/uploads/%s", filename)
	c.JSON(http.StatusOK, gin.H{"url": imageURL})
}

// GetBadges 获取所有勋章
func GetBadges(c *gin.Context) {
	var badges []models.Badge
	if err := db.Order("points_required ASC").Find(&badges).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"badges": badges})
}

// AddWish 添加愿望
func AddWish(c *gin.Context) {
	var wish models.Wish
	if err := c.ShouldBindJSON(&wish); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if wish.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "愿望内容不能为空"})
		return
	}

	wish.Type = "pending"
	if err := db.Create(&wish).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "添加愿望成功！",
		"wish":    wish,
	})
}

// GetWishes 获取愿望列表
func GetWishes(c *gin.Context) {
	var wishes []models.Wish
	wishType := c.DefaultQuery("type", "all") // all, pending, revealed, completed

	query := db.Order("created_at DESC")
	if wishType != "all" {
		query = query.Where("type = ?", wishType)
	}

	if err := query.Find(&wishes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"wishes": wishes})
}

// DeleteWish 删除愿望
func DeleteWish(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := db.Delete(&models.Wish{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// CompleteWish 完成愿望
func CompleteWish(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var wish models.Wish

	if err := db.First(&wish, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}

	now := time.Now()
	wish.Type = "completed"
	wish.CompletedAt = &now
	db.Save(&wish)

	c.JSON(http.StatusOK, gin.H{
		"message": "愿望已完成！",
		"wish":    wish,
	})
}

// GetCheckIns 获取打卡数据（用于热力图）
func GetCheckIns(c *gin.Context) {
	// 获取最近一年的打卡数据
	oneYearAgo := time.Now().AddDate(-1, 0, 0)
	
	var checkIns []models.CheckIn
	if err := db.Where("date >= ?", oneYearAgo).Order("date ASC").Find(&checkIns).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为日期字符串和次数的映射
	checkInMap := make(map[string]int)
	for _, checkIn := range checkIns {
		dateStr := checkIn.Date.Format("2006-01-02")
		checkInMap[dateStr] = checkIn.Count
	}

	c.JSON(http.StatusOK, gin.H{"check_ins": checkInMap})
}

