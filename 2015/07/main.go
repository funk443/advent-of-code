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
	"strconv"
	"strings"
)

type solver struct {
	wires    map[string]string
	firstAns string
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{wires: map[string]string{}})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	for _, str := range raw {
		segments := strings.Split(str, " -> ")
		if len(segments) != 2 {
			return fmt.Errorf("invalid input: %s", str)
		}

		trimed := make([]string, len(segments))
		for i, seg := range segments {
			trimed[i] = strings.TrimSpace(seg)
		}

		s.wires[trimed[1]] = trimed[0]
	}

	return nil
}

func (s *solver) Solve1() (string, error) {
	res, err := s.resolve("a")
	if err != nil {
		return "", err
	}

	s.firstAns = strconv.Itoa(int(res))
	return s.firstAns, nil
}

func (s *solver) Solve2() (string, error) {
	s.wires["b"] = s.firstAns

	res, err := s.resolve("a")
	if err != nil {
		return "", err
	}
	return strconv.Itoa(int(res)), nil
}

func (s *solver) resolve(target string) (uint16, error) {
	if val, err := strconv.Atoi(target); err == nil {
		return uint16(val), nil
	}

	values := map[string]uint16{}
	for {
		if _, ok := values[target]; ok {
			break
		}

		for dst, src := range s.wires {
			if _, ok := values[dst]; ok {
				continue
			}

			if after, found := strings.CutPrefix(src, "NOT "); found {
				if val, err := strconv.Atoi(after); err == nil {
					values[dst] = ^uint16(val)
				} else if val, ok := values[after]; ok {
					values[dst] = ^val
				}
				continue
			}

			if isSimpleAssignment(src) {
				if val, err := strconv.Atoi(src); err == nil {
					values[dst] = uint16(val)
				} else if val, ok := values[src]; ok {
					values[dst] = val
				}
				continue
			}

			segments := strings.Split(src, " ")
			if len(segments) != 3 {
				return 0, fmt.Errorf("invalid input: %s", src)
			}

			var a uint16
			if val, err := strconv.Atoi(segments[0]); err == nil {
				a = uint16(val)
			} else if val, ok := values[segments[0]]; ok {
				a = val
			} else {
				continue
			}

			var b uint16
			if val, err := strconv.Atoi(segments[2]); err == nil {
				b = uint16(val)
			} else if val, ok := values[segments[2]]; ok {
				b = val
			} else {
				continue
			}

			switch segments[1] {
			case "AND":
				values[dst] = a & b

			case "OR":
				values[dst] = a | b

			case "LSHIFT":
				values[dst] = a << b

			case "RSHIFT":
				values[dst] = a >> b

			default:
				return 0, fmt.Errorf("unrecognized operation: %s", segments[1])
			}
		}
	}

	return values[target], nil
}

func isSimpleAssignment(s string) bool {
	return !strings.Contains(s, "NOT") &&
		!strings.Contains(s, "AND") &&
		!strings.Contains(s, "OR") &&
		!strings.Contains(s, "LSHIFT") &&
		!strings.Contains(s, "RSHIFT")
}
