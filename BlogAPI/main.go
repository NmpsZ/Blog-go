package main

import (
	"blogapi/controllers"
	"blogapi/database"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	app := fiber.New(fiber.Config{
		ReadBufferSize: 16384, // 16KB, default 4KB
	})
	godotenv.Load()
	PORT := os.Getenv("PORT")

	app.Static("uploads", "./uploads")
	app.Static("uploads_user_img", "./uploads_user_img")

	// เปิดใช้งาน CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173, http://127.0.0.1:5173", // Vue localhost
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	database.Connectdatabase()

	// 🔒 Auth Routes
	app.Post("/auth/signup", controllers.PostRegister)
	app.Post("/auth/login", controllers.PostLogin)
	app.Post("/logout", controllers.PostLogout)

	// 👤 User Profile
	app.Get("/users/profile", controllers.JwtMiddleware, controllers.GetProfile)
	app.Put("/users/profile/:id", controllers.JwtMiddleware, controllers.EditProfile)

	// 📚 Posts (จัดเรียง route ก่อน :id)
	app.Get("/posts/sorted", controllers.SortPost) // 🟢 before :id
	app.Get("/posts", controllers.GetPosts)
	app.Get("/post/rand", controllers.GetPostRandom)
	app.Get("/posts/user/:id", controllers.JwtMiddleware, controllers.GetPostUserbyID)
	app.Get("/posts/:id", controllers.JwtMiddleware, controllers.GetPostByID)

	app.Post("/posts", controllers.JwtMiddleware, controllers.CreatePost)
	app.Put("/posts/:id", controllers.JwtMiddleware, controllers.UpdatePost)
	app.Delete("/posts/:id", controllers.JwtMiddleware, controllers.DeletePost)

	// 💬 Comments
	app.Get("/comment/:id", controllers.JwtMiddleware, controllers.GetCommentbyID)
	app.Post("/comment", controllers.JwtMiddleware, controllers.PostComment)
	app.Delete("/comment/:id", controllers.JwtMiddleware, controllers.DeleteComment)

	// 🏷️ Categories
	app.Get("/category", controllers.GetCategory)
	app.Get("/category/:categoryId", controllers.GetCategoryfilter)
	app.Post("/category", controllers.JwtMiddleware, controllers.PostCategory)

	app.Listen(":" + PORT)

}
