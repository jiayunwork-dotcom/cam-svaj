# cam-svaj — Go 编写的盘形凸轮从动件 SVAJ 运动规律 Web 核算工具

cam-svaj 是凸轮运动学核算工具：输入升程 h、升程角 β、角速度 ω 与规律类型（等加速等减速、余弦、摆线），对转角网格算出从动件位移 s、速度 v、加速度 a、跃度 j，并给出闭式峰值与端点连续性检查。内置 example/cycloid-30.json 摆线升程算例。

## 构建 / 运行 / 测试

```text
go build ./...     # 编译
go run . -http :8080   # 启动 Web 控制台，页面可一键加载 example/cycloid-30.json 并核算
go test ./...      # 测试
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
