package src

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Waf struct {
}

func (w *Waf) RequestIdMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		RequestId := c.GetHeader("X-Request-Id")

		if RequestId == "" {
			RequestId = uuid.New().String()
		}
		c.Set("request_id", RequestId)
		c.Header("X-Request-Id", RequestId)
		c.Next()
	}
}

func (w *Waf) SlogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		requestId, _ := c.Get("request_id")
		logger.Info("request",
			slog.String("request_id", requestId.(string)),
			slog.String("method", c.Request.Method),
			slog.String("ip", c.ClientIP()),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
		)

	}
}

func (w *Waf) Run(port string) {
	gin.DisableConsoleColor()
	router := gin.New()

	logFile, _ := os.Create("gin.log")

	logger := slog.New(slog.NewJSONHandler(logFile, nil))

	router.Use(w.RequestIdMiddleware())
	router.Use(w.SlogMiddleware(logger))
	router.Use(gin.Recovery())
	router.Use(gin.BasicAuth(gin.Accounts{
		"admin": "pwd2027",
	}))

	router.GET("/", func(ctx *gin.Context) {

		user := ctx.MustGet(gin.AuthUserKey).(string)

		ctx.String(http.StatusOK, user)
	})

	router.Run(port)
}
