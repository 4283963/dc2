package main

import (
	"log"
	"os"

	"github.com/dc2/rider-gateway/internal/handler"
	"github.com/dc2/rider-gateway/internal/store"
	"github.com/dc2/rider-gateway/internal/ws"
	"github.com/gin-gonic/gin"
)

func main() {
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	poolSize := 20
	listenAddr := envOrDefault("LISTEN_ADDR", ":8080")

	rdb := store.NewRedisStore(redisAddr, poolSize)
	if err := rdb.Ping(nil); err != nil {
		log.Fatalf("redis connect failed: %v", err)
	}
	log.Println("redis connected")

	hub := ws.NewHub()
	locHandler := handler.NewLocationHandler(rdb, hub)

	r := gin.Default()
	r.Use(corsMiddleware())

	api := r.Group("/api/v1")
	{
		rider := api.Group("/rider")
		{
			rider.POST("/location", locHandler.ReportLocation)
			rider.GET("/ws", locHandler.WebSocketHandler)
			rider.POST("/opportunities/accept", locHandler.AcceptOpportunity)
			rider.POST("/opportunities/reject", locHandler.RejectOpportunity)
		}

		api.POST("/orders/assign", locHandler.AssignOrders)
		api.POST("/orders/seed", locHandler.SeedOrder)
		api.POST("/opportunities/check", locHandler.CheckOpportunity)
		api.GET("/health", locHandler.HealthCheck)
	}

	log.Printf("rider-gateway listening on %s", listenAddr)
	if err := r.Run(listenAddr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
