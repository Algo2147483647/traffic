# 通用道路设计与执行边界

## 职责

`internal/infrastructure/road/network` 定义版本化计划、步骤、能力输入和闭包接口，不引用 experiments 或 app。`experiments/road` 提供通用网格布局、道路连接、设施组装、设施选型和三维道路编译闭包。`experiments/interchange` 提供具体立交设计能力。

应用只负责读取、调用、BuildGraph 校验、缓存和发布。启动配置在 `example/defaults/startup.json`，预设身份来自各自 manifest。地图目录名称不影响算法行为。旧的 app/map3.go、scripts/generate_map3.py 和二维专用 crossing 检查入口已删除，不保留隐式兼容分支。

## 计划格式

```json
{
  "schema":"road-design/v1",
  "constraints":{"min_clearance_m":3.8,"deck_thickness_m":0.8},
  "steps":[
    {"id":"layout","capability":"rectangular-grid","input":{
      "prefix":"town","origin":{"x":120,"y":-300,"z":11},
      "axis_x":{"x":1,"y":0,"z":0},"axis_y":{"x":0,"y":1,"z":0},
      "columns":3,"rows":2,"spacing_x":100,"spacing_y":150,
      "lanes":2,"lane_width":3.5,"speed_limit":15
    }},
    {"id":"spatial","capability":"spatial-roads","input":{}}
  ]
}
```

基础 city 配置负责名称、范围和仿真参数；网格闭包不假设原点、地图名称、坐标轴方向或固定网格数量。

interchange 步骤的 input 包含：
- design：标准立交请求，显式 XYZ 中心、方向、参数、约束、空间端口。
- replace_nodes / replace_ways：本次明确拥有并替换的实体，不按角色或类型偷偷删除。
- boundary_ways：保留的外部接口道路，从输入城市解析，不能同时属于删除集合。
- routes / name：可选的配置覆盖，不设置则使用算法输出。
- selection：可选接入方向与候选签名。按接入数量匹配唯一候选；无匹配或多匹配都报错，不静默挑选。候选类型由配置提供，不在应用中写死。

road-links 步骤显式声明 replace 与 ways。空间曲线缺省时由普通道路能力根据端点生成；已提供曲线保留。跨步骤重接时必须先明确移除旧连接，再生成设施并建立新连接。保留道路的端口不允许随设施参数悄悄移动。

计划级 cross_sections 按道路 ID 覆盖横断面，未知道路 ID 报错。

## 数据实例与能力的区别

Map3 当前设计计划显式声明现有设施的输入与所有权，普通道路是 road.json 中的空间设计数据。没有将旧 Python 布局逻辑整体挪到一个新的 Map3 函数；旧的隐式参数推断已经删除。新增城市可以从空基础配置调用 grid/links/interchange，也可以以已有三维道路为基础做受控替换。

边缘四处三向设施通过配置选用通用 trumpet 能力，明确替换范围、方向和外接 XYZ 曲线；内部八座菱形保留。通用 lane-connectivity 能力在连接道路后生成车道关系，没有地图标识或坐标判断执行分支。

## 交汇区域构面

标准在 `internal/infrastructure/road/region.go`，闭包实现为 `experiments/road.NewRegion()`。输入只有 XYZ 入口、横断面、可占用长度和设计半径，不含信号或车流。

先按几何分类连续、合流、分流、交叉及末端，再分配相邻区域的道路裁切范围。分叉范围按实际路幅及分支分离位置计算；连续节点不占用长度。保留全部入口截面，生成一个闭合 XYZ 边界及三角网格，不能用凸包丢弃斜接入口。

车道路径在曲面之后生成，受曲面范围约束并使用曲面高度。前端只绘制物理网格和外缘。旧 RoadConnection 逐流铺路类型、编译路径和前端遮线代码已删除。应用与离线入口统一注入闭包；未注入的底层 BuildGraph 只用于不需要交汇曲面的独立拓扑调用。

发布前校验完整入口接缝、有限顶点及三角形、车道覆盖、交汇区域与道路/其他区域的实体三角形净空。三维回环横坡按重力与显式 bank 计算，避免累积扭转错台。曲面随拓扑版本缓存，不随镜头、信号和车辆刷新重建。

地铁和通信现有 JSON 独立加载，不再由道路生成入口顺带重建。历史地图测试夹具不迁移为新地图代码。

## 执行与失败语义

同一个 network.Generator 用于运行时与 cmd/road-build。原生能力可注入；Python/其他进程通过 experiments/road.NewProcess 适配同一 Request/CityConfig 协议，带取消、超时和输出限制。

输入深拷贝后执行，未知能力、重复步骤、所有权冲突、悬空端点、非法外部端口变化及无效几何导致失败。FacilityLoader 只有在完整编译成功后发布新版本，失败保留上一个版本。缓存包含能力版本与输入内容。

```powershell
go run ./api/road-build -config <city.json> -check
go run ./api/road-build -config <city.json> -output <output.json>
```

输出通过同目录临时文件替换；旧的无版本 generation 参数不再被静默解释。

## 定向验证

两套不同位置、旋转方向、尺寸和名称的网格配置；自定义立交类型注入及选型；所有权碰撞和取消；Python 协议；原有实例运行时与离线结果；改名目录加载；参数改变失效、未变内容复用、失败保留旧版本。不执行全量测试。
