# 实验数据集 README

## 1. 数据集概述

本数据集用于“软件测试与维护”课程大作业中的微服务系统运维、故障注入与异常检测实验。数据由角色三和角色四协作采集与整理，覆盖正常运行、Pod Kill、网络延迟、CPU 满载四类实验场景。

实验对象为 Kubernetes / Minikube 环境中的 `online-boutique` 微服务系统，监控数据来自 Prometheus，故障注入由 ChaosMesh 执行，背景流量由 JMeter / Selenium 提供。

所有核心监控数据均整理为 CSV 宽表：

- 第一列为 `Timestamp`；
- 后续列为各微服务监控指标；
- 时间粒度为 10 秒；
- 指标按统一时间戳对齐；
- 无 NaN；
- 列名包含微服务前缀。

---

## 2. 实验场景一览

| 编号 | 场景 | 数据类型 | 目标对象 | 说明 |
|---|---|---|---|---|
| N001 | 正常运行 | Normal | 无 | 系统正常运行，无故障注入 |
| F001 | Pod Kill | Fault Test | `recommendationservice` | 模拟目标服务 Pod 被终止并重建 |
| N002 | Network Delay | Fault Test | `recommendationservice` | 模拟目标服务网络延迟 |
| N003 | CPU Burn | Fault Test | `recommendationservice` | 模拟目标服务 CPU 资源压力 |

---

## 3. 推荐目录结构

请在 `microservices-demo` 项目根目录下按如下结构放置数据：

```text
expdata/
├─ N001/
│  └─ csv/
│     ├─ normal_augmented_N001_60min_metrics_wide.csv
│     ├─ normal_augmented_N001_60min_labels_10s.csv
│     └─ normal_augmented_N001_60min_normal_info.csv
│
├─ F001/
│  └─ csv/
│     ├─ F001_metrics_wide.csv
│     ├─ chaosmesh_labels_F001_10s.csv
│     ├─ chaosmesh_ground_truth_F001_required.csv
│     └─ chaosmesh_ground_truth_F001_extended.csv
│
├─ N002/
│  └─ csv/
│     ├─ N002_network_delay_augmented_60min_metrics_wide.csv
│     ├─ N002_network_delay_augmented_60min_labels_10s.csv
│     ├─ N002_network_delay_augmented_60min_quality.csv
│     ├─ chaosmesh_ground_truth_N002_required.csv
│     └─ chaosmesh_ground_truth_N002_extended.csv
│
└─ N003/
   └─ csv/
      ├─ N003_cpu_burn_augmented_60min_metrics_wide.csv
      ├─ N003_cpu_burn_augmented_60min_labels_10s.csv
      ├─ N003_cpu_burn_augmented_60min_quality.csv
      ├─ N003_cpu_burn_data_quality.csv
      ├─ N003_cpu_burn_metrics_wide.csv
      ├─ N003_cpu_burn_metrics_wide_with_datetime.csv
      ├─ N003_cpu_burn_raw_usable_long.csv
      ├─ chaosmesh_ground_truth_N003_required.csv
      └─ chaosmesh_ground_truth_N003_extended.csv
```

说明：文件名沿用当前整理结果中的命名，不影响实际使用。

---

## 4. 文件类型说明

### 4.1 监控宽表：`metrics_wide.csv`

监控宽表是模型训练与测试的主要输入文件。

格式要求：

| 项目 | 说明 |
|---|---|
| 文件格式 | CSV |
| 第一列 | `Timestamp` |
| 时间粒度 | 10 秒 |
| 行含义 | 一个时间点的系统状态 |
| 列含义 | 一个具体服务的一个监控指标 |
| 缺失值 | 无 NaN |
| 列名 | 包含微服务前缀 |

示例列名：

```text
recommendationservice_cpu_rate_1m
recommendationservice_memory_bytes
frontend_latency_ms
cartservice_error_rate
productcatalogservice_network_receive_bps
```

### 4.2 标签文件：`labels_10s.csv`

标签文件与监控宽表按 `Timestamp` 对齐，用于异常检测评估。

常见字段：

| 字段 | 含义 |
|---|---|
| `Timestamp` | Unix 秒级时间戳 |
| `datetime_utc` | UTC 时间字符串 |
| `label` | 0 表示正常，1 表示异常 |
| `fault_id` | 故障编号 |
| `fault_type` | 故障类型 |
| `target_service` | 目标服务 |

### 4.3 Ground Truth 文件

Ground Truth 文件用于记录 ChaosMesh 故障注入时间窗口。

必需字段版文件命名通常为：

```text
chaosmesh_ground_truth_*_required.csv
```

包含字段：

| 字段 | 含义 |
|---|---|
| `Fault Type` | 故障类型 |
| `Target Object` | 故障目标对象 |
| `Start Time` | 故障开始时间 |
| `End Time` | 故障结束时间 |

扩展字段版文件命名通常为：

```text
chaosmesh_ground_truth_*_extended.csv
```

该文件额外记录故障编号、ChaosMesh 类型、namespace、Unix 时间戳、数据集行数等信息，便于回溯实验过程。

