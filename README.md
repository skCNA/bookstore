# Bookstore 微服务系统

基于 go-zero 框架构建的现代化书店微服务系统，演示如何快速构建完整的生产级微服务架构。

[English](bookstore-en.md) | 简体中文

## 📋 项目简介

本项目是一个基于 [go-zero 微服务框架](https://github.com/zeromicro/go-zero) 构建的现代化书店系统，演示如何快速构建完整的生产级微服务架构。

### 核心功能
- 📚 **添加图书** - 向书店添加新图书和价格信息
- 🔍 **查询图书** - 检查指定图书的价格信息
- ⚡ **高性能** - 支持高并发访问，集成缓存机制
- 📊 **可观测性** - 内置链路追踪、指标监控和日志系统

### 技术特点
- **微服务架构** - API Gateway + 多个独立 RPC 服务
- **自动代码生成** - 通过 `goctl` 工具快速生成各层代码
- **服务治理** - 内置负载均衡、熔断、限流、缓存等功能
- **云原生支持** - 容器化部署，支持 Prometheus 监控

## 🏗️ 系统架构

```mermaid
graph TB
    Client[客户端] --> Gateway[API Gateway:8888]
    Gateway --> AddRPC[Add RPC服务:8080]
    Gateway --> CheckRPC[Check RPC服务:8081]
    AddRPC --> MySQL[(MySQL)]
    CheckRPC --> MySQL
    AddRPC --> Redis[(Redis缓存)]
    CheckRPC --> Redis
    Gateway --> Etcd[etcd服务发现]
    AddRPC --> Etcd
    CheckRPC --> Etcd
```

### 服务组件

| 组件 | 端口 | 功能描述 |
|------|------|----------|
| **API Gateway** | 8888 | 统一入口，HTTP请求路由，集成监控 |
| **Add RPC** | 8080 | 图书添加服务，处理新增图书业务逻辑 |
| **Check RPC** | 8081 | 图书查询服务，处理价格查询业务逻辑 |
| **MySQL** | 3306 | 主数据库，存储图书信息 |
| **Redis** | 6379 | 缓存层，提升查询性能 |
| **etcd** | 2379 | 服务注册与发现 |

## 🚀 快速开始

### 环境准备

确保已安装以下组件：

```bash
# Go 1.21+
go version

# etcd, MySQL, Redis
# macOS (使用 Homebrew)
brew install etcd mysql redis

# 安装 protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 安装 goctl 工具
go install github.com/zeromicro/go-zero/tools/goctl@latest

# 检查环境
goctl env check -i -f
```

### 项目结构

```
bookstore/
├── api/                    # API Gateway 服务
│   ├── etc/
│   │   └── bookstore-api.yaml    # API 配置文件
│   ├── internal/
│   │   ├── config/        # 配置结构定义
│   │   ├── handler/       # HTTP 处理器
│   │   ├── logic/         # 业务逻辑层
│   │   ├── svc/           # 服务上下文
│   │   └── types/         # 请求/响应类型
│   └── bookstore.go       # API 服务入口
├── rpc/                   # RPC 服务目录
│   ├── add/              # 添加图书 RPC 服务
│   │   ├── add.proto     # protobuf 定义
│   │   ├── etc/          # 配置文件
│   │   └── internal/     # 服务实现
│   ├── check/            # 查询图书 RPC 服务
│   │   ├── check.proto   # protobuf 定义
│   │   ├── etc/          # 配置文件
│   │   └── internal/     # 服务实现
│   └── model/            # 数据模型层
│       ├── book.sql      # 数据库表结构
│       ├── bookmodel.go  # CRUD 操作
│       └── vars.go       # 变量定义
├── Dockerfile-*          # 容器化配置
├── *.yaml               # 服务配置文件
├── go.mod               # Go 模块定义
└── README.md            # 项目文档
```

### 数据库初始化

创建数据库和表结构：

```sql
-- 创建数据库
CREATE DATABASE gozero;

-- 使用数据库
USE gozero;

-- 创建图书表
CREATE TABLE `book`
(
  `book` varchar(255) NOT NULL COMMENT 'book name',
  `price` int NOT NULL COMMENT 'book price',
  PRIMARY KEY(`book`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 本地开发

1. **启动依赖服务**

```bash
# 启动 etcd
etcd

# 启动 MySQL
mysql.server start

# 启动 Redis
redis-server
```

2. **配置服务**

修改配置文件中的服务地址（如将 etcd 地址改为 `localhost:2379`）：

- `api/etc/bookstore-api.yaml`
- `rpc/add/etc/add.yaml`
- `rpc/check/etc/check.yaml`

3. **启动服务**

```bash
# 启动 RPC 服务
cd rpc/add && go run add.go -f etc/add.yaml
cd rpc/check && go run check.go -f etc/check.yaml

# 启动 API Gateway
cd api && go run bookstore.go -f etc/bookstore-api.yaml
```

### API 接口

#### 添加图书
```bash
curl -i "http://localhost:8888/add?book=go-zero&price=10"
```

响应：
```json
{"ok":true}
```

#### 查询图书
```bash
curl -i "http://localhost:8888/check?book=go-zero"
```

响应：
```json
{"found":true,"price":10}
```

## 5. 编写API Gateway代码

* 在`bookstore/api`目录下通过goctl生成`api/bookstore.api`：

  ```bash
  goctl api -o bookstore.api
  ```

  编辑`bookstore.api`，为了简洁，去除了文件开头的`info`，代码如下：

  ```go
  type (
  	addReq {
  		book string `form:"book"`
  		price int64 `form:"price"`
  	}
  	
  	addResp {
  		ok bool `json:"ok"`
  	}
  )
  
  type (
  	checkReq {
  		book string `form:"book"`
  	}
  	
  	checkResp {
  		found bool `json:"found"`
  		price int64 `json:"price"`
  	}
  )
  
  service bookstore-api {
  	@handler AddHandler
  	get /add (addReq) returns (addResp)
  	
  	@handler CheckHandler
  	get /check (checkReq) returns (checkResp)
  }
  ```

  type用法和go一致，service用来定义get/post/head/delete等api请求，解释如下：

    * `service bookstore-api {`这一行定义了service名字
    * `@handler`定义了服务端handler名字
    * `get /add(addReq) returns(addResp)`定义了get方法的路由、请求参数、返回参数等

* 使用goctl生成API Gateway代码

  ```shell
  goctl api go -api bookstore.api -dir .
  ```

  生成的文件结构如下：

  ```Plain Text
  api
  ├── bookstore.api                  // api定义
  ├── bookstore.go                   // main入口定义
  ├── etc
  │   └── bookstore-api.yaml         // 配置文件
  └── internal
      ├── config
      │   └── config.go              // 定义配置
      ├── handler
      │   ├── addhandler.go          // 实现addHandler
      │   ├── checkhandler.go        // 实现checkHandler
      │   └── routes.go              // 定义路由处理
      ├── logic
      │   ├── addlogic.go            // 实现AddLogic
      │   └── checklogic.go          // 实现CheckLogic
      ├── svc
      │   └── servicecontext.go      // 定义ServiceContext
      └── types
          └── types.go               // 定义请求、返回结构体
  ```

* 在 `api` 目录下启动API Gateway服务，默认侦听在8888端口

  ```shell
  go run bookstore.go -f etc/bookstore-api.yaml
  ```

* 测试API Gateway服务

  ```shell
  curl -i "http://localhost:8888/check?book=go-zero"
  ```

  返回如下：

  ```http
  HTTP/1.1 200 OK
  Content-Type: application/json
  Date: Thu, 03 Sep 2020 06:46:18 GMT
  Content-Length: 25
  
  {"found":false,"price":0}
  ```

  可以看到我们API Gateway其实啥也没干，就返回了个空值，接下来我们会在rpc服务里实现业务逻辑

* 可以修改`internal/svc/servicecontext.go`来传递服务依赖（如果需要）

* 实现逻辑可以修改`internal/logic`下的对应文件

* 可以通过`goctl`生成各种客户端语言的api调用代码

* 到这里，你已经可以通过goctl生成客户端代码给客户端同学并行开发了，支持多种语言，详见文档

## 6. 编写add rpc服务

- 在 `bookstore` 下创建 `rpc` 目录

* 在`rpc/add`目录下编写`add.proto`文件

  可以通过命令生成proto文件模板

  ```shell
  goctl rpc template -o add.proto
  ```

  修改后文件内容如下：

  ```protobuf
  syntax = "proto3";
  
  package add;
  
  option go_package = "./add";
  
  message addReq {
      string book = 1;
      int64 price = 2;
  }
  
  message addResp {
      bool ok = 1;
  }
  
  service adder {
      rpc add(addReq) returns(addResp);
  }
  ```

* 用`goctl`生成rpc代码，在`rpc/add`目录下执行命令

  ```shell
  goctl rpc protoc add.proto --go_out=. --go-grpc_out=. --zrpc_out=.
  ```

  文件结构如下：

  ```Plain Text
  rpc/add
  ├── add                   // pb.go
  │   ├── add.pb.go
  │   └── add_grpc.pb.go
  ├── add.go                // main函数入口
  ├── add.proto             // proto源文件
  ├── adder                 // rpc client call entry
  │   └── adder.go
  ├── etc                   // yaml配置文件
  │   └── add.yaml
  └── internal              
      ├── config            // yaml配置文件对应的结构体定义
      │   └── config.go
      ├── logic             // 业务逻辑
      │   └── addlogic.go
      ├── server            // rpc server
      │   └── adderserver.go
      └── svc               // 资源依赖
          └── servicecontext.go
  ```

  直接可以运行，如下：

  ```shell
  $ go run add.go -f etc/add.yaml
    Starting rpc server at 127.0.0.1:8080...
  ```

  `etc/add.yaml`文件里可以修改侦听端口等配置

## 7. 编写check rpc服务

* 在`rpc/check`目录下编写`check.proto`文件

  可以通过命令生成proto文件模板

  ```shell
  goctl rpc template -o check.proto
  ```

  修改后文件内容如下：

  ```protobuf
  syntax = "proto3";
  
  package check;
  
  option go_package = "./check";
  
  message checkReq {
      string book = 1;
  }
  
  message checkResp {
      bool found = 1;
      int64 price = 2;
  }
  
  service checker {
      rpc check(checkReq) returns(checkResp);
  }
  ```

* 用`goctl`生成rpc代码，在`rpc/check`目录下执行命令

  ```shell
  goctl rpc protoc check.proto --go_out=. --go-grpc_out=. --zrpc_out=.
  ```

  文件结构如下：

  ```Plain Text
  rpc/check
  ├── check                     // pb.go
  │   ├── check.pb.go
  │   └── check_grpc.pb.go
  ├── check.go                  // main入口
  ├── check.proto               // proto源文件
  ├── checker                   // rpc client call entry
  │   └── checker.go
  ├── etc                       // yaml配置文件
  │   └── check.yaml
  └── internal
      ├── config                // yaml配置文件对应的结构体定义
      │   └── config.go
      ├── logic                 // 业务逻辑
      │   └── checklogic.go
      ├── server                // rpc server
      │   └── checkerserver.go
      └── svc                   // 资源依赖
          └── servicecontext.go
  
  ```

  `etc/check.yaml`文件里可以修改侦听端口等配置

  需要修改`etc/check.yaml`的端口为`8081`，因为`8080`已经被`add`服务使用了，直接可以运行，如下：

  ```shell
  $ go run check.go -f etc/check.yaml
  Starting rpc server at 127.0.0.1:8081...
  ```

## 8. 修改API Gateway代码调用add/check rpc服务

* 修改配置文件`bookstore-api.yaml`，增加如下内容

  ```yaml
  Add:
    Etcd:
      Hosts:
        - localhost:2379
      Key: add.rpc
  Check:
    Etcd:
      Hosts:
        - localhost:2379
      Key: check.rpc
  ```

  通过etcd自动去发现可用的add/check服务

* 修改`api/internal/config/config.go`如下，增加add/check服务依赖

  ```go
  type Config struct {
      rest.RestConf
      Add   zrpc.RpcClientConf     // 手动代码
      Check zrpc.RpcClientConf     // 手动代码
  }
  ```

* 修改`api/internal/svc/servicecontext.go`，如下：

  ```go
  type ServiceContext struct {
      Config  config.Config
      Adder   adder.Adder          // 手动代码
      Checker checker.Checker      // 手动代码
  }
  
  func NewServiceContext(c config.Config) *ServiceContext {
      return &ServiceContext{
          Config:  c,
          Adder:   adder.NewAdder(zrpc.MustNewClient(c.Add)),         // 手动代码
          Checker: checker.NewChecker(zrpc.MustNewClient(c.Check)),   // 手动代码
      }
  }
  ```

  通过ServiceContext在不同业务逻辑之间传递依赖

* 修改`api/internal/logic/addlogic.go`里的`Add`方法，如下：

  ```go
  func (l *AddLogic) Add(req *types.AddReq) (resp *types.AddResp, err error) {
  	// 手动代码开始
  	r, err := l.svcCtx.Adder.Add(l.ctx, &adder.AddReq{
  		Book:  req.Book,
  		Price: req.Price,
  	})
  	if err != nil {
  		return nil, err
  	}
  
  	return &types.AddResp{
  		Ok: r.Ok,
  	}, nil
  	// 手动代码结束
  }
  ```

  通过调用`adder`的`Add`方法实现添加图书到bookstore系统

* 修改`api/internal/logic/checklogic.go`里的`Check`方法，如下：

  ```go
  func (l *CheckLogic) Check(req *types.CheckReq) (resp *types.CheckResp,err error) {
  	// 手动代码开始
  	r, err := l.svcCtx.Checker.Check(l.ctx, &checker.CheckReq{
  		Book: req.Book,
  	})
  	if err != nil {
  		logx.Error(err)
  		return &types.CheckResp{}, err
  	}
  
  	return &types.CheckResp{
  		Found: r.Found,
  		Price: r.Price,
  	}, nil
  	// 手动代码结束
  }
  ```

  通过调用`checker`的`Check`方法实现从bookstore系统中查询图书的价格

## 9. 定义数据库表结构，并生成CRUD+cache代码

* bookstore下创建`rpc/model`目录：`mkdir -p rpc/model`

* 在rpc/model目录下编写创建book表的sql文件`book.sql`，如下：

  ```sql
  CREATE TABLE `book`
  (
    `book` varchar(255) NOT NULL COMMENT 'book name',
    `price` int NOT NULL COMMENT 'book price',
    PRIMARY KEY(`book`)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
  ```

* 创建DB和table

  ```sql
  create database gozero;
  ```

  ```sql
  source book.sql;
  ```

* 在`rpc/model`目录下执行如下命令生成CRUD+cache代码，`-c`表示使用`redis cache`

  ```shell
  goctl model mysql ddl -c -src book.sql -dir .
  ```

  也可以用`datasource`命令代替`ddl`来指定数据库链接直接从schema生成

  生成后的文件结构如下：

  ```Plain Text
  rpc/model
  ├── book.sql
  ├── bookstoremodel.go     // CRUD+cache代码
  └── vars.go               // 定义常量和变量
  ```

## 10. 修改add/check rpc代码调用crud+cache代码

* 修改`rpc/add/etc/add.yaml`和`rpc/check/etc/check.yaml`，增加如下内容：

  ```yaml
  DataSource: root:@tcp(localhost:3306)/gozero 
  # mysql链接地址，满足 $user:$password@tcp($ip:$port)/$db?$queries 格式即可
  Table: book
  Cache:
    - Host: localhost:6379
  ```

  可以使用多个redis作为cache，支持redis单点或者redis集群

* 修改`rpc/add/internal/config/config.go`和`rpc/check/internal/config/config.go`，如下：

  ```go
  type Config struct {
      zrpc.RpcServerConf
      DataSource string             // 手动代码
      Cache      cache.CacheConf    // 手动代码
  }
  ```

  增加了mysql和redis cache配置

* 修改`rpc/add/internal/svc/servicecontext.go`和`rpc/check/internal/svc/servicecontext.go`，如下：

  ```go
  type ServiceContext struct {
      c     config.Config
      Model model.BookModel   // 手动代码
  }
  
  func NewServiceContext(c config.Config) *ServiceContext {
      return &ServiceContext{
          c:             c,
          Model: model.NewBookModel(sqlx.NewMysql(c.DataSource), c.Cache), // 手动代码
      }
  }
  ```

* 修改`rpc/add/internal/logic/addlogic.go`，如下：

  ```go
  func (l *AddLogic) Add(in *add.AddReq) (*add.AddResp, error) {
      // 手动代码开始
      _, err := l.svcCtx.Model.Insert(l.ctx,&model.Book{
          Book:  in.Book,
          Price: in.Price,
      })
      if err != nil {
          return nil, err
      }
  
      return &add.AddResp{
          Ok: true,
      }, nil
      // 手动代码结束
  }
  ```

* 修改`rpc/check/internal/logic/checklogic.go`，如下：

  ```go
  func (l *CheckLogic) Check(in *check.CheckReq) (*check.CheckResp, error) {
      // 手动代码开始
      resp, err := l.svcCtx.Model.FindOne(l.ctx,in.Book)
      if err != nil {
          return nil,err
      }
  
      return &check.CheckResp{
          Found: true,
          Price: resp.Price,
      }, nil
      // 手动代码结束
  }
  ```

  至此代码修改完成，凡是手动修改的代码我加了标注

## 11. 完整调用演示

* add api调用

  ```shell
  curl -i "http://localhost:8888/add?book=go-zero&price=10"
  ```

  返回如下：

  ```http
  HTTP/1.1 200 OK
  Content-Type: application/json
  Date: Thu, 03 Sep 2020 09:42:13 GMT
  Content-Length: 11
  
  {"ok":true}
  ```

* check api调用

  ```shell
  curl -i "http://localhost:8888/check?book=go-zero"
  ```

  返回如下：

  ```http
  HTTP/1.1 200 OK
  Content-Type: application/json
  Date: Thu, 03 Sep 2020 09:47:34 GMT
  Content-Length: 25
  
  {"found":true,"price":10}
  ```

## 🐳 容器化部署

### Docker 部署

项目包含多个 Dockerfile 用于容器化部署：

```bash
# 构建 API Gateway 镜像
docker build -f Dockerfile-api -t bookstore-api .

# 构建 Add RPC 服务镜像
docker build -f Dockerfile-add -t bookstore-add .

# 构建 Check RPC 服务镜像
docker build -f Dockerfile-check -t bookstore-check .
```

### Docker Compose 部署

```yaml
version: '3.8'
services:
  etcd:
    image: quay.io/coreos/etcd:latest
    ports:
      - "2379:2379"
    environment:
      - ETCD_LISTEN_CLIENT_URLS=http://0.0.0.0:2379
      - ETCD_ADVERTISE_CLIENT_URLS=http://localhost:2379

  mysql:
    image: mysql:8.0
    ports:
      - "3306:3306"
    environment:
      - MYSQL_ROOT_PASSWORD=root
      - MYSQL_DATABASE=gozero
    volumes:
      - ./rpc/model/book.sql:/docker-entrypoint-initdb.d/init.sql

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  add-rpc:
    build:
      context: ./rpc/add
      dockerfile: ../../Dockerfile-add
    depends_on:
      - etcd
      - mysql
      - redis
    ports:
      - "8080:8080"

  check-rpc:
    build:
      context: ./rpc/check
      dockerfile: ../../Dockerfile-check
    depends_on:
      - etcd
      - mysql
      - redis
    ports:
      - "8081:8081"

  api-gateway:
    build:
      context: ./api
      dockerfile: ../Dockerfile-api
    depends_on:
      - add-rpc
      - check-rpc
    ports:
      - "8888:8888"
```

## 📊 性能测试

项目经过性能测试，具有出色的表现：

### 测试环境
- MacBook Pro
- MySQL + Redis 缓存
- 日志级别设置为 error

### 测试结果
- **QPS**: 30,000+
- **响应时间**: < 10ms (P99)
- **并发支持**: 10,000+ 连接

### 性能优化建议

1. **调整系统限制**:
```bash
ulimit -n 20000
```

2. **配置日志级别**:
```yaml
Log:
  Level: error
```

3. **启用缓存**: 确保 Redis 正确配置以提升查询性能

## 🔧 监控与可观测性

### 链路追踪
项目已集成 OpenTelemetry，支持：
- 分布式链路追踪
- 性能指标监控
- 服务依赖分析

### 配置示例
```yaml
Telemetry:
  Name: "bookstore.api.http"
  Endpoint: "localhost:4319"  # OTLP Endpoint
  Sampler: 1.0
  Batcher: otlphttp
```

### Prometheus 监控
取消注释配置文件中的 Prometheus 部分：
```yaml
Prometheus:
  Host: 0.0.0.0
  Port: 9091
  Path: /metrics
```

## 🛠️ 开发指南

### 代码生成命令

```bash
# 生成 API 代码
goctl api go -api bookstore.api -dir .

# 生成 RPC 代码
goctl rpc protoc add.proto --go_out=. --go-grpc_out=. --zrpc_out=.

# 生成 Model 代码
goctl model mysql ddl -c -src book.sql -dir .
```

### 项目扩展

1. **添加新服务**:
   - 在 `rpc/` 目录下创建新的服务目录
   - 编写 `.proto` 文件定义服务接口
   - 使用 `goctl` 生成服务代码

2. **添加新 API**:
   - 修改 `api/bookstore.api` 文件
   - 重新生成 API 代码
   - 实现对应的 Logic 层逻辑

## 📚 相关资源

- [go-zero 官方文档](https://go-zero.dev/)
- [go-zero GitHub](https://github.com/zeromicro/go-zero)
- [goctl 工具文档](https://go-zero.dev/docs/tools/goctl)
- [完整示例代码](https://github.com/zeromicro/zero-examples/tree/main/bookstore)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request 来改进这个项目！

## 📄 许可证

本项目采用 MIT 许可证。