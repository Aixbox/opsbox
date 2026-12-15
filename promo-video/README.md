# opsbox 应用界面版 · 视频工程

[96 秒成片](../opsbox-应用界面版.mp4) · [互动项目页](../docs/promo-video-plan.html) · [标题、简介与发布文案](发布文案.md)

通过一次磁盘空间查询演示 AI Agent 如何调用本机 `sshctl`，由 opsbox 通过 SSH 转发命令，并将结果返回对话。演示使用模拟数据。将仓库克隆到本地后，直接用浏览器打开项目页即可按章节播放。

## 视频封面

[16:9 横版](covers/opsbox-16x9.jpg) · [4:3 横版](covers/opsbox-4x3.jpg) · [3:4 竖版](covers/opsbox-3x4.jpg)

`covers/` 里的两张 WebP 是 Magpie Image 生成的无字底图。按下方步骤安装依赖后，可在 `cover.py` 修改 `heading` 和 `subheading`，从仓库根目录执行 `& $filmPy -X utf8 promo-video/cover.py` 重新生成三张 JPG。项目页使用 16:9 横版作为播放器封面。

## 重建成片

使用 Windows、Python 3.12、OpenGL 和支持 H.264 NVENC 的 NVIDIA 显卡。渲染使用 `C:/Windows/Fonts` 下的 `NotoSansSC-VF.ttf`、`consola.ttf` 和 `segoeuib.ttf`。从仓库根目录运行以下 PowerShell 命令，以便脚本找到 `build/logo.png` 和项目页。

```powershell
uv venv --python 3.12 promo-video/.venv
$filmPy = 'promo-video/.venv/Scripts/python.exe'
uv pip install --python $filmPy -r promo-video/requirements.txt
& $filmPy -X utf8 promo-video/film.py --check
& $filmPy -X utf8 promo-video/score.py
& $filmPy -X utf8 promo-video/film.py
& $filmPy -X utf8 promo-video/finish.py
```

安装依赖后，已有素材足以离线重建。`finish.py` 合并画面、声音、可选中文字幕和 11 个章节，检查时长、帧数、文件大小和完整解码。输出为 `promo-video/master.mp4`，确认后可用它替换仓库根目录的 `opsbox-应用界面版.mp4`。

## 修改内容

- `film.py`：`times`、`chapters` 和 `scenes` 定义时间轴、章节与镜头。画面按 1920 × 1080 排版，以 3840 × 2160、60 fps 输出。`connections` 和 `connect` 绘制连接页与表单。`question` 同时绘制约 34 秒的提问和约 70 秒的回显。
- `relay/`：6 张 Magpie Image 生成的 4K 素材、11 段晓晓中文合成旁白、对应的逐词时间标记和 `zh.srt`。`relay/voice.py` 中的 `lines` 为旁白原稿，`offsets` 为各段起始偏移。`spoken()` 单独处理“命令行”的 háng 读音及缩写。
- `score.py`：生成配乐、按键与转场音效，按时间轴混入旁白。调整镜头时长时同步修改音效时间、章节和页面跳转时间。
- 重新合成某段旁白时，先把对应的 `xiaoxiaoNN.mp3` 和 `.jsonl` 备份到工程外，再运行 `& $filmPy -X utf8 promo-video/relay/voice.py`。脚本使用在线 `edge-tts` 服务合成缺失片段，并更新字幕文件和项目页中的 `narration`。最后重新运行混音、渲染和合成命令。
