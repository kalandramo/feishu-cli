# feishu-cli MCP Server 部署指南（Kubernetes）

把 feishu-cli 作为 MCP server 部署到 Kubernetes，供集群内外的 AI 客户端
（VSCode Copilot / Cursor / 自研 Agent）通过 Streamable HTTP 接入。

本文档对应**无状态部署形态**：凭证与认证 token 全部通过 Secret 环境变量注入，
不挂载任何持久卷，可水平扩展、可滚动更新。

---

## 1. 部署形态与约束

### 1.1 为什么容器部署使用 Streamable HTTP

cobramcp 提供两种传输形态：

| 形态 | 启动命令 | 适用场景 |
| --- | --- | --- |
| stdio | `feishu-cli mcp start` | 客户端与进程在同一台机器（本地编辑器直接拉起） |
| Streamable HTTP | `feishu-cli mcp stream` | 跨进程 / 跨主机，**容器部署使用这个** |

stdio 依赖客户端与进程共享标准输入输出，跨 Pod 边界无法提供，因此容器里固定用
`mcp stream`，客户端连接到 `/mcp` 端点。

### 1.2 配置与凭证从哪来（关键）

feishu-cli 的配置目录**硬编码在 `$HOME/.feishu-cli`**（见
`internal/profile/store.go:120` 的 `RootDir()`），无法用环境变量覆盖。容器里
`nonroot` 用户没有可写的 HOME，所以本方案**不依赖任何配置文件**，凭证全部走
环境变量：

| 环境变量 | 作用 | 必需 |
| --- | --- | --- |
| `FEISHU_APP_ID` | 飞书应用 app_id | 是 |
| `FEISHU_APP_SECRET` | 飞书应用 app_secret | 是 |
| `MCP_AUTH_TOKEN` | MCP 客户端静态 Bearer token | 生产必需 |
| `FEISHU_WIKI_SPACE_ID` | 限制 MCP 创建文档资源的目标知识空间；不填则不启用 | 否 |
| `FEISHU_WIKI_PARENT_NODE_TOKEN` | 固定新建 Wiki 文档的父节点 token；不填则不限制父节点 | 否 |

优先级链（见 `internal/config/config.go`）：命令行 flag > 环境变量 > 配置文件。

### 1.3 MCP 文档工具范围

MCP 默认只暴露 Docx、原生 Markdown 工具，Wiki 文档节点的创建/读取，以及 Sheet 的读取、单元格写入和追加工具。不会暴露应用管理或 Wiki 空间创建/删除；Wiki 文档节点创建受 `FEISHU_WIKI_SPACE_ID` 约束（如已配置），新增命令必须在 `cmd/mcp.go` 的 allowlist 中显式批准。
在容器 `env` 中配置 `FEISHU_WIKI_SPACE_ID` 后，`wiki create` 会使用该既有空间；调用方传入其他空间 ID 时会被拒绝。
同时配置 `FEISHU_WIKI_PARENT_NODE_TOKEN` 后，新文档会创建在该既有节点下：省略 `parent-node` 时自动填入固定值，传入相同 token 允许，传入其他 token 在请求飞书前拒绝。值为 Wiki 链接中 `/wiki/` 后的节点 token，不是文档对象 token；该节点须属于目标空间，应用须有创建权限。

配置空间或父节点任一限制时，MCP 都会隐藏可绕过创建位置的其他资源创建工具。这只约束新资源创建位置，不限制已有文档的读取和正文编辑。建议同时配置空间与父节点；需构建包含此功能的新镜像并更新 Deployment 后生效。

构建后用 `feishu-cli mcp tools` 检查工具列表，确认没有 `apps`、`wiki space-create`、`wiki delete-space`、`sheet create` 等工具。飞书应用自身的开放平台权限仍需按最小权限原则配置。

> **局限**：本形态不支持 `auth login` 的持久化 User Token（那需要写
> `~/.feishu-cli/token.json`）。需要 User Token 的工具可通过
> `FEISHU_USER_ACCESS_TOKEN` 注入预生成的 token，但它会过期且不能自动刷新；
> 以此方式运行时，所有调用都共享该 User Token 对应的用户身份。若要让多个调用者
> 以各自身份执行，需要实现调用者身份认证与逐用户 Token 映射，不能共用单一环境变量。

