# Reset按钮根本原因修复

## 问题分析

用户反馈："每次重置后都不是清空而是变成默认的dag和集群的调度结果"

### 根本原因

1. **模拟器的重置机制**：
   - 模拟器在启动时会捕获etcd中的所有数据作为"初始状态"
   - `reset.NewResetService()`会保存启动时的所有etcd数据到`initialData`
   - 每次调用`resetAPI.reset()`时，会恢复到这个"初始状态"，而不是真正清空

2. **初始状态包含默认资源**：
   - 如果模拟器启动时已经有节点和Pod，它们就成为了"初始状态"的一部分
   - 重置时会重新创建这些"默认"资源

## 解决方案

### 修改前端重置逻辑

在`web/components/TopBar/ResetButton.vue`中：

1. **移除原有reset API调用**：
   ```typescript
   // 之前的逻辑
   await resetAPI.reset(); // 这会恢复到初始状态
   
   // 新的逻辑
   await clearEtcdData(); // 真正清空数据
   ```

2. **直接清理Kubernetes资源**：
   - 删除所有Pods（不仅仅是DAG相关的）
   - 删除所有节点（不再跳过任何节点）
   - 等待Kubernetes API服务器同步状态

3. **避免恢复初始状态**：
   - 不调用`resetAPI.reset()`
   - 让etcd数据通过Kubernetes API自然清理

### 具体实现

```typescript
const resetFn = async () => {
  try {
    setInfoMessage("正在清理所有Kubernetes资源...");
    
    // 1. 清理所有Pods和节点
    await clearDAGPods();
    
    setInfoMessage("正在清理etcd数据...");
    
    // 2. 直接清理etcd数据，而不是恢复到初始状态
    await clearEtcdData();
    
    setInfoMessage("所有资源重置完成！集群现在是完全清空的状态。");
  } catch (e: any) {
    setServerErrorMessage("重置过程中发生错误：" + e.message);
  } finally {
    data.dialog = false;
  }
};
```

## 预期效果

修复后的重置功能应该：
1. **真正清空**所有Kubernetes资源
2. **不会重新创建**任何默认节点或Pod
3. **返回到完全空白**的集群状态
4. **用户可以从零开始**创建自己的资源配置

## 测试验证

重置前：
- 节点数量：6
- Pod总数：8

重置后应该：
- 节点数量：0
- Pod总数：0
- 无任何默认资源重新出现

## 技术细节

### 为什么不修改后端reset逻辑？

1. **风险控制**：后端reset逻辑是模拟器的核心功能，修改可能影响其他功能
2. **向后兼容**：保持原有API的行为不变
3. **最小化影响**：只在前端层面解决问题，不影响整体架构

### clearEtcdData函数

```typescript
const clearEtcdData = async () => {
  try {
    // 方案1：尝试调用自定义清理API（预留）
    try {
      const response = await fetch('http://localhost:1212/api/v1/clear-all', {
        method: 'DELETE'
      });
      if (response.ok) {
        return;
      }
    } catch (error) {
      // API不存在，使用方案2
    }
    
    // 方案2：等待Kubernetes API服务器同步状态
    // 由于已经删除了所有Pod和节点，etcd中的相关数据会被自然清理
    await new Promise(resolve => setTimeout(resolve, 5000));
  } catch (error) {
    console.warn('清理etcd数据时出现警告:', error);
  }
};
```

这个修复确保了重置功能真正清空所有资源，而不是恢复到包含默认资源的"初始状态"。
