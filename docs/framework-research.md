# 应用模板选型研究：若依 × SpringBoot → Go

> 历史选型研究。当前已定方案见[2026-12-03 开发决策](2026-12-03-pi-loop-harness-开发理念与模板选型.md)：Gin / Wails 3 两套模板，默认 GORM + SQLite。下文 `net/http`、默认不用 ORM 及若依模块映射保留为旧方案背景，不作为新模板要求。

> 目的：为 `framework/` 搭建 Go 应用项目骨架（类比 SpringBoot / 若依）做选型研究。
> 注意：`framework/` 是被平台监管的**应用模板**，不是平台本身。平台核心在 `.pi/`（TypeScript）。
> 研究方式：SpringBoot 核心机制 + 若依结构拆解 + Go 生态对照。
> 研究日期：2026-08-27

---

## 一、SpringBoot 核心机制（要复刻的能力）

### 1.1 自动配置（Auto-Configuration）——最大的魔法

**本质**：基于条件注解的动态 JavaConfig 配置类集合，启动时扫描、条件匹配后批量注册 Bean。

**执行链路**：
```
@SpringBootApplication
  └─ @EnableAutoConfiguration
       └─ @Import(AutoConfigurationImportSelector)
            ├─ 读 META-INF/spring/org.springframework.boot.autoconfigure.AutoConfiguration.imports
            ├─ 去重
            ├─ 应用 exclude 排除
            ├─ @Conditional 条件过滤（只有满足的保留）
            └─ 注册最终 Bean
```

**关键条件注解**（决定"按需加载"）：

| 注解 | 作用 |
|------|------|
| `@ConditionalOnClass` | classpath 有指定类才生效（依赖存在才装配）|
| `@ConditionalOnMissingBean` | 用户没自定义才提供默认 Bean（**用户优先**）|
| `@ConditionalOnProperty` | 配置项开关控制 |
| `@ConditionalOnWebApplication` | Web 环境才生效 |

### 1.2 Starter 模式——场景化接入入口

> Starter 不是"把几个依赖放一起"，而是**场景化入口 + 自动装配 + 配置绑定 + 默认 Bean + 用户覆盖 + 监控**。

业界推荐拆分三层：
```
hospital-client-sdk          真正客户端能力（HTTP/签名/重试），不依赖 Boot
hospital-spring-boot-autoconfigure  自动配置类 + 属性绑定 + 条件装配 + 健康检查
hospital-spring-boot-starter 依赖聚合入口（几乎不写代码）
```

### 1.3 配置体系
`application.yml` 分层 + `@ConfigurationProperties` 类型安全绑定 + profile（多环境）。

### 1.4 常用内置 Starter 模块

| Starter | 解决什么 |
|---------|---------|
| spring-boot-starter-web | Web 应用（内嵌 Tomcat + MVC）|
| spring-boot-starter-security | 认证授权 |
| spring-boot-starter-data-jpa | 数据访问 |
| spring-boot-starter-actuator | 监控端点（健康/指标/条件诊断）|
| spring-boot-starter-validation | 参数校验 |
| spring-boot-starter-cache | 缓存抽象 |
| spring-boot-starter-quartz | 定时任务 |

### 1.5 工程化配套
- 统一异常处理 `@RestControllerAdvice` + `GlobalExceptionHandler`
- 监控：Actuator（`/actuator/conditions` 直接查自动配置诊断）
- 启动流程：`SpringApplication.run` → 上下文 → 自动装配 → 就绪

---

## 二、若依（RuoYi）——"开箱即用的管理系统"

### 2.1 模块化结构

```
ruoyi-admin      启动模块（主程序）
ruoyi-common     公共模块（工具类、通用组件）
ruoyi-framework  框架模块（核心配置、权限控制）
ruoyi-system     系统模块（用户/角色/菜单/部门）
ruoyi-generator  代码生成模块
ruoyi-quartz     定时任务模块
```

### 2.2 内置功能清单（18 项）
用户/部门/岗位/菜单/角色/字典/参数管理、操作日志、登录日志、在线用户、定时任务、**代码生成**、系统接口(Swagger)、服务监控、缓存监控、在线构建器、连接池监视。

### 2.3 RBAC 权限模型（5 张核心表）
```
sys_user ── sys_user_role ── sys_role ── sys_role_menu ── sys_menu
用户          用户角色        角色        角色菜单         菜单(按钮/权限标识)
```
流程：登录生成 JWT → 请求带 token → 注解级权限校验（`@PreAuthorize`）。

### 2.4 代码生成器（核心价值）
1. 读取数据库表元数据（字段/类型/注释）
2. Velocity 模板引擎渲染
3. 输出全套代码：Entity / Mapper / Service / Controller / 前端页面 / SQL 脚本

模板类型：单表 CRUD / 树形结构 / 主子表。
配置：`generator.yml`（作者、包名、去表前缀）+ 模板目录 `resources/vm/`。

