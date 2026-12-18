# xiaociwei Docker Image

xiaociwei is an AI API Gateway Platform for distributing and managing AI product subscription API quotas.

## Quick Start

```bash
docker run -d \
  --name xiaociwei \
  -p 8080:8080 \
  -e DATABASE_URL="postgres://user:pass@host:5432/xiaociwei" \
  -e REDIS_URL="redis://host:6379" \
  ghcr.io/your-account/xiaociwei:<version>
```


## Docker Compose

```yaml
version: '3.8'

services:
  xiaociwei:
    image: ghcr.io/your-account/xiaociwei:<version>
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:postgres@db:5432/xiaociwei?sslmode=disable
      - REDIS_URL=redis://redis:6379
    depends_on:
      - db
      - redis

  db:
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=<password>
      - POSTGRES_DB=xiaociwei
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

## 内置充值钱包

钱包运行在主 `xiaociwei` 服务内，标准 Compose 无需新增 signer 容器。PostgreSQL、Redis 仍按所选 Compose 配置提供；使用外部依赖时只部署 `xiaociwei` 应用服务。

钱包沿用主 PostgreSQL `settings` 表的 `crypto.signer.vault` 密文行和历史 `crypto_signer_audit` 审计表。旧行名仅用于数据兼容；无需 signer socket、policy 文件或 SQLite state，不能改写旧迁移 263 或其 schema。

Docker 中必须持久保留环境变量或 secret 提供的 `TOTP_ENCRYPTION_KEY`（64 位十六进制）。环境变量是权威来源；数据库 `security_secrets.totp_encryption_key` 仅在 env 缺失时作为过渡回退并在启动时 WARN。钱包从该安装密钥独立派生加密子密钥，AES-256-GCM 密文保存在 PostgreSQL；不依赖容器临时文件，也不需要额外钱包密码、解锁操作或 signer 容器。重建容器后保留原安装密钥，种子自动加载。迁移步骤见 `deploy/TOTP_KEY_MIGRATION.md`。

首次导入两份有效且不同的助记词，通过后端新的 2FA 即可。更换 Gas 种子无未完成归集时立即生效。Gas 地址 EVM 路径为 `m/44'/60'/0'/0/0`；只有 Gas 助记词不能恢复用户充值私钥。

