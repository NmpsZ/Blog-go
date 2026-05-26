package controllers

import (
	"blogapi/database"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreatePost(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uint)
	db := database.Db

	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid token payload",
		})
	}

	// รับค่าจาก form
	title := c.FormValue("title")
	content := c.FormValue("content")
	status := c.FormValue("status")

	// รับไฟล์รูป
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to read image",
		})
	}

	var imagePath string
	if file != nil {
		imagePath = "uploads/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "_" + file.Filename + ".png"
		if err := c.SaveFile(file, imagePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to save image",
			})
		}
	}

	categorystr := c.FormValue("category")
	fmt.Println("Received category:", categorystr)

	categoryId, err := strconv.ParseUint(categorystr, 10, 64)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid category ID",
		})
	}

	var category database.Category
	if err := db.First(&category, categoryId).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Category not found",
		})
	}

	// สร้างโพสต์
	post := database.Post{
		UserID:     userID,
		Title:      title,
		Content:    content,
		Status:     status,
		ImagePath:  imagePath,
		Categories: []database.Category{category},
	}

	result := db.Create(&post)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to create post")
	}

	var createdPost database.Post
	db.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("ID", "Username", "Email")
	}).Preload("Categories").First(&createdPost, post.ID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Post created successfully",
		"post":    createdPost,
	})
}

func GetPosts(c *fiber.Ctx) error {

	var posts []database.Post
	db := database.Db

	result := db.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("ID", "Username", "Email", "Image_User")
	}).Preload("Categories").Find(&posts)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch posts",
			"error":   result.Error.Error(),
		})
	}

	type CategoryResponse struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}

	type PostResponse struct {
		ID         uint               `json:"id"`
		Title      string             `json:"title"`
		Content    string             `json:"content"`
		Username   string             `json:"username"`
		CreatedAt  string             `json:"created_at"`
		ImagePath  string             `json:"image_path"`
		Image_User string             `json:"image_user"`
		Categories []CategoryResponse `json:"categories"`
	}

	response := make([]PostResponse, 0)

	for _, post := range posts {
		var categories []CategoryResponse
		for _, cat := range post.Categories {
			categories = append(categories, CategoryResponse{
				ID:   cat.ID,
				Name: cat.Name,
			})
		}

		response = append(response, PostResponse{
			ID:         post.ID,
			Title:      post.Title,
			Content:    post.Content,
			Username:   post.User.Username,
			CreatedAt:  post.CreatedAt.Format("Jan 02 2006"),
			ImagePath:  post.ImagePath,
			Image_User: post.User.Image_User,
			Categories: categories,
		})
	}

	return c.JSON(response)
}

func GetPostByID(c *fiber.Ctx) error {
	postID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	db := database.Db
	var post database.Post

	result := db.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("ID", "Username", "Email")
	}).First(&post, postID)

	// result := db.Preload("User").First(&post, postID)

	if result.Error != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Post not found",
		})
	}

	type PostResponse struct {
		ID        uint   `json:"id"`
		Title     string `json:"title"`
		Content   string `json:"content"`
		Username  string `json:"username"`
		CreatedAt string `json:"created_at"`
		Status    string `json:"status"`
		ImagePath string `json:"image_path"`
	}

	response := PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		Username:  post.User.Username,
		CreatedAt: post.CreatedAt.Format("Jan 02 2006"),
		Status:    post.Status,
		ImagePath: post.ImagePath,
	}

	return c.JSON(response)
}

