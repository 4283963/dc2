package handler

import (
	"context"
	"encoding/json"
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
	store  *store.RedisStore
	hub    *ws.Hub
	filter *service.GPSFilter
}

func NewLocationHandler(s *store.RedisStore, hub *ws.Hub) *LocationHandler {
	return &LocationHandler{
		store:  s,
		hub:    hub,
		filter: service.NewGPSFilter(s),
	}
}

func (h *LocationHandler) loadRiderOrders(ctx context.Context, riderID string) ([]model.DeliveryOrder, error) {
	orderIDs, err := h.store.GetRiderOrders(ctx, riderID)
	if err != nil {
		return nil, err
	}
	if len(orderIDs) == 0 {
		return nil, nil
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
	return orders, nil
}

func (h *LocationHandler) computeAndPushRoute(ctx context.Context, riderID string, lng, lat float64) *model.RouteUpdate {
	orders, err := h.loadRiderOrders(ctx, riderID)
	if err != nil {
		log.Printf("load rider %s orders error: %v", riderID, err)
		return nil
	}
	if len(orders) == 0 {
		return nil
	}

	newRoute := service.OptimizeRoute(lng, lat, orders)

	var pushed *model.RouteUpdate
	lastRouteJSON, _ := h.store.GetLastRoute(ctx, riderID)
	if lastRouteJSON != "" {
		var prevRoute model.RouteUpdate
		if err := json.Unmarshal([]byte(lastRouteJSON), &prevRoute); err == nil {
			if service.ShouldSuppressRouteUpdate(&prevRoute, newRoute) {
				pushed = &prevRoute
			} else {
				pushed = newRoute
			}
		} else {
			pushed = newRoute
		}
	} else {
		pushed = newRoute
	}

	if pushed != nil {
		routeBytes, _ := json.Marshal(pushed)
		h.store.SetLastRoute(ctx, riderID, string(routeBytes))
		h.hub.PushRoute(riderID, pushed)
	}
	return pushed
}

func (h *LocationHandler) ReportLocation(c *gin.Context) {
	var req model.LocationReport
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	result := h.filter.Filter(req.RiderID, &req)
	if !result.Accepted {
		c.JSON(http.StatusOK, gin.H{
			"status":      "location_rejected",
			"reason":      result.Reason,
			"is_drifting": result.IsDrifting,
		})
		return
	}

	effectiveLng := result.Lng
	effectiveLat := result.Lat

	if err := h.store.UpdateRiderLocation(ctx, req.RiderID, effectiveLng, effectiveLat); err != nil {
		log.Printf("redis geoadd error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "location update failed"})
		return
	}

	now := time.Now().Unix()
	acc := req.Accuracy
	if result.IsDrifting && acc < 50 {
		acc = 200
	}
	h.store.SetRiderState(ctx, req.RiderID, &store.RiderState{
		Lng:       effectiveLng,
		Lat:       effectiveLat,
		Accuracy:  acc,
		UpdatedAt: now,
	})

	route := h.computeAndPushRoute(ctx, req.RiderID, effectiveLng, effectiveLat)

	c.JSON(http.StatusOK, gin.H{
		"status":      "location_saved",
		"route":       route,
		"is_drifting": result.IsDrifting,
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
	if err := c.ShouldBindJSON(&req); err != nil {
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

func (h *LocationHandler) CheckOpportunity(c *gin.Context) {
	var req struct {
		RiderID   string              `json:"rider_id" binding:"required"`
		Candidate model.DeliveryOrder `json:"candidate" binding:"required"`
		SkipSeed  bool                `json:"skip_seed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	rejected, err := h.store.IsOpportunityRejected(ctx, req.RiderID, req.Candidate.OrderID)
	if err == nil && rejected {
		c.JSON(http.StatusOK, gin.H{"status": "rejected_recently", "opportunity": nil})
		return
	}

	orders, err := h.loadRiderOrders(ctx, req.RiderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(orders) == 0 {
		c.JSON(http.StatusOK, gin.H{"status": "no_active_orders", "opportunity": nil})
		return
	}

	st, err := h.store.GetRiderState(ctx, req.RiderID)
	if err != nil || st == nil {
		c.JSON(http.StatusOK, gin.H{"status": "no_rider_location", "opportunity": nil})
		return
	}

	if !req.SkipSeed {
		err := h.store.SetOrderInfo(ctx, req.Candidate.OrderID,
			req.Candidate.MerchantLng, req.Candidate.MerchantLat, req.Candidate.MerchantName,
			req.Candidate.CustomerLng, req.Candidate.CustomerLat, req.Candidate.CustomerName,
		)
		if err != nil {
			log.Printf("seed candidate order error: %v", err)
		}
	}

	opp := service.MatchOpportunity(st.Lng, st.Lat, orders, req.Candidate)
	if opp == nil {
		c.JSON(http.StatusOK, gin.H{"status": "not_opportunity", "opportunity": nil})
		return
	}

	oppJSON, _ := json.Marshal(opp)
	ttl := int(time.Until(time.Unix(opp.ExpiresAt, 0)).Seconds())
	if ttl <= 0 {
		ttl = 45
	}
	h.store.SetPendingOpportunity(ctx, req.RiderID, string(oppJSON), opp.OpportunityID, ttl)

	h.hub.PushOpportunity(req.RiderID, opp)

	c.JSON(http.StatusOK, gin.H{
		"status":      "matched",
		"opportunity": opp,
	})
}

func (h *LocationHandler) AcceptOpportunity(c *gin.Context) {
	var req struct {
		RiderID       string `json:"rider_id" binding:"required"`
		OpportunityID string `json:"opportunity_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	oppJSON, err := h.store.GetPendingOpportunity(ctx, req.RiderID, req.OpportunityID)
	if err != nil || oppJSON == "" {
		c.JSON(http.StatusGone, gin.H{"status": "opportunity_expired"})
		return
	}

	var opp model.Opportunity
	if err := json.Unmarshal([]byte(oppJSON), &opp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid opportunity"})
		return
	}

	orderIDs, err := h.store.GetRiderOrders(ctx, req.RiderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	found := false
	for _, oid := range orderIDs {
		if oid == opp.OrderID {
			found = true
			break
		}
	}
	if !found {
		orderIDs = append(orderIDs, opp.OrderID)
		err = h.store.SetRiderOrders(ctx, req.RiderID, orderIDs)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	h.store.DeletePendingOpportunity(ctx, req.RiderID, req.OpportunityID)

	st, err := h.store.GetRiderState(ctx, req.RiderID)
	if err == nil && st != nil {
		h.computeAndPushRoute(ctx, req.RiderID, st.Lng, st.Lat)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":         "accepted",
		"added_eta_min":  opp.AddedTotalEtaMin,
		"extra_earnings": opp.ExtraEarnings,
		"order_id":       opp.OrderID,
	})
}

func (h *LocationHandler) RejectOpportunity(c *gin.Context) {
	var req struct {
		RiderID       string `json:"rider_id" binding:"required"`
		OpportunityID string `json:"opportunity_id" binding:"required"`
		OrderID       string `json:"order_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	h.store.DeletePendingOpportunity(ctx, req.RiderID, req.OpportunityID)
	if req.OrderID != "" {
		h.store.MarkOpportunityRejected(ctx, req.RiderID, req.OrderID, 2*time.Hour)
	}

	c.JSON(http.StatusOK, gin.H{"status": "rejected"})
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
