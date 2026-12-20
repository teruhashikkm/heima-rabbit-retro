// 按 manifest.json 把静态图片下载到 internal/assets/images。
// 图片不在 git 里，首次运行或换机器后先执行：
//
//	go run ./scripts/fetchassets
//
// 默认跳过已存在的文件，加 -force 全量重下。
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	xdraw "golang.org/x/image/draw"
)

//go:embed manifest.json
var manifestFS embed.FS

const (
	panelW = 480
	panelH = 1220
	agent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"
)

// Entry 一条图片记录：Path 相对 images 目录，Op 为空直接保存原图，stretch 拉成楼层海报。
type Entry struct {
	Path string `json:"path"`
	URL  string `json:"url"`
	Op   string `json:"op,omitempty"`
}

func main() {
	out := flag.String("out", "internal/assets/images", "图片输出目录")
	force := flag.Bool("force", false, "忽略已存在的文件，全部重新下载")
	workers := flag.Int("workers", 8, "并发下载数")
	flag.Parse()

	raw, err := manifestFS.ReadFile("manifest.json")
	if err != nil {
		fmt.Println("读取清单失败:", err)
		os.Exit(1)
	}
	var entries []Entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		fmt.Println("解析清单失败:", err)
		os.Exit(1)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	jobs := make(chan Entry)
	var done, skipped, failed atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				dst := filepath.Join(*out, filepath.FromSlash(e.Path))
				if !*force {
					if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
						skipped.Add(1)
						continue
					}
				}
				if err := fetch(client, e, dst); err != nil {
					fmt.Printf("下载失败 %s: %v\n", e.Path, err)
					failed.Add(1)
					continue
				}
				done.Add(1)
			}
		}()
	}
	for _, e := range entries {
		jobs <- e
	}
	close(jobs)
	wg.Wait()

	fmt.Printf("图片清单 %d 张：下载 %d，跳过 %d，失败 %d\n", len(entries), done.Load(), skipped.Load(), failed.Load())
	if failed.Load() > 0 {
		os.Exit(1)
	}
}

// fetch 下载单张图片并落盘，失败重试 3 次。
func fetch(client *http.Client, e Entry, dst string) error {
	var lastErr error
	for i := 0; i < 3; i++ {
		if err := download(client, e, dst); err == nil {
			return nil
		} else {
			lastErr = err
			time.Sleep(time.Duration(i+1) * 500 * time.Millisecond)
		}
	}
	return lastErr
}

func download(client *http.Client, e Entry, dst string) error {
	req, err := http.NewRequest(http.MethodGet, e.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", agent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return errors.New("响应为空")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if e.Op == "stretch" {
		body, err = stretch(body)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(dst, body, 0o644)
}

// stretch 把源图直接拉伸成 480x1220 的 JPEG（楼层左图是 240x610 的竖槽位）。
func stretch(body []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, panelW, panelH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
