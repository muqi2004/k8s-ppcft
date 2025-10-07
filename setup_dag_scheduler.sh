#!/bin/bash

# DAG调度器设置脚本
echo "🚀 设置DAG任务调度器..."

# 1. 停止现有服务
echo "📋 停止现有服务..."
docker-compose down

# 2. 清理Docker缓存
echo "🧹 清理Docker缓存..."
docker system prune -f
docker builder prune -f

# 3. 删除旧镜像
echo "🗑️ 删除旧的前端镜像..."
docker rmi $(docker images | grep simulator-frontend | awk '{print $3}') 2>/dev/null || true

# 4. 重新构建前端
echo "🔨 重新构建前端..."
cd web
rm -rf node_modules/.cache
rm -rf .nuxt
NODE_OPTIONS="--openssl-legacy-provider" yarn build
cd ..

# 5. 重新构建Docker镜像
echo "🐳 重新构建Docker镜像..."
docker-compose build --no-cache simulator-frontend

# 6. 启动服务
echo "🚀 启动所有服务..."
docker-compose up -d

echo "✅ DAG调度器设置完成！"
echo ""
echo "📖 使用说明："
echo "1. 访问 http://localhost:3000"
echo "2. 在主页中查找 'DAG调度器' 按钮"
echo "3. 上传依赖矩阵和性能矩阵文件"
echo "4. 查看调度结果和甘特图"
echo ""
echo "📁 示例文件位置："
echo "- simulator/heftscheduler/examples/sample_dependency_matrix.txt"
echo "- simulator/heftscheduler/examples/sample_performance_matrix.txt"
