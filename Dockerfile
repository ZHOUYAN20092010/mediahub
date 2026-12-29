ARG BUILD_FROM=docker.m.daocloud.io/library/alpine:3.22
ARG BUILD_NODE=docker.m.daocloud.io/library/node:22-alpine
ARG BUILD_GO=docker.m.daocloud.io/library/golang:1.27-alpine

# ---- 阶段 1：构建前端 ----
FROM ${BUILD_NODE} AS frontend-build
WORKDIR /build
ENV npm_config_registry=https://registry.npmmirror.com \
    npm_config_audit=false \
    npm_config_fund=false
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ---- 阶段 2：编译 Go 后端（纯 Go SQLite，无 CGO，静态单二进制） ----
FROM ${BUILD_GO} AS backend-build
WORKDIR /build
ENV GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# 显式复制入口：避免构建上下文遗漏 cmd/mediahub 导致 go build 报目录不存在
COPY backend/cmd/mediahub/main.go ./cmd/mediahub/main.go
RUN go build -trimpath -ldflags="-s -w" -o /out/mediahub ./cmd/mediahub

# ---- 阶段 3：运行时（极小镜像） ----
FROM ${BUILD_FROM}
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

ENV PORT=8105 \
    DB_PATH=/data/mediahub.db \
    DATA_DIR=/data \
    STATIC_DIR=/app/static \
    OPTIONS_PATH=/data/options.json

COPY --from=backend-build /out/mediahub /app/mediahub
COPY --from=frontend-build /build/dist /app/static

EXPOSE 8105
CMD ["/app/mediahub"]
