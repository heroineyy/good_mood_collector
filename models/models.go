package models

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// HappyItem 美好事物模型
type HappyItem struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"not null"`       // 标题
	Description string    `json:"description"`                // 描述
	ImageURL    string    `json:"image_url"`                  // 图片URL
	Category    string    `json:"category"`                   // 分类（如：小蛋糕、小熊、风景等）
	Tags        string    `json:"tags"`                       // 标签（逗号分隔）
	MoodPoints  int       `json:"mood_points" gorm:"default:0"` // 心情值
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Reward 奖励记录
type Reward struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ItemID      uint      `json:"item_id"`                    // 关联的美好事物ID
	Points      int       `json:"points"`                     // 获得的积分
	RewardType  string    `json:"reward_type"`                // 奖励类型（如：添加、点赞、分享等）
	Description string    `json:"description"`                 // 奖励描述
	CreatedAt   time.Time `json:"created_at"`
}

// UserStats 用户统计
type UserStats struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	TotalItems      int       `json:"total_items" gorm:"default:0"`      // 总收集数
	TotalPoints     int       `json:"total_points" gorm:"default:0"`    // 总积分
	StreakDays      int       `json:"streak_days" gorm:"default:0"`     // 连续天数
	LastActiveDate  time.Time `json:"last_active_date"`                 // 最后活跃日期
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Badge 勋章成就
type Badge struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null"`              // 勋章名称
	Description string    `json:"description"`                        // 勋章描述
	Icon        string    `json:"icon"`                               // 勋章图标（emoji）
	PointsRequired int    `json:"points_required"`                    // 所需积分
	Unlocked    bool      `json:"unlocked" gorm:"default:false"`      // 是否已解锁
	UnlockedAt  *time.Time `json:"unlocked_at"`                       // 解锁时间
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Wish 愿望清单
type Wish struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Content     string    `json:"content" gorm:"not null"`            // 愿望内容
	Type        string    `json:"type" gorm:"default:'pending'"`     // 状态：pending(待实现), revealed(已弹出), completed(已完成)
	RevealedAt  *time.Time `json:"revealed_at"`                       // 弹出时间
	CompletedAt *time.Time `json:"completed_at"`                      // 完成时间
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CheckIn 打卡记录
type CheckIn struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Date      time.Time `json:"date" gorm:"uniqueIndex:idx_date"`      // 打卡日期（只存储日期部分）
	Count     int       `json:"count" gorm:"default:1"`               // 当天打卡次数
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InitDB 初始化数据库
func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("good_mood.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	err = db.AutoMigrate(&HappyItem{}, &Reward{}, &UserStats{}, &Badge{}, &Wish{}, &CheckIn{})
	if err != nil {
		return nil, err
	}

	// 初始化勋章（如果不存在）
	badges := []Badge{
		{Name: "初出茅庐", Description: "获得10积分", Icon: "🌱", PointsRequired: 10},
		{Name: "小有成就", Description: "获得50积分", Icon: "⭐", PointsRequired: 50},
		{Name: "渐入佳境", Description: "获得100积分", Icon: "🌟", PointsRequired: 100},
		{Name: "成就斐然", Description: "获得200积分", Icon: "💫", PointsRequired: 200},
		{Name: "大师级", Description: "获得500积分", Icon: "🏆", PointsRequired: 500},
		{Name: "传奇", Description: "获得1000积分", Icon: "👑", PointsRequired: 1000},
	}
	
	for _, badge := range badges {
		var existing Badge
		result := db.Where("points_required = ?", badge.PointsRequired).First(&existing)
		if result.Error != nil {
			db.Create(&badge)
		}
	}

	// 初始化用户统计
	var stats UserStats
	result := db.FirstOrCreate(&stats, UserStats{ID: 1})
	if result.Error != nil {
		return nil, result.Error
	}
	
	// 如果是新创建的，设置初始值
	if result.RowsAffected > 0 {
		stats.LastActiveDate = time.Now()
		db.Save(&stats)
	}

	return db, nil
}

