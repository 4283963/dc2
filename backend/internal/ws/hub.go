package ws

import (
	"encoding/json"
	"log"
	"sync"
	"sync/atomic"

	"github.com/dc2/rider-gateway/internal/model"
)

const (
	MsgTypeRoute       = "route_update"
	MsgTypeOpportunity = "opportunity_push"
)

type typedMsg struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
	seq     atomic.Int64
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) Register(riderID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[riderID] == nil {
		h.clients[riderID] = make(map[*Client]struct{})
	}
	h.clients[riderID][c] = struct{}{}
}

func (h *Hub) Unregister(riderID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[riderID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, riderID)
		}
	}
}

func (h *Hub) PushRoute(riderID string, route *model.RouteUpdate) {
	if route == nil {
		return
	}
	route.Type = MsgTypeRoute
	route.RiderID = riderID
	route.Seq = h.seq.Add(1)

	h.broadcast(riderID, route)
}

func (h *Hub) PushOpportunity(riderID string, opp *model.Opportunity) {
	if opp == nil {
		return
	}
	msg := typedMsg{
		Type: MsgTypeOpportunity,
		Data: opp,
	}
	h.broadcast(riderID, msg)
}

func (h *Hub) broadcast(riderID string, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("ws: marshal error: %v", err)
		return
	}

	h.mu.RLock()
	set := h.clients[riderID]
	h.mu.RUnlock()

	if len(set) == 0 {
		return
	}

	for c := range set {
		select {
		case c.send <- data:
		default:
			go func(cl *Client) {
				cl.Close()
			}(c)
		}
	}
}
