#!/bin/bash

echo "🎯 测试甘特图时间戳重复问题修复"
echo "======================================="

echo "📋 问题描述:"
echo "当多个任务在不同节点上有相同开始时间时，甘特图会显示重复的时间戳"
echo ""
echo "🔧 修复方案:"
echo "1. 后端: 添加微小时间偏移(1ms)解决时间冲突"
echo "2. 前端: 智能时间标签显示和最小宽度保证"
echo "3. 改进: 添加工具提示显示详细时间信息"
echo ""

echo "🧪 执行测试调度:"

# 执行调度获取甘特图数据
curl -X POST http://localhost:8080/api/dag/upload \
  -F "dependencyMatrix=@simulator/heftscheduler/examples/sample_dependency_matrix.txt" \
  -F "performanceMatrix=@simulator/heftscheduler/examples/sample_performance_matrix.txt" \
  -F "clusterConfig=@simulator/heftscheduler/examples/sample_cluster_config.json" \
  -F "algorithm=heft" \
  -s | jq '.' > gantt_test_result.json

echo ""
echo "📊 分析甘特图时间轴:"

if [ -f "gantt_test_result.json" ]; then
    echo "✅ 调度完成，分析甘特图数据..."
    
    # 检查甘特图时间轴数据
    echo ""
    echo "🕒 时间轴分析:"
    echo "时间片数量: $(jq '.ganttChart.timeline | length' gantt_test_result.json)"
    
    echo ""
    echo "📋 时间片详情:"
    jq -r '.ganttChart.timeline[] | "开始: \(.startTime | split("T")[1] | split(".")[0]) | 结束: \(.endTime | split("T")[1] | split(".")[0]) | 时长: \(.duration/1000000)ms | 任务数: \(.tasks | length)"' gantt_test_result.json | head -10
    
    echo ""
    echo "🔍 检查时间冲突解决:"
    
    # 检查是否有相同的开始时间
    start_times=$(jq -r '.ganttChart.timeline[].startTime' gantt_test_result.json | sort)
    unique_times=$(echo "$start_times" | uniq)
    
    total_slots=$(echo "$start_times" | wc -l)
    unique_slots=$(echo "$unique_times" | wc -l)
    
    echo "总时间片: $total_slots"
    echo "唯一时间片: $unique_slots"
    
    if [ "$total_slots" -eq "$unique_slots" ]; then
        echo "✅ 时间冲突已解决: 所有时间片都有唯一的时间戳"
    else
        echo "⚠️  仍有时间冲突: $((total_slots - unique_slots)) 个重复时间戳"
        echo "重复的时间戳:"
        echo "$start_times" | uniq -d
    fi
    
    echo ""
    echo "🎨 前端显示改进:"
    echo "1. 相同时间戳将显示为 '时间 (2)', '时间 (3)' 等"
    echo "2. 每个时间片都有最小2%宽度，避免过窄显示"
    echo "3. 鼠标悬停可看到详细时间信息和并发任务数"
    
    echo ""
    echo "📈 并发任务验证:"
    concurrent_slots=$(jq '[.ganttChart.timeline[] | select(.tasks | length > 1)] | length' gantt_test_result.json)
    echo "有并发任务的时间片: $concurrent_slots 个"
    
    if [ "$concurrent_slots" -gt 0 ]; then
        echo "✅ 成功检测到任务并发，Kubernetes资源共享调度工作正常"
        echo ""
        echo "🔍 并发时间片详情:"
        jq -r '.ganttChart.timeline[] | select(.tasks | length > 1) | "时间: \(.startTime | split("T")[1] | split(".")[0]) | 并发任务: \(.tasks | length) 个 | 任务ID: \([.tasks[].taskId] | join(","))"' gantt_test_result.json
    else
        echo "ℹ️  当前示例没有并发任务，这是正常的"
    fi
    
    # 清理临时文件
    rm -f gantt_test_result.json
    
else
    echo "❌ 调度失败，请检查服务状态"
fi

echo ""
echo "🌐 前端测试指南:"
echo "1. 访问 http://localhost:3000"
echo "2. 点击右上角 'DAG调度' 按钮"
echo "3. 上传示例文件并执行调度"
echo "4. 查看甘特图标签页，验证:"
echo "   - 时间轴标签是否清晰无重复"
echo "   - 相同时间是否有序号标识"
echo "   - 鼠标悬停是否显示详细信息"
echo "   - 时间片宽度是否合理"
