# 三维道路与立交算法闭包

## 范围

四层定向、菱形、苜蓿叶与喇叭形均由统一 Go 闭包直接生成 XYZ 曲线控制点。Map3 包含中央 STACK、8 座菱形和 4 座边缘三向喇叭形，整网共 796 条原生三维道路。历史测试夹具仍保留兼容导入。

## 数据与职责

- `internal/infrastructure/road/interchange`：闭包输入输出契约、三维端口、几何约束及结果校验。
- `experiments/interchange/native_curves.go`：共享三维五次曲线、三维圆弧 Hermite 分段、端口和车道接合、约束校验。曲线先定义 XYZ 控制点，再由基础设施统一编译弧长、坡度及曲率。
- `experiments/interchange/spatial.go`：中央立交三维曲线能力。输入 Type 仍由统一闭包分派。入口、出口先在同一标高完成分叉和汇合，再升降。
- `internal/infrastructure/road/spatial.go`：XYZ 曲线求值、离散三维弧长表、以重力为基准的横向框架和显式横坡、曲率、纵坡、车道弧长换算。原生曲线按不大于 2 米的控制多边形步长编译；运行时使用弧长查表，不把参数 t 当作行驶距离。
- `spatial_connections.go`：车道路径受实体交汇曲面约束，并沿曲面高度行驶。信号冲突按横向距离和垂向分离判断。
- `spatial_validation.go`：检查裁切后道路的空间包络、非局部自交、净空；交汇区域由 `region_validation.go` 检查实际三角形。接缝使用路幅尺度，不再豁免固定 150 米范围。检查基于编译采样，是数值约束检查，不是解析证明。
- `desktop/frontend/src/rendering/spatialScene.ts`：显示后端道路曲面及交汇区域网格、外边界、标线和流量线。不再逐车流铺路或隐藏内部边界。WebGL 深度缓冲处理道路及车辆遮挡，支持俯视、45°、65°视角。二维画布仍负责文字和选择等界面叠加。

节点物理分类为 junction、merge、diverge、continuation、transition、terminal。坡度变化本身不构成路口；连续端点不预留路口空区，横断面或横坡变化由过渡区域接合。

## 约束与诊断

`example/Map3/generation.json` 中设计步骤的 `input.design.constraints` 与计划级 `constraints` 显式设置：最大纵坡 0.10、最小空间曲率半径 50 米、最小净空 3.8 米、桥面厚度 0.8 米。纵坡是 dz/水平距离。当前默认参数检查结果约为：最大纵坡 9.38%、最小半径 58.3 米、最小道路净空 4.2 米；交汇实体网格另通过净空校验。生成不满足约束时拒绝发布新拓扑。

`/api/city` 返回 `spatial_audit`；立交详情显示检查结果。三维姿态与路径以 `spatial`、`spatial_connections`、`pose_3d` 提供；现有 XY 位置作为兼容投影继续保留。

## 缓存与运行

设施指纹包含算法版本和输入文件内容。新参数、端口或约束通过显式 Reload 产生新拓扑；失败时保留旧拓扑。每个图拥有固定的三维路径和连接缓存，发布后只读。车辆按车道真实弧长推进，镜头和车辆变化不重新生成静态道路几何。

## 验证范围

三维弧长/局部框架、不同车道的实际长度、非有限数据和不连续曲线拒绝、立交净空与不合格参数拒绝、12 个中央立交通行方向、合流排队、换道安全、拓扑缓存，以及桌面俯视/倾斜/近景检查。未执行全量测试。

## 其他立交配置

同一 `Generator` 按 `Input.Type` 分派，所有返回道路必须包含 `reference_line`，结果必须带 `geometry_version`。Python/其他进程闭包遵守同一标准；离线桥接脚本保留这些三维控制点。

运行时使用 road-design/v1 计划。每个步骤显式指定能力和输入，立交参数、朝向、空间端口、约束及替换范围均由配置给出；应用不按类型猜测参数来源。见 road-design-pipeline.md。

本次定向验证包括三种新增原生算法、离线数据保真、Python 三维结果契约以及各方向车辆穿越，不执行全量测试。

全路网 JSON 设计与迁移边界见 [road-network-3d.md](road-network-3d.md)。
