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

### DFS (Depth first serach)
DFS is used to find more paths in a given graph so as to minimise the number of turns

**How it works**
* Goes deep into a particular path until the end or **dead end**

* Using Backtracking recursion and tries other routes to get to the end
* Find all paths

```
start
├── A → B → end (path 1)
├── A → C → end (path 2)
└── D → end (path 3)

Finds all 3 paths
```

## Edmonds karp in DFS
computes the maximum flow of the network using breadth first search\
It finds the maximum number number of vertex desjoint meaning the paths that dont share rooms they oly share the start and the end

```
Without disjoint paths:          With disjoint paths:
                                 
start → A → B → end              start → A → B → end
start → A → C → end              start → C → D → end
         ↑                            ↑
    SHARES ROOM A!              NO SHARED ROOMS!
    Ants block each other       Ants move in parallel!
```

## Learning Goals

* Graph algorithms
* Data parsing
* Algorithm optimization
* Clean architecture in Go

### Authors
* Geremy Mwaro
* Amon Ochuka
* Ryan Kikayi
