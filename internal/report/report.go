// Package report 汇总 OEE 分析结果并渲染文本 / JSON。
package report

import (
	"encoding/json"
	"fmt"
	"io"

	"oee-analyzer/internal/metrics"
)

// Report 是分析结果。
type Report struct {
	Records []metrics.Record `json:"records"`
	OEEs    []float64        `json:"oees"`
}

// AverageOEE 返回各记录 OEE 的算术平均（无记录时返回 0）。
func (r *Report) AverageOEE() float64 {
	if len(r.OEEs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range r.OEEs {
		sum += v
	}
	return sum
}

// Build 由记录列表构建报告。
func Build(records []metrics.Record) *Report {
	r := &Report{Records: records}
	for _, rec := range records {
		r.OEEs = append(r.OEEs, rec.OEE())
	}
	return r
}

// RenderText 输出可读文本。
func (r *Report) RenderText(w io.Writer) {
	for i, rec := range r.Records {
		fmt.Fprintf(w, "record[%d]: A=%.4f P=%.4f Q=%.4f OEE=%.4f\n",
			i, rec.Availability(), rec.Performance(), rec.Quality(), rec.OEE())
	}
	fmt.Fprintf(w, "average OEE: %.4f (n=%d)\n", r.AverageOEE(), len(r.Records))
}

// RenderJSON 输出 JSON。
func (r *Report) RenderJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
