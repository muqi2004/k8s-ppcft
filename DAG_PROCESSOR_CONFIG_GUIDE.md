# DAG调度器处理器信息配置指南

## 概述

DAG调度器页面 (`http://localhost:3000/dag-scheduler`) 的处理器信息可以通过多种方式进行配置。

## 处理器信息来源

### 1. 自动从Kubernetes获取（优先级最高）

系统会首先尝试从Kubernetes API获取真实的节点信息：
- API端点：`http://localhost:3131/api/v1/nodes`
- 自动解析节点的CPU、内存等资源信息
- 计算能力基于CPU容量自动计算：`computePower = max(0.5, cpuCapacity / 4000)`

### 2. 使用默认配置（备用）

当Kubernetes API不可用时，系统使用默认的模拟节点配置。

## 配置方法

### 方法1：修改默认处理器配置

编辑文件：`web/pages/dag-scheduler.vue`

找到 `useDefaultNodes()` 方法，修改其中的节点配置：

```javascript
useDefaultNodes() {
  this.nodes = [
    {
      nodeId: 'your-node-name',        // 节点ID/名称
      computePower: 2.0,               // 计算能力倍数 (相对性能)
      networkLatency: 5.0,             // 网络延迟 (毫秒)
      cpuCapacity: 16000,              // CPU容量 (millicores, 1000m = 1 core)
      memoryCapacity: 32768            // 内存容量 (MB)
    },
    // 添加更多节点...
  ]
}
```

### 方法2：通过Kubernetes节点配置

如果您希望使用真实的Kubernetes节点信息：

1. 确保Kubernetes集群运行正常
2. 添加或修改集群中的节点
3. 系统会自动获取节点的资源信息

### 方法3：创建配置文件（高级）

您也可以创建一个配置文件来管理处理器信息：

```javascript
// 在 web/config/processors.js 中
export const processorConfigs = {
  highPerformance: {
    nodeId: 'high-performance-node',
    computePower: 3.0,
    networkLatency: 2.0,
    cpuCapacity: 32000,
    memoryCapacity: 65536
  },
  standard: {
    nodeId: 'standard-node', 
    computePower: 1.0,
    networkLatency: 10.0,
    cpuCapacity: 8000,
    memoryCapacity: 16384
  },
  edge: {
    nodeId: 'edge-node',
    computePower: 0.3,
    networkLatency: 50.0,
    cpuCapacity: 1000,
    memoryCapacity: 2048
  }
}
```

## 参数说明

### nodeId (字符串)
- 节点的唯一标识符
- 在调度结果中用于标识任务分配到哪个节点

### computePower (数字)
- 节点的相对计算能力
- 1.0 = 基准性能
- 2.0 = 两倍性能
- 0.5 = 一半性能
- 影响任务在该节点上的执行时间

### networkLatency (数字，单位：毫秒)
- 节点间的网络延迟
- 影响任务间通信的延迟计算
- 用于HEFT算法的通信成本计算

### cpuCapacity (数字，单位：millicores)
- 节点的CPU容量
- 1000 millicores = 1 CPU core
- 8000 = 8 CPU cores
- 影响节点能够并行执行的任务数量

### memoryCapacity (数字，单位：MB)
- 节点的内存容量
- 单位为兆字节(MB)
- 16384 MB = 16 GB
- 影响节点能够运行的任务内存需求

## 应用配置更改

修改配置后，需要重新构建和重启前端：

```bash
# 重新构建前端镜像
docker-compose build simulator-frontend --no-cache

# 重启前端容器
docker-compose restart simulator-frontend
```

## 验证配置

1. 访问 `http://localhost:3000/dag-scheduler`
2. 查看"集群节点信息"部分
3. 点击刷新按钮验证节点信息是否正确显示

## 调度算法影响

处理器配置直接影响HEFT调度算法的决策：

- **computePower**: 影响任务执行时间计算
- **networkLatency**: 影响任务间通信延迟
- **cpuCapacity/memoryCapacity**: 影响资源分配和约束

## 示例配置

### 异构计算环境
```javascript
this.nodes = [
  {
    nodeId: 'cpu-intensive-node',
    computePower: 2.5,
    networkLatency: 5.0,
    cpuCapacity: 24000,
    memoryCapacity: 49152
  },
  {
    nodeId: 'gpu-accelerated-node', 
    computePower: 5.0,
    networkLatency: 8.0,
    cpuCapacity: 16000,
    memoryCapacity: 32768
  },
  {
    nodeId: 'memory-optimized-node',
    computePower: 1.2,
    networkLatency: 10.0,
    cpuCapacity: 8000,
    memoryCapacity: 131072
  }
]
```

### 边缘计算环境
```javascript
this.nodes = [
  {
    nodeId: 'cloud-node',
    computePower: 3.0,
    networkLatency: 2.0,
    cpuCapacity: 32000,
    memoryCapacity: 65536
  },
  {
    nodeId: 'edge-gateway',
    computePower: 1.0,
    networkLatency: 25.0,
    cpuCapacity: 4000,
    memoryCapacity: 8192
  },
  {
    nodeId: 'iot-device',
    computePower: 0.2,
    networkLatency: 100.0,
    cpuCapacity: 500,
    memoryCapacity: 1024
  }
]
```

## 故障排除

### 问题1：节点信息不显示
- 检查Kubernetes API是否可访问
- 查看浏览器控制台是否有错误信息
- 确认默认节点配置是否正确

### 问题2：配置修改后未生效
- 确保重新构建了前端镜像
- 清除浏览器缓存
- 检查Docker容器是否使用了新镜像

### 问题3：调度结果不符合预期
- 验证computePower值是否合理
- 检查networkLatency设置
- 确认CPU和内存容量配置正确
