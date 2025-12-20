package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	ico "github.com/Kodeworks/golang-image-ico"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// 日志初始化配置
func init() {
	// 创建日志文件夹
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建日志文件夹失败: %v\n", err)
		os.Exit(1)
	}

	// 创建日志文件
	logFilename := fmt.Sprintf("%s/%s.log", logDir, time.Now().Format("2006-01-02"))
	logFile, err := os.OpenFile(logFilename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开日志文件失败: %v\n", err)
		os.Exit(1)
	}

	// 自定义时间格式
	customTimeEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("2006-01-02 15:04:05"))
	}

	// 自定义级别格式
	customLevelEncoder := func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(strings.ToUpper(level.String()))
	}

	// 自定义编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    customLevelEncoder,
		EncodeTime:     customTimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建编码器
	encoder := zapcore.NewConsoleEncoder(encoderConfig)

	// 创建输出器
	consoleWriter := zapcore.AddSync(os.Stdout)
	fileWriter := zapcore.AddSync(logFile)

	// 设置日志级别
	atomicLevel := zap.NewAtomicLevel()
	atomicLevel.SetLevel(zap.InfoLevel)

	// 创建核心
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, consoleWriter, atomicLevel),
		zapcore.NewCore(encoder, fileWriter, atomicLevel),
	)

	// 创建logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))

	// 替换全局logger
	zap.ReplaceGlobals(logger)
}

func main() {
	zap.S().Info("正在启动图片转换服务器...")
	gin.SetMode(gin.ReleaseMode)
	// 创建Gin路由引擎
	r := gin.Default()
	// 设置静态文件目录（确保目录存在）
	if err := os.MkdirAll("./static", 0755); err != nil {
		zap.S().Fatalf("创建静态文件目录失败: %v", err)
	}
	r.Static("/static", "./static")
	// 设置模板目录
	r.LoadHTMLGlob("templates/*")

	// 定义路由
	r.GET("/", indexHandler)
	r.POST("/convert", convertHandler)

	// 启动服务器
	zap.S().Infof("服务器已启动，监听端口: %s", ":8020")
	r.Run(":8020")
}

// 首页处理函数
func indexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

// 图片转换处理函数
	func convertHandler(c *gin.Context) {
	targetFormat := c.PostForm("format")
	zap.S().Info("收到转换请求")

	// 验证目标格式
	if targetFormat != "ico" && targetFormat != "jpg" && targetFormat != "png" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的目标格式"})
		return
	}

	// 获取多文件上传
	form, err := c.MultipartForm()
	if err != nil {
		zap.S().Errorf("文件上传失败 - 错误: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件上传失败"})
		return
	}

	files := form.File["image"]
	zap.S().Infof("文件上传成功 - 共 %d 个文件", len(files))

	// 设置最大上传文件大小（10MB）
	maxFileSize := int64(10 * 1024 * 1024)

	// 处理所有上传的文件
	results := make([]map[string]string, 0, len(files))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i, fileHeader := range files {
		// 限制文件大小
		if fileHeader.Size > maxFileSize {
			zap.S().Infof("文件过大: %s - 大小: %d bytes", fileHeader.Filename, fileHeader.Size)
			continue
		}

		wg.Add(1)
		go func(i int, fileHeader *multipart.FileHeader) {
			defer wg.Done()

			zap.S().Infof("处理文件 %d/%d: %s (%d bytes)", i+1, len(files), fileHeader.Filename, fileHeader.Size)

			// 打开文件
			file, err := fileHeader.Open()
			if err != nil {
				zap.S().Errorf("打开文件失败: %s - 错误: %v", fileHeader.Filename, err)
				return
			}
			defer file.Close()

			// 执行转换
			outputFilename, err := convertImage(file, fileHeader.Filename, targetFormat)
			if err != nil {
				zap.S().Errorf("转换失败: %s - 错误: %v", fileHeader.Filename, err)
				return
			}

			zap.S().Infof("转换成功: %s -> %s", fileHeader.Filename, outputFilename)

			// 添加到结果列表
			mu.Lock()
			results = append(results, map[string]string{
				"original": fileHeader.Filename,
				"url":      "/static/" + outputFilename,
				"filename": outputFilename,
			})
			mu.Unlock()
		}(i, fileHeader)
	}

	// 等待所有文件处理完成
	wg.Wait()

	if len(results) == 0 {
		zap.S().Error("所有文件转换失败")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "所有文件转换失败"})
		return
	}

	zap.S().Infof("转换完成 - 成功 %d/%d 个文件", len(results), len(files))

	// 返回转换结果
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"results": results,
	})
}

// 处理透明背景，将其替换为白色
func removeTransparency(img image.Image) image.Image {
	// 检查图片是否有Alpha通道
	rgba, hasAlpha := img.(*image.RGBA)
	if !hasAlpha {
		// 没有Alpha通道，直接返回
		return img
	}

	// 创建一个新的RGBA图像，背景为白色
	bounds := rgba.Bounds()
	newImg := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := rgba.At(x, y).RGBA()
			if a == 0 {
				// 透明像素，设置为白色
				newImg.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			} else {
				// 不透明像素，直接复制
				newImg.SetRGBA(x, y, color.RGBA{
					uint8(r >> 8),
					uint8(g >> 8),
					uint8(b >> 8),
					uint8(a >> 8),
				})
			}
		}
	}

	return newImg
}

// 图片转换函数
func convertImage(reader io.Reader, originalFilename string, targetFormat string) (string, error) {
	// 解码图片
	srcImage, _, err := image.Decode(reader)
	if err != nil {
		return "", fmt.Errorf("图片解码失败: %v", err)
	}

	// 使用原始文件名的基础部分，只更改扩展名，确保文件名安全
	// 移除路径部分，只保留文件名
	baseName := filepath.Base(originalFilename)
	// 移除文件扩展名
	nameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]
	// 确保文件名不包含特殊字符
	nameWithoutExt = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '_'
	}, nameWithoutExt)
	// 生成安全的输出文件名
	outputFilename := fmt.Sprintf("%s.%s", nameWithoutExt, targetFormat)
	outputPath := fmt.Sprintf("./static/%s", outputFilename)

	// 创建输出文件
	dstFile, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("创建输出文件失败: %v", err)
	}
	defer dstFile.Close()

	// 执行转换
	switch targetFormat {
	case "ico":
		err = ico.Encode(dstFile, srcImage)
	case "jpg":
		// 处理透明背景，将其替换为白色
		processedImage := removeTransparency(srcImage)
		err = jpeg.Encode(dstFile, processedImage, &jpeg.Options{Quality: 85})
	case "png":
		err = png.Encode(dstFile, srcImage)
	default:
		err = fmt.Errorf("不支持的格式: %s", targetFormat)
	}

	if err != nil {
		return "", fmt.Errorf("图片转换失败: %v", err)
	}

	return outputFilename, nil
}
