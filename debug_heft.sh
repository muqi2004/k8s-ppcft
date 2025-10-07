#!/bin/bash

echo "=== HEFT调度器调试工具 ==="
echo ""

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go未安装，请先安装Go"
    exit 1
fi

echo "✅ Go版本: $(go version)"
echo ""

# 选择调试方式
echo "请选择调试方式:"
echo "1. 运行单元测试 (推荐)"
echo "2. 启动调试服务器"
echo "3. 查看现有日志"
echo "4. 运行性能测试"

read -p "请输入选择 (1-4): " choice

case $choice in
    1)
        echo ""
        echo "🧪 运行单元测试..."
        cd simulator/heftscheduler
        go test -v ./pkg -run TestDAGScheduler
        ;;
    2)
        echo ""
        echo "🚀 启动调试服务器 (监听端口8080)..."
        echo "使用 Ctrl+C 停止服务器"
        echo ""
        cd simulator/heftscheduler
        go run cmd/main.go
        ;;
    3)
        echo ""
        echo "📋 查看Docker容器日志..."
        echo "HEFT调度器日志:"
        docker logs heft-scheduler --tail 50
        echo ""
        echo "前端日志:"
        docker logs simulator-frontend --tail 20
        ;;
    4)
        echo ""
        echo "⚡ 运行性能测试..."
        cd simulator/heftscheduler
        go test -v ./pkg -bench=. -run=^$
        ;;
    *)
        echo "❌ 无效选择"
        exit 1
        ;;
esac

echo ""
echo "调试完成！"
