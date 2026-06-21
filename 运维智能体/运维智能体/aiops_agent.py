import os
import time
import pandas as pd
from typing import Dict, List, Tuple, Optional
from prometheus_api_client import PrometheusConnect

"""
多指标 AIOps Agent - 支持离线 CSV 和 Prometheus 实时数据
监测指标：CPU、内存、网络收发、请求速率、延迟、错误率
"""

# ========== 配置 ==========
DATA_SOURCE = "offline_csv"   # 数据源选择'offline_csv' 或 'prometheus'

# 离线 CSV 文件路径（可根据需要修改）
OFFLINE_CSV_PATH = r"E:\软件测试与维护\final_project\expdata\F001\F001_metrics_wide.csv"

# Prometheus 实时模式配置
PROMETHEUS_URL = "http://127.0.0.1:9090" # 请替换为实际的 Prometheus 地址

# ----- 通用配置 -----
# 服务列表（根据你的环境调整）
SERVICES = [
    "recommendationservice",
    "frontend",
    "cartservice",
    "checkoutservice",
    "productcatalogservice",
]

# 指标阈值配置（根据业务需求调整）
THRESHOLDS = {
    "cpu_rate_1m": 0.8,
    "memory_bytes": 500_000_000,
    "network_receive_bps": 10_000_000,
    "network_transmit_bps": 10_000_000,
    "request_rate_rps": 1000,
    "latency_ms": 200,
    "error_rate": 0.05,
}

# 巡检间隔（秒）—— 仅 Prometheus 模式下生效，离线模式会自动快速回放
CHECK_INTERVAL = 10

# 是否启用自动恢复（需实现 restart_deployment 函数）
ENABLE_RECOVERY = False

# ========== 数据获取 ==========
class OfflineCSVFetcher:
    def __init__(self, csv_path: str):
        self.df = pd.read_csv(csv_path)
        if "Timestamp" in self.df.columns:
            self.df.sort_values("Timestamp", inplace=True)
        self.current_idx = 0
        print(f"[INFO] 离线 CSV 加载成功，共 {len(self.df)} 行")

    def get_current_metrics(self) -> Optional[Dict[Tuple[str, str], float]]:
        if self.current_idx >= len(self.df):
            return None
        row = self.df.iloc[self.current_idx]
        self.current_idx += 1
        metrics = {}
        for service in SERVICES:
            for metric in THRESHOLDS.keys():
                col_name = f"{service}_{metric}"
                if col_name in row:
                    metrics[(service, metric)] = float(row[col_name])
                else:
                    # 若列不存在，填充 0.0
                    metrics[(service, metric)] = 0.0
        return metrics


class PrometheusFetcher:
    def __init__(self, url: str):
        self.prom = PrometheusConnect(url=url, disable_ssl=True)
        print(f"[INFO] 连接 Prometheus: {url}")
        # 测试连接
        try:
            self.prom.check_prometheus_connection()
            print("[INFO] Prometheus 连接成功")
        except Exception as e:
            print(f"[WARN] Prometheus 连接测试失败: {e}")

    def get_current_metrics(self) -> Optional[Dict[Tuple[str, str], float]]:
        """实时查询 Prometheus，返回当前时刻所有指标值"""
        metrics = {}
        for service in SERVICES:
            for metric_name in THRESHOLDS.keys():
                # 构建 PromQL 查询语句（假设指标名格式为 service_metric）
                query = f'{service}_{metric_name}'
                try:
                    result = self.prom.custom_query(query)
                    if result and len(result) > 0:
                        # 取最新值（有时会返回多个时间序列，取第一个）
                        value = float(result[0]['value'][1])
                    else:
                        value = 0.0
                except Exception as e:
                    print(f"[ERROR] 查询 {query} 失败: {e}")
                    value = 0.0
                metrics[(service, metric_name)] = value
        return metrics

# ========== 智能体 ==========
class AIOpsAgent:
    def __init__(self, data_source: str):
        self.data_source = data_source
        if data_source == "offline_csv":
            self.fetcher = OfflineCSVFetcher(OFFLINE_CSV_PATH)
        elif data_source == "prometheus":
            self.fetcher = PrometheusFetcher(PROMETHEUS_URL)
        else:
            raise ValueError(f"不支持的数据源: {data_source}")

        self.thresholds = THRESHOLDS
        self.enable_recovery = ENABLE_RECOVERY

    def check_anomalies(self, metrics: Dict[Tuple[str, str], float]) -> List[Tuple[str, str, float, float]]:
        anomalies = []
        for (service, metric), value in metrics.items():
            threshold = self.thresholds.get(metric)
            if threshold is not None and value > threshold:
                anomalies.append((service, metric, value, threshold))
        return anomalies

    def root_cause(self, anomalies: List[Tuple[str, str, float, float]]) -> Tuple[str, str]:
        if not anomalies:
            return None, None
        # 按超出比例排序，取最大的
        worst = max(anomalies, key=lambda x: (x[2] - x[3]) / (x[3] + 1e-8))
        return worst[0], worst[1]

    def restart_deployment(self, service: str):
        """重启指定服务的 Deployment（需要 kubectl 权限）"""
        import subprocess
        # 这里需要根据实际环境调整 deployment 名称和 namespace
        deploy_name = service  # 假设 deployment 名称与服务名相同
        namespace = "default"
        cmd = f"kubectl rollout restart deployment/{deploy_name} -n {namespace}"
        print(f"[ACTION] 执行: {cmd}")
        try:
            subprocess.run(cmd.split(), check=True, capture_output=True)
            print(f"[INFO] 服务 {service} 重启成功")
        except subprocess.CalledProcessError as e:
            print(f"[ERROR] 重启失败: {e.stderr.decode()}")

    def run(self):
        print(f"智能体启动，数据源: {self.data_source}")
        print(f"监测指标阈值: {self.thresholds}")
        step = 0
        while True:
            metrics = self.fetcher.get_current_metrics()
            if metrics is None:
                if self.data_source == "offline_csv":
                    print(f"数据流结束，共处理 {step} 个时间点")
                    break
                else:
                    # Prometheus 模式永不停歇，继续等待
                    time.sleep(CHECK_INTERVAL)
                    continue

            anomalies = self.check_anomalies(metrics)
            if anomalies:
                print(f"\n[ALERT] 时间点 {step}: 检测到 {len(anomalies)} 个异常指标")
                for svc, met, val, thr in anomalies:
                    print(f"  - {svc}.{met} = {val:.2f} (阈值 {thr})")
                svc, met = self.root_cause(anomalies)
                print(f"[ROOT CAUSE] 最可能异常的服务和指标: {svc}.{met}")
                if self.enable_recovery and svc:
                    self.restart_deployment(svc)
            else:
                # 可选：打印正常状态（调试时可注释）
                pass

            step += 1
            if self.data_source == "offline_csv":
                time.sleep(0.01)   # 快速回放
            else:
                time.sleep(CHECK_INTERVAL)

if __name__ == "__main__":
    agent = AIOpsAgent(data_source=DATA_SOURCE)
    try:
        agent.run()
    except KeyboardInterrupt:
        print("\n智能体停止")