# path-split

本机路径分流工具：一个监听端口，按 URL 前缀把请求转到不同本机端口或静态目录，支持托盘常驻、实时日志和 Windows 安装包。

技术栈：Wails v3 + Go + Vue 3 + Element Plus。

---

## 功能概览

| 能力 | 说明 |
|------|------|
| 前缀分流 | 最长前缀匹配，如 `/api`、`/card`、`/` |
| 本机反代 | `prefix` + `port` → `127.0.0.1:port` |
| 静态资源 | `prefix` + 绝对路径 / UNC（含 WSL） |
| 剥离前缀 | `strip` 控制转发时是否去掉前缀 |
| 访问日志 | 方法、状态码、请求参数、响应体（支持 gzip 解压） |
| 托盘 | 关闭窗口隐藏到托盘；托盘可启停监听 |
| 内网穿透 | 可配合 ngrok 等，对外一个域名按路径分流 |

---

## 演示

### 1. 主界面：映射配置与实时日志

配置监听端口、添加前缀映射，底部实时显示请求日志。

![主界面](docs/images/01-main.png)

示例映射：

- `/salary-admin` → 端口 `9091`（不剥前缀）
- `/img` → WSL 静态目录（剥前缀）
- `/card` → 端口 `2000`（剥前缀）

### 2. 浏览器访问效果（经 ngrok）

对外访问 `https://xxx.ngrok-free.app/card`，由 path-split 转到本机 `2000` 端口对应服务。

![访问演示](docs/images/02-demo.png)

### 3. 日志详情

点击日志「详情」可查看完整 URL、请求参数、响应体（JSON 会格式化显示）。

![日志详情](docs/images/03-log-detail.png)

---

## 配置说明

配置文件：`config.json`（优先放在 exe 同目录）。

```json
{
  "listenPort": 9000,
  "configs": [
    { "id": 1, "prefix": "/card", "port": 2000, "strip": true },
    { "id": 2, "prefix": "/img", "target": "D:\\\\www\\\\dist", "strip": true }
  ]
}
```

| 字段 | 含义 |
|------|------|
| `listenPort` | 对外监听端口 |
| `prefix` | 路径前缀 |
| `port` | 本机反代端口（与 `target` 二选一） |
| `target` | 静态资源绝对路径 / UNC（与 `port` 二选一） |
| `strip` | 是否剥离前缀后再转发 |

规则：

- 一条映射只能填 `port` 或 `target` 其中一个  
- 多条前缀并存时按**最长前缀**匹配  
- 静态整站建议挂 `/`，子路径前缀更适合接口反代  

请求示例：

```text
GET http://127.0.0.1:9000/card/list
  → strip=true 时转发 http://127.0.0.1:2000/list

GET http://127.0.0.1:9000/img/2.png
  → 读取 target 目录下的 2.png
```

---

## 开发与运行

环境：Go、Node/pnpm、Wails v3、Windows WebView2。

```bash
# 开发（热重载）
wails3 dev

# 仅编译 exe
wails3 build
# 产物：bin/path-split.exe
```

托盘：

- 关闭窗口 → 隐藏到托盘（进程不退出）  
- 托盘「启动 / 停止」→ 控制监听  
- 托盘「退出」→ 结束进程  

---

## 打包 Windows 安装包（NSIS）

1. 安装 [NSIS](https://nsis.sourceforge.io/Download)，并把安装目录（如 `D:\NSIS`）加入 PATH：

   ```cmd
   makensis /VERSION
   ```

2. 在项目根目录执行：

   ```cmd
   wails3 package GOOS=windows
   ```

3. 安装包一般在：

   ```text
   build\windows\nsis\path-split-installer.exe
   ```

可选：

```cmd
# 当前用户安装（通常不弹 UAC）
wails3 task windows:package INSTALL_SCOPE=user
```

元数据与图标：`build/config.yml`、`build/windows/info.json`、`build/appicon.png`。

说明：安装包默认不自动附带 `config.json`，可首次在 UI 里保存，或自行改 NSIS 脚本把默认配置拷进安装目录。

---

## 目录结构（简要）

```text
path-split/
├── main.go                 # 入口、托盘、窗口
├── App.go                  # 前端可调用的后端方法
├── config.json             # 运行配置
├── internal/types/         # 分流、监听、日志
├── frontend/               # Vue 界面
├── build/                  # 打包资源（图标、NSIS、info）
└── docs/images/            # 文档演示图
```

---

## 常见问题

**从 `bin` 启动提示找不到 config.json**  
把 `config.json` 放在 exe 同目录，或先在项目根启动一次并保存配置。

**任务栏名称/图标仍是旧的**  
Windows 会缓存同路径 exe 的显示信息；取消固定后换文件名再运行，或清缓存后重开。

**静态资源 404**  
确认 `strip`：目录已是资源根时一般要开启剥离前缀；路径须为绝对路径或 UNC。

**响应体乱码**  
多为 gzip；日志侧会按 `Content-Encoding` 解压后再展示。

