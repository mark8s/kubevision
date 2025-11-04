FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装必要的工具
RUN apk add --no-cache git

# 复制 go mod 文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

# 安装 Helm（可选，用于应用商店功能）
RUN curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | sh

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8000

CMD ["./main"]

