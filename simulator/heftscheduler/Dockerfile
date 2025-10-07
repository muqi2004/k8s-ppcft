# HEFT DAG调度器Dockerfile
FROM golang:1.23-alpine AS builder

WORKDIR /app

# 复制go.mod
COPY go.mod ./
RUN go mod download

# 复制源代码
COPY . .

# 检查源文件内容
RUN echo "=== 检查源文件内容 ===" && ls -la ./cmd/ && head -50 ./cmd/main.go | grep -n "MAIN FUNCTION STARTED" || echo "WARNING: MAIN FUNCTION STARTED not found in source"

# 生成go.sum并编译应用
RUN go mod tidy && go mod download && CGO_ENABLED=0 GOOS=linux go build -o heft-scheduler ./cmd/main.go

# 检查编译后的二进制文件
RUN strings ./heft-scheduler | grep "ECHO_SERVER_WORKING" || echo "WARNING: ECHO_SERVER_WORKING not found in binary"

# 运行时镜像
FROM alpine:latest

# 安装CA证书
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从builder复制编译好的二进制文件
COPY --from=builder /app/heft-scheduler .

# 复制配置文件
COPY --from=builder /app/config.yaml .
COPY --from=builder /app/examples ./examples/

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["./heft-scheduler", "--port=8080"]