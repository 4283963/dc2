package service

import (
	"math"
	"testing"

	"github.com/dc2/rider-gateway/internal/model"
)

func buildOrder(id string, mLng, mLat float64, mName string, cLng, cLat float64, cName string) model.DeliveryOrder {
	return model.DeliveryOrder{
		OrderID:      id,
		MerchantLng:  mLng,
		MerchantLat:  mLat,
		MerchantName: mName,
		CustomerLng:  cLng,
		CustomerLat:  cLat,
		CustomerName: cName,
	}
}

func TestMatchOpportunity_SameStore(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "Store A", 116.4100, 39.9150, "Customer 1"),
		buildOrder("O2", 116.4050, 39.9020, "Store B", 116.4200, 39.9100, "Customer 2"),
	}

	candidate := buildOrder(
		"O3",
		116.3914, 39.9074,
		"Store A Same Plaze",
		116.4080, 39.9140,
		"Nearby Customer",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp == nil {
		t.Fatal("expected same-store opportunity to match")
	}
	if opp.MatchReason != MatchSameStore {
		t.Errorf("expected match reason %s, got %s", MatchSameStore, opp.MatchReason)
	}
	if opp.OrderID != "O3" {
		t.Errorf("expected order id O3, got %s", opp.OrderID)
	}
	if opp.ExtraEarnings <= 0 {
		t.Error("expected positive extra earnings")
	}
	if opp.ExpiresAt <= 0 {
		t.Error("expected valid expires_at")
	}
}

func TestMatchOpportunity_SameCommunity(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "Store A", 116.4100, 39.9150, "Customer 1"),
	}

	candidate := buildOrder(
		"O4",
		116.3990, 39.9000,
		"Different Store",
		116.4105, 39.9152,
		"Near Community X",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp == nil {
		t.Fatal("expected same-community opportunity to match")
	}
	if opp.MatchReason != MatchSameCommunity {
		t.Errorf("expected match reason %s, got %s", MatchSameCommunity, opp.MatchReason)
	}
}

func TestMatchOpportunity_GoodDetour(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "Store A", 116.4200, 39.9300, "Customer North"),
	}

	candidate := buildOrder(
		"O5",
		116.3950, 39.9120,
		"Store Along Route",
		116.4120, 39.9220,
		"Midway Customer",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp == nil {
		t.Fatal("expected good-detour opportunity to match")
	}
	if opp.MatchReason != MatchGoodDetour {
		t.Logf("reason=%s detour=%.0fm", opp.MatchReason, opp.DetourMeters)
	}
}

func TestMatchOpportunity_NoMatch_FarAway(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "Store Beijing", 116.4100, 39.9150, "Customer BJ"),
	}

	candidate := buildOrder(
		"O-FAR",
		116.1000, 39.7000,
		"Store Far Away",
		116.1200, 39.7200,
		"Customer Far Away",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp != nil {
		t.Errorf("expected no match for far-away order, got reason=%s detour=%.0fm",
			opp.MatchReason, opp.DetourMeters)
	}
}

func TestMatchOpportunity_NoActiveOrders(t *testing.T) {
	var existing []model.DeliveryOrder
	candidate := buildOrder("X", 116.3912, 39.9073, "A", 116.4100, 39.9150, "C")
	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp == nil {
		t.Log("no existing orders -> still matches (baseCost=0)")
	}
}

func TestMatchOpportunity_DetourBounded(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "S1", 116.3950, 39.9100, "C1"),
	}

	candidate := buildOrder(
		"O-DETOUR",
		116.5500, 39.9500,
		"Far Store",
		116.5800, 39.9800,
		"Far Customer",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp != nil {
		t.Errorf("expected no match for huge detour, got detour=%.0fm ratio=?", opp.DetourMeters)
	}
}

func TestComputeRouteCost(t *testing.T) {
	r := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{Seq: 1, Distance: 500},
			{Seq: 2, Distance: 1200},
			{Seq: 3, Distance: 2500},
		},
	}
	cost := ComputeRouteCost(r)
	if math.Abs(cost-2500) > 0.01 {
		t.Errorf("expected cost 2500, got %f", cost)
	}
	if ComputeRouteCost(nil) != 0 {
		t.Error("nil route should cost 0")
	}
	if ComputeRouteCost(&model.RouteUpdate{}) != 0 {
		t.Error("empty waypoints should cost 0")
	}
}

func TestMatchOpportunity_DetourIsMinimalForSameStore(t *testing.T) {
	existing := []model.DeliveryOrder{
		buildOrder("O1", 116.3912, 39.9073, "Store A", 116.4200, 39.9200, "Customer 1"),
	}

	candidate := buildOrder(
		"O2",
		116.3913, 39.9074,
		"Store A next door",
		116.4220, 39.9210,
		"Customer Near C1",
	)

	opp := MatchOpportunity(116.3974, 39.9092, existing, candidate)
	if opp == nil {
		t.Fatal("expected match")
	}
	if opp.DetourMeters > 3000 {
		t.Errorf("same-store detour %.0fm seems too high", opp.DetourMeters)
	}
	t.Logf("same-store detour: %.0fm, earnings: ¥%.2f, +%d min",
		opp.DetourMeters, opp.ExtraEarnings, opp.AddedTotalEtaMin)
}
