package metrictest

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Sample is a single metric sample line (name + labels + value).
type Sample struct {
	Name   string
	Labels map[string]string
	Value  string
}

// Float64 parses the sample Value as a Prometheus float.
func (s Sample) Float64() (float64, error) {
	return parsePromFloat(s.Value)
}

// Snapshot is a parsed view of a Prometheus text exposition payload.
type Snapshot struct {
	Samples []Sample
	byKey   map[string]int
}

// Get returns the sample that exactly matches name and label pairs.
// tags must be provided as [label value] pairs.
func (s Snapshot) Get(name string, tags ...string) (Sample, bool) {
	if s.byKey == nil {
		return Sample{}, false
	}
	key, ok := exactKeyFromPairs(name, tags...)
	if !ok {
		return Sample{}, false
	}
	idx, ok := s.byKey[key]
	if !ok {
		return Sample{}, false
	}
	return s.Samples[idx], true
}

// Find returns all samples with the given name whose label set is a superset of
// the provided [label value] pairs.
func (s Snapshot) Find(name string, tags ...string) []Sample {
	want, ok := mapFromPairs(tags...)
	if !ok {
		return nil
	}

	out := make([]Sample, 0, 1)
	for _, sample := range s.Samples {
		if sample.Name != name {
			continue
		}
		if !labelsContainAll(sample.Labels, want) {
			continue
		}
		out = append(out, sample)
	}
	return out
}

// One returns exactly one sample matching Find(name, tags...), or an error if
// it finds zero or multiple matches.
func (s Snapshot) One(name string, tags ...string) (Sample, error) {
	matches := s.Find(name, tags...)
	switch len(matches) {
	case 0:
		return Sample{}, fmt.Errorf("metrictest: sample not found: %s%s", name, formatPairs(tags...))
	case 1:
		return matches[0], nil
	default:
		return Sample{}, fmt.Errorf(
			"metrictest: sample not unique: %s%s (matches=%d)",
			name,
			formatPairs(tags...),
			len(matches),
		)
	}
}

func labelsContainAll(got map[string]string, want map[string]string) bool {
	if len(want) == 0 {
		return true
	}
	if len(got) == 0 {
		return false
	}
	for k, v := range want {
		if gotv, ok := got[k]; !ok || gotv != v {
			return false
		}
	}
	return true
}

func exactKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.Grow(len(name) + 2 + len(keys)*8)
	sb.WriteString(name)
	sb.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(k)
		sb.WriteString(`="`)
		sb.WriteString(labels[k])
		sb.WriteByte('"')
	}
	sb.WriteByte('}')
	return sb.String()
}

func exactKeyFromPairs(name string, tags ...string) (string, bool) {
	m, ok := mapFromPairs(tags...)
	if !ok {
		return "", false
	}
	return exactKey(name, m), true
}

func mapFromPairs(tags ...string) (map[string]string, bool) {
	if len(tags) == 0 {
		return nil, true
	}
	if len(tags)%2 != 0 {
		return nil, false
	}
	m := make(map[string]string, len(tags)/2)
	for i := 0; i < len(tags); i += 2 {
		m[tags[i]] = tags[i+1]
	}
	return m, true
}

func formatPairs(tags ...string) string {
	if len(tags) == 0 {
		return ""
	}
	if len(tags)%2 != 0 {
		return " (invalid label/value pairs)"
	}
	m, _ := mapFromPairs(tags...)
	keys := slices.Collect(maps.Keys(m))
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(k)
		sb.WriteString(`="`)
		sb.WriteString(m[k])
		sb.WriteByte('"')
	}
	sb.WriteByte('}')
	return sb.String()
}

func parsePromFloat(token string) (float64, error) {
	switch token {
	case "+Inf", "Inf":
		return math.Inf(1), nil
	case "-Inf":
		return math.Inf(-1), nil
	case "NaN":
		return math.NaN(), nil
	default:
		f, err := strconv.ParseFloat(token, 64)
		if err != nil {
			return 0, fmt.Errorf("metrictest: invalid sample value %q: %w", token, err)
		}
		return f, nil
	}
}
