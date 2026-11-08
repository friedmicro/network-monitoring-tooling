package main

import (
	"bufio"
	"strconv"
	"strings"
)

func ParseKumaMetrics(body []byte) ([]Monitor, error) {
	var monitors []Monitor
	sc := bufio.NewScanner(strings.NewReader(string(body)))
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "monitor_status{") {
			continue
		}
		if m, ok := parseMonitorStatusLine(line); ok {
			monitors = append(monitors, m)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return monitors, nil
}

func parseMonitorStatusLine(line string) (Monitor, bool) {
	open := strings.IndexByte(line, '{')
	close := strings.IndexByte(line, '}')
	if open < 0 || close <= open {
		return Monitor{}, false
	}
	valStr := strings.TrimSpace(line[close+1:])
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return Monitor{}, false
	}

	labels := parseLabels(line[open+1 : close])
	idStr, ok := labels["monitor_id"]
	if !ok {
		return Monitor{}, false
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return Monitor{}, false
	}
	name, ok := labels["monitor_name"]
	if !ok {
		return Monitor{}, false
	}

	return Monitor{ID: id, Name: name, Status: val, StatusLabel: LabelFor(val)}, true
}

func parseLabels(s string) map[string]string {
	out := make(map[string]string)
	for _, part := range strings.Split(s, ",") {
		eq := strings.IndexByte(part, '=')
		if eq < 0 {
			continue
		}
		k := strings.TrimSpace(part[:eq])
		v := strings.TrimSpace(part[eq+1:])
		out[k] = unescapeLabelValue(v)
	}
	return out
}

func unescapeLabelValue(raw string) string {
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	if !strings.ContainsRune(raw, '\\') {
		return raw
	}
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == '\\' && i+1 < len(raw) {
			switch raw[i+1] {
			case '\\', '"':
				b.WriteByte(raw[i+1])
				i++
				continue
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}
