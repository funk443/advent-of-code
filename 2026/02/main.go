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
)

const numColors = 6

type solver struct {
	instructions []int
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	for _, r := range raw[0] {
		var val int
		switch r {
		case 'r':
			val = 0
		case 'o':
			val = 1
		case 'y':
			val = 2
		case 'g':
			val = 3
		case 'b':
			val = 4
		case 'v':
			val = 5
		default:
			return fmt.Errorf("unknown color: %c", r)
		}

		s.instructions = append(s.instructions, val)
	}
	return nil
}

func (s *solver) Solve1() (string, error) {
	traveled := 0
	for _, x := range s.instructions {
		rem := traveled % numColors
		switch {
		case rem == x:
			traveled += numColors
		case rem > x:
			traveled += numColors - rem + x
		default:
			traveled += x - rem
		}
	}

	return strconv.Itoa(traveled), nil
}

func (s *solver) Solve2() (string, error) {
	colors := map[int]struct{}{}
	for _, x := range s.instructions {
		if x == 0 {
			colors[numColors] = struct{}{}
		} else {
			colors[x] = struct{}{}
		}
	}

	colorDists := []int{}
	for k, _ := range colors {
		colorDists = append(colorDists, k)
	}
	slices.Sort(colorDists)

	correction := 0
	for i := 1; i < len(colorDists); i++ {
		correction += colorDists[i-1] - colorDists[i]
	}

	return strconv.Itoa(len(s.instructions)*numColors + correction), nil
}
