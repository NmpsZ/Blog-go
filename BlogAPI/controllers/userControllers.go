package controllers

import (
	"blogapi/database"
	"strconv"

	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

func PostRegister(c *fiber.Ctx) error {
	db := database.Db

	type UserInput struct {
		Username        string `json:"username"`
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmpassword"`
	}

	var input UserInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Invalid request",
		})
	}

	if input.Username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Username is required",
		})
	}

	if input.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Email is required",
		})
	}

	if len(input.Password) < 6 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Password must be at least 6 characters",
		})
	}

	if input.ConfirmPassword != input.Password {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Passwords do not match",
		})
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Failed to hash password",
		})
	}

	user := database.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashPassword),
	}

	result := db.Create(&user)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"isRegister": false,
			"message":    "Failed to create user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"isRegister": true,
		"message":    "register success",
	})
}

func PostLogin(c *fiber.Ctx) error {
	db := database.Db

	type UserInput struct {
		Email    string `json:"email"`
		Password string `่json:"password"`
	}

	var input UserInput

	var user database.User

	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isLogin": false,
			"message": "Invalid request",
		})
	}

	if input.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isLogin": false,
			"message": "Email is required",
		})
	}

	if input.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"isLogin": false,
			"message": "Password is required",
		})

	}

	result := db.Where("email = ?", input.Email).First(&user)

	if result.Error != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"isLogin": false,
			"message": "Invalid email or password",
		})
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"isLogin": false,
			"message": "Invalid email or password",
		})
	}

	// สร้าง token

	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["user_id"] = user.ID
	claims["username"] = user.Username
	claims["exp"] = time.Now().Add(time.Hour * 72).Unix()

	t, err := token.SignedString([]byte(os.Getenv("SECRETKEY")))

	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	c.Cookie(&fiber.Cookie{
		Name:    "token",
		Value:   t,
		Expires: time.Now().Add(time.Hour * 72),
		// HTTPOnly: true,
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "login success",
		"user":    user.Email,
		"token":   t,
		"isLogin": true,
	})

}

func GetProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uint)
	var user database.User
	db := database.Db

	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid token payload",
		})
	}

	result := db.First(&user, userID)

	if result.Error != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "User not found",
		})
	}

	type ProfileResponse struct {
		Username   string `json:"username"`
		Email      string `json:"email"`
		Image_User string `json:"image_user"`
	}

	profileResponse := ProfileResponse{
		Username:   user.Username,
		Email:      user.Email,
		Image_User: user.Image_User,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": profileResponse,
	})

}

func PostLogout(c *fiber.Ctx) error {

	token := c.Cookies("token")
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "No token found",
		})
	}

	c.ClearCookie("token")
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Clear cookie success",
	})

}

func EditProfile(c *fiber.Ctx) error {
	userID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	db := database.Db
	var user database.User

	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found to update",
		})
	}

	username := c.FormValue("username")
	email := c.FormValue("email")

	file, err := c.FormFile("image")
	var imageUser string

	if file != nil && err == nil {
		imageUser = "uploads_user_img/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "_" + file.Filename
		if err := c.SaveFile(file, imageUser); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to save image",
			})
		}
	}

	updateData := map[string]interface{}{}

	if username != "" {
		updateData["username"] = username
	}
	if email != "" {
		updateData["email"] = email
	}
	if imageUser != "" {
		updateData["image_user"] = imageUser
	}

	if err := db.Model(&user).Updates(updateData).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "User updated successfully",
	})
}
