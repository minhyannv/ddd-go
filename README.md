# DDD Go Project Template

基于领域驱动设计 (DDD) 的 Go 语言项目模板。

## 项目架构依赖图

```mermaid
graph TD
    %% Layers
    subgraph User_Interface ["User Interface (API Layer)"]
        API[api/http]
    end

    subgraph Application ["Application Layer (Service)"]
        Service[service]
    end

    subgraph Domain ["Domain Layer (Biz)"]
        Biz["biz/bo, biz/repository"]
    end

    subgraph Infrastructure ["Infrastructure Layer (Data)"]
        Data["data/impl, data/db, data/cache"]
    end

    %% Dependencies
    API -->|Calls| Service
    Service -->|Uses| Biz
    Data -->|Implements| Biz

    %% Detailed connections
    Service -.->|Depends on Interface| Biz
    Data -.->|Implements Interface| Biz
```

# DTO/BO/DO的关系
```mermaid
graph TB
    subgraph "外部世界"
        HTTP[HTTP请求/响应]
        gRPC[gRPC消息]
    end
    
    subgraph "接口层 API Layer"
        RequestDTO[Request DTO]
        ResponseDTO[Response DTO]
    end
    
    subgraph "应用层 Service Layer"
        Command[Command/Query]
    end
    
    subgraph "领域层 Domain Layer"
        BO[Business Object<br/>业务对象]
    end
    
    subgraph "数据层 Data Layer"
        DO[Domain Object<br/>数据对象]
        DB[(数据库)]
    end
    
    HTTP -->|"JSON → RequestDTO"| RequestDTO
    RequestDTO -->|"参数校验<br/>格式转换"| Command
    Command -->|"执行业务用例"| BO
    
    BO -->|"封装业务逻辑"| BO
    BO -->|"转换为DO<br/>用于持久化"| DO
    DO -->|"ORM操作"| DB
    DB -->|"查询结果"| DO
    DO -->|"转换为BO"| BO
    BO -->|"转换为ResponseDTO"| ResponseDTO
    ResponseDTO -->|"DTO → JSON/Protobuf"| HTTP
    
    gRPC -->|Protobuf消息| RequestDTO
    ResponseDTO -->|响应转换| gRPC
```
## 目录结构与职责

### 1. API层
**职责**：系统对外的契约和协议层。

- `proto/`: 使用 Protobuf 定义 gRPC 服务接口和消息结构。这是强类型的 API 契约，是前后端、服务间协作的基石。
- `pb/`: 通常由 protoc 编译器根据 .proto 文件自动生成的 Go 代码。不应手动修改。
- `api/`: 通常也包含 http 相关的路由定义、请求/响应结构体（如果用 RESTful）。

**最佳实践**：
- 保持纯粹的协议定义，不包含任何业务逻辑。
- proto 文件中的命名（如 `CreateUserRequest`）应体现 API 视角，可能与内部业务对象不同。

### 2. Service层
**职责**：应用服务层 / 用例入口层。它是连接外部世界（API）和内部领域（Biz）的桥梁和“防腐层”。

- **参数校验**：对 API 层传入的请求参数进行有效性、安全性校验（如格式、范围）。
- **协议转换**：将 pb 生成的 DTO 或 HTTP 请求体，转换成 Biz层 所需的 BO（Business Object）。反之，将 BO 转换回 DTO 返回给调用方。
- **事务控制**：一个 Service 方法通常代表一个完整的“用例”或“事务边界”。在这里开启和提交数据库事务，并注入到 Biz 和 Data 层。
- **轻量编排**：协调多个 Biz 领域对象的操作，但其本身不应包含核心业务规则。

**关键点**：此层是“用例”的直接体现，方法名应如 `CreateUser`、`PlaceOrder`。

### 3. Biz层（核心领域层）
**职责**：承载业务逻辑和领域规则的核心。这是系统的“大脑”。

- `bo/` (Business Object): 领域对象。它们是有状态、有行为的实体或值对象，封装了最核心的业务规则和状态变化。例如 `User`、`Order`、`Wallet`。BO 是纯净的，不应包含任何数据访问或框架相关的注解。
- `do/` (Domain Object): 有时与 bo 合并，或特指与数据表结构更接近的领域实体，用于和 Data 层交互。
- `repository/`: 领域仓库接口。这里只定义接口，如 `UserRepository`，声明领域层需要什么样的数据持久化能力（如 `Save(user *bo.User) error`, `FindByID(id int64) (*bo.User, error)`）。接口定义在此，实现则在 Data 层。这是依赖倒置原则（DIP）的关键。

