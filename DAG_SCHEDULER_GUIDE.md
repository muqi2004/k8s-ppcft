# 🎯 DAG任务调度器 - 使用指南

## 📖 概述

DAG任务调度器是一个基于HEFT（异构最早完成时间）算法的两阶段调度系统，可以根据任务依赖关系和性能要求，在Kubernetes模拟器上进行智能调度。

## 🏗️ 系统架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端界面      │    │   HEFT服务      │    │   K8s模拟器     │
│   (Vue.js)      │───▶│   (Go语言)      │───▶│   (调度执行)    │
│                 │    │                 │    │                 │
│ • 文件上传      │    │ • 矩阵解析      │    │ • Pod创建       │
│ • 参数配置      │    │ • DAG调度       │    │ • 节点绑定      │
│ • 结果展示      │    │ • 策略生成      │    │ • 资源管理      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 📁 项目文件结构

### 后端服务
```
simulator/heftscheduler/
├── pkg/
│   ├── dag_types.go          # 数据结构定义
│   ├── matrix_parser.go      # 矩阵解析器
│   ├── dag_scheduler.go      # HEFT调度算法
│   ├── gantt_generator.go    # 甘特图生成器
│   └── dag_api.go           # API接口定义
├── cmd/
│   └── main.go              # 服务入口
├── examples/
│   ├── sample_dependency_matrix.txt    # 示例依赖矩阵
│   └── sample_performance_matrix.txt   # 示例性能矩阵
├── config.yaml              # 服务配置
├── Dockerfile              # Docker构建文件
└── deployment.yaml         # Kubernetes部署配置
```

### 前端界面
```
web/
├── pages/
│   └── index.vue           # 主页（包含DAG调度器按钮）
├── components/TopBar/
│   ├── TopBar.vue          # 顶部工具栏
│   └── DAGSchedulerButton.vue  # DAG调度器弹窗组件（完整功能）
└── components/
   └── [其他K8s管理组件]
```

## 🚀 快速开始

### 方法1：使用设置脚本（推荐）

```bash
# 运行自动设置脚本
./setup_dag_scheduler.sh
```

### 方法2：手动设置

1. **停止现有服务**
   ```bash
   docker-compose down
   ```

2. **清理缓存**
   ```bash
   docker system prune -f
   docker builder prune -f
   ```

3. **重新构建前端**
   ```bash
   cd web
   rm -rf .nuxt node_modules/.cache
   NODE_OPTIONS="--openssl-legacy-provider" yarn build
   cd ..
   ```

4. **重新构建Docker镜像**
   ```bash
   docker-compose build --no-cache
   ```

5. **启动服务**
   ```bash
   docker-compose up -d
   ```

## 📊 输入文件格式

### 依赖关系矩阵（dependency_matrix.txt）
表示任务间的通信数据量（MB）：
```
# 任务依赖矩阵 (通信数据量，单位：MB)
#     T1   T2   T3   T4
T1     0   18   12    9
T2     0    0   11   13
T3     0    0    0   19
T4     0    0    0    0
```

### 性能矩阵（performance_matrix.txt）
表示每个任务在不同节点上的执行时间：
```
# 性能矩阵 (执行时间，单位：秒)
#     Node1  Node2  Node3
T1      14     16     9
T2      13     19    18
T3      11     13    19
T4      13      8    17
```

## 🎮 使用步骤

1. **访问界面**
   - 打开浏览器访问 `http://localhost:3000`
   - 在主页顶部找到"DAG调度器"按钮

2. **上传文件**
   - 点击"DAG调度器"按钮打开调度界面
   - 上传依赖关系矩阵文件
   - 上传性能矩阵文件

3. **配置参数**
   - 选择调度算法（HEFT/CPOP/PEFT）
   - 查看节点性能信息
   - 设置其他调度参数

4. **执行调度**
   - 点击"开始调度"按钮
   - 等待调度完成

5. **查看结果**
   - 调度摘要（完成时间、资源利用率等）
   - 详细调度表（任务-节点映射）
   - 甘特图（时间线视图）
   - 资源利用率图表
   - 任务依赖关系图