恢复需要完整数据库和原持久安装密钥，或离线保存的对应助记词。缺失安装密钥不能解密数据库中的种子；更换该值也会影响已有 2FA。旧 v1 口令密文不会自动覆盖，须从旧版本先导出并受控迁移。管理与恢复边界见 [支付文档](../docs/PAYMENT_CN.md#内置充值钱包部署与恢复)。

## Startup and Database Recovery

xiaociwei runs database migrations while starting. PostgreSQL may still be
recovering briefly after a host or Docker daemon restart. The application
retries transient PostgreSQL startup and connection errors with bounded
exponential backoff, then continues startup when the database is ready.
Permanent errors such as invalid credentials, migration checksum mismatches,
SQL errors, and incompatible data fail immediately.

The Compose deployment also checks PostgreSQL readiness with both `pg_isready`
and a simple SQL query. `depends_on: condition: service_healthy` helps order a
fresh Compose start, but application-level retries are still required when
Docker restores existing containers after a host restart.

## Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `DATABASE_URL` | PostgreSQL connection string | Yes | - |
| `REDIS_URL` | Redis connection string | Yes | - |
| `PORT` | Server port | No | `8080` |
| `GIN_MODE` | Gin framework mode (`debug`/`release`) | No | `release` |

## Supported Architectures

- `linux/amd64`
- `linux/arm64`

## Tags

- `latest` - Latest stable release
- `x.y.z` - Specific version
- `x.y` - Latest patch of minor version
- `x` - Latest minor of major version

## One-click rolling updates

The admin version menu uses the regular binary updater by default. A Docker
container cannot safely replace the executable inside its image, so production
Compose deployments should opt into the orchestrated updater instead.

The image contains `update-orchestrator.sh` at
`/usr/local/bin/xiaociwei-update`. Configure the application container with:

```yaml
environment:
  UPDATE_STRATEGY: orchestrated
  UPDATE_ORCHESTRATOR: /usr/local/bin/xiaociwei-update
  XIAOCIWEI_UPDATE_MODE: image
  XIAOCIWEI_UPDATE_COMPOSE_FILE: /opt/xiaociwei/docker-compose.yml
  XIAOCIWEI_UPDATE_SERVICES: xiaociwei-1,xiaociwei-2,xiaociwei-3
  XIAOCIWEI_UPDATE_HEALTH_URLS: http://127.0.0.1:7101/health,http://127.0.0.1:7102/health,http://127.0.0.1:7103/health
  XIAOCIWEI_UPDATE_PROJECT: xiaociwei
  SERVER_SHUTDOWN_TIMEOUT_SECONDS: "600"
  # Keep Docker's hard stop above the application drain window.
  XIAOCIWEI_UPDATE_DRAIN_TIMEOUT_SECONDS: "610"
  # Optional command wrapper when the container cannot use the socket group.
  # Example: sudo -n docker (requires a narrowly-scoped host sudo rule).
  XIAOCIWEI_UPDATE_DOCKER_COMMAND: docker
  XIAOCIWEI_UPDATE_AUTO_DOCKER_GROUP: "true"
  # Optional when .env is mode 600 and the app runs as a non-root user.
  XIAOCIWEI_UPDATE_HELPER_IMAGE: ghcr.io/your-account/xiaociwei:<version>
volumes:
  - /var/run/docker.sock:/var/run/docker.sock
  - /opt/xiaociwei:/opt/xiaociwei:ro
# Match the host socket group (get it with: stat -c '%g' /var/run/docker.sock).
group_add:
  - "989"
```

The image automatically mirrors the mounted socket's numeric group into the
`xiaociwei` user's supplementary groups before dropping privileges. This keeps
the documented `group_add` form optional for standard Compose deployments; set
`XIAOCIWEI_UPDATE_AUTO_DOCKER_GROUP=false` when group membership must remain
explicit. The socket is still a deliberate host-control capability and should
only be mounted for a trusted deployment.

The application image includes the Docker CLI, but Docker socket access is
intentionally opt-in because it grants host-level control. The Compose project
must be mounted at the same path inside the updater container. In `image` mode
the script pulls the target image, recreates each configured service in order,
waits for its health endpoint, and restores the previous version if any step
fails. If the mounted `.env` is root-only, the script starts the configured
helper image as UID 0 with only the Compose file, env file, and Docker socket
mounted; it never changes secret-file permissions. Compose files should use the
version variable so the target image is unambiguous:

```yaml
image: ghcr.io/your-account/xiaociwei:${XIAOCIWEI_VERSION:?set XIAOCIWEI_VERSION}
```

During each replacement the updater sends `SIGTERM` to exactly one replica.
The Go server closes its listener immediately, which prevents new requests
from entering that replica, and then waits for active HTTP/SSE requests to
finish. Docker applies `XIAOCIWEI_UPDATE_DRAIN_TIMEOUT_SECONDS` as the hard stop;
it must remain greater than `SERVER_SHUTDOWN_TIMEOUT_SECONDS`. Only after the
replica exits, starts on the new version, and passes its health check does the
updater continue to the next service.

When the release image is private or the deployment uses a locally built image,
use `runtime` mode instead. It downloads and verifies the matching release
binary, atomically replaces a mounted runtime path, and then performs the same
rolling health checks and rollback. For Docker, the path must be the path inside
the updater container and services are found by Compose labels, so no Compose
file or `.env` read is needed during the rollout:

```yaml
environment:
  UPDATE_STRATEGY: orchestrated
  UPDATE_ORCHESTRATOR: /usr/local/bin/xiaociwei-update
  XIAOCIWEI_UPDATE_MODE: runtime
   XIAOCIWEI_UPDATE_RUNTIME_PATH: /app/runtime/xiaociwei
   XIAOCIWEI_UPDATE_REPOSITORY: your-account/xiaociwei
   XIAOCIWEI_UPDATE_PROJECT: xiaociwei
   XIAOCIWEI_UPDATE_SERVICES: api,worker
command: ["/app/runtime/xiaociwei"]
volumes:
   - /opt/xiaociwei/runtime:/app/runtime
   - /var/run/docker.sock:/var/run/docker.sock
group_add:
   - "989"
```

For a source-built systemd service, keep `UPDATE_STRATEGY=orchestrated`, set
`XIAOCIWEI_UPDATE_MODE=runtime`, point `XIAOCIWEI_UPDATE_RUNTIME_PATH` at the
installed binary, and provide a fixed command such as
`XIAOCIWEI_UPDATE_RESTART_COMMAND="systemctl restart xiaociwei"`. Use health URLs
for every service; the command is executed only after checksum verification and
is never accepted from the HTTP request.

The updater API does not expose arbitrary shell commands; it executes only the
absolute path configured in `UPDATE_ORCHESTRATOR` and passes the current and
target versions as arguments.

## Links

- [GitHub Repository](https://github.com/your-account/xiaociwei)
- [Documentation](https://github.com/your-account/xiaociwei#readme)
