# Docker 与运行环境审计

- 日期：2026-10-01，Asia/Shanghai。
- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
- diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。
- 来源：主代理，omo:debugging 运行审计，只读环境检查与限时隔离项目构建。
- Verdict：**FAIL**，当前不能确认容器成功启动。Docker daemon 自身处于运行状态。

## R1：当前 Docker 未启动的原因与证据

### 镜像获取路径受阻，置信度高

Docker Server 29.8.1 可响应，systemd 显示 active/running。当前并非 daemon 没启动。[daemon 证据](runtime-evidence/00-daemon.txt)。

实际 daemon 配置的 HTTP/HTTPS 代理为 192.168.5.11:7890；通过此代理请求 registry-1.docker.io/v2/ 均返回 HTTP 000、curl exit 28。shell 使用 192.168.5.24:7890，经当前 shell 代理访问同一地址返回 HTTP 401、exit 0，说明该路径能收到 registry 响应，401 是未认证请求的响应。[代理对照](runtime-evidence/03-proxy-comparison.txt)。

限时 25 秒执行独立项目 `gosling-review-20261001-dmwg` 的 Compose build，停在 FROM golang:1.24-alpine，退出 124，未生成项目镜像。此结果与 daemon 代理不可达一致，但限时内没有获取 Docker 自身的详细代理错误，因此不把它写成新的完整拉取错误栈。[构建日志](runtime-evidence/06-docker-build.txt)。

建议将 Docker daemon 代理改为当前可达的受控代理，或按网络策略移除代理后重新验证镜像获取。当前评审未修改 /etc、重启 Docker 或启动完整基础设施栈，不能声称已修复。

### 默认 8080 发布存在独立端口冲突，置信度高

`ss` 显示宿主机 *:8080 已监听。旧 Jenkins 容器处于 Created，保留了 bind 8080 address already in use 错误，标签工作目录是旧路径 `/home/evity/share/Repos/Gosling`。它不是当前已运行的 Gosling 容器，也不能据此断言当前占用者就是 Jenkins。[端口与旧容器证据](runtime-evidence/01-port-conflict.txt)。

Compose 默认 Gosling 仍发布 8080，因此镜像构建成功后仍可能被该端口冲突阻止。`GOSLING_PORT=8081 docker compose config --quiet` 通过，渲染结果发布 8081，gosling 没有 depends_on；Makefile dry-run 仅启动 gosling。[配置证据](runtime-evidence/02-compose-config.txt)。8081 是否可用仍应在真正启动前检查。

### systemd drop-in 格式存在原有问题

UnitFileState 为 bad。只读结构检查发现 http-proxy.conf 仅一条非注释行，起始 section header 后有其他内容，不符合独立 `[Service]` 行格式。[格式证据](runtime-evidence/05-dropin-format.txt)。这是后续 reload/restart 的配置风险，不能用它解释当前 daemon 没运行，因为当前状态明确为 running。

## R2：验证工具链缺口

主机 Go 是 go1.27.1-X:nodwarf5，golangci-lint 2.12.2 使用 go1.26.4 构建。当前 make lint 在 Go 标准库 math/rand/v2 的 typecheck 失败，报 method must have no type parameters 和 undefined: rand，exit 2。不是业务代码已经被证明 lint 失败，也不能声称 lint 通过。[完整日志](runtime-evidence/04-lint.txt)。应使用与项目和分析工具兼容的固定 Go 工具链重跑。

## 已验证与尚未验证

- Docker daemon 可访问、代理端点对照、8080 冲突、Compose 解析和独立应用入口均有当前证据。
- 镜像构建和容器启动未通过；没有启动或验证 MySQL、Redis、RabbitMQ、ES 等真实后端。
- 当前应用使用 memory/noop，独立 native HTTP 验证与容器、真实 Steam 链路验收是不同证据。
- buildx 缺失导致 classic builder 回退，是工具环境观察；限时构建未显示它是主要失败原因。
- 未删除旧 Jenkins 容器、修改全局镜像缓存、修改系统配置或覆盖已有工作区改动。

## 主代理亲自执行 HTTP 复核

首次连接 QA 的 19081 端口时，QA 服务已停止，curl 全部 exit 7；此为验证交接失败，未作为产品功能失败。[失败交接记录](runtime-evidence/07-root-manual-http.txt)。

主代理随后从冻结源码构建独立临时二进制，在 19082 启动进程并亲自使用 curl：health 200、无凭据创建 201、正确 query 搜索 200、错误 JSON 400、删除 204。`query=DoesNotMatch` 返回 total 0，而 `keyword=DoesNotMatch` 返回 total 1，验证前端参数名失配；metrics 返回 TODO 文本；最大 int 页码返回 500，Recovery 报 slice bounds out of range。后续 health 仍 200，说明 panic 被恢复但请求未正确处理。[完整 HTTP 证据](runtime-evidence/08-root-manual-http.txt)。

这些请求证明 native memory/noop 服务可运行，并确认缺陷可观察；最大页码的 500 是缺陷复现成功，不是功能验收通过。进程收到 Ctrl-C 后正常退出，临时二进制在复核后删除。`-h` 正常输出 config 参数；未把测试服务作为部署结果。
