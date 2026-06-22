package service

import (
	"testing"

	"github.com/dc2/rider-gateway/internal/model"
)

func TestHaversine(t *testing.T) {
	d := haversine(116.3974, 39.9092, 116.3974, 39.9092)
	if d != 0 {
		t.Errorf("same point distance should be 0, got %f", d)
	}

	d = haversine(116.3974, 39.9092, 116.4100, 39.9150)
	if d < 500 || d > 2000 {
		t.Errorf("distance between nearby Beijing points unexpected: %f", d)
	}
}

func TestOptimizeRoute_SingleOrder(t *testing.T) {
	orders := []model.DeliveryOrder{
		{
			OrderID:      "ORD-1",
			MerchantLng:  116.3912,
			MerchantLat:  39.9073,
			MerchantName: "Store A",
			CustomerLng:  116.4100,
			CustomerLat:  39.9150,
			CustomerName: "Customer A",
		},
	}

	route := OptimizeRoute(116.3974, 39.9092, orders)
	if route == nil {
		t.Fatal("route should not be nil")
	}
	if len(route.Waypoints) != 2 {
		t.Fatalf("expected 2 waypoints, got %d", len(route.Waypoints))
	}
	if route.Waypoints[0].Type != "pickup" {
		t.Errorf("first waypoint should be pickup, got %s", route.Waypoints[0].Type)
	}
	if route.Waypoints[1].Type != "delivery" {
		t.Errorf("second waypoint should be delivery, got %s", route.Waypoints[1].Type)
	}
}

func TestOptimizeRoute_MultiOrder_PickupBeforeDelivery(t *testing.T) {
	orders := []model.DeliveryOrder{
		{
			OrderID:      "ORD-1",
			MerchantLng:  116.3912,
			MerchantLat:  39.9073,
			MerchantName: "Store A",
			CustomerLng:  116.4100,
			CustomerLat:  39.9150,
			CustomerName: "Customer A",
		},
		{
			OrderID:      "ORD-2",
			MerchantLng:  116.4050,
			MerchantLat:  39.9020,
			MerchantName: "Store B",
			CustomerLng:  116.4200,
			CustomerLat:  39.9100,
			CustomerName: "Customer B",
		},
	}

	route := OptimizeRoute(116.3974, 39.9092, orders)
	if route == nil {
		t.Fatal("route should not be nil")
	}
	if len(route.Waypoints) != 4 {
		t.Fatalf("expected 4 waypoints, got %d", len(route.Waypoints))
	}

	pickupSeq := make(map[string]int)
	deliverySeq := make(map[string]int)
	for _, wp := range route.Waypoints {
		if wp.Type == "pickup" {
			pickupSeq[wp.OrderID] = wp.Seq
		} else {
			deliverySeq[wp.OrderID] = wp.Seq
		}
	}

	for orderID, pSeq := range pickupSeq {
		dSeq, ok := deliverySeq[orderID]
		if !ok {
			t.Errorf("order %s has pickup but no delivery", orderID)
			continue
		}
		if pSeq >= dSeq {
			t.Errorf("order %s: pickup seq %d should be before delivery seq %d", orderID, pSeq, dSeq)
		}
	}
}

func TestOptimizeRoute_EmptyOrders(t *testing.T) {
	route := OptimizeRoute(116.3974, 39.9092, []model.DeliveryOrder{})
	if route != nil {
		t.Error("empty orders should return nil")
	}
}

func TestOptimizeRoute_SequenceNumbers(t *testing.T) {
	orders := []model.DeliveryOrder{
		{
			OrderID:      "ORD-1",
			MerchantLng:  116.3912,
			MerchantLat:  39.9073,
			MerchantName: "Store A",
			CustomerLng:  116.4100,
			CustomerLat:  39.9150,
			CustomerName: "Customer A",
		},
	}

	route := OptimizeRoute(116.3974, 39.9092, orders)
	for i, wp := range route.Waypoints {
		expected := i + 1
		if wp.Seq != expected {
			t.Errorf("waypoint %d: expected seq %d, got %d", i, expected, wp.Seq)
		}
	}
}

