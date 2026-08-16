# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0011`
- 项目名称：馆藏昆虫标本借展服务
- 项目说明：馆藏昆虫标本借展服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0011:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0011:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0011:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 馆藏昆虫标本借展服务

中文 | [English](#)

## 项目简介

本项目是一个基于 Go 标准库的馆藏昆虫标本借展服务，提供标本登记、保存状况检查、借展申请、审核、出库、归还验收以及按分类查询可借标本等功能。服务使用内存存储，无需外部依赖，所有数据在进程内维护，适合演示与测试。

## 功能特性

- 标本登记：记录标本分类、名称和保存状况。
- 保存状况检查：更新标本保存状况，自动调整标本借出限制状态。
- 借展申请：为可借标本创建借展申请，防止同一标本同时存在多个有效借展。
- 审核批准：仅保存状况适合展出的标本可被批准借展。
- 出库：批准后的申请方可出库。
- 归还验收：归还时若发现损伤，标本自动变为限制借出状态，并标记申请为损伤归还。
- 分类查询：按分类列出当前可借标本（保存状况良好且无有效借展）。

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go          # 服务入口
├── internal/
│   ├── domain/
│   │   └── models.go        # 领域模型定义
│   ├── storage/
│   │   └── memory.go        # 内存存储实现
│   ├── service/
│   │   ├── service.go       # 业务逻辑层
│   │   └── service_test.go  # 业务逻辑测试
│   └── api/
│       ├── router.go        # 路由定义
│       └── handlers.go      # HTTP 处理器
├── go.mod
└── README.md
```

## 快速开始

### 环境要求

- Go 1.21 或更高版本（本仓库在 go1.26.5 下验证通过）

### 运行服务

```bash
go run ./cmd/server
```

服务默认监听 `:8080` 端口。

### 运行测试

```bash
go test ./...
```

### 运行静态检查

```bash
go vet ./...
```

### 构建

```bash
go build ./...
```

## API 文档

所有接口均返回 JSON 格式。

### 1. 登记标本

- **URL**: `POST /specimens`
- **请求体**:
```json
{
  "category": "鳞翅目",
  "name": "金斑喙凤蝶",
  "condition": "good"
}
```
- **响应** (201):
```json
{
  "specimen": {
    "id": "SP001",
    "category": "鳞翅目",
    "name": "金斑喙凤蝶",
    "condition": "good",
    "status": "available"
  }
}
```

### 2. 保存状况检查

- **URL**: `POST /specimens/condition`
- **请求体**:
```json
{
  "specimen_id": "SP001",
  "condition": "poor"
}
```
- **响应** (200):
```json
{
  "message": "condition updated"
}
```

### 3. 查询可借标本（按分类筛选）

- **URL**: `GET /specimens?category=鳞翅目`
- **响应** (200):
```json
{
  "specimens": [
    {
      "id": "SP001",
      "category": "鳞翅目",
      "name": "金斑喙凤蝶",
      "condition": "good",
      "status": "available"
    }
  ]
}
```

### 4. 创建借展申请

- **URL**: `POST /loan-applications`
- **请求体**:
```json
{
  "specimen_id": "SP001",
  "applicant": "自然博物馆"
}
```
- **响应** (201):
```json
{
  "loan": {
    "id": "LN001",
    "specimen_id": "SP001",
    "applicant": "自然博物馆",
    "status": "pending"
  }
}
```

### 5. 批准借展申请

- **URL**: `POST /loan-applications/approve`
- **请求体**:
```json
{
  "loan_id": "LN001"
}
```
- **响应** (200):
```json
{
  "message": "loan approved"
}
```

### 6. 出库

- **URL**: `POST /loan-applications/checkout`
- **请求体**:
```json
{
  "loan_id": "LN001"
}
```
- **响应** (200):
```json
{
  "message": "loan checked out"
}
```

### 7. 归还验收

- **URL**: `POST /loan-applications/return`
- **请求体**:
```json
{
  "loan_id": "LN001",
  "damaged": true
}
```
- **响应** (200):
```json
{
  "message": "loan returned"
}
```

## 状态模型说明

### 标本保存状况（Condition）

- `good`：保存状况良好，适合展出
- `poor`：保存状况不佳，不适合展出

### 标本状态（Status）

- `available`：可借出（保存状况良好且无有效借展）
- `restricted`：限制借出（保存状况不佳或归还时发现损伤）

### 借展申请状态（LoanStatus）

- `pending`：待审核
- `approved`：已批准
- `checked_out`：已出库
- `returned`：已归还（无损伤）
- `returned_damaged`：已归还（有损伤）
- `rejected`：已拒绝（本实现未使用，保留扩展）

## 部署说明

本仓库包含完整的 Docker 和 BENZHI 构建环境文件（如 Dockerfile、benzhi.Dockerfile、build_docker.sh 等），可通过以下命令构建并运行容器：

```bash
# 构建标准 Docker 镜像
./build_docker.sh

# 构建 BENZHI 镜像
./build_benzhi_docker.sh
```

镜像默认基于 linux/amd64 和 linux/arm64 双架构，可在离线环境下运行。详细说明参见 `BENZHI_README.md`。

## 示例使用（curl）

```bash
# 登记标本
curl -X POST http://localhost:8080/specimens \
  -H "Content-Type: application/json" \
  -d '{"category":"鞘翅目","name":"独角仙","condition":"good"}'

# 创建借展申请
curl -X POST http://localhost:8080/loan-applications \
  -H "Content-Type: application/json" \
  -d '{"specimen_id":"SP001","applicant":"昆虫研究所"}'

# 查询可借标本
curl "http://localhost:8080/specimens?category=鞘翅目"
```

## 许可证

MIT
