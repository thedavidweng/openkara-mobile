# 手机版交接说明

写于 2026-12-29，给接手的团队。各个功能的进度也写在对应的 [issue](https://github.com/thedavidweng/openkara-mobile/issues) 里。

## 1. 先知道这几件事

1. **现在不能上架。** 正式构建打开是空曲库，也没有导入入口（[#4](https://github.com/thedavidweng/openkara-mobile/issues/4) 没做）。能看到歌的只有带 `sample` 标记的开发构建，里面有真实封面和歌词，不能对外发。
2. **第 3 节的分支几乎都没编译过。** 交接前没有构建，只写完并推送。例外是罗马音修复，相关测试跑过，全过。
3. **歌词放大要等桌面版发新版本。** 手机版只能用桌面版（openkara）的正式版本，而桌面版一发布，桌面用户会自动更新。发不发由 Davy 决定。
4. 主线（[#2](https://github.com/thedavidweng/openkara-mobile/issues/2)）构建过，在模拟器里看过，可以直接用。
5. 苹果后台的 App 记录已经建好，里面还是空的，没传过包。证书、描述文件和密钥都还没有。

## 2. 接手后先做什么

1. 从 `feat/background-audio` 开始构建和测试（`mise run gate`），改掉编译错误，合并。
2. 再合 `feat/singing-screen`，做法一样。到这里都不用等桌面版。
3. 试跑 `chore/ios-release` 的发布流程，合并时按 [background-audio.md](branches/background-audio.md) 解决一处小冲突。
4. openkara 仓库：两个歌词分支跑完整检查后合并。请 Davy 同意后发一个桌面版新版本，两样一起发一次。
5. 手机版改用新的 openkara 版本，再合 `feat/singing-lyrics`。
6. 做 #4 导入歌曲，然后按 [app-store.md](app-store.md) 准备上架。

## 3. 还没合并的分支

都没开 PR。

| 仓库 | 分支 | 内容 | 状态和细节 |
|---|---|---|---|
| 手机版 | [feat/background-audio](https://github.com/thedavidweng/openkara-mobile/tree/feat/background-audio) | 锁屏和后台继续放，静音开关打开也有声，锁屏控制，来电和拔耳机时暂停 | 没编译，测试没跑。[说明](branches/background-audio.md) |
| 手机版 | [feat/singing-screen](https://github.com/thedavidweng/openkara-mobile/tree/feat/singing-screen) | 手机唱歌页、声音面板、iPad 声音按钮、播放时屏幕不熄、出错提示 | 没编译，测试没跑。[说明](branches/singing-screen.md) |
| 手机版 | [feat/singing-lyrics](https://github.com/thedavidweng/openkara-mobile/tree/feat/singing-lyrics) | 叠在上一个上面：接上歌词放大，设置页加“显示注音”开关 | 现在一定编译不过，要等 openkara 发新版本。[说明](branches/singing-screen.md) |
| 手机版 | [chore/ios-release](https://github.com/thedavidweng/openkara-mobile/tree/chore/ios-release) | 自动签名、打包、上传 TestFlight，隐私清单，拿掉本地网络权限 | 没跑过，没做过签名的真机包，密钥没放。[说明](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md) |
| openkara | [fix/romaji-small-tsu](https://github.com/thedavidweng/openkara/tree/fix/romaji-small-tsu) | 罗马音对错字（[#991](https://github.com/thedavidweng/openkara/issues/991)） | 相关测试全过，完整检查没跑。[说明](branches/shared-code.md) |
| openkara | [feat/lyric-line-sizes](https://github.com/thedavidweng/openkara/tree/feat/lyric-line-sizes) | 当前句放大，和手机版要用的其他歌词选项 | 没编译，测试没跑。最先看换句会不会跳。[说明](branches/shared-code.md)、[接口](branches/stage-options-api.md) |
| openkara | [docs/ios-privacy-support](https://github.com/thedavidweng/openkara/tree/docs/ios-privacy-support) | 隐私政策补手机版，新增支持页，中英文 | 没构建，没看过页面。合并到主线会自动更新正式网站，要 Davy 同意 |

## 4. 设计

- [曲库、标签栏、平板三栏](design/navigation/README.md)（#2，已做完）
- [唱歌页和声音面板](design/singing/README.md)（#3）

`design-*.png` 是 Davy 的原图，`spec-*.png` 是要做成的样子。都是示意图，不是 App 截图。规格和原图不同的地方，规格里写了原因。

## 5. 已经定下的事

| 决定 | 原因 |
|---|---|
| 歌词当前这句放大，手机一行至少放下 8 个汉字，做成可选设置 | 站远一点也看得清；桌面版的样子不能变 |
| 只有当前句显示注音 | 避免一屏太满。换句时晃眼，就按唱歌页规格第 2 节的顺序往回退 |
| 左边那个键是“从头唱”，不是上一首，iPad 也一样 | 设计图的意思 |
| 还没做的功能不放按钮。投屏等 #7，队列页和麦克风混响以后再说 | 不让用户点到没用的东西 |
| “在线”和“房间”先放说明页，上架前要做完或者藏起来 | 上架时不能有没做完的页面 |
| 搜索提示不写“拼音” | 现在的搜索不认拼音 |
| 手机上不显示歌词的悬浮工具条，注音开关放进设置页 | 平时透明，但手指会误点 |
| 示例歌曲和带真实封面、歌词的截图不进仓库 | 版权 |
| 加载慢（[#992](https://github.com/thedavidweng/openkara/issues/992)）直接做边播边转换，不做四条音轨同时处理 | 同时处理不省内存 |
| 自动查歌词第一版保留 | 送审前要先看三个歌词网站的使用条款 |
| 本地网络权限先拿掉，做 #5 时再加回来 | 现在用不到 |
| 建议第一版先不在法国上架 | 那里要另交加密申报，由提交的人确认 |

可以考虑：App 里自带一首公版、自己录音的歌，第一次打开就能唱，审核员也有歌可试。还没决定。

## 6. App Store

- 每一栏怎么填、截图要求和送审步骤：[app-store.md](app-store.md)
- 商店文案：[store/](../../store/)
- 截图版式和出图脚本：[store/screenshots](../../store/screenshots/README.md)。现在里面是示意图，要换成实拍
- 签名、打包、上传：[docs/release.md](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md)，在 `chore/ios-release` 分支

密钥、证书和审核联系人的资料不要写进仓库。密钥放进 GitHub 的加密变量，做法在 release.md 里。

## 7. 要 Davy 定的事

1. 桌面版什么时候发新版本。
2. 给新团队的哪些人开苹果账号的权限。App 上架过一个版本以后才能转到别的账号，所以第一版要从现在这个账号上架。
3. 网站的隐私政策和支持页什么时候上线。支持页 https://openkara.blahaj.uk/support/ 现在是 404。上线那天要改隐私政策的更新日期。
4. 公开的联系邮箱。现在只能在 GitHub 留言。
5. 价格、版权写谁的名字、第一版的版本号。后台现在是 1.0，代码里是 0.0.1，送审前要改成一样。

## 8. 已知问题

- iPad 切到“在线”或“房间”时没有暂停按钮，等 #8、#5 开放这两页时补。
- 接上歌词放大后，歌词大小、对齐、样式和时间微调在手机和 iPad 上改不了，停在默认值。
- 主线上的歌单读取失败提示不会自己消失，还显示技术报错。`feat/singing-screen` 里已改，没验证。
- App 每次启动都会开一个投屏用的网络服务，手机版用不到，要在 openkara 里改（`internal/app/runtime.go`）。
- 测试时 App 有一次自己退回主屏幕，改之前的版本也出现过一次，没看到崩溃记录，原因不清楚。
- 有一次 48 kHz 的 m4a 被读成 16 kHz，音轨没加载上，只出现过一次，原因不明。
- One Last Kiss 的 3:32 和 3:50 两句注音看着不对，没有改。
- 服务条款只写了网站和桌面版，还没补手机版。

## 9. 没验证的

真机（声音、后台播放、锁屏）、安卓、读屏、减弱动态效果、染色图标。中英文以外的译文没请母语者看过。
