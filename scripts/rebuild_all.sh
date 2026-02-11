#!/bin/bash

# Centra AI 全自动构建与同步脚本
# 作用：构建 Console 和 Portal 前端，同步到后端 static 目录，为 Docker 镜像构建做准备

set -e

# 获取项目根目录
PROJECT_ROOT=$(pwd)

echo "🚀 开始构建 Centra AI..."

# 1. 构建 web/console
echo "📦 [1/3] 构建管理后台 (Console)..."
cd $PROJECT_ROOT/web/console
npm install
npm run build
cd $PROJECT_ROOT

# 2. 构建 web/front
echo "📦 [2/3] 构建前台门户 (Portal)..."
cd $PROJECT_ROOT/web/front
npm install
npm run build
cd $PROJECT_ROOT

# 3. 同步到 api/static
echo "🔄 [3/3] 同步静态资源到后端..."
# 清理旧资源
rm -rf api/static/console/*
rm -rf api/static/front/*

# 复制新资源
cp -R web/console/dist/* api/static/console/
cp -R web/front/out/renderer/* api/static/front/

echo "✅ 构建同步完成！"
echo "👉 您现在可以运行: docker compose -f docker/docker-compose.prod.yml up -d --build"
