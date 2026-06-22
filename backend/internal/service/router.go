package service

import (
	"math"

	"github.com/dc2/rider-gateway/internal/model"
)

const earthRadiusM = 6371000.0

func haversine(lng1, lat1, lng2, lat2 float64) float64 {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dphi := (lat2 - lat1) * math.Pi / 180
	dlam := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(dphi/2)*math.Sin(dphi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dlam/2)*math.Sin(dlam/2)
	return earthRadiusM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

type point struct {
	lng float64
	lat float64
}

type waypointInfo struct {
	orderID string
	wpType  string
	name    string
	pIdx    int
	point   point
	pairIdx int
}

const (
	wpPickup   = "pickup"
	wpDelivery = "delivery"
)

func buildWaypoints(orders []model.DeliveryOrder) []waypointInfo {
	wps := make([]waypointInfo, 0, len(orders)*2)
	for _, o := range orders {
		pIdx := len(wps)
		wps = append(wps, waypointInfo{
			orderID: o.OrderID,
			wpType:  wpPickup,
			name:    o.MerchantName,
			pIdx:    pIdx,
			point:   point{lng: o.MerchantLng, lat: o.MerchantLat},
		})
		wps = append(wps, waypointInfo{
			orderID: o.OrderID,
			wpType:  wpDelivery,
			name:    o.CustomerName,
			pIdx:    pIdx + 1,
			point:   point{lng: o.CustomerLng, lat: o.CustomerLat},
		})
	}
	for i := range wps {
		if wps[i].wpType == wpPickup {
			wps[i].pairIdx = wps[i].pIdx + 1
		} else {
			wps[i].pairIdx = wps[i].pIdx - 1
		}
	}
	return wps
}

func buildDistMatrix(origin point, wps []waypointInfo) [][]float64 {
	n := len(wps)
	all := make([]point, n+1)
	all[0] = origin
	copy(all[1:], func() []point {
		pts := make([]point, n)
		for i, w := range wps {
			pts[i] = w.point
		}
		return pts
	}())

	size := n + 1
	dm := make([][]float64, size)
	for i := range dm {
		dm[i] = make([]float64, size)
		for j := range dm {
			if i == j {
				continue
			}
			dm[i][j] = haversine(all[i].lng, all[i].lat, all[j].lng, all[j].lat)
		}
	}
	return dm
}

func solveConstrainedTSP(dm [][]float64, wps []waypointInfo) []int {
	n := len(wps)
	if n == 0 {
		return nil
	}
	if n > 20 {
		return greedySolve(dm, wps)
	}

	type state struct {
		cost float64
		last int
	}

	pickupOf := make(map[int]bool)
	for _, w := range wps {
		if w.wpType == wpPickup {
			pickupOf[w.pIdx] = true
		}
	}

	precedence := make(map[int]int)
	for _, w := range wps {
		if w.wpType == wpDelivery {
			precedence[w.pIdx] = w.pairIdx
		}
	}

	fullMask := (1 << n) - 1
	dp := make([]map[int]state, 1<<n)

	for mask := 0; mask <= fullMask; mask++ {
		dp[mask] = make(map[int]state)
	}

	for i := 0; i < n; i++ {
		if _, ok := precedence[i]; ok {
			continue
		}
		dp[1<<i][i] = state{cost: dm[0][i+1], last: i}
	}

	for mask := 1; mask <= fullMask; mask++ {
		for last, st := range dp[mask] {
			for next := 0; next < n; next++ {
				bit := 1 << next
				if mask&bit != 0 {
					continue
				}
				if prec, ok := precedence[next]; ok {
					if mask&(1<<prec) == 0 {
						continue
					}
				}
				newMask := mask | bit
				newCost := st.cost + dm[last+1][next+1]
				if cur, exists := dp[newMask][next]; !exists || newCost < cur.cost {
					dp[newMask][next] = state{cost: newCost, last: last}
				}
			}
		}
	}

	bestCost := math.Inf(1)
	bestLast := -1
	for last, st := range dp[fullMask] {
		if st.cost < bestCost {
			bestCost = st.cost
			bestLast = last
		}
	}

	if bestLast < 0 {
		return greedySolve(dm, wps)
	}

	path := make([]int, 0, n)
	mask := fullMask
	cur := bestLast
	for mask > 0 {
		path = append(path, cur)
		st := dp[mask][cur]
		prevMask := mask ^ (1 << cur)
		cur = st.last
		mask = prevMask
		if mask == 0 {
			break
		}
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

func greedySolve(dm [][]float64, wps []waypointInfo) []int {
	n := len(wps)
	visited := make([]bool, n)
	pickedUp := make(map[string]bool)
	path := make([]int, 0, n)

	cur := -1
	for len(path) < n {
		best := -1
		bestDist := math.Inf(1)
		for i := 0; i < n; i++ {
			if visited[i] {
				continue
			}
			if wps[i].wpType == wpDelivery && !pickedUp[wps[i].orderID] {
				continue
			}
			var d float64
			if cur < 0 {
				d = dm[0][i+1]
			} else {
				d = dm[cur+1][i+1]
			}
			if d < bestDist {
				bestDist = d
				best = i
			}
		}
		if best < 0 {
			break
		}
		visited[best] = true
		if wps[best].wpType == wpPickup {
			pickedUp[wps[best].orderID] = true
		}
		path = append(path, best)
		cur = best
	}
	return path
}

func OptimizeRoute(riderLng, riderLat float64, orders []model.DeliveryOrder) *model.RouteUpdate {
	if len(orders) == 0 {
		return nil
	}

	origin := point{lng: riderLng, lat: riderLat}
	wps := buildWaypoints(orders)
	dm := buildDistMatrix(origin, wps)
	path := solveConstrainedTSP(dm, wps)

	result := &model.RouteUpdate{
		Waypoints: make([]model.Waypoint, 0, len(path)),
	}

	runningDist := 0.0
	prevIdx := 0
	for seq, wpIdx := range path {
		w := wps[wpIdx]
		var segDist float64
		if seq == 0 {
			segDist = dm[0][wpIdx+1]
		} else {
			segDist = dm[prevIdx+1][wpIdx+1]
		}
		runningDist += segDist
		result.Waypoints = append(result.Waypoints, model.Waypoint{
			OrderID:  w.orderID,
			Type:     w.wpType,
			Name:     w.name,
			Lng:      w.point.lng,
			Lat:      w.point.lat,
			Seq:      seq + 1,
			Distance: math.Round(runningDist),
		})
		prevIdx = wpIdx
	}

	return result
}
