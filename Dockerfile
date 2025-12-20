# 构建阶段
FROM golang:1.24-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 设置Go代理环境变量
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on

# 下载依赖
RUN go mod download

# 复制代码文件
COPY main.go ./
COPY templates/ ./templates/

# 编译代码
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o iconverter

# 运行阶段
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 复制编译好的可执行文件
COPY --from=builder /app/iconverter ./
COPY --from=builder /app/templates/ ./templates/

# 创建必要的目录
RUN mkdir -p logs static

# 设置环境变量
ENV GIN_MODE=release

# 暴露端口
EXPOSE 8020

# 运行可执行文件
CMD ["./iconverter"]