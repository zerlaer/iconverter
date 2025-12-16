package main

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	ico "github.com/Kodeworks/golang-image-ico"
	log "github.com/sirupsen/logrus"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

// SimpleFormatter 自定义日志格式化器，输出简洁的日志格式
// 格式：2025-12-16 21:51:20 INFO 正在启动图片转换服务器...
type SimpleFormatter struct{}

// Format 实现 logrus.Formatter 接口，自定义日志输出格式
func (f *SimpleFormatter) Format(entry *log.Entry) ([]byte, error) {
	// 构建日志消息：时间戳 级别 消息
	msg := fmt.Sprintf("%s %s %s\n",
		entry.Time.Format("2006-01-02 15:04:05"),
		strings.ToUpper(entry.Level.String()),
		entry.Message,
	)
	return []byte(msg), nil
}

// 日志初始化配置
func init() {
	// 创建日志文件夹
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatalf("创建日志文件夹失败: %v", err)
	}

	// 创建日志文件
	logFilename := fmt.Sprintf("%s/%s.log", logDir, time.Now().Format("2006-01-02"))
	logFile, err := os.OpenFile(logFilename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("打开日志文件失败: %v", err)
	}

	// 设置日志格式和级别
	log.SetLevel(log.InfoLevel)
	log.SetFormatter(&SimpleFormatter{})

	// 设置日志输出到控制台和文件
	log.SetOutput(io.MultiWriter(os.Stdout, logFile))
}

// App struct
type App struct {}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

func main() {
	log.Println("正在启动图片转换服务器...")

	// 创建应用程序实例
	app := NewApp()

	// 设置静态文件目录（确保目录存在）
	if err := os.MkdirAll("./static", 0755); err != nil {
		log.Fatalf("创建静态文件目录失败: %v", err)
	}

	// 创建 Wails 应用程序
	err := wails.Run(&options.App{
		Title:       "图片格式转换工具",
		Width:       800,
		Height:      600,
		AssetServer: &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{
			R: 255,
			G: 255,
			B: 255,
			A: 1,
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatalf("启动应用程序失败: %v", err)
	}
}

// ConvertImage 转换图片格式
func (a *App) ConvertImage(imageData []byte, filename string, targetFormat string) (map[string]interface{}, error) {
	log.Printf("收到转换请求: %s -> %s\n", filename, targetFormat)

	// 验证目标格式
	if targetFormat != "ico" && targetFormat != "jpg" && targetFormat != "png" {
		return nil, fmt.Errorf("不支持的目标格式")
	}

	// 设置最大上传文件大小（10MB）
	maxFileSize := int64(10 * 1024 * 1024)
	if int64(len(imageData)) > maxFileSize {
		return nil, fmt.Errorf("文件过大")
	}

	// 使用原始文件名的基础部分，只更改扩展名，确保文件名安全
	baseName := filepath.Base(filename)
	nameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]
	nameWithoutExt = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '_'
	}, nameWithoutExt)
	outputFilename := fmt.Sprintf("%s.%s", nameWithoutExt, targetFormat)
	outputPath := fmt.Sprintf("./static/%s", outputFilename)

	// 创建文件读取器
	reader := strings.NewReader(string(imageData))

	// 解码图片
	srcImage, _, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("图片解码失败: %v", err)
	}

	// 创建输出文件
	dstFile, err := os.Create(outputPath)
	if err != nil {
		return nil, fmt.Errorf("创建输出文件失败: %v", err)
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
		return nil, fmt.Errorf("图片转换失败: %v", err)
	}

	log.Printf("转换成功: %s -> %s\n", filename, outputFilename)

	return map[string]interface{}{
		"success":      true,
		"original":     filename,
		"converted":    outputFilename,
		"path":         outputPath,
	}, nil
}

// BatchConvertImage 批量转换图片格式
func (a *App) BatchConvertImage(imageDataList [][]byte, filenames []string, targetFormat string) (map[string]interface{}, error) {
	log.Printf("收到批量转换请求: %d 个文件 -> %s\n", len(imageDataList), targetFormat)

	// 验证目标格式
	if targetFormat != "ico" && targetFormat != "jpg" && targetFormat != "png" {
		return nil, fmt.Errorf("不支持的目标格式")
	}

	// 设置最大上传文件大小（10MB）
	maxFileSize := int64(10 * 1024 * 1024)

	// 处理所有上传的文件
	results := make([]map[string]string, 0, len(imageDataList))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i, imageData := range imageDataList {
		// 限制文件大小
		if int64(len(imageData)) > maxFileSize {
			log.Printf("文件过大: %s - 大小: %d bytes\n", filenames[i], len(imageData))
			continue
		}

		wg.Add(1)
		go func(i int, imageData []byte, filename string) {
			defer wg.Done()

			log.Printf("处理文件 %d/%d: %s (%d bytes)\n", i+1, len(imageDataList), filename, len(imageData))

			// 使用原始文件名的基础部分，只更改扩展名，确保文件名安全
			baseName := filepath.Base(filename)
			nameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]
			nameWithoutExt = strings.Map(func(r rune) rune {
				if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
					return r
				}
				return '_'
			}, nameWithoutExt)
			outputFilename := fmt.Sprintf("%s.%s", nameWithoutExt, targetFormat)
			outputPath := fmt.Sprintf("./static/%s", outputFilename)

			// 创建文件读取器
			reader := strings.NewReader(string(imageData))

			// 解码图片
			srcImage, _, err := image.Decode(reader)
			if err != nil {
				log.Printf("图片解码失败: %s - 错误: %v\n", filename, err)
				return
			}

			// 创建输出文件
			dstFile, err := os.Create(outputPath)
			if err != nil {
				log.Printf("创建输出文件失败: %s - 错误: %v\n", outputFilename, err)
				return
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
				log.Printf("转换失败: %s - 错误: %v\n", filename, err)
				return
			}

			log.Printf("转换成功: %s -> %s\n", filename, outputFilename)

			// 添加到结果列表
			mu.Lock()
			results = append(results, map[string]string{
				"original":     filename,
				"converted":    outputFilename,
				"path":         outputPath,
			})
			mu.Unlock()
		}(i, imageData, filenames[i])
	}

	// 等待所有文件处理完成
	wg.Wait()

	if len(results) == 0 {
		log.Printf("所有文件转换失败\n")
		return nil, fmt.Errorf("所有文件转换失败")
	}

	log.Printf("批量转换完成 - 成功 %d/%d 个文件\n", len(results), len(imageDataList))

	return map[string]interface{}{
		"success": true,
		"results": results,
	}, nil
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
