package solver

import "lem-in/models"

func FindShortestPath(colony *models.Colony) []*models.Room {
	if colony.Start == nil || colony.End == nil {
		return nil
	}

	// Each entry in the queue holds the current room and the path taken to reach it
	type state struct {
		room *models.Room
		path []*models.Room
	}

	visited := make(map[string]bool)
	visited[colony.Start.Name] = true

	queue := []state{{
		room: colony.Start,
		path: []*models.Room{colony.Start},
	}}

	for len(queue) > 0 {
		// Dequeue front
		current := queue[0]
		queue = queue[1:]

		// Check if we reached the end
		if current.room == colony.End {
			return current.path
		}

		// Explore neighbors level by level
		for _, neighbor := range current.room.Connected {
			if visited[neighbor.Name] {
				continue
			}

			visited[neighbor.Name] = true

			// Build new path
			newPath := make([]*models.Room, len(current.path)+1)
			copy(newPath, current.path)
			newPath[len(current.path)] = neighbor

			queue = append(queue, state{
				room: neighbor,
				path: newPath,
			})
		}
	}

	// No path found
	return nil
}