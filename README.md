
# 软件测试与维护大作业——第24组

## 📋 项目概述

本项目为南开大学软件学院「软件测试与维护」课程大作业（2025~2026学年第二学期）。围绕 **Online Boutique** 微服务电商系统，完成了从系统部署、监控搭建、故障注入、自动化测试到论文算法复现的完整实验流程，并额外完成了**微服务开发扩展**（第三档评分标准）和**智能运维Agent封装**（加分项）。

- **微服务系统**：Online Boutique（Google Cloud Platform 开源） — 原始11个微服务 → 扩展至18个
- **组号**：第24组
- **指导老师**：张圣林

---

## 👥 小组成员与分工

| 姓名 | 负责内容 | 备注 |
|------|---------|------|
| 李玮宁 | 论文选择与阅读（OmniAnomaly & GDN）+ 智能运维Agent封装 | 加分项负责人 |
| 管湘宇 | Minikube集群搭建 + Docker环境配置 + Online Boutique微服务系统部署与验证 | ARM64架构服务器 |
| 孙旭哲 | Prometheus监控部署与配置 + ChaosMesh故障注入 + 实验数据采集与整理 | 三类故障注入实验 |
| 刘颜硕 | Selenium自动化功能测试 + JMeter性能测试 + 测试数据整理与质量验证 | 配合故障实验保持背景流量 |
| 杨棨辰 | OmniAnomaly算法复现 + GDN算法复现 + 实验数据分析与对比评估 | PyTorch MPS加速 |
| 胡介凯程 | 微服务开发（7个新服务 + i18n中文本地化 + 推荐服务增强） | 总服务数：11→18 |

---

## 📁 仓库目录结构

```
test_work/
│
├── 大作业.tex                    # 🔥 LaTeX实验报告（主文件，1397行）
├── figure/                       # 报告插图（43.png ~ 61.png + nankai.jpg）
│   ├── 43.png ~ 52.png          #   微服务开发截图（用户/订单/库存/评论/通知/优惠券/邮件/推荐/中文）
│   ├── 53.png                   #   系统架构图
│   ├── 54.png ~ 55.png          #   前端页面截图
│   ├── 56.png ~ 58.png          #   OmniAnomaly模型（训练/检测/根因定位）
│   ├── 59.png ~ 61.png          #   GDN模型（初始依赖/检测性能/拓扑图）
│   └── nankai.jpg               #   封面校徽
│
├── online-boutique-upload/      # 🔥 微服务系统完整源码（18个微服务）
│   ├── src/                     #   各微服务源代码
│   │   ├── frontend/            #     前端界面（Go模板 + i18n国际化）
│   │   ├── cartservice/         #     购物车服务（C#）
│   │   ├── productcatalogservice/ #   商品目录服务（Go）
│   │   ├── currencyservice/     #     货币服务（Node.js）
│   │   ├── paymentservice/      #     支付服务（Node.js）
│   │   ├── shippingservice/     #     物流服务（Go）
│   │   ├── emailservice/        #     邮件服务（Python，原版）
│   │   ├── emailservice-go/     #     邮件服务（Go重写版）✨ 新增
│   │   ├── checkoutservice/     #     结账服务（Go）
│   │   ├── recommendationservice/#    推荐服务（Python，已增强）✨
│   │   ├── adservice/           #     广告服务（Java）
│   │   ├── loadgenerator/       #     负载生成器（Python）
│   │   ├── userservice/         #     用户服务 ✨ 新增
│   │   ├── orderhistoryservice/ #     订单历史服务 ✨ 新增
│   │   ├── inventoryservice/    #     库存服务 ✨ 新增
│   │   ├── reviewservice/       #     评论评分服务 ✨ 新增
│   │   ├── notificationservice/ #     通知服务 ✨ 新增
│   │   ├── couponservice/       #     优惠券服务 ✨ 新增
│   │   └── shoppingassistantservice/ # 购物助手服务
│   ├── kubernetes-manifests/    #   K8s部署YAML文件
│   ├── protos/                  #   gRPC Proto定义文件
│   ├── helm-chart/              #   Helm Chart部署配置
│   ├── docs/                    #   项目文档（含开发设计文档）
│   ├── expdata/                 #   实验数据目录结构
│   └── skaffold.yaml            #   Skaffold开发部署配置
│
├── 大作业(2)/                    # Prometheus监控 & ChaosMesh故障注入
│   └── 大作业/
│       ├── 故障注入与Prometheus导出操作清单.md   # 完整操作文档
│       ├── 软测第3阶段.md                        # 阶段三工作记录
│       ├── 数据格式.md                           # 数据格式规范
│       └── 试验数据/                             # 原始实验数据（CSV）
│           ├── F001故障注入/    # Pod Kill 数据
│           ├── N001正常数据/    # 正常运行数据
│           ├── N002网络延迟/    # Network Delay 数据
│           └── N003CPU满载/     # CPU Burn 数据
│
├── 文献复现(1)/                  # 论文算法复现
│   └── 文献复现/
│       ├── 文献复现结果.md      #   完整复现报告
│       ├── train.ipynb          #   Jupyter训练Notebook
│       ├── AAAI21-GDN.pdf       #   GDN原论文
│       ├── KDD(A)19-OmniAnomaly.pdf  # OmniAnomaly原论文
│       └── *.png                #   实验结果截图（6张）
│
├── 试验数据/                     # 实验数据集（README说明完整）
│   ├── README.md                #   数据集详细说明文档
│   ├── F001故障注入/            #   Pod Kill故障测试数据
│   ├── N001正常数据/            #   正常训练数据（无故障）
│   ├── N002网络延迟/            #   Network Delay故障测试数据
│   └── N003CPU满载/             #   CPU Burn故障测试数据
│
├── 运维智能体/                   # AIOps智能运维Agent
│   └── 运维智能体/
│       ├── aiops_agent.py       #   Agent主程序
│       └── 智能体说明.md        #   使用说明与实现原理
│
├── .gitignore                   # Git忽略规则
└── README.md                    # 👈 本文件
```

