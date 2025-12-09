#!/bin/bash

# DGSF 开源项目发布脚本
# 使用方法: ./scripts/publish_to_github.sh

set -e

echo "🚀 DGSF 开源项目发布流程"
echo "=========================="

# 检查是否已初始化git
if [ ! -d ".git" ]; then
    echo "📦 初始化Git仓库..."
    git init
    git add .
    git commit -m "feat: initial commit - DGSF Distributed Game Server Framework"
fi

# 设置GitHub仓库信息
read -p "请输入GitHub用户名: " GITHUB_USERNAME
read -p "请输入仓库名称 (默认为 dgsf): " REPO_NAME
REPO_NAME=${REPO_NAME:-dgsf}

echo "🔗 设置Git远程仓库..."
git remote add origin "https://github.com/$GITHUB_USERNAME/$REPO_NAME.git" || true

# 创建GitHub仓库
echo "📝 在GitHub上创建仓库..."
read -p "是否需要在GitHub上创建新仓库? (y/n): " CREATE_REPO
if [ "$CREATE_REPO" = "y" ] || [ "$CREATE_REPO" = "Y" ]; then
    echo "请确保已安装GitHub CLI (gh) 并已完成认证"
    echo "运行: gh auth login"
    read -p "按回车键继续..." 
    
    gh repo create "$REPO_NAME" \
        --description "Distributed Game Server Framework - 高性能分布式游戏服务器框架" \
        --public \
        --push \
        --remote origin \
        --source=. \
        --confirm
fi

# 推送代码
echo "📤 推送代码到GitHub..."
git branch -M main
git push -u origin main

echo "✅ 代码推送完成!"

# 设置GitHub Pages (用于文档)
echo "🌐 设置GitHub Pages..."
read -p "是否要设置GitHub Pages用于文档? (y/n): " SETUP_PAGES
if [ "$SETUP_PAGES" = "y" ] || [ "$SETUP_PAGES" = "Y" ]; then
    gh repo edit "$GITHUB_USERNAME/$REPO_NAME" --enable-pages --pages-build-type workflow
    echo "GitHub Pages已启用，请配置docs/目录下的文档"
fi

# 设置GitHub Actions secrets
echo "🔐 设置GitHub Secrets..."
read -p "是否要设置Docker Hub凭据? (y/n): " SETUP_DOCKER
if [ "$SETUP_DOCKER" = "y" ] || [ "$SETUP_DOCKER" = "Y" ]; then
    read -p "请输入Docker Hub用户名: " DOCKER_USERNAME
    read -s -p "请输入Docker Hub访问令牌: " DOCKER_TOKEN
    echo
    
    gh secret set DOCKERHUB_USERNAME -b "$DOCKER_USERNAME"
    gh secret set DOCKERHUB_TOKEN -b "$DOCKER_TOKEN"
fi

echo "🎉 发布流程完成!"
echo ""
echo "下一步行动:"
echo "1. 检查GitHub Actions运行状态"
echo "2. 完善项目文档"
echo "3. 开始社区推广"
echo "4. 接受贡献和反馈"
echo ""
echo "项目地址: https://github.com/$GITHUB_USERNAME/$REPO_NAME"