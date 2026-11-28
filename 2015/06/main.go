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
	"iter"
	"regexp"
	"strconv"
)

type mode int

const (
	turnOn mode = iota
	turnOff
	toggle
)

type instruction struct {
	mode     mode
	from, to position
}

func (ins instruction) region() iter.Seq[position] {
	return func(yield func(position) bool) {
		for y := ins.from.y; y <= ins.to.y; y++ {
			for x := ins.from.x; x <= ins.to.x; x++ {
				if !yield(position{x: x, y: y}) {
					return
				}
			}
		}
	}
}

type position struct {
	x, y int
}

type solver struct {
	instructions []instruction
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	re := regexp.MustCompile(`(toggle|on|off) (\d+),(\d+) through (\d+),(\d+)`)
	for _, str := range raw {
		invalidInputErr := fmt.Errorf("invalid input: %s", str)

		m := re.FindStringSubmatch(str)
		if m == nil {
			return invalidInputErr
		}

		var err error
		ins := instruction{}
		ins.mode, err = toMode(m[1])
		if err != nil {
			return invalidInputErr
		}

		ins.from, err = toPosition(m[2], m[3])
		if err != nil {
			return invalidInputErr
		}

		ins.to, err = toPosition(m[4], m[5])
		if err != nil {
			return invalidInputErr
		}

		s.instructions = append(s.instructions, ins)
	}

	return nil
}

func (s *solver) Solve1() (string, error) {
	lights := map[position]struct{}{}
	for _, ins := range s.instructions {
		for pos := range ins.region() {
			switch ins.mode {
			case turnOn:
				lights[pos] = struct{}{}

			case turnOff:
				delete(lights, pos)

			case toggle:
				_, ok := lights[pos]
				if ok {
					delete(lights, pos)
				} else {
					lights[pos] = struct{}{}
				}
			}
		}
	}

	return strconv.Itoa(len(lights)), nil
}

func (s *solver) Solve2() (string, error) {
	lights := map[position]int{}
	for _, ins := range s.instructions {
		for pos := range ins.region() {
			switch ins.mode {
			case turnOn:
				lights[pos]++

			case turnOff:
				if lights[pos] > 0 {
					lights[pos]--
				}

			case toggle:
				lights[pos] += 2
			}
		}
	}

	acc := 0
	for _, v := range lights {
		acc += v
	}

	return strconv.Itoa(acc), nil
}

func toMode(s string) (mode, error) {
	switch s {
	case "on":
		return turnOn, nil

	case "off":
		return turnOff, nil

	case "toggle":
		return toggle, nil
	}

	return turnOn, fmt.Errorf("no such mode: %s", s)
}

func toPosition(sx, sy string) (position, error) {
	x, err := strconv.Atoi(sx)
	if err != nil {
		return position{}, err
	}

	y, err := strconv.Atoi(sy)
	if err != nil {
		return position{}, err
	}

	return position{x: x, y: y}, nil
}
