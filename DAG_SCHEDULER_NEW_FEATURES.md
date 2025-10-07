# DAG调度器新功能使用指南

## 🆕 新功能概览

根据用户需求，DAG调度器新增了两个重要功能：

1. **处理器集群配置文件上传** - 通过文件自定义集群节点配置
2. **调度前资源自动清理** - 每次调度前自动清空之前的所有资源

## 📁 功能1：处理器集群配置文件上传

### 支持的文件格式
- **JSON格式** (推荐): `.json`
- **YAML格式**: `.yaml`, `.yml`
- **文本格式**: `.txt` (JSON格式内容)

### 配置文件结构

#### JSON格式示例
```json
{
  "nodes": [
    {
      "nodeId": "high-performance-node",
      "computePower": 2.0,
      "networkLatency": 5.0,
      "cpuCapacity": 16000,
      "memoryCapacity": 32768,
      "description": "高性能计算节点"
    },
    {
      "nodeId": "standard-node",
      "computePower": 1.0,
      "networkLatency": 10.0,
      "cpuCapacity": 8000,
      "memoryCapacity": 16384,
      "description": "标准计算节点"
    },
    {
      "nodeId": "edge-node",
      "computePower": 0.5,
      "networkLatency": 20.0,
      "cpuCapacity": 2000,
      "memoryCapacity": 4096,
      "description": "边缘计算节点"
    }
  ],
  "networkMatrix": {
    "description": "节点间网络延迟矩阵 (毫秒)",
    "matrix": [
      [0, 5, 20],
      [5, 0, 15],
      [20, 15, 0]
    ]
  },
  "metadata": {
    "version": "1.0",
    "description": "自定义处理器集群配置",
    "created": "2024-01-01T00:00:00.000Z"
  }
}
```

#### YAML格式示例
```yaml
nodes:
  - nodeId: "high-performance-node"
    computePower: 2.0
    networkLatency: 5.0
    cpuCapacity: 16000
    memoryCapacity: 32768
    description: "高性能计算节点"
  - nodeId: "standard-node"
    computePower: 1.0
    networkLatency: 10.0
    cpuCapacity: 8000
    memoryCapacity: 16384
    description: "标准计算节点"
```

### 配置参数说明

| 参数 | 类型 | 单位 | 说明 |
|------|------|------|------|
| `nodeId` | String | - | 节点唯一标识符 |
| `computePower` | Number | 倍数 | 计算能力系数（1.0为基准） |
| `networkLatency` | Number | 毫秒 | 网络延迟 |
| `cpuCapacity` | Number | millicores | CPU容量（1000m = 1 core） |
| `memoryCapacity` | Number | MB | 内存容量（兆字节） |
| `description` | String | - | 节点描述（可选） |

### Kubernetes网络通信模型

关于您提到的通信效率问题：

**Kubernetes集群网络特点**：
- **扁平网络**：所有Pod可以直接通信，无需NAT
- **节点间通信**：通过集群网络（如CNI插件）实现
- **延迟特性**：
  - 同节点Pod间：极低延迟（< 1ms）
  - 不同节点Pod间：取决于网络基础设施（通常5-50ms）
  - 跨可用区：延迟更高（50-200ms）

**配置建议**：
- **同机房节点**：5-10ms
- **跨机房节点**：20-50ms  
- **边缘节点**：50-200ms
- **网络矩阵**：可定义节点间的具体延迟

## 🧹 功能2：调度前资源自动清理

### 清理范围
每次点击"开始调度"时，系统会自动：

1. **删除DAG相关Pods**
   - 所有带有 `dag-scheduler=true` 标签的Pods
   - 包括之前调度创建的所有任务Pod

2. **重新加载节点信息**
   - 从Kubernetes API获取最新节点状态
   - 或使用配置文件中的节点信息
   - 或回退到默认节点配置

3. **清理状态重置**
   - 清空之前的调度结果
   - 重置界面显示状态

### 清理过程
```
开始调度
    ↓
清理之前资源 (2秒)
    ↓
解析集群配置文件 (如有)
    ↓
执行DAG调度 (2秒)
    ↓
创建新的Kubernetes Pods
    ↓
显示调度结果
```

## 🚀 使用步骤

### 基本使用（仅必需文件）
1. 访问 `http://localhost:3000`
2. 点击"DAG调度器"按钮
3. 上传依赖关系矩阵文件
4. 上传性能矩阵文件
5. 点击"开始调度"
6. 系统使用默认节点配置进行调度

