# 故障注入与 Prometheus 导出操作清单

## 1. 时间安排

建议按下面时间执行：

- `16:23`：第 4 位同学开始 JMeter / Selenium 正常测试
- `16:28`：我开始查看 Prometheus 正常指标
- `16:48`：我执行 ChaosMesh 故障注入
- `T0 + 10min ~ T0 + 11min`：观察故障中指标
- `T0 + 11min ~ T0 + 20min`：故障恢复后继续观察
- `T0 + 20min`：结束本轮实验并导出数据

---

## 2. 主要测试的 Prometheus 查询指令

### 2.1 服务存活
```promql
up
```

### 2.2 CPU
```promql
rate(container_cpu_usage_seconds_total[5m])#4.五分钟CPU使用率

rate(container_cpu_usage_seconds_total{namespace="online-boutique",pod=~"recommendationservice.*"}[1m])
#计算 online-boutique 命名空间下，所有名称以 recommendationservice 开头的 Pod，过去 1 分钟内的 CPU 使用率
```

### 2.3 内存
```promql
sum(container_memory_working_set_bytes) by (container)#6.按容器看内存
```

### 2.4 请求量
```promql
rate(http_requests_total[5m])
```

### 2.5 响应时间 P95
```promql
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

### 2.6 Pod 重启次数
```promql
kube_pod_container_status_restarts_total
```

### 2.7 接收量
```promql
rate(container_network_receive_bytes_total[1m])
```

### 2.8 节点状态
```promql
kube_node_status_condition{condition="Ready",status="true"}
```

---

## 3. 注入 Pod 故障的命令行指令

下面给出三个服务的故障文件，第一次实验建议优先用 `recommendationservice`。

### 3.1 `recommendationservice` 故障文件：做pod杀死

创建文件：

```bash
nano pod-chaos-recommendationservice.yaml
```

写入内容：

```yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: kill-recommendationservice
  namespace: chaos-mesh
spec:
  action: pod-kill
  mode: one
  duration: 60s
  selector:
    namespaces:
      - online-boutique
    labelSelectors:
      app: recommendationservice
```

应用故障：

```bash
kubectl apply -f pod-chaos-recommendationservice.yaml
```

删除故障：

```bash
kubectl delete -f pod-chaos-recommendationservice.yaml
```

删除指定故障对象：

```bash
kubectl delete podchaos kill-recommendationservice -n chaos-mesh
```

---

### 3.2 `emailservice` 故障文件

创建文件：

```bash
nano pod-chaos-emailservice.yaml
```

写入内容：

```yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: kill-emailservice
  namespace: chaos-mesh
spec:
  action: pod-kill
  mode: one
  duration: 60s
  selector:
    namespaces:
      - online-boutique
    labelSelectors:
      app: emailservice
```

应用故障：

```bash
kubectl apply -f pod-chaos-emailservice.yaml
```

删除故障：

```bash
kubectl delete -f pod-chaos-emailservice.yaml
```

删除指定故障对象：

```bash
kubectl delete podchaos kill-emailservice -n chaos-mesh
```

---

### 3.3 `shippingservice` 故障文件

创建文件：

```bash
nano pod-chaos-shippingservice.yaml
```

写入内容：

```yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: kill-shippingservice
  namespace: chaos-mesh
spec:
  action: pod-kill
  mode: one
  duration: 60s
  selector:
    namespaces:
      - online-boutique
    labelSelectors:
      app: shippingservice
