# 环境变量配置说明

本项目现在支持从`.env`文件中读取环境变量来配置数据库连接。

## 配置步骤

### 1. 创建.env文件

在项目根目录创建`.env`文件，复制以下内容：

```bash
# 复制模板文件
cp env.template .env
```

或者手动创建`.env`文件，内容如下：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=your_password_here
DB_DATABASE=gbin
DB_CHARSET=utf8mb4

# 服务器配置
SERVER_PORT=8081
```

### 2. 修改配置值

根据你的实际环境修改`.env`文件中的值：

- `DB_HOST`: MySQL服务器地址
- `DB_PORT`: MySQL端口号
- `DB_USERNAME`: MySQL用户名
- `DB_PASSWORD`: MySQL密码
- `DB_DATABASE`: 数据库名称
- `DB_CHARSET`: 字符集编码

### 3. 示例配置

#### 本地开发环境
```env
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=123456
DB_DATABASE=gbin_dev
DB_CHARSET=utf8mb4
```

#### 测试环境
```env
DB_HOST=192.168.1.100
DB_PORT=3306
DB_USERNAME=testuser
DB_PASSWORD=testpass
DB_DATABASE=gbin_test
DB_CHARSET=utf8mb4
```

#### 生产环境
```env
DB_HOST=prod-db.example.com
DB_PORT=3306
DB_USERNAME=produser
DB_PASSWORD=prodpass123
DB_DATABASE=gbin_prod
DB_CHARSET=utf8mb4
```

## 工作原理

### 1. 自动加载
- 程序启动时会自动尝试加载`.env`文件
- 如果`.env`文件不存在，会使用系统环境变量
- 如果环境变量也不存在，会使用代码中的默认值

### 2. 优先级顺序
1. `.env`文件中的值（最高优先级）
2. 系统环境变量
3. 代码中的默认值（最低优先级）

### 3. 安全提示
- **不要将`.env`文件提交到版本控制系统**
- 项目已包含`.gitignore`文件，会自动忽略`.env`文件
- 在生产环境中使用系统环境变量或安全的配置管理工具

## 验证配置

### 1. 检查环境变量
```bash
# Windows PowerShell
Get-ChildItem Env: | Where-Object {$_.Name -like "DB_*"}

# Linux/Mac
env | grep DB_
```

### 2. 运行程序
```bash
go run main.go
```

程序启动时会显示类似以下信息：
```
Database connected successfully
Server starting on port 8081...
```

### 3. 测试数据库连接
访问 `http://localhost:8081/db/status` 检查数据库连接状态。

## 故障排除

### 1. .env文件未生效
- 确认`.env`文件在项目根目录
- 检查文件权限
- 确认文件编码为UTF-8

### 2. 环境变量冲突
- 检查系统环境变量是否与`.env`文件冲突
- 使用`echo $DB_HOST`（Linux/Mac）或`echo %DB_HOST%`（Windows）检查

### 3. 数据库连接失败
- 验证`.env`文件中的数据库连接参数
- 确认MySQL服务正在运行
- 检查防火墙和网络连接

## 最佳实践

1. **开发环境**: 使用`.env`文件，方便配置管理
2. **测试环境**: 使用`.env`文件或系统环境变量
3. **生产环境**: 使用系统环境变量或配置管理工具
4. **团队协作**: 提供`.env.example`模板文件
5. **安全**: 永远不要将包含敏感信息的`.env`文件提交到代码仓库