func GetPostUserbyID(c *fiber.Ctx) error {
	userID, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	db := database.Db
	var posts []database.Post

	result := db.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("ID", "Username", "Email")
	}).Where("user_id = ?", userID).Find(&posts)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to find post")
	}

	type PostResponse struct {
		ID        uint   `json:"id"`
		Title     string `json:"title"`
		Content   string `json:"content"`
		Username  string `json:"username"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		ImagePath string `json:"image_path"`
	}

	response := make([]PostResponse, 0)

	for _, post := range posts {
		response = append(response, PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			Username:  post.User.Username,
			Status:    post.Status,
			CreatedAt: post.CreatedAt.Format("Jan 02 2006"),
			ImagePath: post.ImagePath,
		})
	}

	return c.JSON(response)
}

func GetPostRandom(c *fiber.Ctx) error {
	var posts []database.Post
	db := database.Db

	// Preload User และสุ่ม 3 โพสต์
	result := db.Preload("User").Order("RANDOM()").Limit(3).Preload("Categories").Find(&posts)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch random posts",
		})
	}

	type CategoryResponse struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}

	type PostResponse struct {
		ID         uint               `json:"id"`
		Title      string             `json:"title"`
		Content    string             `json:"content"`
		Username   string             `json:"username"`
		CreatedAt  string             `json:"created_at"`
		ImagePath  string             `json:"image_path"`
		Image_User string             `json:"image_user"`
		Categories []CategoryResponse `json:"categories"`
	}

	response := make([]PostResponse, 0)

	for _, post := range posts {
		var categories []CategoryResponse
		for _, cat := range post.Categories {
			categories = append(categories, CategoryResponse{
				ID:   cat.ID,
				Name: cat.Name,
			})
		}

		response = append(response, PostResponse{
			ID:         post.ID,
			Title:      post.Title,
			Content:    post.Content,
			Username:   post.User.Username,
			CreatedAt:  post.CreatedAt.Format("Jan 02 2006"),
			ImagePath:  post.ImagePath,
			Image_User: post.User.Image_User,
			Categories: categories,
		})
	}

	return c.JSON(response)
}

func UpdatePost(c *fiber.Ctx) error {
	postID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":    "Invalid request",
			"isUpdate": false,
		})
	}

	db := database.Db
	var post database.Post

	if err := db.First(&post, postID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":    "Post not found to update",
			"isUpdate": false,
		})
	}

	title := c.FormValue("title")
	content := c.FormValue("content")
	file, err := c.FormFile("image")
	status := c.FormValue("status")

	var image_path string

	if file != nil && err == nil {
		image_path = "uploads/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "_" + file.Filename
		if err := c.SaveFile(file, image_path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":    "Failed to save image",
				"isUpdate": false,
			})
		}
	}

	updateData := map[string]interface{}{}

	if title != "" {
		updateData["title"] = title
	}
	if content != "" {
		updateData["content"] = content
	}
	if status != "" {
		updateData["status"] = status
	}
	if image_path != "" {
		updateData["image_path"] = image_path
	}

	// if err := c.BodyParser(&updateData); err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	// 		"error": "Data is required",
	// 	})
	// }

	if err := db.Model(&post).Updates(updateData).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":    "Post can't update",
			"isUpdate": false,
		})
	}

	var updatedPost database.Post
	if err := db.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("ID", "Username", "Email")
	}).First(&updatedPost, post.ID).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":    "Post download don't success",
			"isUpdate": false,
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":     "Update Success",
		"updatedPost": updatedPost,
		"isUpdate":    true,
	})
}

func DeletePost(c *fiber.Ctx) error {
	postID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	db := database.Db
	var post database.Post

	if err := db.First(&post, postID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Post not found",
		})
	}

	if err := db.Delete(&post).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cant Delete Post",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete Success",
	})
}

func SortPost(c *fiber.Ctx) error {
	sort := c.Query("sort")
	db := database.Db

	var posts []database.Post
	var orderBy string
	switch sort {
	case "newest":
		orderBy = "created_at DESC"
	case "oldest":
		orderBy = "created_at ASC"
	case "title":
		orderBy = "title ASC"
	default:
		orderBy = "created_at DESC"
	}

	err := db.
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("ID", "Username", "Email", "Image_User")
		}).
		Preload("Categories").
		Order(orderBy).
		Find(&posts).Error

	// if err := db.Order(orderBy).Find(&posts).Error; err != nil {
	// 	return c.Status(500).JSON(fiber.Map{
	// 		"error": "Failed to fetch posts",
	// 	})
	// }

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch posts",
		})
	}

	type CategoryResponse struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}

	type PostResponse struct {
		ID         uint               `json:"id"`
		Title      string             `json:"title"`
		Content    string             `json:"content"`
		Username   string             `json:"username"`
		CreatedAt  string             `json:"created_at"`
		ImagePath  string             `json:"image_path"`
		Image_User string             `json:"image_user"`
		Categories []CategoryResponse `json:"categories"`
	}

	response := make([]PostResponse, 0)

	for _, post := range posts {
		var categories []CategoryResponse
		for _, cat := range post.Categories {
			categories = append(categories, CategoryResponse{
				ID:   cat.ID,
				Name: cat.Name,
			})
		}

		response = append(response, PostResponse{
			ID:         post.ID,
			Title:      post.Title,
			Content:    post.Content,
			Username:   post.User.Username,
			CreatedAt:  post.CreatedAt.Format("Jan 02 2006"),
			ImagePath:  post.ImagePath,
			Image_User: post.User.Image_User,
			Categories: categories,
		})
	}

	return c.JSON(response)

}