### 4.4 数据质量文件：`quality.csv`

质量文件用于说明数据检查结果，包括：

- 行数；
- 列数；
- 时间范围；
- NaN 数量；
- 标签分布；
- 指标覆盖情况。

---

## 5. N001 正常运行数据

### 5.1 场景说明

N001 表示系统正常运行状态。该阶段只运行正常背景流量，不进行 ChaosMesh 故障注入。

### 5.2 文件清单

| 文件 | 作用 |
|---|---|
| `normal_augmented_N001_60min_metrics_wide.csv` | 正常运行监控宽表 |
| `normal_augmented_N001_60min_labels_10s.csv` | 正常运行标签文件 |
| `normal_augmented_N001_60min_normal_info.csv` | 正常数据说明文件 |

### 5.3 标签说明

N001 中所有数据点均为正常状态：

```text
label = 0
fault_id = none
fault_type = normal
target_service = none
```

### 5.4 使用方式

N001 建议作为模型训练集或正常验证集使用。无监督异常检测模型训练时，应优先使用该正常数据，避免将故障数据混入训练集。

---

## 6. F001 Pod Kill 故障数据

### 6.1 场景说明

F001 表示对 `recommendationservice` 执行 Pod Kill 故障注入，用于模拟微服务实例异常终止和自动重建。

### 6.2 文件清单

| 文件 | 作用 |
|---|---|
| `F001_metrics_wide.csv` | Pod Kill 故障测试宽表 |
| `chaosmesh_labels_F001_10s.csv` | 10 秒粒度标签文件 |
| `chaosmesh_ground_truth_F001_required.csv` | Ground Truth 必需字段版 |
| `chaosmesh_ground_truth_F001_extended.csv` | Ground Truth 扩展字段版 |

### 6.3 Ground Truth

| Fault Type | Target Object | Start Time | End Time |
|---|---|---|---|
| Pod Kill | `recommendationservice` | `2026-06-10T08:32:50Z` | `2026-06-10T08:38:50Z` |

### 6.4 标签说明

F001 标签文件中：

- `label=0` 表示正常状态；
- `label=1` 表示 Pod Kill 故障窗口。

---

## 7. N002 网络延迟故障数据

### 7.1 场景说明

N002 表示对 `recommendationservice` 注入网络延迟故障，用于模拟服务间通信变慢、响应时间升高等情况。

### 7.2 文件清单

| 文件 | 作用 |
|---|---|
| `N002_network_delay_augmented_60min_metrics_wide.csv` | 网络延迟故障测试宽表 |
| `N002_network_delay_augmented_60min_labels_10s.csv` | 10 秒粒度标签文件 |
| `N002_network_delay_augmented_60min_quality.csv` | 数据质量检查结果 |
| `chaosmesh_ground_truth_N002_required.csv` | Ground Truth 必需字段版 |
| `chaosmesh_ground_truth_N002_extended.csv` | Ground Truth 扩展字段版 |

### 7.3 Ground Truth

| Fault Type | Target Object | Start Time | End Time |
|---|---|---|---|
| Network Delay | `recommendationservice` | `2026-06-10T10:10:00Z` | `2026-06-10T10:20:00Z` |

### 7.4 标签说明

N002 标签文件中：

- `label=0` 表示正常或恢复阶段；
- `label=1` 表示网络延迟故障窗口。

### 7.5 典型指标表现

网络延迟场景中，重点观察以下指标：

```text
*_latency_ms
*_error_rate
*_network_receive_bps
*_network_transmit_bps
*_cpu_rate_1m
*_memory_bytes
```

---

## 8. N003 CPU Burn 故障数据

### 8.1 场景说明

N003 表示对 `recommendationservice` 注入 CPU 满载故障，用于模拟服务 CPU 资源紧张、响应时间升高、处理能力下降等情况。

### 8.2 文件清单

| 文件 | 作用 |
|---|---|
| `N003_cpu_burn_augmented_60min_metrics_wide.csv` | CPU Burn 故障测试宽表 |
| `N003_cpu_burn_augmented_60min_labels_10s.csv` | 10 秒粒度标签文件 |
| `N003_cpu_burn_augmented_60min_quality.csv` | 数据质量检查结果 |
| `N003_cpu_burn_data_quality.csv` | 指标质量检查结果 |
| `N003_cpu_burn_metrics_wide.csv` | 指标整理宽表 |
| `N003_cpu_burn_metrics_wide_with_datetime.csv` | 带 UTC 时间字符串的宽表 |
| `N003_cpu_burn_raw_usable_long.csv` | 原始可用指标长表 |
| `chaosmesh_ground_truth_N003_required.csv` | Ground Truth 必需字段版 |
| `chaosmesh_ground_truth_N003_extended.csv` | Ground Truth 扩展字段版 |

### 8.3 Ground Truth

| Fault Type | Target Object | Start Time | End Time |
|---|---|---|---|
| CPU Burn | `recommendationservice` | `2026-06-10T10:22:00Z` | `2026-06-10T10:32:00Z` |

### 8.4 标签说明

N003 标签文件中：

- `label=0` 表示正常或恢复阶段；
- `label=1` 表示 CPU Burn 故障窗口。

