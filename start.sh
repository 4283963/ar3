#!/bin/bash

echo "=== 徽墨温度监控系统启动脚本 ==="

echo "1. 检查 Docker 是否安装..."
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装，请先安装 Docker"
    exit 1
fi

echo "2. 启动所有服务..."
docker-compose up -d

echo "3. 等待服务启动..."
sleep 10

echo "✅ 系统启动完成！"
echo ""
echo "访问地址："
echo "  - 前端监控面板: http://localhost:3000"
echo "  - 后端API: http://localhost:8080"
echo "  - MySQL: localhost:3306 (root/root123456)"
echo ""
echo "查看日志: docker-compose logs -f"
echo "停止服务: docker-compose down"