---

## 🚀 微服务系统部署

### 环境要求

- Kubernetes 集群（Minikube / K8s）
- Docker 运行时
- Helm 3+
- ARM64 或 AMD64 架构

### 快速部署

```bash
# 1. 创建命名空间
kubectl create namespace online-boutique

# 2. 使用 Kubernetes manifests 部署
kubectl apply -f online-boutique-upload/kubernetes-manifests/ -n online-boutique

# 3. 或使用 Helm Chart 部署
helm install online-boutique online-boutique-upload/helm-chart/ -n online-boutique

# 4. 检查所有服务运行状态
kubectl get pods -n online-boutique

# 5. 端口转发访问前端
kubectl port-forward -n online-boutique svc/frontend 8081:80 --address 0.0.0.0
# 访问 http://localhost:8081
```

### 新增微服务说明

在原版11个微服务基础上，新增了7个服务：

| 服务 | 语言 | 功能 |
|------|------|------|
| userservice | Go | 用户注册/登录/个人信息管理（bcrypt加密） |
| orderhistoryservice | Go | 订单持久化存储/查询/取消 |
| inventoryservice | Go | 商品库存管理/校验/预留/释放 |
| reviewservice | Go | 商品评分(1-5★)/文字评论 |
| notificationservice | Go | 站内消息推送/通知中心 |
| couponservice | Go | 优惠券验证/折扣计算（百分比/固定/免邮） |
| emailservice-go | Go | HTML订单确认邮件（163 SMTP，Python→Go重写） |

增强功能：
- **recommendationservice**：随机推荐 → 基于类别的智能推荐
- **中文本地化（i18n）**：60+键值对翻译映射，全站中英文切换，商品数据双语
- **商品扩充**：9→19个商品，自定义SVG商品图片

---

## 📊 实验数据集

### 故障注入实验

使用 ChaosMesh 对 `recommendationservice` 进行三类故障注入：

