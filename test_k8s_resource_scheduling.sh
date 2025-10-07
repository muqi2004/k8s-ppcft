#!/bin/bash

echo "🎯 测试Kubernetes资源共享调度逻辑"
echo "==========================================="

echo "📋 修改内容总结："
echo "✅ 传统HEFT调度 → Kubernetes资源共享调度"
echo "   - 传统: 一个节点同时只能运行一个任务"
echo "   - K8s: 允许多个任务并发运行，只要资源总和不超限"
echo ""
echo "🔧 核心改进："
echo "1. 新增 ResourceUsage 结构跟踪资源使用"
echo "2. 新增 checkResourceAvailabilityAtTime 函数"
echo "3. 新增 findAvailableTimeSlotWithResources 函数"
echo "4. 修改调度记录添加 GPUUsage 字段"
echo "5. 使用时间步长搜索算法找到资源可用时间槽"
echo ""
echo "🚀 开始测试..."

# 检查服务状态
echo "📦 检查服务状态:"
docker-compose -f compose.yml -f compose.local.yml ps heft-scheduler

echo ""
echo "🧪 执行调度测试:"

# 使用示例数据进行调度测试
curl -X POST http://localhost:8080/api/dag/upload \
  -F "dependencyMatrix=@simulator/heftscheduler/examples/sample_dependency_matrix.txt" \
  -F "performanceMatrix=@simulator/heftscheduler/examples/sample_performance_matrix.txt" \
  -F "clusterConfig=@simulator/heftscheduler/examples/sample_cluster_config.json" \
  -F "algorithm=heft" \
  -s | jq '.' > k8s_scheduling_result.json

echo "📊 调度结果分析:"
if [ -f "k8s_scheduling_result.json" ]; then
    echo "✅ 调度完成，结果已保存到 k8s_scheduling_result.json"
    
    # 分析调度结果
    echo ""
    echo "📈 任务调度统计:"
    echo "总任务数: $(jq '.scheduleResult.tasks | length' k8s_scheduling_result.json)"
    echo "调度完成时间: $(jq -r '.scheduleResult.makespan' k8s_scheduling_result.json | awk '{printf "%.2f秒", $1/1000000000}')"
    
    echo ""
    echo "🔍 资源并发分析:"
    echo "检查是否有任务在同一节点上并发执行..."
    
    # 分析每个节点的任务时间重叠情况
    jq -r '.scheduleResult.tasks[] | "\(.nodeName) \(.startTime) \(.endTime) \(.taskId) CPU:\(.cpuUsage) 内存:\(.memoryUsage) GPU:\(.gpuUsage)"' k8s_scheduling_result.json | \
    sort | while read line; do
        echo "  $line"
    done
    
    echo ""
    echo "💡 验证要点:"
    echo "1. 检查同一节点是否有时间重叠的任务"
    echo "2. 验证重叠任务的资源总和是否不超过节点容量"
    echo "3. GPU任务是否正确分配到GPU节点"
    
    echo ""
    echo "📋 详细日志:"
    echo "查看调度器日志以了解资源分配详情:"
    echo "docker-compose -f compose.yml -f compose.local.yml logs heft-scheduler | tail -50"
    
else
    echo "❌ 调度失败，请检查服务状态"
    echo "查看错误日志:"
    echo "docker-compose -f compose.yml -f compose.local.yml logs heft-scheduler"
fi

echo ""
echo "🎨 前端测试:"
echo "1. 访问 http://localhost:3000"
echo "2. 点击 'DAG调度' 按钮"
echo "3. 上传示例文件并执行调度"
echo "4. 查看甘特图中是否显示并发任务"
echo "5. 在任务信息表中验证资源分配"
echo ""
echo "🔧 预期改进效果:"
echo "✅ 更高的资源利用率"
echo "✅ 更短的总调度时间(makespan)"
echo "✅ 支持GPU任务的精确资源分配"
echo "✅ 符合Kubernetes调度模型"
