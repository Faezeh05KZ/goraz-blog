package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	"goraz/config"
	"goraz/db"
	"goraz/handlers"
	"goraz/middleware"
)



type TemplateRenderer struct {
	templates map[string]*template.Template
}

func (r *TemplateRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	tmpl, ok := r.templates[name]
	
	if !ok {
		return fmt.Errorf("قالبی با نام %s پیدا نشد", name)
	}

	return tmpl.ExecuteTemplate(w, "layout", data)
}

func newTemplateRenderer() *TemplateRenderer {

	funcMap := template.FuncMap{

		"truncate":   truncateText,
		"formatDate": formatPersianFriendlyDate,
	}

	pageNames := []string{"home", "login", "register", "create_board", "board_detail"}
	templates := make(map[string]*template.Template)

	for _, page := range pageNames {

		parsed := template.Must(
			template.New("layout.html").Funcs(funcMap).ParseFiles(
				"templates/layout.html",
				"templates/"+page+".html",
			),
		)
		templates[page] = parsed
	}

	return &TemplateRenderer{templates: templates}
}

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		log.Fatalf("نمی‌شه پوشه‌ی آپلود رو ساخت: %v", err)
	}

	conn := db.Connect(cfg.DatabaseURL)
	defer conn.Close()

	middleware.InitSessionStore(cfg.SessionSecret)

	e := echo.New()
	e.Renderer = newTemplateRenderer()

	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())

	e.Use(middleware.LoadCurrentUser(conn))

	e.Static("/static", "static")

	authHandler := handlers.NewAuthHandler(conn)
	boardHandler := handlers.NewBoardHandler(conn, cfg.UploadDir)
	commentHandler := handlers.NewCommentHandler(conn)

	e.GET("/", boardHandler.ShowHomePage)
	e.GET("/weblog/:id", boardHandler.ShowBoardDetail)

	e.GET("/register", authHandler.ShowRegisterPage)
	e.POST("/register", authHandler.HandleRegister)
	e.GET("/login", authHandler.ShowLoginPage)
	e.POST("/login", authHandler.HandleLogin)
	e.POST("/logout", authHandler.HandleLogout)

	e.GET("/weblog/new", boardHandler.ShowCreateBoardPage, middleware.RequireAuth)
	e.POST("/weblog/new", boardHandler.HandleCreateBoard, middleware.RequireAuth)
	e.POST("/weblog/:id/delete", boardHandler.HandleDeleteBoard, middleware.RequireAuth)
	e.POST("/weblog/:id/comments", commentHandler.HandleCreateComment, middleware.RequireAuth)

	log.Printf("سرور گوراز روی پورت %s راه افتاد → http://localhost:%s", cfg.Port, cfg.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
