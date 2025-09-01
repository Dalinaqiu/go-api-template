# MySQL数据库集成说明

本项目已成功集成MySQL数据库支持，包含完整的用户管理CRUD操作。

## 项目结构

```
gbin/
├── config/
│   └── database.go          # 数据库配置
├── database/
│   ├── mysql.go             # MySQL连接管理
│   └── init.sql             # 数据库初始化脚本
├── models/
│   └── user.go              # 用户模型和数据操作
├── handlers/
│   └── user_handler.go      # 用户API处理器
├── main.go                  # 主程序入口
├── go.mod
└── go.sum
```

## 环境配置

### 1. 设置环境变量

在项目根目录创建 `.env` 文件（参考以下配置）：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=your_password_here
DB_DATABASE=gbin
DB_CHARSET=utf8mb4
```

如果不设置环境变量，系统将使用以下默认值：
- DB_HOST: localhost
- DB_PORT: 3306
- DB_USERNAME: root
- DB_PASSWORD: (空)
- DB_DATABASE: gbin
- DB_CHARSET: utf8mb4

### 2. 数据库初始化

使用 `database/init.sql` 文件初始化数据库：

```bash
mysql -u root -p < database/init.sql
```

或者在MySQL客户端中执行：

```sql
source database/init.sql
```

## API接口

### 基础接口

- `GET /ping` - 健康检查
- `GET /db/status` - 数据库连接状态检查
- `GET /someJSON` - 原有测试接口

### 用户管理接口

#### 获取所有用户
```
GET /api/users
```

#### 获取单个用户
```
GET /api/users/{id}
```

#### 创建用户
```
POST /api/users
Content-Type: application/json

{
    "username": "newuser",
    "email": "newuser@example.com",
    "password": "password123"
}
```

#### 更新用户
```
PUT /api/users/{id}
Content-Type: application/json

{
    "username": "updateduser",
    "email": "updated@example.com"
}
```

#### 删除用户
```
DELETE /api/users/{id}
```

## 运行项目

1. 确保MySQL服务已启动
2. 配置数据库连接参数（环境变量或使用默认值）
3. 初始化数据库表结构
4. 运行项目：

```bash
go run main.go
```

服务将在 `http://localhost:8081` 启动

## 示例请求

### 创建用户
```bash
curl -X POST http://localhost:8081/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "test123"
  }'
```

### 获取所有用户
```bash
curl http://localhost:8081/api/users
```

### 获取单个用户
```bash
curl http://localhost:8081/api/users/1
```

### 更新用户
```bash
curl -X PUT http://localhost:8081/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "username": "updateduser",
    "email": "updated@example.com"
  }'
```

### 删除用户
```bash
curl -X DELETE http://localhost:8081/api/users/1
```

## 注意事项

1. 确保MySQL服务正在运行
2. 确保数据库用户有足够的权限创建数据库和表
3. 密码字段在API响应中会被隐藏（json:"-"标签）
4. 创建和更新时间会自动设置
5. 数据库连接池已配置，支持并发访问

## 故障排除

### 数据库连接失败
1. 检查MySQL服务状态
2. 验证数据库连接参数
3. 确认数据库用户权限
4. 检查防火墙设置

### API请求失败
1. 检查请求格式和数据
2. 查看服务器日志
3. 验证数据库表结构
4. 确认API路径正确
