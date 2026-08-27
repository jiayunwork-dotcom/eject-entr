# eject-entr：Go 气体喷射器卷吸核算（CLI + HTTP）

eject-entr 是 Go 实现的气体喷射器卷吸核算工具，提供 **CLI 子命令**与 **HTTP JSON API** 两种入口。读入工作喷嘴、引射流与混合室面积，输出卷吸比 ω、两股流壅塞状态与混合马赫数，并支持设计变量趋势对比与压力扫描。

## 构建 / 运行 / 测试

```text
go build ./...
go run . serve -addr :8080
go run . ratio example/air-ejector.json
go test ./...
```

HTTP 路由：`GET /health`；`POST /api/ratio`、`/api/trends`、`/api/sweep`（请求体为算例 JSON）。CLI 子命令见项目 `README.md`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name eject-entr-b14 <image-name>:latest
curl -sS http://127.0.0.1:$(docker port eject-entr-b14 8080/tcp | sed 's/.*://')/health
docker rm -f eject-entr-b14
```
