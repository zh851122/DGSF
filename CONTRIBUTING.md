# 贡献者指南

欢迎参与 DGSF 项目贡献！本指南将帮助您了解如何为项目做出贡献。

## 开始之前

### 行为准则
请阅读并遵守我们的 [行为准则](CODE_OF_CONDUCT.md)。

### 需要帮助？
- 查看 [文档](docs/)
- 在 [GitHub Discussions](https://github.com/yourname/dgsf/discussions) 提问
- 加入我们的 [Discord 社区](https://discord.gg/your-invite-link)

## 如何贡献

### 报告问题
1. 在提交问题前，请先搜索是否已有类似问题
2. 使用问题模板提供详细信息
3. 包括复现步骤、期望行为和实际行为

### 功能请求
1. 描述您需要的功能
2. 解释为什么这个功能很重要
3. 提供使用场景示例

### 代码贡献

#### 第一步：Fork 项目
1. 点击页面右上角的 "Fork" 按钮
2. 克隆您的 fork 到本地
```bash
git clone https://github.com/your-username/dgsf.git
cd dgsf
```

#### 第二步：设置开发环境
1. 安装 Go 1.21+
2. 安装依赖
```bash
go mod download
```

#### 第三步：创建分支
```bash
git checkout -b feature/your-feature-name
```

#### 第四步：开发代码
1. 遵循代码规范
2. 编写测试用例
3. 更新相关文档

#### 第五步：提交代码
```bash
git add .
git commit -m "feat: add your feature description"
```

#### 第六步：推送代码
```bash
git push origin feature/your-feature-name
```

#### 第七步：创建 Pull Request
1. 访问您的 fork 页面
2. 点击 "Compare & pull request"
3. 填写 PR 描述，使用模板
4. 等待代码审查

## 代码规范

### Go 代码规范
- 使用 `gofmt` 格式化代码
- 遵循 Effective Go 指南
- 使用 `golangci-lint` 进行代码检查

### 提交信息规范
使用约定式提交格式：
- `feat:` 新功能
- `fix:` 修复问题
- `docs:` 文档更新
- `style:` 代码格式调整
- `refactor:` 代码重构
- `test:` 测试相关
- `chore:` 构建过程或辅助工具变动

### 测试要求
- 新功能必须包含测试用例
- 测试覆盖率不能降低
- 使用表格驱动测试

## 项目结构

```
dgsf/
├── cmd/          # 命令行程序
├── internal/     # 内部包（不对外暴露）
├── pkg/          # 可公开使用的包
├── docs/         # 文档
├── examples/     # 使用示例
└── deployments/   # 部署配置
```

## 开发流程

### 1. 讨论设计
在开始编码前，请在 Discussions 中讨论设计方案。

### 2. 编写文档
代码变更必须包含相应的文档更新。

### 3. 代码审查
所有 PR 都需要经过至少一位维护者的审查。

### 4. 持续集成
PR 必须通过所有 CI 检查才能合并。

## 环境设置

### 本地开发
```bash
# 安装工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 运行测试
make test

# 代码检查
make lint

# 构建项目
make build
```

### 依赖管理
- 使用 Go Modules
- 定期更新依赖
- 审核第三方依赖安全性

## 文档贡献

### 文档类型
1. **技术文档** - API 参考、架构设计
2. **用户指南** - 快速开始、教程
3. **开发文档** - 贡献指南、设计决策

### 文档格式
- 使用 Markdown 格式
- 遵循一致的风格指南
- 包含代码示例

## 社区角色

### 贡献者
- 提交代码、文档、问题报告
- 参与讨论和代码审查

### 维护者
- 合并 PR
- 管理版本发布
- 指导新贡献者

### 项目负责人
- 制定项目路线图
- 管理社区资源
- 做出最终决策

## 获取帮助

### 学习资源
- [Go 官方文档](https://golang.org/doc/)
- [GitHub 协作指南](https://docs.github.com/en/github/collaborating-with-issues-and-pull-requests)

### 联系方式
- GitHub Issues: 报告问题
- GitHub Discussions: 技术讨论
- Discord: 实时交流

## 致谢
感谢您的贡献！每个贡献者都将被列入 [贡献者列表](CONTRIBUTORS.md)。

---

Happy Contributing! 🚀