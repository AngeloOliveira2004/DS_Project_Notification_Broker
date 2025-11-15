package db

import (
	"log"
	"myapp/internal/config"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB wraps the GORM client
type DB struct {
	Client *gorm.DB
}

// NewDB initializes the database connection
func NewDB(cfg *config.Config) *DB {
	var gormDB *gorm.DB
	var err error

	dialector := postgres.Open(cfg.DatabaseURL)

	// Retry loop in case DB is not ready yet
	for i := 0; i < 20; i++ {
		gormDB, err = gorm.Open(dialector, &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			break
		}
		log.Printf("Waiting for DB... attempt %d/20", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	// Auto-migrate tables
	if err := gormDB.AutoMigrate(&Notification{}, &Preferences{}); err != nil {
		log.Fatalf("Failed to migrate DB: %v", err)
	}

	return &DB{Client: gormDB}
}

// SaveNotification inserts a new notification
func (db *DB) SaveNotification(userID string, payload []byte) error {
	notification := Notification{
		UserID:    userID,
		Type:      Email, // default, could parse from payload later
		Payload:   string(payload),
		Seen:      false,
		CreatedAt: time.Now(),
	}
	return db.Client.Create(&notification).Error
}

// GetNotifications returns all notifications for a user
func (db *DB) GetNotifications(userID string) ([]Notification, error) {
	var notifications []Notification
	err := db.Client.Where("user_id = ?", userID).Find(&notifications).Error
	return notifications, err
}

// GetUnseenNotifications returns only unseen notifications
func (db *DB) GetUnseenNotifications(userID string) ([]Notification, error) {
	var notifications []Notification
	err := db.Client.Where("user_id = ? AND seen = false", userID).Find(&notifications).Error
	return notifications, err
}

// MarkNotificationSeen updates a notification as seen
func (db *DB) MarkNotificationSeen(notificationID uint) error {
	return db.Client.Model(&Notification{}).Where("id = ?", notificationID).Update("seen", true).Error
}

// GetPreferences retrieves preferences for a user
func (db *DB) GetPreferences(userID string) (Preferences, error) {
	var prefs Preferences
	err := db.Client.Where("user_id = ?", userID).First(&prefs).Error
	return prefs, err
}

// UpdatePreferences updates preferences for a user
func (db *DB) UpdatePreferences(userID string, prefs Preferences) error {
	return db.Client.Model(&Preferences{}).Where("user_id = ?", userID).Updates(prefs).Error
}
