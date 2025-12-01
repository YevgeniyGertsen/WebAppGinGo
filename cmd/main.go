package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("Новый запрос:", c.Request.Method, c.Request.URL.Path)
		c.Next() // Передаем управление следующему обработчику
	}
}

type ContactForm struct {
	Name    string `form:"name"`
	Email   string `form:"email"`
	Message string `form:"message"`
}

func GetDataD(c *gin.Context) {
	var b ContactForm
	c.Bind(&b)
	c.JSON(200, gin.H{
		"name":    b.Name,
		"email":   b.Email,
		"message": b.Message,
	})
}

func main() {

	// Создаём роутер Gin с дефолтным middleware (логгирование и recovery)
	r := gin.Default()

	// Подключаем middleware
	//Теперь перед обработкой каждого запроса в консоли будет выводиться информация о методе и пути запроса.
	r.Use(LoggerMiddleware())

	r.GET("/getb", GetDataD)

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Главная страница")
	})

	// Определяем простой GET‑эндпоинт
	r.GET("/ping", func(c *gin.Context) {
		// Возвращаем JSON‑ответ
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	r.GET("/user/:name/:age", func(c *gin.Context) {
		name := c.Param("name") // Получаем параметр name из URL
		c.String(http.StatusOK, "Привет, %s!", name)
	})

	r.GET("/search", func(c *gin.Context) {
		// Получаем параметр или ставим значение по умолчанию
		name := c.DefaultQuery("query", "ничего не найдено")
		age := c.DefaultQuery("age", "")

		c.String(http.StatusOK, "Результаты поиска для: %s (%s)", name, age)
	})

	r.POST("/user", func(c *gin.Context) {
		var user User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Пользователь получен",
			"user":    user,
		})
	})

	// Запускаем сервер на порту 8080 (по умолчанию)
	// Сервер слушает на 0.0.0.0:8080 (для Windows — localhost:8080)
	r.Run()
}
