package model

type LocationReport struct {
	RiderID  string  `json:"rider_id" binding:"required"`
	Lng      float64 `json:"lng" binding:"required"`
	Lat      float64 `json:"lat" binding:"required"`
	Accuracy float64 `json:"accuracy,omitempty"`
}

type Waypoint struct {
	OrderID  string  `json:"order_id"`
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Lng      float64 `json:"lng"`
	Lat      float64 `json:"lat"`
	Seq      int     `json:"seq"`
	Distance float64 `json:"distance_m"`
}

type RouteUpdate struct {
	Type      string     `json:"type"`
	RiderID   string     `json:"rider_id"`
	Seq       int64      `json:"seq"`
	Waypoints []Waypoint `json:"waypoints"`
}

type DeliveryOrder struct {
	OrderID      string  `json:"order_id"`
	MerchantID   string  `json:"merchant_id"`
	MerchantLng  float64 `json:"merchant_lng"`
	MerchantLat  float64 `json:"merchant_lat"`
	MerchantName string  `json:"merchant_name"`
	CustomerLng  float64 `json:"customer_lng"`
	CustomerLat  float64 `json:"customer_lat"`
	CustomerName string  `json:"customer_name"`
	Status       string  `json:"status"`
}

type Opportunity struct {
	OpportunityID    string  `json:"opportunity_id"`
	OrderID          string  `json:"order_id"`
	MerchantName     string  `json:"merchant_name"`
	MerchantLng      float64 `json:"merchant_lng"`
	MerchantLat      float64 `json:"merchant_lat"`
	CustomerName     string  `json:"customer_name"`
	CustomerLng      float64 `json:"customer_lng"`
	CustomerLat      float64 `json:"customer_lat"`
	MatchReason      string  `json:"match_reason"`
	DetourMeters     float64 `json:"detour_meters"`
	ExtraEarnings    float64 `json:"extra_earnings"`
	AddedTotalEtaMin int     `json:"added_total_eta_min"`
	ExpiresAt        int64   `json:"expires_at"`
}