func TestOptimizeRoute_CumulativeDistance(t *testing.T) {
	orders := []model.DeliveryOrder{
		{
			OrderID:      "ORD-1",
			MerchantLng:  116.3912,
			MerchantLat:  39.9073,
			MerchantName: "Store A",
			CustomerLng:  116.4100,
			CustomerLat:  39.9150,
			CustomerName: "Customer A",
		},
	}

	route := OptimizeRoute(116.3974, 39.9092, orders)
	for i := 1; i < len(route.Waypoints); i++ {
		if route.Waypoints[i].Distance <= route.Waypoints[i-1].Distance {
			t.Errorf("waypoint %d distance (%f) should be > waypoint %d distance (%f)",
				i, route.Waypoints[i].Distance, i-1, route.Waypoints[i-1].Distance)
		}
	}
}

func TestGreedySolveRespectsConstraints(t *testing.T) {
	orders := make([]model.DeliveryOrder, 12)
	for i := range orders {
		orders[i] = model.DeliveryOrder{
			OrderID:      "ORD-" + string(rune('A'+i)),
			MerchantLng:  116.39 + float64(i)*0.002,
			MerchantLat:  39.90 + float64(i)*0.001,
			MerchantName: "Store " + string(rune('A'+i)),
			CustomerLng:  116.41 + float64(i)*0.002,
			CustomerLat:  39.91 + float64(i)*0.001,
			CustomerName: "Customer " + string(rune('A'+i)),
		}
	}

	route := OptimizeRoute(116.3974, 39.9092, orders)
	if route == nil {
		t.Fatal("route should not be nil for 12 orders")
	}
	if len(route.Waypoints) != 24 {
		t.Fatalf("expected 24 waypoints, got %d", len(route.Waypoints))
	}

	pickupSeq := make(map[string]int)
	deliverySeq := make(map[string]int)
	for _, wp := range route.Waypoints {
		if wp.Type == "pickup" {
			pickupSeq[wp.OrderID] = wp.Seq
		} else {
			deliverySeq[wp.OrderID] = wp.Seq
		}
	}

	for orderID, pSeq := range pickupSeq {
		dSeq := deliverySeq[orderID]
		if pSeq >= dSeq {
			t.Errorf("order %s: pickup seq %d >= delivery seq %d", orderID, pSeq, dSeq)
		}
	}
}

func BenchmarkOptimizeRoute_3Orders(b *testing.B) {
	orders := []model.DeliveryOrder{
		{OrderID: "A", MerchantLng: 116.3912, MerchantLat: 39.9073, CustomerLng: 116.4100, CustomerLat: 39.9150},
		{OrderID: "B", MerchantLng: 116.4050, MerchantLat: 39.9020, CustomerLng: 116.4200, CustomerLat: 39.9100},
		{OrderID: "C", MerchantLng: 116.3980, MerchantLat: 39.9120, CustomerLng: 116.3880, CustomerLat: 39.9180},
	}
	for i := 0; i < b.N; i++ {
		OptimizeRoute(116.3974, 39.9092, orders)
	}
}

func BenchmarkOptimizeRoute_8Orders(b *testing.B) {
	orders := make([]model.DeliveryOrder, 8)
	for i := range orders {
		orders[i] = model.DeliveryOrder{
			OrderID:     string(rune('A' + i)),
			MerchantLng: 116.39 + float64(i)*0.003,
			MerchantLat: 39.90 + float64(i)*0.002,
			CustomerLng: 116.41 + float64(i)*0.003,
			CustomerLat: 39.91 + float64(i)*0.002,
		}
	}
	for i := 0; i < b.N; i++ {
		OptimizeRoute(116.3974, 39.9092, orders)
	}
}
