#!/bin/bash

echo "=== 确保容器完全更新的脚本 ==="
echo

# 1. 停止并删除现有容器
echo "1. 停止并删除现有容器..."
docker-compose down
docker container prune -f

# 2. 删除旧镜像（可选，但推荐）
echo "2. 清理旧镜像..."
docker image prune -f

# 3. 强制重新构建镜像（不使用缓存）
echo "3. 强制重新构建镜像..."
docker-compose build --no-cache --pull heft-scheduler

# 4. 启动新容器
echo "4. 启动新容器..."
docker-compose up -d heft-scheduler

# 5. 等待容器启动
echo "5. 等待容器启动..."
sleep 5

# 6. 检查容器状态
echo "6. 检查容器状态..."
docker ps | grep heft

# 7. 显示最新日志
echo "7. 显示最新日志..."
docker logs heft-scheduler --tail=20

echo
echo "✅ 容器更新完成！"
