# OpenList Share Portal

[English](README.md)

OpenList Share Portal 是一个为 [OpenList](https://github.com/OpenListTeam/OpenList) 提供外部门户能力的独立 Web 项目。它把文件分享、资料收集和轻量管理从完整 OpenList 后台中拆出来，让外部用户只接触干净、可控的分享页或收集页。

![OpenList Share Portal](docs/images/cover.png)

## 功能特性

- **外部分享页**：可以为目录或指定文件创建独立分享链接。
- **访问控制**：支持密码、过期时间、启用/禁用和访问次数限制。
- **批量下载**：访问者可以勾选多个文件并打包下载 ZIP。
- **资料收集表单**：创建上传链接，让外部用户提交文件或文件夹。
- **自定义收集字段**：可以配置姓名、团队、备注、编号等字段。
- **管理后台**：统一管理分享链接、收集链接、提交记录和链接状态。
- **基于 OpenList API**：文件存储和文件操作仍由 OpenList 提供，门户只保存元数据。
- **部署简单**：Go 后端内嵌 React SPA，SQLite 存储元数据，并提供 Docker 镜像。

## 截图

### 管理后台

![管理后台](docs/images/admin-dashboard.png)

### 分享页面

![分享页面](docs/images/share-page.png)

### 收集表单

![收集表单](docs/images/collect-form.png)

## Docker 镜像

镜像已发布到 Docker Hub：

```bash
docker pull introlqwq/openlist-share-portal:latest
```

已推送镜像信息：

```text
docker.io/introlqwq/openlist-share-portal:latest
digest: sha256:00c93bc433f35cff7f60f13fdf18e9629134227b198a9aa077f2080aa7dead41
```

## 快速部署

如果你已经用 Docker Compose 部署了 OpenList，只需要在原来的 Compose 文件里追加 `openlist-share-portal` 服务，并让 `OPENLIST_URL` 指向 OpenList 的内部服务名即可。

下面是基于常见 OpenList Compose 的示例：

```yaml
services:
  openlist:
    image: openlistteam/openlist:latest
    restart: unless-stopped
    volumes:
      - openlist-data:/opt/openlist/data
    ports:
      - "5244:5244"
    environment:
      - UMASK=022
      - TZ=Asia/Shanghai

  openlist-share-portal:
    image: introlqwq/openlist-share-portal:latest
    restart: unless-stopped
    depends_on:
      - openlist
    ports:
      - "5245:8080"
    environment:
      - OPENLIST_URL=http://openlist:5244
      - OPENLIST_PUBLIC_URL=http://localhost:5244
      - DB_PATH=/data/openlist-share-portal.db
      - PORT=8080
      - MAX_UPLOAD_SIZE=524288000
      - JWT_REFRESH_INTERVAL=24h
    volumes:
      - openlist-share-portal-data:/data

volumes:
  openlist-data:
  openlist-share-portal-data:
```

启动：

```bash
docker compose up -d
```

访问地址：

- OpenList：`http://localhost:5244`
- Share Portal 管理后台：`http://localhost:5245/admin`

使用 OpenList 的管理员用户名和密码登录 Share Portal。

### 公开访问地址配置

`OPENLIST_PUBLIC_URL` 用于为访问者重写下载链接。它应该填写浏览器能够访问到的 OpenList 地址。

例如：

```yaml
environment:
  - OPENLIST_URL=http://openlist:5244
  - OPENLIST_PUBLIC_URL=https://openlist.example.com
```

## 源码构建部署

仓库内也保留了源码构建用的 Compose 文件：

```bash
docker compose up --build
```

该方式会同时启动 OpenList 和 OpenList Share Portal。OpenList 暴露在 `5244` 端口，Share Portal 暴露在 `5245` 端口。

## 架构

```text
                         docker-compose network
┌───────────────────────────────────────────────────────────┐
│                                                           │
│  ┌─────────────────────┐      ┌────────────────────────┐  │
│  │      OpenList        │      │ OpenList Share Portal  │  │
│  │      :5244           │      │ :8080                  │  │
│  │                      │      │  ┌──────────────────┐  │  │
│  │  REST API            │◄─────┤  │ Go + Gin         │  │  │
│  │  /api/fs/list        │ JWT  │  │ SQLite metadata  │  │  │
│  │  /api/fs/get         │+sign │  ├──────────────────┤  │  │
│  │  /d/*path            │      │  │ React SPA        │  │  │
│  │  /p/*path            │      │  └──────────────────┘  │  │
│  └─────────────────────┘      └────────────────────────┘  │
└───────────────────────────────────────────────────────────┘
```

- **Go 后端**：代理 OpenList API，管理会话，校验分享范围，并保存门户元数据。
- **React SPA**：提供管理后台、分享文件浏览器和资料收集表单。
- **SQLite**：保存分享链接、收集链接、自定义字段、提交记录和管理会话元数据。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `OPENLIST_URL` | `http://localhost:5244` | Share Portal 调用 OpenList API 的内部地址。 |
| `OPENLIST_PUBLIC_URL` | `http://localhost:5244` | 浏览器可访问的 OpenList 地址，用于重写下载链接。 |
| `DB_PATH` | `ext-web.db` | SQLite 数据库路径。Docker 部署时建议挂载到数据卷。 |
| `PORT` | `8080` | 容器内 HTTP 监听端口。 |
| `MAX_UPLOAD_SIZE` | `524288000` | 最大上传大小，默认 500 MB。 |
| `JWT_REFRESH_INTERVAL` | `24h` | 刷新 OpenList 管理员 JWT 的间隔。 |
| `DEV_MODE` | `false` | 开发模式下设为 `true`，非 API 请求会代理到 Vite。 |

## 本地开发

### 前置要求

- Go 1.24+
- Node.js 20+

### 启动开发环境

```bash
# 前端
cd web
npm install
npm run dev

# 后端，另开一个终端
DEV_MODE=true go run main.go
```

开发模式下，后端监听 `:8080`，非 API 请求会代理到 Vite。

### 构建

```bash
cd web
npm run build

cd ..
go build -o ext-web .
```

### 测试

```bash
go test ./...

cd web
npm run test
npm run test:coverage
```

## License

OpenList Share Portal 使用 MIT License 发布，详见 [LICENSE](LICENSE)。
