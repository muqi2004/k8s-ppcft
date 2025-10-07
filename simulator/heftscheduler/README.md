# DAG任务调度器 (HEFT Scheduler)

基于矩阵文件输入的DAG任务调度系统，支持HEFT算法和甘特图可视化。

## 功能特性

- 📁 **矩阵文件输入**: 支持依赖关系矩阵和任务性能矩阵文件上传
- 🧮 **HEFT调度算法**: 实现异构最早完成时间调度算法
- 📊 **甘特图可视化**: 实时显示任务调度结果和执行时间线
- 📈 **资源利用率监控**: CPU、内存、网络利用率图表
- 🌐 **任务依赖图**: 可视化任务依赖关系和关键路径
- ⚡ **实时调度**: 与Kubernetes集群集成，自动创建和调度Pods

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                    前端上传界面                               │
├─────────────────────────────────────────────────────────────┤
│  文件1: 依赖矩阵      │  文件2: 任务性能矩阵                  │
│  (通信传输量)         │  (计算量、内存、镜像)                │
├─────────────────────────────────────────────────────────────┤
│                    矩阵解析器                                │
├─────────────────────────────────────────────────────────────┤
│                  DAG任务调度算法                             │
│  - 依赖关系分析       │  - HEFT优先级计算                   │
│  - 关键路径计算       │  - 资源感知调度                     │
├─────────────────────────────────────────────────────────────┤
│                  调度结果可视化                              │
│  - 调度策略表         │  - 甘特图展示                       │
│  - 资源占用图         │  - 性能指标                         │
└─────────────────────────────────────────────────────────────┘
```

## 快速开始

### 1. 启动HEFT调度器服务

```bash
cd simulator/heftscheduler
go run cmd/main.go --port=8080
```

### 2. 访问前端界面

打开浏览器访问：`http://localhost:3000/dag-scheduler`

### 3. 上传矩阵文件

#### 依赖关系矩阵格式 (dependency_matrix.txt)
```
5
0 10 0 0 0
0 0 20 15 0
0 0 0 0 25
0 0 0 0 30
0 0 0 0 0
```
- 第一行：任务数量 n
- 接下来n行n列：通信传输量矩阵
- matrix[i][j] = 任务i到任务j的数据传输量(MB)

#### 任务性能矩阵格式 (performance_matrix.txt)
```
5
0 100.0 512 200 0 ubuntu:20.04
1 150.0 1024 300 1 tensorflow/tensorflow:latest-gpu
2 80.0 256 150 0 nginx:latest
3 200.0 2048 500 2 pytorch/pytorch:latest
4 120.0 512 250 0 node:16
```
- 第一行：任务数量 n
- 接下来n行，每行格式：taskId computationCost memoryRequirement cpuRequirement gpuRequirement dockerImage
- gpuRequirement: GPU需求数量（0表示不需要GPU）

### 4. 开始调度

1. 选择调度算法（默认HEFT）
2. 点击"开始调度"按钮
3. 查看调度结果和可视化图表

## API接口

### 上传DAG文件并调度
```http
POST /api/dag/upload
Content-Type: multipart/form-data

dependencyMatrix: 依赖矩阵文件
performanceMatrix: 性能矩阵文件
algorithm: heft (可选)
```

### 获取示例文件
```http
GET /api/dag/samples?type=dependency
GET /api/dag/samples?type=performance
```

### 获取节点性能信息
```http
GET /api/dag/nodes
```

### 获取调度历史
```http
GET /api/dag/history
```

## 文件结构

```
simulator/heftscheduler/
├── cmd/
│   └── main.go                 # 主程序入口
├── pkg/
│   ├── dag_types.go           # DAG数据类型定义
│   ├── matrix_parser.go       # 矩阵文件解析器
│   ├── dag_scheduler.go       # DAG调度算法实现
│   ├── gantt_generator.go     # 甘特图数据生成器
│   └── dag_api.go            # HTTP API处理器
├── examples/
│   ├── sample_dependency_matrix.txt    # 示例依赖矩阵
│   └── sample_performance_matrix.txt   # 示例性能矩阵
├── go.mod
├── go.sum
└── README.md
```

