# Excel 智理助手 (Excel Logic Cleaner API)

这是一套基于 Golang 开发的专业 Excel 处理工具，旨在通过自动化方式清除 Excel 中的公式，仅保留计算后的原始数据和合并单元格样式。本项目为纯后端 API 架构。

## 🛠 技术栈
- **Backend**: Golang 1.24 + Gin + Gorm + Excelize
- **Database**: MySQL 8.0
- **Container**: Docker + Docker Compose

## 🚀 启动指南 (How to Run)
1. 确保 Docker Desktop 已启动。
2. 在项目根目录执行：
   ```bash
   docker compose up --build
   ```
3. 等待容器启动完成。初次启动时，后端会自动等待数据库就绪并进行初始化。

## 🔗 服务地址 (Services)
- **后端 API**: [http://localhost:8350](http://localhost:8350)
- **数据库**: `localhost:33066` (User: `root`, Pass: `root`)

## 🧪 功能验证 (Verification)

### 1. 生成测试件
```bash
curl -X GET http://localhost:8350/api/generate-test
```
下载获得 `test.xlsx`。

### 2. 上传文件并处理
```bash
curl -X POST http://localhost:8350/api/upload \
  -F "file=@./backend/outputs/test.xlsx"
```
响应将包含处理后的文件名。

### 3. 下载结果
根据上一步返回的 `file_name` 进行下载：
```bash
curl -O http://localhost:8350/outputs/<返回的文件名>
```

### 4. 获取历史记录
```bash
curl -X GET http://localhost:8350/api/records
```