## 🔧 API接口

### 上传和调度
```http
POST http://localhost:8080/api/dag/upload
Content-Type: multipart/form-data

dependencyMatrix: [file]
performanceMatrix: [file]
algorithm: "heft"
```

### 获取示例文件
```http
GET http://localhost:8080/api/dag/samples
```

### 获取节点信息
```http
GET http://localhost:8080/api/dag/nodes
```

### 查看调度历史
```http
GET http://localhost:8080/api/dag/history
```

## 📈 调度算法

### HEFT（异构最早完成时间）
- **优先级计算**：基于任务的向上排名（upward rank）
- **处理器选择**：选择最早完成时间的处理器
- **特点**：平衡计算成本和通信成本

### CPOP（关键路径优先）
- **关键路径识别**：找出最长的执行路径
- **优先级分配**：关键路径上的任务优先级最高
- **特点**：专注于关键路径优化

### PEFT（预测最早完成时间）
- **乐观成本表**：预测任务在不同处理器上的成本
- **动态调整**：根据实际调度情况调整预测
- **特点**：更精确的完成时间预测

## 📊 输出结果

### 调度摘要
```json
{
  "algorithm": "HEFT",
  "totalTasks": 10,
  "totalNodes": 3,
  "makespan": 43.5,
  "avgResourceUtilization": 0.78,
  "criticalPath": ["T1", "T3", "T6", "T10"]
}
```

### 任务调度表
```json
{
  "tasks": [
    {
      "taskId": "T1",
      "nodeName": "node-1",
      "startTime": "2023-09-27T10:00:00Z",
      "endTime": "2023-09-27T10:00:14Z",
      "duration": 14000000000
    }
  ]
}
```

## 🛠️ 故障排除

### 常见问题

1. **前端没有显示DAG调度器按钮**
   ```bash
   # 重新构建前端
   ./setup_dag_scheduler.sh
   ```

2. **后端服务无法启动**
   ```bash
   # 检查Go环境
   go version
   
   # 手动启动HEFT服务
   cd simulator/heftscheduler
   go run cmd/main.go --port=8080
   ```

3. **文件上传失败**
   - 检查文件格式是否正确
   - 确保文件大小不超过限制
   - 验证矩阵维度是否匹配

4. **调度结果异常**
   - 验证输入矩阵的数据完整性
   - 检查任务依赖关系是否形成循环
   - 确认节点性能数据的合理性

### 日志查看
```bash
# 查看所有服务日志
docker-compose logs

# 查看特定服务日志
docker-compose logs simulator-frontend
docker-compose logs simulator-server

# 实时查看日志
docker-compose logs -f simulator-frontend
```

## 🎯 高级功能

### 自定义节点配置
可以通过API动态配置节点性能参数：
```json
{
  "nodeId": "custom-node-1",
  "computePower": 2.5,
  "networkLatency": 5.0,
  "cpuCapacity": 8000,
  "memoryCapacity": 32768
}
```

### 批量任务处理
支持一次处理多个DAG任务集：
```bash
curl -X POST http://localhost:8080/api/dag/batch \
  -H "Content-Type: application/json" \
  -d '{"taskSets": [...]}'
```

### 调度策略导出
将调度结果导出为Kubernetes YAML：
```bash
curl http://localhost:8080/api/dag/export/k8s/latest
```

## 📚 参考资料

- [HEFT算法论文](https://ieeexplore.ieee.org/document/993206)
- [Kubernetes调度器文档](https://kubernetes.io/docs/concepts/scheduling-eviction/kube-scheduler/)
- [Vue.js官方文档](https://vuejs.org/)
- [Vuetify组件库](https://vuetifyjs.com/)

## 🤝 贡献指南

欢迎提交问题报告和功能请求！请遵循以下步骤：

1. Fork本项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启Pull Request

---

**🎉 恭喜！您已经成功设置了DAG任务调度器！**

如有任何问题，请参考故障排除部分或查看项目日志。
