#!/bin/bash

echo "🔍 测试GPU任务调度修复"
echo "========================"

# 启动服务（如果还没启动）
echo "📦 启动服务..."
docker-compose -f compose.yml -f compose.local.yml up -d

# 等待服务启动
echo "⏰ 等待服务启动..."
sleep 10

# 测试API调用
echo "🚀 测试调度API..."
curl -X POST http://localhost:8080/api/dag/upload \
  -F "dependencyMatrix=@simulator/heftscheduler/examples/sample_dependency_matrix.txt" \
  -F "performanceMatrix=@simulator/heftscheduler/examples/sample_performance_matrix.txt" \
  -F "clusterConfig=@simulator/heftscheduler/examples/sample_cluster_config.json" \
  -F "algorithm=HEFT" \
  -o test_result.json

echo ""
echo "📊 调度结果:"
cat test_result.json | jq '.tasks[] | {taskId: .taskId, nodeName: .nodeName, gpuRequest: .gpuRequest}'

echo ""
echo "🎯 预期结果:"
echo "- 任务1 (需要1个GPU) 应该分配到 gpu-node 或 high-gpu-node"
echo "- 任务3 (需要2个GPU) 应该分配到 gpu-node 或 high-gpu-node"
echo ""
echo "🔍 检查日志:"
docker-compose logs heft-scheduler | grep -E "(GPU约束|资源约束|任务.*最终选择)" | tail -20
