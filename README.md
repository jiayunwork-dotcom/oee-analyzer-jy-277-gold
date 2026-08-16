# oee-analyzer

整体设备效率（OEE）分析 CLI（纯 Go 标准库，离线可用）。

OEE = 可用率(Availability) × 表现性(Performance) × 良率(Quality)。

- 可用率 = 运行时间 / 计划生产时间，其中 运行时间 = 计划生产时间 − 停机时间
- 表现性 = (理想节拍 × 总产量) / 运行时间
- 良率 = 良品数 / 总产量

## 用法

```bash
# 分析一份生产记录 CSV（含表头：planned,downtime,ideal_cycle,total,good）
oee-analyzer analyze --csv example/records.csv

# 单条记录即时计算
oee-analyzer calc --planned 480 --downtime 60 --cycle 1.0 --total 400 --good 380

# 指定输出格式
oee-analyzer analyze --csv example/records.csv --format json
```

除零等异常输入会被安全地置为 0（受控），不会崩溃。
