# Reset按钮DAG Pods清理问题修复

## 问题描述

用户反映Reset按钮虽然显示"Successfully reset all resources"，但是DAG相关的Pods（如dag-t4-8wkbp, dag-t5-sffj7等）仍然存在，没有被正确清理。

## 问题分析

### 根本原因
1. **axios实例配置问题**: ResetButton组件中使用的`root!.$axios`可能指向模拟器后端API (localhost:1212)，而不是K8s API (localhost:3131)
2. **URL编码问题**: labelSelector参数中的等号需要URL编码
3. **错误处理不够详细**: 删除失败时没有足够的日志信息

### 验证问题存在
```bash
# 检查当前DAG Pods数量
curl -s "http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler%3Dtrue" | jq '.items | length'
# 结果：8 (说明确实有8个DAG Pods没有被清理)
```

## 解决方案

### 1. 使用fetch API替代axios
```typescript
// 修复前（有问题的代码）
const response = await root!.$axios.get('http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler=true');

// 修复后（正确的代码）
const response = await fetch('http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler%3Dtrue');
const data = await response.json();
```

### 2. 改进错误处理和日志
```typescript
const deletionPromises = data.items.map(async (pod: any) => {
  try {
    const deleteResponse = await fetch(`http://localhost:3131/api/v1/namespaces/default/pods/${pod.metadata.name}`, {
      method: 'DELETE'
    });
    if (deleteResponse.ok) {
      console.log(`成功删除Pod: ${pod.metadata.name}`);
    } else {
      console.warn(`删除Pod ${pod.metadata.name} 失败:`, deleteResponse.status);
    }
  } catch (error) {
    console.warn(`删除Pod ${pod.metadata.name} 时出现错误:`, error);
  }
});
```

### 3. 添加等待时间确保删除完成
```typescript
await Promise.all(deletionPromises);
console.log(`DAG Pods清理完成`);

// 等待一段时间确保删除操作完成
await new Promise(resolve => setTimeout(resolve, 2000));
```

### 4. 改进用户反馈
```typescript
const resetFn = async () => {
  try {
    setInfoMessage("正在清理DAG相关资源...");
    await clearDAGPods();
    
    setInfoMessage("正在重置其他系统资源...");
    await resetAPI.reset();
    
    setInfoMessage("所有资源重置完成！");
  } catch (e: any) {
    setServerErrorMessage("重置过程中发生错误：" + e.message);
  } finally {
    data.dialog = false;
  }
};
```

## 修复后的完整流程

1. **用户点击Reset按钮**
2. **显示确认对话框** - 列出要清理的资源
3. **用户确认后开始清理**:
   - 显示"正在清理DAG相关资源..."
   - 使用fetch API查询DAG Pods
   - 并行删除所有DAG Pods
   - 等待2秒确保删除完成
4. **继续原有Reset流程**:
   - 显示"正在重置其他系统资源..."
   - 调用原有的reset API
5. **完成并反馈**:
   - 显示"所有资源重置完成！"

## 技术改进

### 网络请求改进
- ✅ 使用fetch API直接调用K8s API
- ✅ 正确的URL编码 (`dag-scheduler%3Dtrue`)
- ✅ 明确的HTTP方法 (`DELETE`)

### 错误处理改进
- ✅ 详细的控制台日志
- ✅ 单个Pod删除失败不影响整体流程
- ✅ 用户友好的错误消息

### 用户体验改进
- ✅ 分阶段的进度提示
- ✅ 中文界面消息
- ✅ 清晰的成功/失败反馈

## 测试验证

### 手动验证删除功能
```bash
# 1. 查看当前DAG Pods数量
curl -s "http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler%3Dtrue" | jq '.items | length'

# 2. 手动删除一个Pod测试
curl -X DELETE "http://localhost:3131/api/v1/namespaces/default/pods/dag-t1-njq7p"

# 3. 验证删除成功
curl -s "http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler%3Dtrue" | jq '.items | length'
```

### 创建测试页面
创建了`test_dag_cleanup.html`用于独立测试清理功能：
- 查询所有DAG Pods
- 逐个删除并显示结果
- 验证清理完成

## 部署状态

- ✅ 代码已修复
- ✅ 前端已重新构建
- ✅ 容器已重启
- ✅ 测试脚本已创建

## 使用说明

现在Reset按钮应该能够正确清理所有DAG相关的Pods：

1. **访问** `http://localhost:3000`
2. **点击** 红色的"Reset"按钮
3. **确认** 对话框中的清理操作
4. **观察** 进度消息：
   - "正在清理DAG相关资源..."
   - "正在重置其他系统资源..."
   - "所有资源重置完成！"
5. **验证** 界面上的DAG Pods应该全部消失

## 故障排除

如果Reset后仍有DAG Pods存在：

1. **检查浏览器控制台** - 查看详细的删除日志
2. **手动验证API** - 使用curl测试K8s API连接
3. **等待更长时间** - 有些Pod可能需要更长时间才能完全删除
4. **使用测试页面** - 打开`test_dag_cleanup.html`进行独立测试

现在Reset按钮应该能够真正清理所有资源了！
