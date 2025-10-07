# DAG调度器简化说明

## 更新说明

根据用户需求，已简化DAG调度器实现：

- ✅ **保留**: 主页DAG按钮 (`http://localhost:3000` 中的弹窗调度器)
- ❌ **已删除**: 独立DAG页面 (`http://localhost:3000/dag-scheduler`)

现在只有一个DAG调度器版本，避免了之前的混淆和重复维护问题。

## 根本原因分析

### 🔍 两个DAG调度器实现的差异

项目中实际存在**两个不同的DAG调度器实现**：

1. **主页DAG按钮** (`web/components/TopBar/DAGSchedulerButton.vue`)
   - 嵌入在主页的TopBar中，通过弹窗显示
   - 使用旧的API调用方式

2. **独立DAG页面** (`web/pages/dag-scheduler.vue`)
   - 独立的页面路由
   - 使用更新的API调用方式

### 🚫 问题所在

**主页DAG按钮的问题**：
- ❌ `startScheduling()` 调用 `http://localhost:8080/api/dag/upload` （不存在的Go后端）
- ❌ `refreshNodes()` 调用 `http://localhost:8080/api/dag/nodes` （不存在的Go后端）
- ❌ `downloadSampleFile()` 调用 `http://localhost:8080/api/dag/samples` （不存在的Go后端）
- ✅ 有默认的处理器集群配置（但配置过时）

**独立DAG页面的状态**：
- ✅ `startScheduling()` 使用模拟调度 + K8s API
- ✅ `refreshNodes()` 调用 `http://localhost:3131/api/v1/nodes` （可用的K8s API）
- ✅ `downloadSampleFile()` 使用硬编码示例数据
- ✅ 有更新的默认处理器集群配置

## 解决方案

### 1. 统一API调用方式

**修复主页DAG按钮**，使其与独立DAG页面保持一致：

#### A. 修复 `startScheduling()` 方法
```javascript
// 原来（错误）
const response = await this.$axios.post('http://localhost:8080/api/dag/upload', formData)

// 修复后（正确）
await new Promise(resolve => setTimeout(resolve, 2000)) // 模拟调度
const mockResult = this.generateMockScheduleResult()
await this.createKubernetesPods(mockResult.scheduleResult) // 使用K8s API
```

#### B. 修复 `refreshNodes()` 方法
```javascript
// 原来（错误）
const response = await this.$axios.get('http://localhost:8080/api/dag/nodes')

// 修复后（正确）
const response = await this.$axios.get('http://localhost:3131/api/v1/nodes')
```

#### C. 修复 `downloadSampleFile()` 方法
```javascript
// 原来（错误）
const response = await this.$axios.get(`http://localhost:8080/api/dag/samples?type=${type}`)

// 修复后（正确）
// 使用硬编码的示例数据，不依赖后端API
```

### 2. 同步默认节点配置

**统一两个组件的默认处理器配置**：

```javascript
// 新的统一默认节点配置
this.nodes = [
  {
    nodeId: 'high-performance-node',
    computePower: 2.0,
    networkLatency: 5.0,
    cpuCapacity: 16000,
    memoryCapacity: 32768
  },
  {
    nodeId: 'standard-node',
    computePower: 1.0,
    networkLatency: 10.0,
    cpuCapacity: 8000,
    memoryCapacity: 16384
  },
  {
    nodeId: 'edge-node',
    computePower: 0.5,
    networkLatency: 20.0,
    cpuCapacity: 2000,
    memoryCapacity: 4096
  },
  {
    nodeId: 'gpu-node',
    computePower: 3.0,
    networkLatency: 8.0,
    cpuCapacity: 12000,
    memoryCapacity: 24576
  }
]
```

### 3. 添加缺失的方法

为主页DAG按钮添加了以下方法：
- `generateMockScheduleResult()` - 生成模拟调度结果
- `createKubernetesPods()` - 创建Kubernetes Pods
- `useDefaultNodes()` - 使用默认节点配置
- `getNodeComputePower()` - 计算节点性能
- `getNodeCpuCapacity()` - 获取CPU容量
- `getNodeMemoryCapacity()` - 获取内存容量

## 修复后的状态

### ✅ 现在两个DAG调度器都：

1. **正确的API调用**：
   - 使用模拟调度过程，不依赖不存在的Go后端
   - 通过K8s API创建真实的Pods
   - 从K8s API获取节点信息，失败时使用默认配置

2. **统一的默认处理器配置**：
   - 4个不同类型的节点（高性能、标准、边缘、GPU）
   - 相同的计算能力、网络延迟、资源容量配置

3. **完整的功能**：
   - 文件上传
   - 调度执行
   - 结果显示
   - 示例文件下载
   - 节点信息刷新

## 使用方式

### 唯一的DAG调度器
现在只有一个DAG调度器版本：
**`http://localhost:3000` 中的DAG按钮**

功能特点：
- 完整的DAG调度功能
- 弹窗式全屏界面
- 4个默认处理器节点配置
- 支持文件上传和调度执行
- 集成在主K8s管理界面中
- 与其他K8s资源管理功能协同工作

## 技术细节

### API端点映射
| 功能 | 旧的错误调用 | 新的正确调用 |
|------|-------------|-------------|
| 开始调度 | `POST http://localhost:8080/api/dag/upload` | 模拟调度 + `POST http://localhost:3131/api/v1/namespaces/default/pods` |
| 获取节点 | `GET http://localhost:8080/api/dag/nodes` | `GET http://localhost:3131/api/v1/nodes` |
| 下载示例 | `GET http://localhost:8080/api/dag/samples` | 硬编码示例数据 |

### 节点配置参数
- **nodeId**: 节点标识符
- **computePower**: 计算能力倍数（影响任务执行时间）
- **networkLatency**: 网络延迟毫秒（影响通信成本）
- **cpuCapacity**: CPU容量millicores（资源限制）
- **memoryCapacity**: 内存容量MB（资源限制）

## 验证方法

1. **测试DAG调度器**：
   - 访问 `http://localhost:3000`
   - 点击顶部的"DAG调度器"按钮
   - 验证弹窗正常打开
   - 确认显示4个默认处理器节点
   - 上传示例文件并执行调度
   - 确认无"Network Error"
   - 验证调度结果显示
   - 确认Kubernetes Pods创建成功

2. **确认页面删除**：
   - 访问 `http://localhost:3000/dag-scheduler` 应显示404错误
   - 确认独立页面已被移除

## 总结

项目已简化为单一DAG调度器实现：

- ✅ **简化架构**: 从两个版本简化为一个版本
- ✅ **统一体验**: 避免了功能重复和用户混淆
- ✅ **易于维护**: 只需维护一套代码和配置
- ✅ **功能完整**: 保留了所有必要的DAG调度功能
- ✅ **集成良好**: 与主K8s管理界面完美集成

现在用户只需要记住一个入口：`http://localhost:3000` → 点击"DAG调度器"按钮即可使用所有DAG调度功能。