```

应用故障：

```bash
kubectl apply -f pod-chaos-shippingservice.yaml
```

删除故障：

```bash
kubectl delete -f pod-chaos-shippingservice.yaml
```

删除指定故障对象：

```bash
kubectl delete podchaos kill-shippingservice -n chaos-mesh
```

---

### 3.4 查看故障对象

```bash
kubectl get podchaos -n chaos-mesh
kubectl describe podchaos -n chaos-mesh kill-recommendationservice
kubectl describe podchaos -n chaos-mesh kill-emailservice
kubectl describe podchaos -n chaos-mesh kill-shippingservice
```

---

### 3.5 观察目标 Pod

```bash
kubectl get pods -n online-boutique -w
```

---

### 3.6 查看目标 Pod 详情

```bash
kubectl describe pod -n online-boutique <pod名>
```

---

### 3.7 查看目标 Pod 日志

```bash
kubectl logs -n online-boutique <pod名>
```

---

## 4. 故障记录表生成指令

### 4.1 创建目录

```bash
mkdir -p expdata/raw expdata/csv expdata/json expdata/scripts
```

### 4.2 生成故障记录表模板

创建文件：

```bash
nano expdata/csv/ground_truth.csv
```

写入表头：

```csv
fault_type,target_service,start_time,end_time,label,note
```

示例内容：

```csv
pod-kill,recommendationservice,2026-06-10 10:10:00,2026-06-10 10:11:00,1,first test
```

### 4.3 生成实验总表模板

创建文件：

```bash
nano expdata/csv/experiment_summary.csv
```

写入表头：

```csv
experiment_id,date,start_time,fault_start_time,fault_end_time,end_time,fault_type,target_service,test_type,note
```

---

## 5. Prometheus JSON 导出指令

### 5.1 导出单个指标的时间序列

```bash
curl "http://100.97.117.12:9090/api/v1/query_range?query=up&start=2026-06-10T16:00:00Z&end=2026-06-10T17:00:00Z&step=10s" > expdata/json/up.json
```

### 5.2 导出 CPU

```bash
curl "http://100.97.117.12:9090/api/v1/query_range?query=rate(rate(container_cpu_usage_seconds_total{pod=~"recommendationservice.*"}[1m])
)&start=2026-06-10T16:00:00Z&end=2026-06-10T17:00:00Z&step=10s" > expdata/json/pod_kill_test.json
```

### 5.3 导出内存

```bash
curl "http://100.97.117.12:9090/api/v1/query_range?query=container_memory_working_set_bytes&start=2026-06-10T16:00:00Z&end=2026-06-10T17:00:00Z&step=10s" > expdata/json/memory.json
```

### 5.4 导出请求量

```bash
curl "http://100.97.117.12:9090/api/v1/query_range?query=rate(http_requests_total[5m])&start=2026-06-10T16:00:00Z&end=2026-06-10T17:00:00Z&step=10s" > expdata/json/http_requests.json
```

### 5.5 导出响应时间 P95

```bash
curl "http://100.97.117.12:9090/api/v1/query_range?query=histogram_quantile(0.95,%20rate(http_request_duration_seconds_bucket[5m]))&start=2026-06-10T10:00:00Z&end=2026-06-10T11:00:00Z&step=10s" > expdata/json/http_p95.json
```

---

### 5.6 导出网络接收 JSON

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=rate(container_network_receive_bytes_total{namespace=\"online-boutique\",pod=~\"recommendationservice.*\"}[1m])&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/network_receive_bps.json
```

---

### 5.7 导出网络发送 JSON

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=rate(container_network_transmit_bytes_total{namespace=\"online-boutique\",pod=~\"recommendationservice.*\"}[1m])&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/network_transmit_bps.json
```

---

### 5.8  导出 up JSON

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=up{namespace=\"online-boutique\",pod=~\"recommendationservice.*\"}&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/up.json
```

### 5.9  导出重启次数 JSON

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=kube_pod_container_status_restarts_total{namespace=\"online-boutique\",pod=~\"recommendationservice.*\"}&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/restarts.json
```

---

### 5.10 导出 Pod 状态 JSON

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=kube_pod_status_phase{namespace=\"online-boutique\",pod=~\"recommendationservice.*\"}&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/phase.json
```

---

### 5.11  额外导出多服务 CPU

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=rate(container_cpu_usage_seconds_total{namespace=\"online-boutique\",pod=~\"(frontend|recommendationservice|productcatalogservice|cartservice|checkoutservice).*\"}[1m])&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/services_cpu_rate_1m.json
```

---

### 5.12 额外导出多服务内存

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=container_memory_working_set_bytes{namespace=\"online-boutique\",pod=~\"(frontend|recommendationservice|productcatalogservice|cartservice|checkoutservice).*\"}&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/services_memory_bytes.json
```

---

### 5.13  额外导出多服务网络接收

```bash
curl -g "http://100.97.117.12:9090/api/v1/query_range?query=rate(container_network_receive_bytes_total{namespace=\"online-boutique\",pod=~\"(frontend|recommendationservice|productcatalogservice|cartservice|checkoutservice).*\"}[1m])&start=2026-06-10T10:10:00Z&end=2026-06-10T10:20:00Z&step=10s" -o expdata/services_network_receive_bps.json
```

## 6. 故障前后记录顺序

### 6.1 故障前

```bash
kubectl get pods -n online-boutique
kubectl get pods -n chaos-mesh
kubectl get podchaos -n chaos-mesh
```

Prometheus 查询：

```promql
up
rate(container_cpu_usage_seconds_total[1m])
container_memory_working_set_bytes
rate(http_requests_total[5m])
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

### 6.2 故障中

```bash
kubectl get pods -n online-boutique -w
kubectl describe pod -n online-boutique recommendationservice-5cbdb4d6b5-q92cx
kubectl logs -n online-boutique recommendationservice-5cbdb4d6b5-q92cx
```

Prometheus 重复查询同样指标。

### 6.3 故障后

```bash
kubectl get pods -n online-boutique
kubectl get podchaos -n chaos-mesh
```

Prometheus 再查一次同样指标。
