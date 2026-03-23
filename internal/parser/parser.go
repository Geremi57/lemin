package parser

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func ReadFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func ParseAnts(line string) (int, error) {
	ants, err := strconv.Atoi(line)
	if err != nil || ants <= 0 {
		return 0, fmt.Errorf("ERROR:Invalid data format")
	}
	return ants, nil
}
