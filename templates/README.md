# 模板清单与项目创建

两套源码放在本仓库同级的独立 Git 仓库，harness 只保存清单、固定提交与可选创建入口。GitHub 仓库为 chentianxiong123/pi-loop-template-gin 与 chentianxiong123/pi-loop-template-wails，均为私有仓库，需要对应访问权限。

模板是已验证的参考实现。目标项目也可以由 agent 直接调用上游工具初始化；不要求使用自建 CLI 或模板脚本。

| ID | 本机源码仓库 | 技术栈 |
|---|---|---|
| gin | ../pi-loop-template-gin | React / Gin / GORM / SQLite |
| wails | ../pi-loop-template-wails | React / Wails 3 / GORM / SQLite |

```sh
# 首次准备同级模板源码；在 harness 的父目录执行
gh repo clone chentianxiong123/pi-loop-template-gin
gh repo clone chentianxiong123/pi-loop-template-wails
cd pi-loop-harness
python3 scripts/templates.py list
python3 scripts/templates.py create gin /path/to/my-web-project
python3 scripts/templates.py create wails /path/to/my-desktop-project
python3 scripts/templates.py run /path/to/my-web-project install
python3 scripts/templates.py run /path/to/my-web-project check
```

create 使用 catalog.json 固定的提交创建独立 Git 仓库，保留模板历史并移除模板 origin，避免把业务代码推回模板。已有目标目录会拒绝覆盖。未提交的本地文件、数据库和依赖目录不会被带入。

run 读取目标项目 project.json 的命令数组，在项目目录执行并保留退出码，支持 install、dev、check、test、build、smoke。具体实现由模板维护。

清单的 source 仍引用同级本机仓库，repository 字段记录 GitHub 来源。迁移到另一台机器时先用 gh 准备模板仓库及所列提交；创建脚本尚未实现自动下载、缓存或升级。原 framework/ 保留旧示例与现有 framework/.pi/ 流程，旧流程的硬编码仍需后续迁移。