### 1.4 暴露的命令面

MCP 工具列表由 `cmd/mcp.go` 的默认拒绝 allowlist 控制，仅暴露文档工作流需要的命令；
新增业务命令不会自动进入工具列表。凭证和本机覆盖参数也不会出现在工具 schema 中。
构建后可用下面的命令核对实际工具数和名称：

```bash
feishu-cli mcp tools && jq 'length' mcp-tools.json
```

扩展暴露面时，在 `cmd/mcp.go` 中显式增加命令组或完整命令路径，并更新选择器测试。

---

## 2. 构建镜像

### 2.1 本地构建

在仓库根目录执行：

```bash
docker build -t feishu-cli-mcp:latest .
```

多阶段构建：builder 阶段用 `golang:1.27.5` 编译静态二进制，runtime 阶段用
`gcr.io/distroless/static-debian12:nonroot`——不含 shell 与包管理器，攻击面最小。

注入版本号：

```bash
docker build \
  --build-arg VERSION=$(git describe --tags --always) \
  --build-arg BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S') \
  -t feishu-cli-mcp:$(git describe --tags --always) .
```

### 2.2 推送到镜像仓库

```bash
REGISTRY=registry.example.com/your-namespace
TAG=$(git describe --tags --always)
docker build -t $REGISTRY/feishu-cli-mcp:$TAG .
docker push $REGISTRY/feishu-cli-mcp:$TAG
```

然后修改 `deploy/k8s/deployment.yaml` 里的 `image:` 字段为实际地址。

> **说明**：本次交付**未在本机验证 `docker build`**（开发环境无 docker）。
> Dockerfile 的正确性依据是：二进制 `CGO_ENABLED=0` 静态编译、无 CGO 依赖、
> 资源全部 `go:embed` 内嵌（`internal/registry/*.go`）、运行时无需外部数据文件
> ——这些都已通过源码核实。首次构建若报错，优先检查 `GO_VERSION` 是否与
> `go.mod` 的 `go` directive 一致。

---

## 3. 创建 Secret

**推荐方式**（不把明文写进文件）：

```bash
kubectl create secret generic feishu-cli-mcp-secret \
  --from-literal=FEISHU_APP_ID=cli_xxxxxxxxxxxx \
  --from-literal=FEISHU_APP_SECRET=xxxxxxxxxxxxxxxx \
  --from-literal=MCP_AUTH_TOKEN=$(openssl rand -hex 32)
```

**模板方式**（适合 GitOps，注意别提交真实值）：

```bash
cp deploy/k8s/secret.example.yaml /tmp/feishu-secret.yaml
# 编辑 /tmp/feishu-secret.yaml 填入真实值
kubectl apply -f /tmp/feishu-secret.yaml
```

生产环境建议用 External Secrets Operator / Vault 从密钥管理系统同步，避免凭证
落在 Git 历史里。

`MCP_AUTH_TOKEN` 生成建议：`openssl rand -hex 32`（64 位十六进制，足够随机）。

---

## 4. 部署

```bash
kubectl apply -f deploy/k8s/deployment.yaml
kubectl apply -f deploy/k8s/service.yaml

# 查看状态
kubectl rollout status deployment/feishu-cli-mcp
kubectl get pods -l app.kubernetes.io/name=feishu-cli-mcp
```

Deployment 的关键设计：

- **`args` 注入 `--auth-token $(MCP_AUTH_TOKEN)`**：cobramcp 的 `--auth-token`
  只从命令行 flag 读取（不读环境变量），而 distroless 无 shell、CMD 里不能做
  `$(VAR)` 展开。因此改用 k8s `args`——`$(MCP_AUTH_TOKEN)` 由 **kubelet 展开**
  （不是 shell 展开），无 shell 镜像同样可用。
- **`readOnlyRootFilesystem: true`**：容器根文件系统只读。feishu-cli 在无配置
  文件时不写盘，因此该约束成立。
- **TCP 探测**：MCP HTTP 服务没有独立的 `/healthz` 端点，用 TCP 探测判断进程是否在
  监听（详见第 6 节）。

---

## 5. 验证部署

### 5.1 端口转发到本地

