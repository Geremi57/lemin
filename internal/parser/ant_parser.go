package parser

import (
	"fmt"
	"strconv"
)

func ParseAnts(line string) (int, error) {
	ants, err := strconv.Atoi(line)
	if err != nil || ants <= 0 {
		return 0, fmt.Errorf("ERROR:Invalid data format")
	}
	return ants, nil
}
