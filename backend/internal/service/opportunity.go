package service

import (
	"math"
	"time"

	"github.com/dc2/rider-gateway/internal/model"
	"github.com/google/uuid"
)

const (
	sameStoreThresholdM = 80.0
	sameCommThresholdM  = 120.0
	maxDetourRatio      = 0.35
	maxDetourAbsM       = 2500.0
	avgSpeedMPS         = 8.3
	baseEarningsYuan    = 3.0
	perKmEarningsYuan   = 1.5
	opportunityTTL      = 45
)

const (
	MatchSameStore     = "same_store"
	MatchSameCommunity = "same_community"
	MatchGoodDetour    = "good_detour"
)

func ComputeRouteCost(route *model.RouteUpdate) float64 {
	if route == nil || len(route.Waypoints) == 0 {
		return 0
	}
	return route.Waypoints[len(route.Waypoints)-1].Distance
}

func MatchOpportunity(
	riderLng, riderLat float64,
	currentOrders []model.DeliveryOrder,
	candidate model.DeliveryOrder,
) *model.Opportunity {

	isSameStore, _ := findMatchStore(currentOrders, candidate)
	isSameCommunity, _ := findMatchCommunity(currentOrders, candidate)

	baseRoute := OptimizeRoute(riderLng, riderLat, currentOrders)
	baseCost := ComputeRouteCost(baseRoute)

	mergedOrders := make([]model.DeliveryOrder, len(currentOrders)+1)
	copy(mergedOrders, currentOrders)
	mergedOrders[len(currentOrders)] = candidate

	mergedRoute := OptimizeRoute(riderLng, riderLat, mergedOrders)
	mergedCost := ComputeRouteCost(mergedRoute)

	var detour float64
	ratio := 0.0
	if baseCost > 0 {
		detour = mergedCost - baseCost
		ratio = detour / baseCost
	} else {
		detour = mergedCost
	}

	isGoodDetour := detour <= maxDetourAbsM && ratio <= maxDetourRatio
	if !isSameStore && !isSameCommunity && !isGoodDetour {
		return nil
	}

	var matchReason string
	switch {
	case isSameStore:
		matchReason = MatchSameStore
	case isSameCommunity:
		matchReason = MatchSameCommunity
	default:
		matchReason = MatchGoodDetour
	}

	candidateDist := haversine(
		candidate.MerchantLng, candidate.MerchantLat,
		candidate.CustomerLng, candidate.CustomerLat,
	)
	extraEarnings := baseEarningsYuan + (candidateDist/1000.0)*perKmEarningsYuan

	extraEtaMin := int(math.Ceil(detour / avgSpeedMPS / 60.0))

	return &model.Opportunity{
		OpportunityID:    uuid.New().String(),
		OrderID:          candidate.OrderID,
		MerchantName:     candidate.MerchantName,
		MerchantLng:      candidate.MerchantLng,
		MerchantLat:      candidate.MerchantLat,
		CustomerName:     candidate.CustomerName,
		CustomerLng:      candidate.CustomerLng,
		CustomerLat:      candidate.CustomerLat,
		MatchReason:      matchReason,
		DetourMeters:     math.Round(detour),
		ExtraEarnings:    math.Round(extraEarnings*100) / 100,
		AddedTotalEtaMin: extraEtaMin,
		ExpiresAt:        time.Now().Add(opportunityTTL * time.Second).Unix(),
	}
}

func findMatchStore(orders []model.DeliveryOrder, candidate model.DeliveryOrder) (bool, string) {
	for _, o := range orders {
		d := haversine(
			candidate.MerchantLng, candidate.MerchantLat,
			o.MerchantLng, o.MerchantLat,
		)
		if d < sameStoreThresholdM {
			return true, o.OrderID
		}
	}
	return false, ""
}

func findMatchCommunity(orders []model.DeliveryOrder, candidate model.DeliveryOrder) (bool, string) {
	for _, o := range orders {
		d := haversine(
			candidate.CustomerLng, candidate.CustomerLat,
			o.CustomerLng, o.CustomerLat,
		)
		if d < sameCommThresholdM {
			return true, o.OrderID
		}
	}
	return false, ""
}
