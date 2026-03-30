package solver

import (
	"lem-in/models"
	"testing"
)

// createSimpleColony creates a simple colony with a single path from start to end:
func createSimpleColony() *models.Colony {
	start := &models.Room{Name: "start"}
	a := &models.Room{Name: "A"}
	end := &models.Room{Name: "end"}

	start.Connected = []*models.Room{a}
	a.Connected = []*models.Room{start, end}
	end.Connected = []*models.Room{a}

	return &models.Colony{
		Start: start,
		End:   end,
		Rooms: map[string]*models.Room{
			"start": start,
			"A":     a,
			"end":   end,
		},
	}
}

// TestFindShortestPath verifies that FindShortestPath returns the correct path in a simple colony.
func TestFindShortestPath(t *testing.T) {
	colony := createSimpleColony()

	path := FindShortestPath(colony)

	if path == nil {
		t.Fatalf("Expected path, got nil")
	}

	if len(path) != 3 {
		t.Fatalf("Expected path length 3, got %d", len(path))
	}

	if path[0].Name != "start" || path[2].Name != "end" {
		t.Fatalf("Incorrect path returned")
	}
}

// TestFindShortestPath_NoPath verifies that FindShortestPath returns nil when no path exists between start and end.
func TestFindShortestPath_NoPath(t *testing.T) {
	start := &models.Room{Name: "start"}
	end := &models.Room{Name: "end"}

	colony := &models.Colony{
		Start: start,
		End:   end,
		Rooms: map[string]*models.Room{
			"start": start,
			"end":   end,
		},
	}

	path := FindShortestPath(colony)

	if path != nil {
		t.Fatalf("Expected nil path, got one")
	}
}

// TestFindShortestPath_SameStartEnd verifies that FindShortestPath returns a valid path when start and end are the same room.
func TestFindShortestPath_SameStartEnd(t *testing.T) {
	room := &models.Room{Name: "room"}

	colony := &models.Colony{
		Start: room,
		End:   room,
		Rooms: map[string]*models.Room{
			"room": room,
		},
	}

	path := FindShortestPath(colony)

	if path == nil {
		t.Fatalf("Expected path, got nil")
	}

	if len(path) != 1 || path[0].Name != "room" {
		t.Fatalf("Expected path with single room, got different path")
	}
}
