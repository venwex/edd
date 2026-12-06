package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New() // Intentionally no Logger or default Recovery (which can dump requests).
	_ = r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		defer func() {
			if recover() != nil {
				c.AbortWithStatusJSON(500, gin.H{"error": "internal_error"})
			}
		}()
		c.Next()
	})
	r.GET("/api/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "version": "1.0"}) })
	r.POST("/api/check", func(c *gin.Context) {
		if strings.Split(c.GetHeader("Content-Type"), ";")[0] != "application/json" {
			c.JSON(415, gin.H{"error": "json_required"})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
		defer c.Request.Body.Close()
		var body struct {
			URL     string `json:"url"`
			Consent bool   `json:"consent"`
		}
		d := json.NewDecoder(c.Request.Body)
		d.DisallowUnknownFields()
		if d.Decode(&body) != nil {
			c.JSON(400, gin.H{"error": "invalid_request"})
			return
		}
		if d.Decode(&struct{}{}) != io.EOF {
			c.JSON(400, gin.H{"error": "invalid_request"})
			return
		}
		if !body.Consent {
			c.JSON(400, gin.H{"error": "consent_required"})
			return
		}
		result, err := Analyze(body.URL)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid_url"})
			return
		}
		c.JSON(200, result)
	})
	return r
}

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	s := &http.Server{Addr: addr, Handler: Router(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(shutdown)
	}()
	// Startup diagnostics contain only the configured listener, never request data.
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		_, _ = fmt.Fprintln(os.Stderr, "ScamShield could not start:", err)
		os.Exit(1)
	}
}
