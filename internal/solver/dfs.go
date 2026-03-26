package solver

import "lem-in/models"

func FindAllPathsDFS(colony *models.Colony) [][]*models.Room {
	if colony.Start == nil || colony.End == nil {
		return nil
	}

	var paths [][]*models.Room
	var path []*models.Room
	visited := make(map[string]bool)

	dfsHelper(colony.Start, colony.End, visited, path, &paths)
	return paths
}

func dfsHelper(current, end *models.Room, visited map[string]bool, path []*models.Room, paths *[][]*models.Room) {

	//add current room to path
	path = append(path, current)

	//save path if we reached the end
	if current == end {
		//make a copy of the path
		temp := make([]*models.Room, len(path))
		copy(temp, path)
		*paths = append(*paths, temp)
		return
	}

	//mark current as visited
	visited[current.Name] = true

	for _, neighbor := range current.Connected {
		if !visited[neighbor.Name] {
			dfsHelper(neighbor, end, visited, path, paths)
		}
	}
	//unamrk before backtracking
	visited[current.Name] = false
}
