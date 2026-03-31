the optimizer:
the optimzer struct paths -> lists all of paths found(each path is a slice of rooms)
each element in the slice is a path (slice of room pointers)

the antcount  total number of ants to distribute

```
paths = [
    [start, A, end],
    [start, B, C, end]
]

antcount = 10
```

NewOptimizer -> function that creates a new optimizer instance.

```
return &Optimizer{
        paths: paths,
        antCount: antCount,
}
```

usage:
``` optimizer := NewOptimzer(allpaths, 20)```

FindOptimalAssignment **distribute** ants to minimize total turns

it returns a slice of pathAssignments (each tells which paths get how many ants)

```
        paths := make([][]*models.Room, len(o.Paths))
        copy(paths, o.paths)
```

creates a copy of the ants (so we dont modify the original) to sort them.


```
sort.Slice(paths, func(i, j int)bool {
    return len(paths[i]) < len(paths[j])>
})
```

**Sorts** paths from shortest to longest using sort.Slice

```
func(i, j int) 
```
bool is a **comparison** function it returns true if path [i] is shorter than path [j]

```
Before sort: [[start,B,C,end], [start,A,end], [start,D,E,F,end]]
After sort:  [[start,A,end], [start,B,C,end], [start,D,E,F,end]]
```

```
	bestTurns := int(^uint(0) >> 1) // MaxInt
```
```
^uint(0) -> flips all bits to 1 (max uint)
```

```
>> 1 -> shifts to the right (makes it max int)
```
Sets bestTurns to the maximum possible value (initialized to a very large number)

```
bestcounts := make([]int, len(paths))
```
Creates a slice to store the best ant distribution counts found

```
for k := 1; k <= len(paths); k++
```
Loops through trying 1 path, then 2 paths, then 3 paths etc.

if there are 5 paths total:

```
k=1: Try using only the shortest path

k=2: Try using the 2 shortest paths

k=3: Try using the 3 shortest paths

etc
```

```
counts := o.distributeAnts(paths[:k])
```
calls distributeAnts to distribute ants among the first k paths.\
Returns a slice of counts(how many ants per path)

example:

```
paths[:2] = [[start,A,end], [start,B,C,end]]
counts = [7, 3]  // Path1 gets 7 ants, Path2 gets 3 ants
```

```
turns := o.calcTurns(paths[:k], counts)
```

Calculates how many total turns this distribution would take

```
		if turns < bestTurns {
			bestTurns = turns
			bestCounts = make([]int, len(paths))
			copy(bestCounts, counts)
		}
```

```
turns < bestTurns: is this faster?
bestTurns -> is this lower value
Creates a new slice and copy the counts into bestcounts
```

```
// Build assignment, skip paths with 0 ants
result := make([]simulator.PathAssignment, 0, len(paths))
```
Creates an empty slice for the result, with capacity equal to number of paths.

```
	for i, p := range paths {
		if bestCounts[i] > 0 {
			result = append(result, simulator.PathAssignment{
				Path:     p,
				AntCount: bestCounts[i],
			})
		}
	}
```

Loops through all paths and adds only the ones that have ants to the result.

```
If bestCounts = [10, 0, 5]
Result will have: Path1 with 10 ants, Path3 with 5 ants (skip Path2)
```

## distributeAnts
```
func (o *Optimizer) distributeAnts(paths [][]*models.Room) []int {
```

Takes a slice of paths(already sorted), returns counts of ants per path

```
k := len(paths)
```

initialise the number of paths we are using to a variable

```
	sumLenMinus1 := 0
	for _, p := range paths {
		sumLenMinus1 += len(p) - 1
	}
```

Calculates total moves needed for one ant on each path

* ``` len(p) - 1 ``` -> number of moves (rooms - 1)
* Example: Path with 4 rooms takes 3 moves

Example:
```
Path1: [start, A, end] → len=3 → moves=2
Path2: [start, B, C, end] → len=4 → moves=3
sumLenMinus1 = 2 + 3 = 5
```

```
	// T = ceil((antCount + sumLenMinus1) / k)
	T := (o.antCount + sumLenMinus1 + k - 1) / k
```
Calculates target finish time(T) using ceiling division

Example: 
```
T = (antCount + sum of moves) / number of paths
Round UP to nearest integer
```

this balances all paths to finish around the same time.
Example:

```
antCount=10, sumLenMinus1=5, k=2
T = (10 + 5 + 2 - 1) / 2 = 16/2 = 8 turns
```

```
	counts := make([]int, k)
	remaining := o.antCount
```
Creates count slice(all zeros), tracks remaining ants to assign.

```
	for i, p := range paths {
		c := T - (len(p) - 1)
```

Calculates how many ants this path needs to finish at time T.
Longer paths fewer ants
shorter paths get more ants

```
	if remaining > 0 {
		counts[0] += remaining
	}
```
If any ants are left over (due to rounding), assign to shortest path

## calcTurns- Calaculate Total turns 
This function calculates how many turns this distribution will take.

```
func (o *Optimizer) calcTurns(paths [][]*models.Room, counts []int) int {
```

```
	max := 0
	for i, p := range paths {
		if counts[i] == 0 {
			continue
		}
```

Loop through paths, skip ones with no ants.

```
		t := (len(p) - 1) + counts[i]
```

calculates turns for this specific path.

```
Path length 4 → moves = 3
If counts[i] = 5 ants
t = 3 + 5 = 8 turns
```

## Full example

```
// Input
paths = [
    [start, A, end],      // length 3, moves=2
    [start, B, C, end],   // length 4, moves=3
    [start, D, end],      // length 3, moves=2
]
antCount = 10

// Step 1: Sort paths
Sorted: same order (path1 and path3 both length 3)

// Step 2: Try k=1 (only shortest path)
distributeAnts([path1]): T = (10+2+1-1)/1 = 12
counts = [10]
turns = 2+10=12

// Step 3: Try k=2 (first 2 paths)
distributeAnts([path1, path2]): 
sumLenMinus1 = 2+3=5, k=2
T = (10+5+2-1)/2 = 16/2=8
counts = [6, 2] (8-2=6, 8-3=5 but remaining=4 so 2)
remaining = 10-6-2=2
counts[0] += 2 → [8, 2]
turns = max(2+8=10, 3+2=5) = 10

// Step 4: Try k=3 (all paths)
distributeAnts([path1, path2, path3]):
sumLenMinus1 = 2+3+2=7, k=3
T = (10+7+3-1)/3 = 19/3=7 (rounded down)
counts = [5, 4, 5] (7-2=5, 7-3=4, 7-2=5)
remaining = 10-14=-4 (already distributed)
turns = max(2+5=7, 3+4=7, 2+5=7) = 7

// Step 5: Choose best (k=3 with 7 turns)
Result: Path1:5 ants, Path2:4 ants, Path3:5 ants
```