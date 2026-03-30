package optimizer

import (
	"lem-in/models"
	"testing"
)

// createPaths creates a simple set of vertex-disjoint paths for testing:
// start -- A -- end
//   \
//    B
//     \
//      end
func createPaths() [][]*models.Room {
	start := &models.Room{Name: "start"}
	a := &models.Room{Name: "A"}
	b := &models.Room{Name: "B"}
	end := &models.Room{Name: "end"}

	path1 := []*models.Room{start, a, end}
	path2 := []*models.Room{start, b, end}

	return [][]*models.Room{
		path1,
		path2,
	}
}

// TestFindOptimalAssignment verifies that FindOptimalAssignment returns a valid assignment for a simple set of paths.
func TestFindOptimalAssignment(t *testing.T) {
	paths := createPaths()
	optimizer := NewOptimizer(paths, 10)

	result := optimizer.FindOptimalAssignment()

	if result == nil {
		t.Fatalf("Expected assignment, got nil")
	}

	if len(result) == 0 {
		t.Fatalf("Expected non-empty assignment")
	}
}

// TestFindOptimalAssignment_NoPaths verifies that FindOptimalAssignment returns nil when no paths are available.
func TestFindOptimalAssignment_NoPaths(t *testing.T) {
	optimizer := NewOptimizer(nil, 10)

	result := optimizer.FindOptimalAssignment()

	if result != nil {
		t.Fatalf("Expected nil result")
	}
}

// TestFindOptimalAssignment_NoAnts verifies that FindOptimalAssignment returns nil when there are no ants to assign.
func TestFindOptimalAssignment_NoAnts(t *testing.T)	 {
	paths := createPaths()
	optimizer := NewOptimizer(paths, 0)

	result := optimizer.FindOptimalAssignment()

	if result != nil {
		t.Fatalf("Expected nil result")
	}
}

// TestFindOptimalAssignment_MoreAntsThanPaths verifies that FindOptimalAssignment can handle more ants than paths.
func TestFindOptimalAssignment_MoreAntsThanPaths(t *testing.T) {
	paths := createPaths()
	optimizer := NewOptimizer(paths, 100)

	result := optimizer.FindOptimalAssignment()

	if result == nil {
		t.Fatalf("Expected assignment, got nil")
	}

	if len(result) == 0 {
		t.Fatalf("Expected non-empty assignment")
	}
}

// TestFindOptimalAssignment_EqualPathLengths verifies that FindOptimalAssignment distributes ants evenly when paths have equal lengths.
func TestFindOptimalAssignment_EqualPathLengths(t *testing.T) {
	paths := createPaths()
	optimizer := NewOptimizer(paths, 10)

	result := optimizer.FindOptimalAssignment()

	if result == nil {
		t.Fatalf("Expected assignment, got nil")
	}

	if len(result) != 2 {
		t.Fatalf("Expected 2 path assignments, got %d", len(result))
	}

	if result[0].AntCount != 5 || result[1].AntCount != 5 {
		t.Fatalf("Expected even distribution of ants, got %d and %d", result[0].AntCount, result[1].AntCount)
	}
}