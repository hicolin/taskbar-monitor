# taskbar-monitor

贴在 Windows 11 居中任务栏左侧的监控。上面一行是上传和 CPU，下面一行是下载和内存。

![任务栏左侧的监控](docs/taskbar.png)

任务栏图标居中之后，左边会空出一块。这个程序就画在那里，背景透明，不占任务栏按钮。它不是系统任务栏插件，Windows 11 已经不支持第三方任务栏插件。

## 显示

- 上传、下载始终保留一位小数，单位是 KB/s、MB/s、GB/s。
- CPU 和内存用系统图标。内存达到 80% 变成琥珀色，达到 90% 更深。
- 鼠标停在上面会显示详情：实时网速、CPU、已用内存 / 总内存，以及本次启动后的流量。

![悬停详情](docs/hover.png)
- 任务栏自动隐藏时，监控会一起收起。

## 托盘

图标在任务栏右下角的向上箭头里，名字是「任务栏监控」。左键或右键打开菜单：

- **暂时隐藏 / 显示**：只对这一次有效。
- **开机启动**：写入当前用户的启动项。
- **配色**：简洁只给方向三角上色；着色会让上传数字变成绿色、下载数字变成蓝色。
- **设置**：同一组选项。
- **退出**

![设置](docs/settings.png)

配色保存在 `%AppData%\taskbar-monitor\config.json`。同一时间只能运行一个实例。

## 构建

需要 Windows 和 Go 1.25。

```powershell
go build -ldflags "-H windowsgui" -o taskbar-monitor.exe .
```

程序图标和名称已经嵌进 exe。改图标或版本信息后，先执行 `go generate`，再重新构建。`go generate` 需要 `goversioninfo`。直接运行 `taskbar-monitor.exe`。