```bash
kubectl port-forward svc/feishu-cli-mcp 8080:8080
```

### 5.2 验证认证生效

```bash
# Streamable HTTP 使用同一个 /mcp 端点收发 JSON-RPC。
INIT='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"curl-check","version":"1.0"}}}'

# 不带 token → 期望 401
curl -s -o /dev/null -w "%{http_code}\n" \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  --data "$INIT" http://127.0.0.1:8080/mcp

# 带正确 token → 期望 200，返回 initialize 响应
curl -s -w "\nHTTP %{http_code}\n" \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  -H 'Authorization: Bearer <你的 MCP_AUTH_TOKEN>' \
  --data "$INIT" http://127.0.0.1:8080/mcp
```

### 5.3 验证工具列表

用任意支持 Streamable HTTP 的 MCP 客户端，或运行下面的命令查看工具列表：

```bash
# 本地二进制直接验证工具面（不经网络）
feishu-cli mcp tools && cat mcp-tools.json | jq 'length'
# 当前源码构建的工具数以实际输出为准；MCP 工具由命令选择器筛选。
```

---

## 6. 健康检查说明

Streamable HTTP 在 `/mcp` 提供统一的 MCP 端点，**没有独立的健康检查端点**。
端点受认证中间件保护；健康探测不应发送未经认证的 MCP 请求。

因此 liveness/readiness probe 使用 TCP 探测（`tcpSocket.port: 8080`），它只判断
端口是否在监听，不经过认证层，语义正确。

> 不要用 MCP 业务端点作为 `httpGet` probe：它需要认证且不是健康检查接口。

---

## 7. 客户端接入

### 7.1 集群内应用

MCP 客户端配置指向：

```
http://feishu-cli-mcp.<namespace>.svc.cluster.local:8080/mcp
Authorization: Bearer <MCP_AUTH_TOKEN>
```

### 7.2 集群外暴露

- **简单**：把 Service 的 `type` 改为 `LoadBalancer` 或 `NodePort`。
- **Ingress**：Streamable HTTP 可能使用流式响应，建议在 Ingress 上关闭响应缓冲、放宽超时，例如
  Nginx Ingress：

  ```yaml
  metadata:
    annotations:
      nginx.ingress.kubernetes.io/proxy-buffering: "off"
      nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"
      nginx.ingress.kubernetes.io/proxy-send-timeout: "3600"
  ```

  并确保 `/mcp` 路径完整转发到本 Service。

> 集群外暴露时，`--auth-token` 是唯一防线（传输层建议再套 TLS）。不要省略。

---

## 8. 常见问题

**Pod 起不来，日志报 "缺少 app_id"**
Secret 未创建或 key 名不匹配。检查 `kubectl get secret feishu-cli-mcp-secret -o
jsonpath='{.data}'`，确认 `FEISHU_APP_ID` / `FEISHU_APP_SECRET` 存在。

**调用工具返回 401**
客户端没带 `Authorization: Bearer <token>`，或 token 与 Secret 里的
`MCP_AUTH_TOKEN` 不一致。

**工具列表为空**
检查 `cmd/mcp.go` 的命令选择器和镜像版本，确认目标业务命令可执行且未被排除。

**调整 MCP 暴露能力**
调整 `cmd/mcp.go` 中的命令选择器并重新构建镜像。扩展前要评估新增命令是否会执行写入或破坏性操作。

**需要 User Token 类能力（审批 / mail / vc / minutes）**
无状态形态可以注入 `FEISHU_USER_ACCESS_TOKEN`，但 Token 会过期且不能自动刷新；
所有请求也会以同一个用户身份执行。多用户场景应实现每个调用者各自的授权和 Token 管理。

---

## 9. 相关文件

| 文件 | 说明 |
| --- | --- |
| `Dockerfile` | 多阶段构建，产出 distroless 运行时镜像 |
| `.dockerignore` | 构建上下文排除项 |
| `deploy/k8s/secret.example.yaml` | Secret 模板（占位值） |
| `deploy/k8s/deployment.yaml` | Deployment（无状态，env 注入凭证与 token） |
| `deploy/k8s/service.yaml` | ClusterIP Service |
| `cmd/mcp.go` | MCP 暴露策略（命令选择器） |