### 高级使用（包含集群配置）
1. 访问 `http://localhost:3000`
2. 点击"DAG调度器"按钮
3. 上传依赖关系矩阵文件
4. 上传性能矩阵文件
5. **上传处理器集群配置文件** ⭐
6. 点击"开始调度"
7. 系统使用自定义节点配置进行调度

## 📥 示例文件下载

在每个文件上传框旁边都有下载按钮，可以获取：

- **依赖矩阵示例** (`sample_dependency_matrix.txt`)
- **性能矩阵示例** (`sample_performance_matrix.txt`)  
- **集群配置示例** (`sample_cluster_config.json`) ⭐

## 🔧 配置文件验证

系统会自动验证上传的集群配置文件：

### 必需字段检查
- ✅ `nodes` 数组存在且非空
- ✅ 每个节点包含所有必需字段
- ✅ 数值字段类型正确

### 错误处理
- 文件格式错误 → 显示解析错误信息
- 缺少必需字段 → 显示验证失败信息
- 无法读取文件 → 显示文件读取错误

## 🎯 实际应用场景

### 场景1：异构计算环境
```json
{
  "nodes": [
    {
      "nodeId": "cpu-intensive-server",
      "computePower": 3.0,
      "networkLatency": 2.0,
      "cpuCapacity": 32000,
      "memoryCapacity": 65536
    },
    {
      "nodeId": "gpu-accelerated-server",
      "computePower": 8.0,
      "networkLatency": 5.0,
      "cpuCapacity": 16000,
      "memoryCapacity": 49152
    },
    {
      "nodeId": "memory-optimized-server",
      "computePower": 1.5,
      "networkLatency": 3.0,
      "cpuCapacity": 12000,
      "memoryCapacity": 131072
    }
  ]
}
```

### 场景2：边缘计算环境
```json
{
  "nodes": [
    {
      "nodeId": "cloud-datacenter",
      "computePower": 4.0,
      "networkLatency": 1.0,
      "cpuCapacity": 64000,
      "memoryCapacity": 262144
    },
    {
      "nodeId": "edge-gateway",
      "computePower": 1.0,
      "networkLatency": 30.0,
      "cpuCapacity": 4000,
      "memoryCapacity": 8192
    },
    {
      "nodeId": "iot-edge-device",
      "computePower": 0.2,
      "networkLatency": 100.0,
      "cpuCapacity": 1000,
      "memoryCapacity": 2048
    }
  ]
}
```

## ⚠️ 注意事项

### 资源清理
- **自动清理**：每次调度前会删除所有DAG相关Pods
- **不影响其他资源**：只清理带有特定标签的资源
- **清理时间**：通常需要2-5秒完成

### 配置文件
- **可选使用**：不上传配置文件时使用默认节点
- **实时应用**：上传后立即应用到当次调度
- **格式严格**：必须符合JSON/YAML语法规范

### 性能考虑
- **节点数量**：建议不超过20个节点
- **文件大小**：配置文件建议小于1MB
- **网络延迟**：合理设置延迟值（0.1-1000ms）

## 🐛 故障排除

### 常见问题

**Q: 集群配置文件上传失败**
A: 检查文件格式是否正确，确保包含所有必需字段

**Q: 调度前清理时间过长**
A: 正常现象，系统需要时间删除之前的Pods

**Q: 节点信息没有更新**
A: 确认配置文件格式正确，查看错误信息

**Q: 调度结果中没有使用自定义节点**
A: 检查配置文件是否成功解析，确认节点ID格式

### 日志查看
- 打开浏览器开发者工具
- 查看Console标签页的日志信息
- 错误信息会显示在页面通知中

## 📊 调度结果验证

调度完成后，可以验证：

1. **节点使用情况**：查看"集群节点信息"表格
2. **Pod创建状态**：通过K8s API查询创建的Pods
3. **调度策略**：查看调度结果表格中的节点分配
4. **资源利用率**：观察调度结果统计信息

## 🔄 工作流程总结

```
用户操作
    ↓
上传文件 (依赖矩阵 + 性能矩阵 + 集群配置)
    ↓
点击开始调度
    ↓
系统自动清理之前资源
    ↓
解析集群配置文件
    ↓
更新节点信息
    ↓
执行HEFT调度算法
    ↓
创建Kubernetes Pods
    ↓
显示调度结果
```

通过这些新功能，DAG调度器现在支持更灵活的集群配置和更可靠的资源管理！
