package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/dc2/rider-gateway/internal/model"
	"github.com/dc2/rider-gateway/internal/service"
	"github.com/dc2/rider-gateway/internal/store"
	"github.com/dc2/rider-gateway/internal/ws"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type LocationHandler struct {
	store *store.RedisStore
	hub   *ws.Hub
}

func NewLocationHandler(s *store.RedisStore, hub *ws.Hub) *LocationHandler {
	return &LocationHandler{store: s, hub: hub}
}

func (h *LocationHandler) ReportLocation(c *gin.Context) {
	var req model.LocationReport
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	if err := h.store.UpdateRiderLocation(ctx, req.RiderID, req.Lng, req.Lat); err != nil {
		log.Printf("redis geoadd error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "location update failed"})
		return
	}

	orderIDs, err := h.store.GetRiderOrders(ctx, req.RiderID)
	if err != nil {
		log.Printf("get rider orders error: %v", err)
		c.JSON(http.StatusOK, gin.H{"status": "location_saved", "route": nil})
		return
	}

	if len(orderIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"status": "location_saved", "route": nil})
		return
	}

	orders := make([]model.DeliveryOrder, 0, len(orderIDs))
	for _, oid := range orderIDs {
		info, err := h.store.GetOrderInfo(ctx, oid)
		if err != nil {
			log.Printf("get order %s info error: %v", oid, err)
			continue
		}
		if len(info) == 0 {
			continue
		}
		mLng, _ := strconv.ParseFloat(info["merchant_lng"], 64)
		mLat, _ := strconv.ParseFloat(info["merchant_lat"], 64)
		cLng, _ := strconv.ParseFloat(info["customer_lng"], 64)
		cLat, _ := strconv.ParseFloat(info["customer_lat"], 64)
		orders = append(orders, model.DeliveryOrder{
			OrderID:      oid,
			MerchantLng:  mLng,
			MerchantLat:  mLat,
			MerchantName: info["merchant_name"],
			CustomerLng:  cLng,
			CustomerLat:  cLat,
			CustomerName: info["customer_name"],
		})
	}

	route := service.OptimizeRoute(req.Lng, req.Lat, orders)

	h.hub.PushRoute(req.RiderID, route)

	c.JSON(http.StatusOK, gin.H{
		"status": "location_saved",
		"route":  route,
	})
}

func (h *LocationHandler) WebSocketHandler(c *gin.Context) {
	riderID := c.Query("rider_id")
	if riderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rider_id required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	client := ws.NewClient(h.hub, conn, riderID)
	h.hub.Register(riderID, client)

	go client.WritePump()
	go client.ReadPump()
}

func (h *LocationHandler) AssignOrders(c *gin.Context) {
	var req struct {
		RiderID  string   `json:"rider_id" binding:"required"`
		OrderIDs []string `json:"order_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	if err := h.store.SetRiderOrders(ctx, req.RiderID, req.OrderIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "orders_assigned"})
}

func (h *LocationHandler) SeedOrder(c *gin.Context) {
	var req model.DeliveryOrder
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.store.SetOrderInfo(ctx, req.OrderID,
		req.MerchantLng, req.MerchantLat, req.MerchantName,
		req.CustomerLng, req.CustomerLat, req.CustomerName,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "order_seeded"})
}

func (h *LocationHandler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "redis": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "timestamp": time.Now().Unix()})
}
