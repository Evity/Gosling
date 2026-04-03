# Gosling Contributing Guide

感谢你对 Gosling 项目的贡献！

## 开发流程

### 1. Fork 仓库

点击 GitHub 页面右上角的 "Fork" 按钮。

### 2. 克隆仓库

```bash
git clone https://github.com/YOUR_USERNAME/Gosling.git
cd Gosling
```

### 3. 创建分支

```bash
git checkout -b feature/your-feature-name
# 或
git checkout -b fix/your-bug-fix
```

### 4. 开发

遵循 `.github/instructions.md` 中的开发规范。

**核心要求:**
- 每次都要测试
- 测试覆盖率要高
- 边界条件都要覆盖
- 完成需求后生成相应文档

### 5. 运行测试

```bash
# 运行所有测试
make test

# 查看覆盖率
make test-coverage

# 运行 lint
make lint
```

### 6. 提交

```bash
git add .
git commit -m "feat(scope): description"
```

**Commit 类型:**
- `feat`: 新功能
- `fix`: Bug 修复
- `docs`: 文档更新
- `test`: 测试相关
- `refactor`: 重构
- `perf`: 性能优化
- `chore`: 构建/工具

### 7. 推送并创建 PR

```bash
git push origin feature/your-feature-name
```

然后在 GitHub 上创建 Pull Request。

## 代码审查

所有 PR 必须通过以下检查：
- [ ] 所有测试通过
- [ ] 测试覆盖率 ≥ 80%
- [ ] Lint 检查通过
- [ ] 文档已更新

## 问题反馈

如果发现 Bug 或有功能建议，请创建 Issue。
