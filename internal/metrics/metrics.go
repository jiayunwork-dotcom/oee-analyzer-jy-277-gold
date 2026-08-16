// Package metrics 计算单条生产记录的 OEE 指标。
package metrics

// Record 是一条生产记录（时间单位：分钟，节拍：分钟/件）。
type Record struct {
	PlannedTime float64 // 计划生产时间
	Downtime    float64 // 停机时间
	IdealCycle  float64 // 理想节拍（分钟/件）
	TotalCount  int     // 总产量
	GoodCount   int     // 良品数
}

// RunTime 运行时间 = 计划生产时间 − 停机时间。
func (r Record) RunTime() float64 {
	return r.PlannedTime - r.Downtime
}

// Availability 可用率 = 运行时间 / 计划生产时间；计划时间为 0 时返回 0。
func (r Record) Availability() float64 {
	if r.PlannedTime == 0 {
		return 0
	}
	return r.RunTime() / r.PlannedTime
}

// Performance 表现性 = (理想节拍 × 总产量) / 运行时间。
func (r Record) Performance() float64 {
	rt := r.RunTime()
	if rt <= 0 || r.TotalCount == 0 {
		return 0
	}
	return (r.IdealCycle * float64(r.TotalCount)) / rt
}

// Quality 良率 = 良品数 / 总产量；总产量为 0 时返回 0。
func (r Record) Quality() float64 {
	if r.TotalCount == 0 {
		return 0
	}
	return float64(r.GoodCount) / float64(r.TotalCount)
}

// OEE = 可用率 × 表现性 × 良率。
func (r Record) OEE() float64 {
	return r.Availability() * r.Performance() * r.Quality()
}
