#!/bin/bash

echo "=== Docker容器内调试 ==="
echo ""

# 检查服务状态
echo "📊 检查服务状态:"
docker-compose ps

echo ""
echo "📋 HEFT调度器日志 (最近50行):"
echo "----------------------------------------"
docker logs heft-scheduler --tail 50

echo ""
echo "🔧 测试HEFT调度器API:"
echo "----------------------------------------"

# 测试健康检查
echo "1. 健康检查:"
curl -s http://localhost:8080/health | jq . || echo "❌ 健康检查失败"

echo ""
echo "2. 测试示例文件下载:"
curl -s "http://localhost:8080/api/dag/samples?type=dependency" | head -5 || echo "❌ 示例文件下载失败"

echo ""
echo "🐛 调试选项:"
echo "1. 查看实时日志: docker logs heft-scheduler -f"
echo "2. 重启服务: docker-compose restart heft-scheduler"
echo "3. 查看容器内文件: docker exec heft-scheduler ls -la /root"
echo "4. 进入容器调试: docker exec -it heft-scheduler /bin/sh"

echo ""
echo "📝 调试提示:"
echo "- 日志中的 [DEBUG] 标签包含详细的调度信息"
echo "- 查看 findBestNode 和 calculateTaskTimeOnNode 的日志输出"
echo "- 检查网络矩阵是否正确加载和使用"
echo "- 验证任务依赖关系和优先级计算"

echo ""
echo "🚀 开始一个完整的调度测试:"
read -p "是否要测试DAG调度? (y/n): " test_dag

if [ "$test_dag" = "y" ]; then
    echo ""
    echo "正在准备测试文件..."
    
    # 创建临时测试文件
    cat > /tmp/test_dependency.txt << 'EOF'
3
0 0 50
1 0 30
2 0 0
EOF

    cat > /tmp/test_performance.txt << 'EOF'
1 100 1024 500 0 ubuntu:20.04
2 80 512 400 0 ubuntu:20.04
3 60 256 300 0 ubuntu:20.04
EOF

    cat > /tmp/test_cluster.json << 'EOF'
{
  "nodes": [
    {
      "nodeId": "test-node-1",
      "computePower": 1.0,
      "networkLatency": 10.0,
      "cpuCapacity": 4000,
      "memoryCapacity": 8192,
      "gpuCapacity": 0
    },
    {
      "nodeId": "test-node-2", 
      "computePower": 2.0,
      "networkLatency": 8.0,
      "cpuCapacity": 8000,
      "memoryCapacity": 16384,
      "gpuCapacity": 0
    }
  ],
  "networkMatrix": {
    "matrix": [
      [0, 5],
      [5, 0]
    ]
  }
}
EOF

    echo "发送DAG调度请求..."
    curl -X POST http://localhost:8080/api/dag/upload \
      -F "dependencyMatrix=@/tmp/test_dependency.txt" \
      -F "performanceMatrix=@/tmp/test_performance.txt" \
      -F "clusterConfig=@/tmp/test_cluster.json" \
      -F "algorithm=heft" | jq .

    echo ""
    echo "查看调度过程日志:"
    docker logs heft-scheduler --tail 20 | grep -E "\[DEBUG\]|\[ERROR\]"
    
    # 清理临时文件
    rm -f /tmp/test_*.txt /tmp/test_*.json
fi

echo ""
echo "调试完成! 🎉"