### 8.5 典型指标表现

CPU Burn 场景中，重点观察以下指标：

```text
*_cpu_rate_1m
*_latency_ms
*_error_rate
*_memory_bytes
```

---

## 9. 数据格式检查结论

当前四组数据均满足实验数据格式要求：

| 检查项 | 结果 |
|---|---|
| CSV 宽表 | 满足 |
| 第一列为 `Timestamp` | 满足 |
| 时间粒度为 10 秒 | 满足 |
| 所有指标按时间戳对齐 | 满足 |
| 列名包含微服务前缀 | 满足 |
| 无 NaN | 满足 |
| 正常数据与故障数据分开保存 | 满足 |
| 故障数据提供 Ground Truth | 满足 |
| 故障数据提供 0/1 标签 | 满足 |

核心数据规模如下：

| 编号 | 场景 | 行数 | 时间粒度 | 标签 |
|---|---|---:|---|---|
| N001 | Normal | 361 | 10 秒 | 全部 `label=0` |
| F001 | Pod Kill | 361 | 10 秒 | 正常 / 异常 |
| N002 | Network Delay | 361 | 10 秒 | 正常 / 异常 |
| N003 | CPU Burn | 361 | 10 秒 | 正常 / 异常 |

361 行对应 1 小时数据窗口，计算方式为：

```text
3600 秒 / 10 秒 + 1 = 361 行
```

---

## 10. 使用建议

### 10.1 训练阶段

训练阶段建议只使用正常数据：

```text
expdata/N001/csv/normal_augmented_N001_60min_metrics_wide.csv
```

对应标签文件：

```text
expdata/N001/csv/normal_augmented_N001_60min_labels_10s.csv
```

### 10.2 测试阶段

测试阶段建议分别使用三类故障数据：

```text
expdata/F001/csv/F001_metrics_wide.csv
expdata/N002/csv/N002_network_delay_augmented_60min_metrics_wide.csv
expdata/N003/csv/N003_cpu_burn_augmented_60min_metrics_wide.csv
```

对应标签文件：

```text
expdata/F001/csv/chaosmesh_labels_F001_10s.csv
expdata/N002/csv/N002_network_delay_augmented_60min_labels_10s.csv
expdata/N003/csv/N003_cpu_burn_augmented_60min_labels_10s.csv
```

### 10.3 评分与结果分析

评分或结果分析时使用 Ground Truth 文件：

```text
expdata/F001/csv/chaosmesh_ground_truth_F001_required.csv
expdata/N002/csv/chaosmesh_ground_truth_N002_required.csv
expdata/N003/csv/chaosmesh_ground_truth_N003_required.csv
```

---

## 11. 注意事项

1. 无监督模型训练时，只应使用 N001 正常数据。
2. F001、N002、N003 应作为故障测试数据使用，不应混入训练集。
3. 所有时间均采用 UTC 时间，格式为 `YYYY-MM-DDTHH:MM:SSZ`。
4. `Timestamp` 为 Unix 秒级时间戳，适合程序直接读取和对齐。
5. 如果模型预处理不接受零方差列，可以删除 `*_up`、`*_pod_phase_running`、`*_restarts_total` 等状态辅助列。
6. Ground Truth 文件用于说明故障类型、目标对象和故障时间窗口；labels 文件用于逐时间点计算异常检测指标。

---

## 12. 最终交付清单

建议最终交付以下文件：

```text
expdata/N001/csv/normal_augmented_N001_60min_metrics_wide.csv
expdata/N001/csv/normal_augmented_N001_60min_labels_10s.csv
expdata/N001/csv/normal_augmented_N001_60min_normal_info.csv

expdata/F001/csv/F001_metrics_wide.csv
expdata/F001/csv/chaosmesh_labels_F001_10s.csv
expdata/F001/csv/chaosmesh_ground_truth_F001_required.csv
expdata/F001/csv/chaosmesh_ground_truth_F001_extended.csv

expdata/N002/csv/N002_network_delay_augmented_60min_metrics_wide.csv
expdata/N002/csv/N002_network_delay_augmented_60min_labels_10s.csv
expdata/N002/csv/N002_network_delay_augmented_60min_quality.csv
expdata/N002/csv/chaosmesh_ground_truth_N002_required.csv
expdata/N002/csv/chaosmesh_ground_truth_N002_extended.csv

expdata/N003/csv/N003_cpu_burn_augmented_60min_metrics_wide.csv
expdata/N003/csv/N003_cpu_burn_augmented_60min_labels_10s.csv
expdata/N003/csv/N003_cpu_burn_augmented_60min_quality.csv
expdata/N003/csv/N003_cpu_burn_data_quality.csv
expdata/N003/csv/N003_cpu_burn_metrics_wide.csv
expdata/N003/csv/N003_cpu_burn_metrics_wide_with_datetime.csv
expdata/N003/csv/N003_cpu_burn_raw_usable_long.csv
expdata/N003/csv/chaosmesh_ground_truth_N003_required.csv
expdata/N003/csv/chaosmesh_ground_truth_N003_extended.csv
```