### 2.5 技术栈
Spring Boot + MyBatis(-Plus) + Spring Security/Shiro + JWT + MySQL + Redis + Quartz + Swagger。

---

## 二.5、源码实读（2026-08-27 克隆 yangzongzhuan/RuoYi 到 /mnt/shared/ruoyi）

> 上面第二、四、五节为初版二手资料整理，本节为**直接读源码**后的校正版，以本节为准。

### 2.5.1 模块与依赖关系（pom.xml 实读）

```
根 pom (packaging=pom)
├─ ruoyi-admin      启动模块（RuoYiApplication + web/controller 全放这）
├─ ruoyi-framework  框架层（shiro/拦截器/切面/数据源/配置）
├─ ruoyi-system     系统业务（domain/mapper/service → 用户/角色/菜单/部门）
├─ ruoyi-quartz     定时任务
├─ ruoyi-generator  代码生成器
└─ ruoyi-common     公共组件（annotation/config/core.domain/constant/enums/
                    exception/json/utils/xss）
```
层级：admin → 依赖 framework / system / quartz / generator；system 用 common；generator 的 `GenConstants` 竟放在 **ruoyi-common** 里——controller/service/mapper 是 standard java 分层。

### 2.5.2 生成器模块解剖（13 个 Java 类 + 15 个模板）

```
domain/GenTable.java / GenTableColumn.java     元数据结构
util/VelocityInitializer.java                   Velocity 引擎初始化
util/GenUtils.java                              元数据→类型/控件推断（核心逻辑）
util/VelocityUtils.java                         prepareContext / getTemplateList / getFileName
mapper/GenTableMapper.xml                       SQL：查表/查列（DBA→生成器）
service/IGenTableService.java                   生成主流程（syncTable→saveTable→代码生成）
controller/GenController.java                   UI 入口
resources/vm/java/*.vm                           6 个 java 模板
resources/vm/html/*.vm                          6 个 html 模板
resources/vm/sql/sql.vm + vm/xml/mapper.xml.vm   菜单/权限 SQL + mapper XML
```

### 2.5.3 生成器方法论：**命名约定推断行为**（GenUtils.initColumnField 实读）

按**列名后缀**自动推断字段行为：
```
*name        → 查询用 LIKE
*status      → html_type=radio（单选框）
*type / *sex → html_type=select（下拉框）
*file        → html_type=upload（上传）
*content     → html_type=summernote（富文本）
varchar>=500 / text → textarea
datetime            → DATE 类型 + datetime 控件
数字 len<=10 → Integer / len>10 → Long / 浮点 → BigDecimal（精确保留精度策略）
```
模板三选一（`tpl_category`）：`crud` / `tree` / `sub`（主子表），决定渲染哪些 vm。

### 2.5.4 生成文件名映射（getFileName 实读）

java 包路径 = packageName → serializer 为目录；生成类名命名规范：
```
domain/{}ClassName.java        mapper/{}ClassNameMapper.java
service/I{}ClassNameService.java       service/impl/{}ClassNameServiceImpl.java
controller/{}ClassNameController.java  resources/mapper/{module}/{ClassName}Mapper.xml
templates/{module}/{business}/{business}.html  (列表/树) + add/edit/view/tree.html
```
权限前缀 = `{moduleName}:{businessName}` → 每种操作再细分 `:list/:add/:edit/:remove/:export/:view`。

### 2.5.5 权限模型（SQL 实录：21 张表）

```
核心5表：sys_user、sys_role、sys_menu、sys_user_role、sys_role_menu
扩展：sys_dept、sys_post、sys_user_post、sys_role_dept、
      sys_dict_type/data、sys_config、sys_notice(+read)、sys_oper_log、
      sys_logininfor、sys_user_online、sys_job/log
生成器自持2表：gen_table、gen_table_column
```
`sys_user` 特色列：**del_flag 软删除**、**salt 字段**（密码=MD5(password+salt)）、status、login_ip/date。
`sys_menu` 即权限标识载体：permission 列 = `{module}:{business}:{action}`。
`sys_user_online` 用 sessionId 主键 + 序列化 session_data（**会话可重启恢复**——这对我们的 watchdog 有启示）。

### 2.5.6 分层模式（ISysUserService 实读）

Service 命名清一色命令式：`selectXxxList / selectXxxById / insertXxx / updateXxx / deleteXxxByIds / checkXxxUnique / importXxx / exportXxx`。
Controller extends BaseController，继承 `startPage/getDataTable/toAjax` 等命令式方法（非注解 AOP，直接继承）。

### 2.5.7 启动类

`RuoYiApplication` 本体极小，全部装配靠 Spring Boot 自动配置 + 子模块目录扫描。

---

## 三、Go 生态对照（先例）

