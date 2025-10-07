# 🐛 HEFT调度器调试指南

## 📋 目录
1. [VS Code调试设置](#vs-code调试设置)
2. [单元测试调试](#单元测试调试)
3. [日志调试](#日志调试)
4. [常见问题排查](#常见问题排查)
5. [性能分析](#性能分析)

## 🔧 VS Code调试设置

### 1. 安装必要扩展
```bash
# 确保安装了Go扩展
code --install-extension golang.go
```

### 2. 调试配置文件
已创建 `.vscode/launch.json`，包含三种调试配置：
- **Debug HEFT Scheduler**: 调试主服务器
- **Debug HEFT Scheduler (attach)**: 附加到运行中的进程
- **Test HEFT Algorithm**: 调试单元测试

### 3. 使用方法
1. 在代码中设置断点
2. 按 `F5` 或点击"运行和调试"
3. 选择相应的调试配置
4. 开始调试！

## 🧪 单元测试调试

### 快速测试
```bash
# 运行调试脚本
./debug_heft.sh
# 选择选项 1

# 或直接运行测试
cd simulator/heftscheduler
go test -v ./pkg -run TestDAGScheduler
```

### 测试覆盖的功能
- ✅ DAG任务调度完整流程
- ✅ findBestNode函数逻辑
- ✅ 通信时间计算
- ✅ 依赖关系验证
- ✅ 节点选择策略

### 添加自定义测试
在 `simulator/heftscheduler/pkg/dag_scheduler_test.go` 中添加新的测试函数。

## 📝 日志调试

### 启用详细日志
代码中已添加详细的DEBUG日志，包括：
- 任务调度决策过程
- 节点选择逻辑
- 通信时间计算
- 资源冲突检测

### 查看日志
```bash
# 查看Docker容器日志
docker logs heft-scheduler --tail 100 -f

# 或使用调试脚本
./debug_heft.sh
# 选择选项 3
```

### 日志级别
- `[DEBUG]`: 详细的调试信息
- `[INFO]`: 一般信息
- `[WARN]`: 警告信息
- `[ERROR]`: 错误信息

## 🔍 常见问题排查

### 问题1: 任务调度顺序不正确
**症状**: 依赖任务在被依赖任务之后执行
**排查步骤**:
1. 检查 `calculateTaskPriorities` 函数
2. 验证 `RankUp` 计算是否正确
3. 确认任务排序逻辑

**调试代码**:
```go
// 在 scheduleWithHEFT 中添加
log.Printf("任务优先级: Task%d=%.2f", task.TaskID, task.Priority)
```

### 问题2: 节点选择不合理
**症状**: 高性能节点未被充分利用
**排查步骤**:
1. 检查 `findBestNode` 函数逻辑
2. 验证节点性能参数
3. 确认通信成本计算

**调试代码**:
```go
// 在 findBestNode 中已添加详细日志
```

### 问题3: 通信时间计算错误
**症状**: 网络矩阵未生效
**排查步骤**:
1. 检查网络矩阵是否正确加载
2. 验证 `calculateCommunicationTime` 函数
3. 确认节点索引映射

**调试代码**:
```go
// 在 calculateCommunicationTime 中添加
log.Printf("网络矩阵[%d][%d] = %.1f", fromIndex, toIndex, networkLatency)
```

### 问题4: 资源冲突处理
**症状**: 同一节点上任务时间重叠
**排查步骤**:
1. 检查 `findAvailableTimeSlot` 函数
2. 验证时间冲突检测逻辑
3. 确认节点调度表更新

## 📊 性能分析

### 基准测试
```bash
cd simulator/heftscheduler
go test -bench=. -benchmem ./pkg
```

### 内存分析
```bash
go test -memprofile=mem.prof ./pkg
go tool pprof mem.prof
```

### CPU分析
```bash
go test -cpuprofile=cpu.prof ./pkg
go tool pprof cpu.prof
```

## 🛠️ 调试工具命令

### 快速调试命令
```bash
# 1. 运行单元测试
./debug_heft.sh

# 2. 查看实时日志
docker logs heft-scheduler -f

# 3. 重启服务并查看日志
docker-compose restart heft-scheduler && docker logs heft-scheduler -f

# 4. 测试API端点
curl -X POST http://localhost:8080/health

# 5. 检查服务状态
docker-compose ps
```

### 调试数据文件
- `simulator/heftscheduler/examples/sample_dependency_matrix.txt`
- `simulator/heftscheduler/examples/sample_performance_matrix.txt`
- `simulator/heftscheduler/examples/sample_cluster_config.json`

## 💡 调试技巧

### 1. 断点调试
- 在关键函数设置断点
- 检查变量值和执行流程
- 单步执行验证逻辑

### 2. 日志调试
- 添加详细的日志输出
- 使用不同日志级别
- 记录关键变量和状态

### 3. 单元测试
- 编写针对性测试用例
- 使用表驱动测试
- 验证边界条件

### 4. 集成测试
- 测试完整的调度流程
- 验证前后端交互
- 检查Kubernetes集成

## 📞 获取帮助

如果遇到调试问题，可以：
1. 查看日志输出寻找错误信息
2. 运行单元测试验证功能
3. 使用VS Code断点调试
4. 检查网络和服务状态

调试愉快！🎉