| 编号 | 场景 | 故障类型 | 目标对象 | 时间窗口 |
|------|------|---------|---------|---------|
| N001 | 正常运行 | 无 | 无 | 60分钟 |
| F001 | Pod Kill | Pod 销毁重建 | recommendationservice | 08:32-08:38 UTC |
| N002 | Network Delay | 网络延迟 | recommendationservice | 10:10-10:20 UTC |
| N003 | CPU Burn | CPU 满载 | recommendationservice | 10:22-10:32 UTC |

### 数据格式

- 时间粒度：10秒/采样点
- 每组数据：361行（1小时）
- 特征指标：10个（5个核心服务的 CPU速率 + 内存字节数）
- 格式：CSV宽表，第一列Timestamp，列名含微服务前缀
- 缺失值：无（已前向填充）
- 标签：0=正常，1=异常

---

## 🔬 论文算法复现

### OmniAnomaly（KDD 2019）

- **方法**：随机循环神经网络（Stochastic RNN = GRU + VAE）
- **原理**：学习正常数据的重构模式 → 重构概率低 = 异常
- **优势**：瞬时突变敏感，Pod Kill场景 F1=0.9412

### GDN（AAAI 2021）

- **方法**：图偏差网络（Graph Deviation Network）
- **原理**：自动学习服务间依赖拓扑 → 图注意力预测 → 偏差评分
- **优势**：依赖传导检测，CPU Burn场景 F1=0.9756

---

## 🤖 智能运维 Agent

自研轻量级AIOps Agent，支持**离线CSV**和**Prometheus实时**双数据源：

- **异常检测**：多指标阈值监测（CPU/内存/网络/延迟/错误率）
- **根因定位**：按超限比例排序，定位最可能异常的服务和指标
- **可扩展**：模块化设计，可集成深度学习模型替代简单阈值

```bash
# 运行Agent
cd 运维智能体/运维智能体/
pip install pandas prometheus-api-client
python aiops_agent.py
```

---

## 📝 实验报告编译

```bash
# 需要 XeLaTeX 环境（TeX Live 或 MiKTeX）

# 编译（需要2-3遍以生成目录和交叉引用）
xelatex 大作业.tex
xelatex 大作业.tex
xelatex 大作业.tex

# 或用 latexmk 一键编译
latexmk -xelatex 大作业.tex
```

报告内容（12章）：
1. 实验背景与系统概述
2. 微服务系统部署
3. 监控系统搭建与故障注入
4. 自动化测试
5. 论文选择与算法复现
6. 微服务开发扩展
7. 智能运维Agent封装（加分项）
8. 小组成员分工
9. 根据答辩反馈修改大作业
10. 总结与展望
11. 结果截图
12. 核心代码与命令

---

## 🛠 技术栈

| 层次 | 技术 | 
|------|------|
| 容器编排 | Kubernetes (Minikube) |
| 容器运行时 | Docker（多阶段构建 + busybox基础镜像） |
| 服务通信 | gRPC + Protobuf |
| 后端语言 | Go / Java / C# / Python / Node.js |
| 数据存储 | SQLite（每服务独立） / Redis（购物车） |
| 监控 | Prometheus（指标采集） |
| 故障注入 | ChaosMesh（混沌工程） |
| 自动化测试 | Selenium（功能） + JMeter（性能） |
| 异常检测 | OmniAnomaly（GRU+VAE） + GDN（图注意力网络） |
| 国际化 | 自研i18n引擎（Go，60+键值对） |
| 安全 | bcrypt密码哈希 / K8s Secret管理SMTP凭据 |

---

## 📄 License

本项目基于 [Apache License 2.0](LICENSE) 开源。

---

## 📮 相关链接

- 原始 Online Boutique 项目：https://github.com/GoogleCloudPlatform/microservices-demo
- ChaosMesh：https://chaos-mesh.org/
- Prometheus：https://prometheus.io/

---

> 🤖 部分内容由 Claude Code 辅助生成 | 第24组 | 2026年6月
