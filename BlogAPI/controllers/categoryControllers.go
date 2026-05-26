package controllers

import (
	"blogapi/database"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func PostCategory(c *fiber.Ctx) error {
	categoryData := new(database.Category)

	if err := c.BodyParser(categoryData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	db := database.Db

	result := db.Create(&categoryData)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create category",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":  "Category created successfully",
		"Category": categoryData,
	})

}

func GetCategory(c *fiber.Ctx) error {

	var category []database.Category
	db := database.Db

	result := db.Find(&category)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch category",
			"error":   result.Error.Error(),
		})
	}

	return c.JSON(category)

}

func GetCategoryfilter(c *fiber.Ctx) error {
	categoryId, err := strconv.Atoi(c.Params("categoryId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid category ID",
		})
	}

	db := database.Db
	var posts []database.Post

	// Join post_categories เพื่อ filter ตาม category
	err = db.
		Joins("JOIN post_categories ON post_categories.post_id = posts.id").
		Where("post_categories.category_id = ?", categoryId).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("ID", "Username", "Email", "Image_User")
		}).
		Preload("Categories").
		Find(&posts).Error

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get posts",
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
