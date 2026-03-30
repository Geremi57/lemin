package solver

import (
	"lem-in/models"
	"testing"
)

// createMultiPathColony creates a colony with multiple paths from start to end:
// start -- A -- end
//   \
//    B
//     \
//      end
func createMultiPathColony() *models.Colony {
	start := &models.Room{Name: "start"}
	a := &models.Room{Name: "A"}
	b := &models.Room{Name: "B"}
	end := &models.Room{Name: "end"}

	start.Connected = []*models.Room{a, b}
	a.Connected = []*models.Room{start, end}
	b.Connected = []*models.Room{start, end}
	end.Connected = []*models.Room{a, b}

	return &models.Colony{
		Start: start,
		End:   end,
		Rooms: map[string]*models.Room{
			"start": start,
			"A":     a,
			"B":     b,
			"end":   end,
		},
	}
}

// TestFindAllPathsDFS verifies that FindAllPathsDFS returns multiple paths when they exist.
func TestFindAllPathsDFS(t *testing.T) {
	colony := createMultiPathColony()

	paths := FindAllPathsDFS(colony)

	if len(paths) < 2 {
		t.Fatalf("Expected at least 2 paths, got %d", len(paths))
	}
}

// TestGetShortestPathLength verifies that GetShortestPathLength returns a valid length for the shortest path.
func TestGetShortestPathLength(t *testing.T) {
	colony := createMultiPathColony()

	length := GetShortestPathLength(colony)

	if length == 0 {
		t.Fatalf("Expected valid path length")
	}
}

// TestFindAllPathsDFS_NoPath verifies that FindAllPathsDFS returns an empty slice when no paths exist.
func TestFindAllPathsDFS_NoPath(t *testing.T) {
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

	paths := FindAllPathsDFS(colony)

	if len(paths) != 0 {
		t.Fatalf("Expected no paths, got %d", len(paths))
	}
}

// TestGetShortestPathLength_NoPath verifies that GetShortestPathLength returns 0 when no paths exist.
func TestGetShortestPathLength_NoPath(t *testing.T) {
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

	length := GetShortestPathLength(colony)

	if length != 0 {
		t.Fatalf("Expected path length 0, got %d", length)
	}
}