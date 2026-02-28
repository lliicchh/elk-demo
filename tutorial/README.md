## Kibana 查询教程 — elk-demo 项目

本教程基于 `elk-demo` 项目，手把手教你在 Kibana 中查看和检索 Go HTTP Server 产生的日志。

---

### 第一步：创建 Data View（数据视图）

Data View 告诉 Kibana 从哪些 Elasticsearch 索引中读取数据。我们的日志索引名格式是 `app-logs-YYYY.MM.DD`，所以用通配符 `app-logs-*` 匹配所有日期。

1. 打开浏览器访问 **http://localhost:5601**
2. 进入 **Stack Management → Kibana → Data Views**
3. 点击右上角 **Create data view**
4. 填写以下信息：
   - **Name**: `app-logs`
   - **Index pattern**: `app-logs-*`
   - **Timestamp field**: 选择 `@timestamp`（会自动出现）
5. 点击 **Save data view to Kibana**

![创建 Data View](tutorial/01-create-data-view.png)

右侧面板会提示 "Your index pattern matches 1 source"，说明成功匹配到了索引。

保存后会看到字段列表页面，显示该 Data View 识别出的所有字段：

![Data View 已保存](tutorial/02-data-view-saved.png)

---

### 第二步：进入 Discover 页面查看日志

Discover 是 Kibana 最常用的日志查看页面。

1. 点击左上角 **汉堡菜单（≡）**，选择 **Discover**（或直接访问 http://localhost:5601/app/discover）
2. 在左上角的数据视图下拉框中，选择刚创建的 **app-logs**
3. 在右上角的时间选择器中，选择合适的时间范围。如果看不到数据，把范围调大，比如选 **Today**

![Discover 页面概览](tutorial/03-discover-overview.png)

页面从上到下分为三个区域：

- **搜索栏**：用于输入 KQL 查询语句
- **时间直方图**：展示日志在时间轴上的分布
- **文档列表**：展示每条日志的详细内容

左侧边栏列出了所有可用字段（如 `level`、`method`、`path`、`status`、`duration_ms`、`message` 等），这些都是我们在 Go Server 中定义的 JSON 结构化字段。

---

### 第三步：使用 KQL 搜索和筛选日志

KQL（Kibana Query Language）是 Kibana 内置的查询语言，语法简洁直观。

#### 基础查询

在顶部搜索栏中输入 KQL 语句，然后按回车或点击 **Refresh** 执行查询。

| 想找什么 | KQL 语句 | 说明 |
|---------|----------|------|
| 所有错误日志 | `level : "ERROR"` | 精确匹配 level 字段 |
| /hello 的请求 | `path : "/hello"` | 精确匹配路径 |
| 状态码 500 | `status : 500` | 数值匹配 |
| 包含 "server" 的消息 | `message : "server"` | 模糊匹配（包含即可） |
| GET 请求 | `method : "GET"` | 匹配 HTTP 方法 |

#### 组合查询

使用 `and`、`or`、`not` 组合多个条件：

| 想找什么 | KQL 语句 |
|---------|----------|
| /random 的慢请求 | `path : "/random" and duration_ms > 100` |
| 排除正常请求 | `not status : 200` |
| 错误或慢请求 | `level : "ERROR" or duration_ms > 150` |
| 非 hello 的 GET 请求 | `method : "GET" and not path : "/hello"` |

#### 示例：筛选所有 ERROR 日志

输入 `level : "ERROR"` 后按回车，页面只显示 11 条错误日志，每条都是 status=500 的 /error 请求：

![KQL 筛选 ERROR 日志](tutorial/04-kql-filter-error.png)

---

### 第四步：定制显示列

默认情况下 Discover 会展示所有字段，信息量太大。你可以自定义表格只显示关心的字段：

1. 在左侧 **Available fields** 列表中，找到想要的字段
2. 将鼠标悬停在字段上，点击右侧的 **+** 按钮
3. 推荐添加这几列：`timestamp`、`level`、`method`、`path`、`status`、`duration_ms`、`message`

这样表格就会变得清爽可读。

---

### 第五步：常用操作小技巧

**调整时间范围**：点击右上角的时间选择器，可以选择预设范围（Last 15 minutes、Today 等），也可以自定义精确的起止时间。

**展开文档详情**：点击文档列表中某一行左侧的 **>** 箭头，可以展开查看该条日志的所有字段和完整 JSON。

**按字段值筛选**：在展开的文档详情中，鼠标悬停某个字段值，会出现 **+**（筛选该值）和 **-**（排除该值）按钮，点击即可快速添加筛选条件。

**字段统计**：在左侧边栏的 Available fields 列表中，找到想看的字段（如 `level`），点击字段名右侧的小图标（字段类型图标，如 `k` 表示 keyword），会弹出一个浮窗，展示该字段的 **Top values** 分布。比如 level 字段会显示 INFO 占 96.2%、ERROR 占 3.8%，还可以直接点击旁边的 **+/-** 按钮快速筛选或排除某个值：

![字段统计 - level](tutorial/05-field-stats-level.png)

**保存搜索**：配置好查询条件和显示列后，点击右上角 **Save** 按钮保存，下次直接打开即可。

---

### 快速参考

```
# 启动 ELK
make up

# 启动 Go HTTP Server（另一个终端）
make app

# 发送测试请求
make test

# 批量模拟流量
make load

# 直接在终端查 ES
make query

# Kibana 地址
http://localhost:5601

# 停止并清理
make clean
```
