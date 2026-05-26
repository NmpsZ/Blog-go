package database

import (
	"fmt"

	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 🧑 User
type User struct {
	gorm.Model
	Username   string `gorm:"unique;not null" json:"username"`
	Email      string `gorm:"unique;not null" json:"email"`
	Password   string `gorm:"not null" json:"password,omitempty"` // ซ่อนไม่ให้ส่ง response
	Image_User string `json:"image_user"`

	Posts    []Post    `json:"posts,omitempty"`
	Comments []Comment `json:"comments,omitempty"`
}

// 📝 Post
type Post struct {
	gorm.Model
	UserID    uint   `json:"user_id"`
	Title     string `gorm:"not null" json:"title"`
	Content   string `gorm:"type:text" json:"content"`
	Status    string `gorm:"default:'draft'" json:"status"`
	ImagePath string `json:"image_path"`

	User       User       `json:"user,omitempty"`
	Comments   []Comment  `json:"comments,omitempty"`
	Categories []Category `gorm:"many2many:post_categories" json:"categories,omitempty"`
}

// 💬 Comment
type Comment struct {
	gorm.Model
	UserID  uint   `json:"user_id"`
	PostID  uint   `json:"post_id"`
	Content string `gorm:"type:text;not null" json:"content"`

	User User `json:"user,omitempty"`
	Post Post `json:"post,omitempty"`
}

// 🏷️ Category
type Category struct {
	gorm.Model
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `json:"description"`

	Posts []Post `gorm:"many2many:post_categories" json:"posts,omitempty"`
}

var Db *gorm.DB

func Connectdatabase() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	if sslmode == "" {
		sslmode = "disable"
	}

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=%s",
		host, port, user, password, database, sslmode)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL threshold เวลาที่ใช้ query
			LogLevel:      logger.Info, // Log level เลเวล log คำอะิบาย log ต่างๆ
			Colorful:      true,        // Enable color
		},
	)
	var err error

	Db, err = gorm.Open(postgres.Open(psqlInfo), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		panic("failed connect database")
	}

	Db.AutoMigrate(&User{}, &Post{}, &Comment{}, &Category{})
}
