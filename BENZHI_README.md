# isotope-mixing-inversion-yq

基于 Go 实现的稳定同位素混合反演与生态源解析引擎 Web 项目，一款后端服务，这是一个面向生态同位素地球化学实验室的纯后端服务，系统把示踪元素面板、潜在源端元、混合样品、质谱仪运行、质量控制、分馏模型、混合比例反演、不确定性传播和专业复核连接成一条可审计的科研流程。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run .
go test ./...
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
