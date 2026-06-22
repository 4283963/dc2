package service

import (
	"log"
	"math"
	"time"

	"github.com/dc2/rider-gateway/internal/model"
	"github.com/dc2/rider-gateway/internal/store"
)

const (
	maxRiderSpeedMPS     = 16.7
	maxAccuracyM         = 100.0
	maxJumpM             = 2000.0
	gpsDriftCooldownSec  = 30
	tunnelResumeGraceSec = 60
)

type FilterResult struct {
	Accepted   bool
	Reason     string
	Lng        float64
	Lat        float64
	IsDrifting bool
}

type GPSFilter struct {
	store *store.RedisStore
}

func NewGPSFilter(s *store.RedisStore) *GPSFilter {
	return &GPSFilter{store: s}
}

func (f *GPSFilter) Filter(riderID string, report *model.LocationReport) FilterResult {
	if report.Accuracy > 0 && report.Accuracy > maxAccuracyM {
		log.Printf("[GPS-Filter] rider=%s accuracy=%.1fm exceeds threshold %.1fm, rejecting",
			riderID, report.Accuracy, maxAccuracyM)
		return FilterResult{
			Accepted:   false,
			Reason:     "accuracy_too_low",
			IsDrifting: true,
		}
	}

	prev, err := f.store.GetRiderState(nil, riderID)
	if err != nil {
		log.Printf("[GPS-Filter] rider=%s get state error: %v, accepting as first report", riderID, err)
		return FilterResult{
			Accepted: true,
			Lng:      report.Lng,
			Lat:      report.Lat,
		}
	}
	if prev == nil {
		return FilterResult{
			Accepted: true,
			Lng:      report.Lng,
			Lat:      report.Lat,
		}
	}

	dist := haversine(prev.Lng, prev.Lat, report.Lng, report.Lat)
	now := time.Now().Unix()
	elapsed := now - prev.UpdatedAt

	if elapsed > 0 {
		speedMPS := dist / float64(elapsed)
		if speedMPS > maxRiderSpeedMPS {
			log.Printf("[GPS-Filter] rider=%s speed=%.1fm/s (%.1fkm/h) exceeds max %.1fm/s, dist=%.0fm, dt=%ds, rejecting",
				riderID, speedMPS, speedMPS*3.6, maxRiderSpeedMPS, dist, elapsed)
			return FilterResult{
				Accepted:   false,
				Reason:     "speed_exceeded",
				IsDrifting: true,
				Lng:        prev.Lng,
				Lat:        prev.Lat,
			}
		}
	}

	if dist > maxJumpM {
		log.Printf("[GPS-Filter] rider=%s jump=%.0fm exceeds max %.0fm, rejecting",
			riderID, dist, maxJumpM)
		return FilterResult{
			Accepted:   false,
			Reason:     "jump_too_large",
			IsDrifting: true,
			Lng:        prev.Lng,
			Lat:        prev.Lat,
		}
	}

	if prev.Accuracy > maxAccuracyM && dist < 50 {
		log.Printf("[GPS-Filter] rider=%s small movement (%.0fm) with previous bad accuracy, keeping previous position",
			riderID, dist)
		return FilterResult{
			Accepted:   true,
			Lng:        prev.Lng,
			Lat:        prev.Lat,
			IsDrifting: true,
		}
	}

	return FilterResult{
		Accepted: true,
		Lng:      report.Lng,
		Lat:      report.Lat,
	}
}

func ShouldSuppressRouteUpdate(prevRoute *model.RouteUpdate, newRoute *model.RouteUpdate) bool {
	if prevRoute == nil || newRoute == nil {
		return false
	}
	if len(prevRoute.Waypoints) != len(newRoute.Waypoints) {
		return false
	}

	orderChanged := false
	for i := range prevRoute.Waypoints {
		pw := prevRoute.Waypoints[i]
		nw := newRoute.Waypoints[i]
		if pw.OrderID != nw.OrderID || pw.Type != nw.Type {
			orderChanged = true
			break
		}
	}

	if !orderChanged {
		return true
	}

	improvementPct := routeCostImprovement(prevRoute, newRoute)
	threshold := 0.15
	if math.Abs(improvementPct) < threshold {
		log.Printf("[Route-Stability] improvement=%.1f%% below threshold=%.0f%%, suppressing reorder",
			improvementPct*100, threshold*100)
		return true
	}

	return false
}

func routeCostImprovement(prev *model.RouteUpdate, new *model.RouteUpdate) float64 {
	if len(prev.Waypoints) == 0 {
		return 1.0
	}
	prevCost := prev.Waypoints[len(prev.Waypoints)-1].Distance
	newCost := new.Waypoints[len(new.Waypoints)-1].Distance
	if prevCost == 0 {
		return 0
	}
	return (prevCost - newCost) / prevCost
}