## 前端组件

```
web/
├── pages/
│   └── dag-scheduler.vue      # DAG调度主页面
└── components/
    ├── GanttChart.vue         # 甘特图组件
    ├── ResourceUtilizationChart.vue  # 资源利用率图表
    └── TaskDependencyGraph.vue       # 任务依赖图组件
```

## 调度算法

### HEFT (Heterogeneous Earliest Finish Time)

1. **任务优先级计算**: 计算每个任务的向上排序值(rank_up)
2. **处理器选择**: 为每个任务选择最早完成时间的处理器
3. **依赖关系处理**: 确保任务在其依赖任务完成后才开始执行
4. **资源感知**: 考虑节点的计算能力、内存容量和网络带宽

### 调度指标

- **Makespan**: 总完成时间
- **资源利用率**: 平均CPU、内存利用率
- **关键路径**: 影响总完成时间的任务序列
- **并行度**: 平均并行执行的任务数量

## 可视化功能

### 甘特图
- 显示任务在时间轴上的执行情况
- 高亮关键路径任务
- 显示任务资源占用情况

### 资源利用率图表
- CPU利用率时间序列
- 内存利用率时间序列
- 网络利用率监控

### 任务依赖图
- 力导向图显示任务依赖关系
- 关键路径高亮显示
- 交互式节点拖拽

## 配置选项

### 调度器配置
```yaml
port: 8080                    # HTTP服务端口
enableTwoStageScheduling: true # 启用两阶段调度
schedulingInterval: 30s       # 调度间隔
maxBatchSize: 50             # 最大批处理大小
```

### 节点性能配置
```yaml
nodes:
  - nodeId: node-1
    computePower: 1.0         # 计算能力系数
    networkLatency: 10.0      # 网络延迟(ms)
    networkBandwidth: 1000.0  # 网络带宽(MB/s)
    cpuCapacity: 4000         # CPU容量(毫核)
    memoryCapacity: 8192      # 内存容量(MB)
```

## 示例场景

### 5任务DAG示例
```
Task 0 ──10MB──> Task 1 ──20MB──> Task 2 ──25MB──> Task 4
         │                        │
         └──15MB──> Task 3 ──30MB─┘
```

- Task 0: 计算密集型 (100.0 cost, 512MB, ubuntu:20.04)
- Task 1: 数据处理 (150.0 cost, 1024MB, python:3.9)
- Task 2: Web服务 (80.0 cost, 256MB, nginx:latest)
- Task 3: 缓存服务 (200.0 cost, 2048MB, redis:6.2)
- Task 4: 最终处理 (120.0 cost, 512MB, node:16)

## 故障排除

### 常见问题

1. **文件格式错误**
   - 确保矩阵文件格式正确
   - 检查任务数量是否匹配

2. **调度失败**
   - 检查DAG是否存在环路
   - 验证节点资源是否充足

3. **连接错误**
   - 确保调度器服务正在运行
   - 检查端口是否被占用

### 日志查看
```bash
# 查看调度器日志
kubectl logs -f deployment/heft-scheduler

# 查看详细调度信息
curl http://localhost:8080/api/dag/history
```

## 开发指南

### 添加新的调度算法

1. 在`pkg/dag_scheduler.go`中实现新算法
2. 在前端添加算法选项
3. 更新API处理器

### 扩展可视化功能

1. 创建新的Vue组件
2. 集成D3.js图表库
3. 添加到主页面

### 自定义矩阵格式

1. 修改`pkg/matrix_parser.go`
2. 更新文件验证逻辑
3. 添加示例文件

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交更改
4. 创建Pull Request

## 许可证

本项目采用Apache 2.0许可证。详见LICENSE文件。