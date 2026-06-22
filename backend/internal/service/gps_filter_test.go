package service

import (
	"testing"

	"github.com/dc2/rider-gateway/internal/model"
)

func TestShouldSuppressRouteUpdate_SameOrder(t *testing.T) {
	prev := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
			{OrderID: "B", Type: "pickup", Seq: 2, Distance: 1200},
			{OrderID: "A", Type: "delivery", Seq: 3, Distance: 2000},
			{OrderID: "B", Type: "delivery", Seq: 4, Distance: 2800},
		},
	}
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 510},
			{OrderID: "B", Type: "pickup", Seq: 2, Distance: 1230},
			{OrderID: "A", Type: "delivery", Seq: 3, Distance: 2050},
			{OrderID: "B", Type: "delivery", Seq: 4, Distance: 2850},
		},
	}

	if !ShouldSuppressRouteUpdate(prev, newR) {
		t.Error("same order should be suppressed (only distances changed)")
	}
}

func TestShouldSuppressRouteUpdate_MinorReorder(t *testing.T) {
	prev := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
			{OrderID: "B", Type: "pickup", Seq: 2, Distance: 1200},
			{OrderID: "A", Type: "delivery", Seq: 3, Distance: 2000},
			{OrderID: "B", Type: "delivery", Seq: 4, Distance: 2800},
		},
	}
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "B", Type: "pickup", Seq: 1, Distance: 600},
			{OrderID: "A", Type: "pickup", Seq: 2, Distance: 1100},
			{OrderID: "B", Type: "delivery", Seq: 3, Distance: 1900},
			{OrderID: "A", Type: "delivery", Seq: 4, Distance: 2700},
		},
	}

	if !ShouldSuppressRouteUpdate(prev, newR) {
		t.Error("minor reorder with < 15% improvement should be suppressed")
	}
}

func TestShouldSuppressRouteUpdate_SignificantReorder(t *testing.T) {
	prev := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
			{OrderID: "B", Type: "pickup", Seq: 2, Distance: 1200},
			{OrderID: "A", Type: "delivery", Seq: 3, Distance: 5000},
			{OrderID: "B", Type: "delivery", Seq: 4, Distance: 10000},
		},
	}
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "B", Type: "pickup", Seq: 1, Distance: 400},
			{OrderID: "A", Type: "pickup", Seq: 2, Distance: 800},
			{OrderID: "B", Type: "delivery", Seq: 3, Distance: 2000},
			{OrderID: "A", Type: "delivery", Seq: 4, Distance: 3500},
		},
	}

	if ShouldSuppressRouteUpdate(prev, newR) {
		t.Error("significant improvement should NOT be suppressed")
	}
}

func TestShouldSuppressRouteUpdate_NilPrev(t *testing.T) {
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
		},
	}
	if ShouldSuppressRouteUpdate(nil, newR) {
		t.Error("nil prev should not suppress")
	}
}

func TestShouldSuppressRouteUpdate_DifferentWaypointCount(t *testing.T) {
	prev := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
		},
	}
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Seq: 1, Distance: 500},
			{OrderID: "A", Type: "delivery", Seq: 2, Distance: 1000},
		},
	}
	if ShouldSuppressRouteUpdate(prev, newR) {
		t.Error("different waypoint count should not suppress")
	}
}

func TestRouteCostImprovement(t *testing.T) {
	prev := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Distance: 500},
			{OrderID: "A", Type: "delivery", Distance: 1000},
		},
	}
	newR := &model.RouteUpdate{
		Waypoints: []model.Waypoint{
			{OrderID: "A", Type: "pickup", Distance: 400},
			{OrderID: "A", Type: "delivery", Distance: 800},
		},
	}
	improvement := routeCostImprovement(prev, newR)
	expected := 0.2
	if improvement < expected-0.01 || improvement > expected+0.01 {
		t.Errorf("expected improvement ~%.2f, got %.4f", expected, improvement)
	}
}
