# Lem-in

##  Description

Lem-in is a Go program that simulates an ant colony finding the fastest path from a start room to an end room through a network of tunnels.

The program:

* Parses a colony description from a file
* Builds a graph of rooms and links
* Finds optimal paths
* Simulates ant movement turn by turn

---

## Usage

```bash
go run ./cmd <filename>
```

Example:

```bash
go run ./cmd testdata/valid/test0.txt
```

---

## Features

* Robust input parsing and validation
* Graph representation using adjacency lists
* Shortest path search (BFS)
* Optimized ant distribution across paths
* Step-by-step movement simulation

---

##  Error Handling

Invalid input will return:

```
ERROR: invalid data format
```

---

##  Tech Stack

* Go (standard library only)

---

## Project Structure

* `cmd/` → entry point
* `internal/parser/` → input parsing
* `internal/solver/` → BFS shortest path algorithm
* `internal/graph/` → graph + algorithms
* `internal/simulation/` → ant movement
* `testdata/` → input test files

---

## Algorithm
### BFS (Breadth-First Search)
BFS is used to find the shortest path from `##start` to `##end`.
It explores rooms level by level, guaranteeing the shortest path in an unweighted graph.

**How it works:**
1. Start at the `start` room
2. Explore all direct neighbors first
3. Then explore neighbors of neighbors, and so on
4. Stop as soon as `end` is reached

**Example:**
```
Graph:
start → room1 → room2 → end
start → roomA → end

BFS explores:
Level 1: room1, roomA
Level 2: room2, end

Shortest path: start → roomA → end
```

**Edge cases handled:**
* Cycles — visited map prevents infinite loops
* No path — returns nil if end is unreachable
* Direct connection — returns immediately if start links to end

## Learning Goals

* Graph algorithms
* Data parsing
* Algorithm optimization
* Clean architecture in Go

### Authors
* Geremy Mwaro
* Amon Ochuka
* Ryan Kikayi