**设计哲学**：这一层应该可以脱离任何具体技术框架（如 Gin、GORM、Redis Client）独立运行和测试。它只关心“业务是什么”，不关心“技术怎么做”。

### 4. Data层（基础设施层）
**职责**：技术细节的实现层。负责所有与外部资源的交互。

- `impl/`: 存放 Biz层 `repository/` 接口的具体实现。这是依赖注入发生的地方。
- `db/`: 使用 GORM、sqlx 等库操作数据库。在这里将 bo/do 映射为数据表记录 (PO - Persistence Object)。
- `cache/`: 操作 Redis、Memcached 等缓存。
- 还可能包含 `rpc/` (调用外部 gRPC 服务)、`mq/` (消息队列)、`es/` (搜索引擎) 等。

**关键点**：这一层是“技术细节”的汇聚地，它依赖并实现了 Biz 层定义的抽象接口 (`repository`)，从而保护了领域核心的纯洁性。

## 核心设计哲学与优势

- **清晰的关注点分离**：每一层职责单一，边界明确，极大提升了代码的可读性和可维护性。
- **领域核心独立**：Biz 层是项目的宝贵资产，它不随技术选型（换数据库、换Web框架）而改变。
- **极高的可测试性**：
    - Biz 层逻辑可以通过 Mock Repository 接口进行纯单元测试，快速、稳定。
    - Service 层和 Data 层可以分别进行集成测试。
- **技术选型灵活性**：只需在 Data 层替换具体实现（如从 MySQL 迁往 PostgreSQL，或增加 Redis 缓存），上层业务代码几乎不受影响。
- **团队协作友好**：架构天然划分了角色，领域专家可更聚焦于 Biz 层，后端工程师可负责 Service 和 Data 层。

## 日志系统

项目集成了 **logrus** 日志库，提供结构化日志记录功能。

### 日志配置

通过环境变量配置日志：

- `LOG_LEVEL`: 日志级别，可选值：`debug`, `info`, `warn`, `error`（默认：`info`）
- `LOG_FORMAT`: 日志格式，可选值：`text`, `json`（默认：`text`）

### 日志使用

- **HTTP 请求日志**：自动记录所有 HTTP 请求的详细信息（路径、方法、状态码、延迟等）
- **业务日志**：在 Service 层记录关键业务操作（用户注册、登录、密码修改等）
- **错误日志**：自动记录错误堆栈和上下文信息

### 日志示例

**文本格式（开发环境）**：
```
INFO[2024-01-01T10:00:00+08:00] Logger initialized env=development level=info format=text
INFO[2024-01-01T10:00:01+08:00] Database connected successfully
INFO[2024-01-01T10:00:02+08:00] User registered successfully user_id=1 username=testuser email=test@example.com
```

**JSON 格式（生产环境）**：
```json
{"level":"info","msg":"User registered successfully","time":"2024-01-01T10:00:02+08:00","user_id":1,"username":"testuser","email":"test@example.com"}
```

## 使用说明

### 1. 环境准备

确保已安装 Go (1.18+), MySQL, Redis。

```bash
# 创建MySQL数据库
CREATE DATABASE demo CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 安装依赖
go mod tidy
```

### 2. 运行项目

```bash
# 设置环境变量 (可选，默认如下)
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=yourpassword
export MYSQL_DATABASE=demo
export REDIS_ADDR=localhost:6379
export JWT_SECRET=your-secret-key

# 日志配置 (可选)
export LOG_LEVEL=info      # debug, info, warn, error
export LOG_FORMAT=text     # text, json

# 运行
go run cmd/server/main.go
```

### 3. API测试

#### 用户注册
```bash
   curl -X POST http://localhost:8080/api/v1/register \
   -H "Content-Type: application/json" \
   -d '{
   "username": "testuser",
   "email": "test@example.com",
   "password": "Test123456",
   "phone": "13800138000"
   }'
```

#### 用户登录
```bash
   curl -X POST http://localhost:8080/api/v1/login \
   -H "Content-Type: application/json" \
   -d '{
   "identifier": "testuser",
   "password": "Test123456"
   }'
```

#### 获取用户信息
```bash
   curl -X GET http://localhost:8080/api/v1/profile \
   -H "Authorization: Bearer <your-jwt-token>"
```

#### 修改密码
```bash
   curl -X PUT http://localhost:8080/api/v1/password \
   -H "Authorization: Bearer <your-jwt-token>" \
   -H "Content-Type: application/json" \
   -d '{
   "old_password": "Test123456",
   "new_password": "NewTest123456"
   }'
```
