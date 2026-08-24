# eject-entr：气体喷射器卷吸核算命令行工具

`eject-entr` 根据工作喷嘴、引射流和混合室面积算一个气体喷射器工作点，输出卷吸比、壅塞状态与混合马赫数。

## 构建 / 运行 / 测试

```text
go build ./...
go run . ratio example/air-ejector.json
go test ./...
```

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
docker run -it <image-name>:latest
```
