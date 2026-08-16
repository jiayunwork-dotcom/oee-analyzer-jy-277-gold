// Package parse 解析生产记录 CSV 为 metrics.Record 列表。
package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"oee-analyzer/internal/metrics"
)

var wantCols = []string{"planned", "downtime", "ideal_cycle", "total", "good"}

// cleanCell 去除首尾空白与可能的 UTF-8 BOM（EF BB BF），避免首列被 BOM 污染。
func cleanCell(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "\ufeff")
	return s
}

// ParseCSV 解析带表头的 CSV：planned,downtime,ideal_cycle,total,good。
func ParseCSV(r io.Reader) ([]metrics.Record, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty csv")
	}
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[strings.ToLower(cleanCell(h))] = i
	}
	for _, c := range wantCols {
		if _, ok := idx[c]; !ok {
			return nil, fmt.Errorf("missing column %q", c)
		}
	}
	var recs []metrics.Record
	for ln, row := range rows[1:] {
		rec, err := parseRow(row, idx)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", ln+2, err)
		}
		recs = append(recs, rec)
	}
	return recs, nil
}

func parseRow(row []string, idx map[string]int) (metrics.Record, error) {
	get := func(name string) string {
		i, ok := idx[name]
		if !ok || i >= len(row) {
			return ""
		}
		return cleanCell(row[i])
	}
	planned, err := strconv.ParseFloat(get("planned"), 64)
	if err != nil {
		return metrics.Record{}, fmt.Errorf("invalid planned %q", get("planned"))
	}
	downtime, err := strconv.ParseFloat(get("downtime"), 64)
	if err != nil {
		return metrics.Record{}, fmt.Errorf("invalid downtime %q", get("downtime"))
	}
	cycle, err := strconv.ParseFloat(get("ideal_cycle"), 64)
	if err != nil {
		return metrics.Record{}, fmt.Errorf("invalid ideal_cycle %q", get("ideal_cycle"))
	}
	total, err := strconv.Atoi(get("total"))
	if err != nil {
		return metrics.Record{}, fmt.Errorf("invalid total %q", get("total"))
	}
	good, err := strconv.Atoi(get("good"))
	if err != nil {
		return metrics.Record{}, fmt.Errorf("invalid good %q", get("good"))
	}
	return metrics.Record{
		PlannedTime: planned,
		Downtime:    downtime,
		IdealCycle:  cycle,
		TotalCount:  total,
		GoodCount:   good,
	}, nil
}
