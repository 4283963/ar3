# 徽墨烧烟温度监控系统

本系统为徽墨手工作坊设计，用于监控烧烟房集烟盅内的烟气温度，确保制墨过程中的温度控制。

## 系统架构

```
┌─────────────────┐     HTTP     ┌─────────────────┐     MySQL     ┌─────────────┐
│   ink-node      │ ───────────▶ │   ink-core      │ ───────────▶ │  Database   │
│  (C++传感器)    │              │   (Go后端)      │              │             │
└─────────────────┘              └─────────────────┘              └─────────────┘
                                           │
                                           │ HTTP API
                                           ▼
                                  ┌─────────────────┐
                                  │   ink-view      │
                                  │ (React前端)     │
                                  └─────────────────┘
```

## 项目结构

- **ink-node/**: C++ 传感器采集节点
  - 安装在烧烟房集烟盅顶部
  - 采集9个点位的温度数据
  - 通过HTTP发送到中心后端

- **ink-core/**: Go 中心后端服务
  - 接收各节点的温度数据
  - 数据存储到 MySQL
  - 提供 REST API 给前端

- **ink-view/**: React + Canvas 前端展示
  - 绘制集烟灶内部剖面图
  - 根据温度显示不同颜色
  - 温度太高变红，温度正好变绿

## 温度范围定义

| 状态 | 温度范围 | 颜色 |
|------|----------|------|
| 温度过低 | 0 - 180°C | 🔵 蓝色 |
| 温度正好 | 180 - 320°C | 🟢 绿色 |
| 温度偏高 | 320 - 380°C | 🟡 橙色 |
| 温度过高 | 380°C+ | 🔴 红色 |

## 快速开始

### 1. 数据库初始化

```bash
mysql -u root -p < ink-core/sql/schema.sql
```

### 2. 启动后端服务

```bash
cd ink-core
go mod download
go run cmd/main.go \
  -db-host localhost \
  -db-port 3306 \
  -db-user root \
  -db-pass your_password \
  -db-name ink_monitor \
  -addr :8080
```

### 3. 启动前端

```bash
cd ink-view
npm install
npm start
```

### 4. 启动传感器节点（模拟）

```bash
cd ink-node
mkdir build && cd build
cmake ..
make
./ink-node node-001 http://localhost:8080 2000
```

## API 接口

### POST /api/readings
提交温度读数

```json
{
  "node_id": "node-001",
  "readings": [
    {
      "sensor_id": "sensor-center",
      "temperature": 285.5,
      "timestamp": 1699999999999,
      "position_x": 150,
      "position_y": 150
    }
  ]
}
```

### GET /api/temperatures/latest
获取最新温度数据

### GET /api/temperatures/history
获取历史温度数据

## 传感器布局

集烟盅内安装9个温度传感器，3x3网格布局：

```
    [50,50]   [150,50]   [250,50]
      左上      上中        右上

    [50,150]  [150,150]  [250,150]
      左中      中心        右中

    [50,250]  [150,250]  [250,250]
      左下      下中        右下
```

## 徽墨烧烟工艺说明

徽墨制作中，烧烟是关键工序：
1. **燃烧区**：底部燃烧松树枝
2. **集烟区**：顶部收集松烟（炭黑）
3. **最佳温度**：200-300°C 区间产出的烟质最佳

本系统帮助匠人实时监控温度，保证墨质稳定。
