package controllers

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func JwtMiddleware(c *fiber.Ctx) error {
	// ดึง cookie
	tokenString := c.Cookies("token")

	if tokenString == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}

	// แปลง token string เป็น token object
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// ตรวจสอบว่า signing method ถูกต้อง
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.ErrUnauthorized
		}
		return []byte(os.Getenv("SECRETKEY")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}

	// ตรวจสอบ expiration
	claims := token.Claims.(jwt.MapClaims)
	exp := int64(claims["exp"].(float64))
	if time.Now().Unix() > exp {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "token expired",
		})
	}

	// ✅ เก็บ user_id ไว้ใน context
	userID := uint(claims["user_id"].(float64))
	c.Locals("user_id", userID)

	// ส่งต่อไปยัง handler ถัดไป
	return c.Next()
}
