# 图片转换服务器

一个基于Go语言开发的高性能图片格式转换服务器，支持多文件并发转换和友好的日志输出。

## 功能特性

- ✨ **多格式支持**：支持PNG、JPG和ICO格式之间的转换
- 🔄 **批量转换**：支持同时上传和转换多个图片文件
- 🚀 **高性能**：使用并发处理技术，提高多文件转换效率
- 📝 **简洁日志**：自定义日志格式，去除冗余信息，易于阅读
- 🛡️ **安全可靠**：包含文件大小限制和安全的文件名处理
- 🎨 **透明背景处理**：转换为JPG格式时自动处理透明背景

## 支持的转换格式

- PNG ↔ JPG
- PNG → ICO
- JPG → PNG
- JPG → ICO
- ICO → PNG
- ICO → JPG

## 技术栈

- **后端框架**：Gin (https://github.com/gin-gonic/gin)
- **日志库**：Logrus (https://github.com/sirupsen/logrus)
- **图片处理**：Golang标准库 + imaging (https://github.com/disintegration/imaging)
- **ICO支持**：golang-image-ico (https://github.com/Kodeworks/golang-image-ico)

## 安装和使用

### 前置要求

- Go 1.16+ 环境

### 安装步骤

1. 克隆项目到本地：

```bash
git clone <项目仓库地址>
cd iconverter
```

2. 安装依赖：

```bash
go mod download
```

3. 运行服务器：

```bash
go run main.go
```

4. 访问应用：

打开浏览器访问 `http://localhost:8080`

### 使用说明

1. 在网页界面中选择要转换的图片文件（支持多选）
2. 选择目标格式（PNG、JPG或ICO）
3. 点击"转换"按钮开始转换
4. 转换完成后，点击下载链接获取转换后的图片

## 项目结构

```
iconverter/
├── main.go          # 主程序入口和核心逻辑
├── templates/       # HTML模板文件
│   └── index.html   # 主页面模板
├── static/          # 静态文件目录（存储转换后的图片）
├── logs/            # 日志文件目录
├── go.mod           # Go模块依赖
├── go.sum           # Go模块校验和
└── README.md        # 项目说明文档
```

## 日志输出

服务器采用自定义的简洁日志格式，示例：

```
2025-12-16 21:51:20 INFO 正在启动图片转换服务器...
2025-12-16 21:51:20 INFO 服务器已启动，监听端口: :8080
2025-12-16 21:52:30 INFO 收到转换请求
2025-12-16 21:52:30 INFO 文件上传成功 - 共 2 个文件
2025-12-16 21:52:30 INFO 处理文件 1/2: example.png (1024 bytes)
2025-12-16 21:52:30 INFO 处理文件 2/2: test.jpg (2048 bytes)
2025-12-16 21:52:30 INFO 转换成功: example.png -> example.ico
2025-12-16 21:52:30 INFO 转换成功: test.jpg -> test.ico
2025-12-16 21:52:30 INFO 转换完成 - 成功 2/2 个文件
```

## 开发说明

### 构建项目

```bash
go build
```

### 运行测试

```bash
go test ./...
```

### 代码结构说明

- `main.go`：包含服务器配置、路由定义和图片转换逻辑
- `SimpleFormatter`：自定义日志格式化器，输出简洁的日志
- `convertHandler`：处理图片转换请求的主要函数
- `convertImage`：执行实际图片转换的核心函数
- `removeTransparency`：处理透明背景的辅助函数

## 安全特性

- 文件大小限制：默认限制10MB，防止过大文件攻击
- 安全的文件名处理：防止路径遍历攻击
- 输入验证：验证目标格式是否受支持

## 贡献指南

欢迎提交Issue和Pull Request来帮助改进项目！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用MIT许可证，详情请见LICENSE文件。

## 联系方式

如有问题或建议，请通过以下方式联系：

- GitHub Issues：<项目仓库地址>/issues

---

**感谢使用图片转换服务器！** 🎉