| 框架 | 技术栈 | 核心能力 | 成熟度 |
|------|--------|---------|--------|
| **go-admin** (go-admin-team) | Gin + Vue3/React + GORM + Casbin + JWT | RBAC、代码生成、表单构建、定时任务 | 高，活跃，文档全 |
| **gin-vue-admin** (flipped-aurora) | Gin + Vue3 + Element + GORM + Casbin | AutoCode 1 分钟 CRUD、AI 辅助(MCP/skills)、动态路由 | 高，活跃 |
| **GoAdmin** (GoAdminGroup) | Gin + bootstrap-table | adm 全程管理（菜单 UI → 代码），类 laravel-admin | 中 |
| **sponge** | Gin + gRPC | 代码生成、一键生成 CRUD | 中 |
| **ruoyi-go 系**（gitee 多个移植版） | Gin + Vue | 若依功能 Go 化（结构大体完整，质量参差）| 中低 |

**共同模式**：Gin + GORM + Casbin + JWT + 代码生成器，这已是 Go 后台框架的事实标准组合。

---

## 四、映射到当前应用模板（设计启示）

### 4.1 当前默认栈

| 维度 | 当前选择 | 说明 |
|------|------|------|
| 前端 | **React + TypeScript + Vite** | React 做 UI 与交互；Vite 提供开发服务器和生产构建 |
| 后端 | **Go + 标准库 `net/http`** | 同源 JSON API；默认不引入大型 Web 框架 |
| 数据库 | **SQLite** | 每个并行 worktree/开发容器使用独立文件 |
| SQL | `database/sql` + 参数化 SQL | 不默认引入 ORM；需要时按真实需求选工具 |
| 静态资源 | Vite 构建后由 Go `embed` 提供 | 单 Go 服务入口；React 是构建期工具，不是服务器运行时 |
| 开发隔离 | Git worktree + Docker | Docker 隔离并行开发依赖和环境，不决定生产拓扑 |

### 4.2 可借鉴的能力（不是预装模块清单）

1. **模块化思路**：参考 admin / common / system / generator 等边界，但先按真实领域拆分，不预建空模块。
2. **显式组装**：Go 使用清晰的 main 与路由组装；不为“自动配置”而加入隐式注册。
3. **权限能力**：只有产品需求出现后，再设计用户、角色、菜单/API 权限模型。
4. **元数据与生成器**：可研究 SQLite `PRAGMA table_info`，但不默认生成 CRUD 或固定 UI。
5. **日志与诊断**：优先标准库 `slog`、健康端点和可观察错误；按需补配置库。

### 4.3 设计边界

- **Loop 引擎入驻**：项目框架服务于 AI 开发流程，不意味着预装业务后台。
- **Spec 驱动**：Spec 是需求与验收依据，不把所有项目约束成固定业务模块。
- **保持默认轻量**：不默认装 RBAC、JWT、ORM、UI 组件库、代码生成器或多套前端框架。
- **可按项目演进**：当并发写入、多个服务实例或团队运维要求确实出现时，才评估 PostgreSQL 等替代方案。

### 4.4 技术栈定版

```text
前端   ：React + TypeScript + Vite
后端   ：Go + net/http + encoding/json
存储   ：SQLite + database/sql + modernc.org/sqlite
接口   ：同源 /api/* JSON API
依赖   ：按需求加入；默认不用 ORM 和 UI 组件框架
构建   ：pnpm 负责 React 构建，Makefile 串接前后端构建与 Go 测试
开发隔离：每个并行 worktree/容器使用独立依赖、端口和 SQLite 文件
```

> 早期方案已由当前 React + Go + SQLite 默认模板取代；唯一技术权威是 `framework/RULES.md`。

---

## 五、结论

- **可择需借鉴**：模块边界、RBAC、元数据生成、日志诊断等成熟实践；只有具体产品需求出现时才引入，不预设成模板必选项。
- **当前模板取舍**：保留显式工程结构和 SQLite 基础，避免复制若依的整套固定后台模块与代码生成器。- **保留的研究启示**：模块边界、元数据检视、权限与生成器都是可按真实需求评估的能力，不代表要作为模板预装模块。

---

## 六、从源码萃取的设计清单（供搭骨架用）

| # | 若依做法 | Go 骨架对应 |
|---|---------|------------|
| 1 | 6 模块 Maven 分层 | internal/{admin,common,framework,system,generator,loop} |
| 2 | GenConstants 放 common | 常量/元数据定义放 internal/common |
| 3 | GenTable/GenTableColumn | internal/generator/domain（元数据表） |
| 4 | PRAGMA 元数据 | SQLite `PRAGMA table_info()` + 人工建 gen_table 配置 |
| 5 | GenUtils 列名推断 | internal/generator/tools/column-rules.go |
| 6 | Velocity vm 模板 | internal/generator/templates/*.tmpl（text/template）|
| 7 | ShipShape controller/service/impl | standard 分层，命名对齐命令式 |
| 8 | sys_user 含 salt+del_flag | SQLite 建表照搬 |
| 9 | sys_user_online session 恢复 | watchdog 的会话持久化参考 |
| 10 | 权限前缀 module:business:action | 自研轻 RBAC，过滤中间件
