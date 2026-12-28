package metrictest

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// Parse parses Prometheus text exposition data into a Snapshot.
//
// Lines beginning with '#' (e.g. HELP/TYPE) and empty lines are ignored.
func Parse(b []byte) (Snapshot, error) {
	samples := make([]Sample, 0, 64)

	lineNo := 0
	for raw := range bytes.Lines(b) {
		lineNo++
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 || raw[0] == '#' {
			continue
		}

		s, err := parseSampleLine(raw)
		if err != nil {
			return Snapshot{}, fmt.Errorf("metrictest: parse line %d: %w", lineNo, err)
		}
		samples = append(samples, s)
	}

	snap := Snapshot{
		Samples: samples,
		byKey:   make(map[string]int, len(samples)),
	}
	for i, s := range samples {
		key := exactKey(s.Name, s.Labels)
		if _, exists := snap.byKey[key]; exists {
			return Snapshot{}, fmt.Errorf("metrictest: duplicate sample: %s", key)
		}
		snap.byKey[key] = i
	}
	return snap, nil
}

func parseSampleLine(line []byte) (Sample, error) {
	idx := indexOfWhitespace(line)
	if idx == -1 {
		return Sample{}, errors.New("missing value")
	}

	nameAndLabels := line[:idx]
	rest := bytes.TrimSpace(line[idx:])
	if len(rest) == 0 {
		return Sample{}, errors.New("missing value")
	}
	valueTok := firstToken(rest)
	if valueTok == "" {
		return Sample{}, errors.New("missing value")
	}

	name, labels, err := parseNameAndLabels(nameAndLabels)
	if err != nil {
		return Sample{}, err
	}

	return Sample{
		Name:   name,
		Labels: labels,
		Value:  valueTok,
	}, nil
}

func parseNameAndLabels(b []byte) (string, map[string]string, error) {
	open := bytes.IndexByte(b, '{')
	if open == -1 {
		name := string(b)
		if name == "" {
			return "", nil, errors.New("empty metric name")
		}
		return name, nil, nil
	}

	if len(b) == 0 || b[len(b)-1] != '}' {
		return "", nil, errors.New("invalid label set (missing closing brace)")
	}
	if open == 0 {
		return "", nil, errors.New("empty metric name")
	}

	name := string(b[:open])
	labelBytes := b[open+1 : len(b)-1]
	labels, err := parseLabels(labelBytes)
	if err != nil {
		return "", nil, err
	}
	return name, labels, nil
}

func parseLabels(b []byte) (map[string]string, error) {
	if len(b) == 0 {
		return nil, nil
	}

	out := make(map[string]string, 4)
	for i := 0; i < len(b); {
		eq := bytes.IndexByte(b[i:], '=')
		if eq == -1 {
			return nil, errors.New("invalid label (missing '=')")
		}
		eq += i
		if eq == i {
			return nil, errors.New("invalid label (empty name)")
		}

		label := string(b[i:eq])
		i = eq + 1
		if i >= len(b) || b[i] != '"' {
			return nil, fmt.Errorf("invalid label %q (missing opening quote)", label)
		}
		i++

		var sb strings.Builder
		for i < len(b) {
			switch b[i] {
			case '\\':
				if i+1 >= len(b) {
					return nil, fmt.Errorf("invalid label %q (dangling escape)", label)
				}
				sb.WriteByte(b[i])
				sb.WriteByte(b[i+1])
				i += 2
			case '"':
				i++
				goto valueDone
			default:
				sb.WriteByte(b[i])
				i++
			}
		}
		return nil, fmt.Errorf("invalid label %q (missing closing quote)", label)

	valueDone:
		if _, exists := out[label]; exists {
			return nil, fmt.Errorf("duplicate label %q", label)
		}
		out[label] = sb.String()

		if i == len(b) {
			break
		}
		if b[i] != ',' {
			return nil, errors.New("invalid label set (expected ',')")
		}
		i++
	}

	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func indexOfWhitespace(b []byte) int {
	for i, c := range b {
		if c == ' ' || c == '\t' {
			return i
		}
	}
	return -1
}

func firstToken(b []byte) string {
	for i, c := range b {
		if c == ' ' || c == '\t' {
			return string(b[:i])
		}
	}
	return string(b)
}
