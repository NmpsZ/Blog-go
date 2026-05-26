package controllers

import (
	"blogapi/database"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func PostComment(c *fiber.Ctx) error {

	userID, ok := c.Locals("user_id").(uint)

	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid token payload",
		})
	}

	commentdata := new(database.Comment)
	db := database.Db

	if err := c.BodyParser(commentdata); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request")
	}

	commentdata.UserID = userID

	result := db.Create(&commentdata)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to create comment")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Comment created successfully",
		"post":    commentdata,
	})

}

func GetCommentbyID(c *fiber.Ctx) error {
	post_id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid comment ID",
		})
	}

	var comment database.Comment
	db := database.Db

	result := db.First(&comment, post_id)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to get comment")
	}

	return c.JSON(comment)
}

func DeleteComment(c *fiber.Ctx) error {
	post_id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid comment ID",
		})
	}

	var comment database.Comment
	db := database.Db

	result := db.Delete(&comment, post_id)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cant Delete Post",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete Comment Success",
	})

}
