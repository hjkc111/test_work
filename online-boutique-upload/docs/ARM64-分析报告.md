# 微服务基准系统 ARM64 部署分析报告
## 机器: NVIDIA DGX Spark (GB10, aarch64, Ubuntu 24.04)

---

## 📂 已克隆的项目

| 项目 | 路径 | 微服务数 | 来源 |
|------|------|:---:|------|
| **TrainTicket** | `train-ticket/` | 41 | 复旦大学 FudanSELab |
| **Hotel-Reservation** | `DeathStarBench/hotelReservation/` | ~15 | DeathStarBench (Cornell) |
| **Social-Network** | `DeathStarBench/socialNetwork/` | ~30 | DeathStarBench (Cornell) |
| **Media-Microservices** | `DeathStarBench/mediaMicroservices/` | ~15 | DeathStarBench (Cornell) |
| **Online-Boutique** | `microservices-demo/` | 11 | Google Cloud Platform |

---

## 🔴 ARM64 兼容性问题

### DeathStarBench 系列

| 镜像 | ARM64 | 解决方案 |
|------|:---:|------|
| `deathstarbench/*` (预构建) | ❌ x86 only | 本地构建 `docker build` |
| `yg397/openresty-thrift:xenial` | ❌ x86 only | 替换为 ARM OpenResty 或自建 |
| `yg397/media-frontend:xenial` | ❌ x86 only | 替换 nginx:latest (ARM) |
| `mongo:4.4.6` | ✅ | 直接用 |
| `redis` | ✅ | 直接用 |
| `memcached` | ✅ | 直接用 |
| `jaegertracing/all-in-one` | ✅ | 直接用 |
| `hashicorp/consul` | ✅ | 直接用 |

### TrainTicket

| 组件 | ARM64 | 说明 |
|------|:---:|------|
| 所有业务镜像 | ⚠️ 需重建 | Java/Node/Python，本地 Dockerfile 构建 |
| MongoDB | ✅ | 固定 `mongo:4.4` |
| MySQL | ✅ | 官方支持 ARM |

### Online-Boutique

| 组件 | ARM64 | 说明 |
|------|:---:|------|
| 无 docker-compose | ⚠️ | 需 K8s/skaffold，复杂 |
| 所有服务镜像 | ⚠️ 需重建 | 有 Dockerfile，可逐服务构建 |

---

## ✅ 部署方案

### 方案 1: TrainTicket (推荐先试 — 最友好)

```bash
cd /home/hjkc/testwork/train-ticket

# 构建所有服务（ARM64 本地构建）
IMG_REPO="local/train-ticket" IMG_TAG="arm64" docker compose build

# 启动
IMG_REPO="local/train-ticket" IMG_TAG="arm64" docker compose up -d
```

国内镜像加速器:
- Docker Hub 代理: `docker.1ms.run`, `dockerpull.org`
- Docker 配置 `/etc/docker/daemon.json` 添加 mirror

### 方案 2: DeathStarBench — 本地构建修复

关键修改:
1. 替换 `yg397/openresty-thrift:xenial` → 自建 ARM OpenResty
2. 替换 `yg397/media-frontend:xenial` → `nginx:latest` (ARM64 native)
3. 构建 `deathstarbench/social-network-microservices` → 本地 `docker build`
4. 构建 `deathstarbench/hotel-reservation` → 本地 `docker build`

### 方案 3: Online-Boutique — 需要 K8s

不适合直接用 Docker Compose，需要安装 MicroK8s:

```bash
sudo snap install microk8s --classic
sudo usermod -aG microk8s $USER
```

---

## 🐳 Docker 国内镜像加速器配置

```bash
sudo mkdir -p /etc/docker
sudo tee /etc/docker/daemon.json << 'EOF'
{
  "registry-mirrors": [
    "https://docker.1ms.run",
    "https://dockerpull.org",
    "https://docker.m.daocloud.io"
  ]
}
EOF
sudo systemctl restart docker
```

---

## 📊 优先级建议

| 优先级 | 系统 | 难度 | 理由 |
|:---:|------|:---:|------|
| 🥇 | TrainTicket | ⭐⭐ | docker-compose 现成，只需 build |
| 🥈 | Hotel-Reservation | ⭐⭐⭐ | 需要修复 openresty image |
| 🥉 | Social-Network | ⭐⭐⭐⭐ | 30+ 服务，openresty+frontend 要改 |
| 4 | Media-Microservices | ⭐⭐⭐⭐ | 同上 |
| 5 | Online-Boutique | ⭐⭐⭐⭐⭐ | 需要 K8s，最复杂 |
