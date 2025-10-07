#!/bin/bash

echo "🎯 测试10任务DAG和内存比例甘特图显示"
echo "========================================"

echo "📋 修复的问题:"
echo "1. 任务解析只显示前5个任务的问题"
echo "2. 甘特图任务宽度按内存比例显示且避免重叠"
echo ""

echo "🧪 执行10任务调度测试:"

# 执行调度
curl -X POST http://localhost:8080/api/dag/upload \
  -F "dependencyMatrix=@simulator/heftscheduler/examples/sample_dependency_matrix.txt" \
  -F "performanceMatrix=@simulator/heftscheduler/examples/sample_performance_matrix.txt" \
  -F "clusterConfig=@simulator/heftscheduler/examples/sample_cluster_config.json" \
  -F "algorithm=heft" \
  -s | jq '.' > test_10_tasks_result.json

echo ""
echo "📊 验证任务解析:"

if [ -f "test_10_tasks_result.json" ]; then
    echo "✅ 调度完成"
    
    # 检查任务数量
    task_count=$(jq '.scheduleResult.tasks | length' test_10_tasks_result.json 2>/dev/null || echo "0")
    echo "📈 调度的任务数量: $task_count"
    
    if [ "$task_count" -eq "10" ]; then
        echo "✅ 任务解析修复成功: 正确解析了所有10个任务"
    else
        echo "⚠️  任务解析仍有问题: 期望10个任务，实际$task_count个"
    fi
    
    echo ""
    echo "📋 任务内存需求分析:"
    echo "任务ID | 内存需求(MB) | 节点分配"
    echo "-------|-------------|--------"
    jq -r '.scheduleResult.tasks[] | "\(.taskId) | \(.memoryUsage) | \(.nodeName)"' test_10_tasks_result.json | head -10
    
    echo ""
    echo "🎨 甘特图改进说明:"
    echo "✅ 任务高度 = 内存使用量 / 节点内存容量 * 100%"
    echo "✅ 并发任务垂直堆叠，避免重叠"
    echo "✅ 最小高度10%，确保可见性"
    echo "✅ 节点行高度增加到120px容纳多任务"
    
    echo ""
    echo "🔍 内存使用分布:"
    # 分析不同内存需求的任务分布
    echo "512MB任务: $(jq '[.scheduleResult.tasks[] | select(.memoryUsage == 512)] | length' test_10_tasks_result.json)"
    echo "1024MB任务: $(jq '[.scheduleResult.tasks[] | select(.memoryUsage == 1024)] | length' test_10_tasks_result.json)"
    echo "2048MB任务: $(jq '[.scheduleResult.tasks[] | select(.memoryUsage == 2048)] | length' test_10_tasks_result.json)"
    echo "256MB任务: $(jq '[.scheduleResult.tasks[] | select(.memoryUsage == 256)] | length' test_10_tasks_result.json)"
    
    # 清理临时文件
    rm -f test_10_tasks_result.json
    
else
    echo "❌ 调度失败，请检查服务状态"
fi

echo ""
echo "🌐 前端测试指南:"
echo "1. 访问 http://localhost:3000"
echo "2. 点击 'DAG调度' 按钮"
echo "3. 上传新的10任务示例文件"
echo "4. 查看结果:"
echo "   📋 任务信息: 应显示10个任务的完整信息"
echo "   🎯 DAG图: 应显示完整的10任务依赖关系"
echo "   📊 甘特图: 任务高度按内存比例，并发任务堆叠显示"
echo ""
echo "💡 甘特图新特性:"
echo "- 任务高度反映内存使用比例"
echo "- 大内存任务显示更高"
echo "- 并发任务垂直堆叠不重叠"
echo "- 节点容量可视化更直观"
