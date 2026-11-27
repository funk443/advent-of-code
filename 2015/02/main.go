// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"fmt"
	"github.com/funk443/advent-of-code/internal"
	"slices"
	"strconv"
	"strings"
)

type solver struct {
	dimensions [][]int
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	for _, line := range raw {
		segments := strings.Split(line, "x")
		if len(segments) != 3 {
			return fmt.Errorf("bad input line: %s", line)
		}

		nums := []int{}
		for _, segment := range segments {
			num, err := strconv.Atoi(segment)
			if err != nil {
				return fmt.Errorf("bad input line: %s", line)
			}

			nums = append(nums, num)
		}

		slices.Sort(nums)

		s.dimensions = append(s.dimensions, nums)
	}

	return nil
}

func (s *solver) Solve1() (string, error) {
	res := 0

	for _, dim := range s.dimensions {
		x, y, z := dim[0], dim[1], dim[2]
		res += 2*(x*y+y*z+z*x) + x*y
	}

	return strconv.Itoa(res), nil
}

func (s *solver) Solve2() (string, error) {
	res := 0

	for _, dim := range s.dimensions {
		x, y, z := dim[0], dim[1], dim[2]
		res += 2*(x+y) + x*y*z
	}

	return strconv.Itoa(res), nil
}
