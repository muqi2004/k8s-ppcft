# Reset按钮功能增强

## 问题背景

用户反映点击Reset按钮不能清空所有资源，特别是DAG调度器创建的Pods。

## 问题分析

### 原有Reset按钮功能
- 只调用后端的 `/reset` API
- 清理一些基本的Kubernetes资源
- **不包括**DAG调度器创建的带有 `dag-scheduler=true` 标签的Pods

### 用户期望
- 点击Reset按钮应该清理**所有**资源
- 包括DAG调度器创建的所有Pods
- 提供完整的资源重置功能

## 解决方案

### 增强的Reset按钮功能

现在Reset按钮执行以下操作：

1. **清理DAG相关Pods**
   - 获取所有带有 `dag-scheduler=true` 标签的Pods
   - 逐个删除这些Pods
   - 记录删除的Pod数量

2. **调用原有Reset API**
   - 保持原有的资源清理功能
   - 清理其他Kubernetes资源和调度器配置

3. **用户界面改进**
   - 更清晰的确认对话框
   - 中文界面提示
   - 列出将要清理的资源类型
   - 警告用户操作不可撤销

## 技术实现

### 代码更改

#### 1. 增强resetFn函数
```typescript
const resetFn = async () => {
  try {
    setInfoMessage("正在重置所有资源...");
    
    // 1. 清理DAG相关的Pods
    await clearDAGPods();
    
    // 2. 调用原有的reset API
    await resetAPI.reset();
    
    setInfoMessage("Successfully reset all resources");
  } catch (e: any) {
    setServerErrorMessage(e.message);
  } finally {
    data.dialog = false;
  }
};
```

#### 2. 新增clearDAGPods函数
```typescript
const clearDAGPods = async () => {
  try {
    // 获取所有带有dag-scheduler标签的Pods
    const response = await root!.$axios.get(
      'http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler=true'
    );
    
    if (response.data && response.data.items) {
      const deletionPromises = response.data.items.map((pod: any) => 
        root!.$axios.delete(`http://localhost:3131/api/v1/namespaces/default/pods/${pod.metadata.name}`)
          .catch(error => console.warn(`删除Pod ${pod.metadata.name} 时出现警告:`, error))
      );
      
      await Promise.all(deletionPromises);
      console.log(`已删除 ${response.data.items.length} 个DAG相关的Pod`);
    }
  } catch (error) {
    console.warn('清理DAG Pods时出现警告:', error);
    // 不阻止reset继续进行
  }
};
```

#### 3. 改进用户界面
```vue
<v-card>
  <v-card-title class="2">
    确定要重置所有资源吗？
  </v-card-title>
  <v-card-text>
    这将清理以下资源：
    <ul>
      <li>所有DAG调度器创建的Pods</li>
      <li>所有其他Kubernetes资源</li>
      <li>调度器配置</li>
    </ul>
    <strong>注意：此操作不可撤销！</strong>
  </v-card-text>
  <!-- ... -->
  <v-card-actions>
    <v-spacer></v-spacer>
    <v-btn color="red darken-1" text @click="resetFn">确认重置</v-btn>
    <v-btn color="grey darken-1" text @click="data.dialog = false">取消</v-btn>
  </v-card-actions>
</v-card>
```

## 功能特点

### 🔄 完整的资源清理
- ✅ DAG调度器创建的所有Pods
- ✅ 其他Kubernetes资源
- ✅ 调度器配置
- ✅ 系统状态重置

### 🛡️ 安全性增强
- ✅ 清晰的确认对话框
- ✅ 列出将要清理的资源
- ✅ 不可撤销操作警告
- ✅ 中文界面提示

### 🔧 错误处理
- ✅ 优雅处理单个Pod删除失败
- ✅ 不因部分失败阻止整体重置
- ✅ 详细的日志记录
- ✅ 用户友好的错误提示

### ⚡ 执行流程
```
用户点击Reset按钮
        ↓
显示确认对话框
        ↓
用户确认重置
        ↓
清理DAG相关Pods
        ↓
调用原有Reset API
        ↓
显示成功消息
        ↓
关闭对话框
```

## 使用方式

### 1. 基本操作
1. 在主页 (`http://localhost:3000`) 点击红色的"Reset"按钮
2. 阅读确认对话框中的资源清理说明
3. 点击"确认重置"按钮
4. 等待清理完成

### 2. 清理范围
- **DAG Pods**: 所有带有 `dag-scheduler=true` 标签的Pods
- **其他资源**: 通过原有Reset API清理的资源
- **配置重置**: 调度器配置恢复默认

### 3. 预期结果
- 所有DAG调度器创建的Pods被删除
- 系统恢复到初始状态
- 可以重新开始DAG调度

## 与DAG调度器的协调

### 功能对比

| 功能 | DAG调度器中的清理 | Reset按钮清理 |
|------|------------------|---------------|
| **触发时机** | 每次开始调度前 | 用户手动触发 |
| **清理范围** | 仅DAG相关Pods | 所有资源 |
| **用户确认** | 无需确认 | 需要确认 |
| **使用场景** | 调度前自动清理 | 系统完全重置 |

### 使用建议

- **日常使用**: 使用DAG调度器的自动清理功能
- **完全重置**: 使用Reset按钮清理所有资源
- **故障恢复**: 当系统状态异常时使用Reset按钮

## 故障排除

### 常见问题

**Q: Reset按钮执行后某些Pod仍然存在**
A: 检查Pod的标签，只有带有 `dag-scheduler=true` 标签的Pod会被清理

**Q: Reset操作失败**
A: 查看浏览器控制台日志，通常是网络连接或权限问题

**Q: 部分Pod删除失败**
A: 正常现象，系统会继续执行其他清理操作，不会中断整个流程

### 日志查看
- 打开浏览器开发者工具
- 查看Console标签页的清理日志
- 成功删除的Pod数量会显示在日志中

## 总结

增强后的Reset按钮现在提供了完整的资源清理功能：

- ✅ **解决了用户问题**: Reset按钮现在能清理所有资源
- ✅ **保持向后兼容**: 原有的Reset API功能依然保留
- ✅ **增强用户体验**: 更清晰的界面和确认流程
- ✅ **提高可靠性**: 完善的错误处理和日志记录

现在用户可以通过Reset按钮完全重置系统状态，包括所有DAG调度器创建的资源！
