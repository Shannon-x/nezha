<div align="center">
  <br>
  <img width="360" style="max-width:80%" src=".github/brand.svg" title="哪吒监控 Nezha Monitoring">
  <br>
  <small><i>LOGO designed by <a href="https://xio.ng" target="_blank">熊大</a> .</i></small>
  <br><br>
<img alt="GitHub release (with filter)" src="https://img.shields.io/github/v/release/nezhahq/nezha?color=brightgreen&style=for-the-badge&logo=github&label=Dashboard">&nbsp;<img src="https://img.shields.io/github/v/release/nezhahq/agent?color=brightgreen&label=Agent&style=for-the-badge&logo=github">&nbsp;<img src="https://img.shields.io/github/actions/workflow/status/nezhahq/agent/agent.yml?label=Agent%20CI&logo=github&style=for-the-badge">&nbsp;<a href="https://hosted.weblate.org/engage/nezha/"><img src="https://img.shields.io/weblate/progress/nezha?color=brightgreen&label=Translated&style=for-the-badge&logo=weblate" alt="Translation status" /></a>
  <br>
  <br>
  <a href="https://trendshift.io/repositories/12344?utm_source=repository-badge&amp;utm_medium=badge&amp;utm_campaign=badge-repository-12344" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/repositories/12344" alt="nezhahq%2Fnezha | Trendshift" width="250" height="55"/></a>
  <br>
  <br>
  <p>:trollface: <b>Nezha Monitoring: Self-hostable, lightweight, servers and websites monitoring and O&M tool.</b></p>
  <p>Supports <b>monitoring</b> system status, HTTP (SSL certificate change, upcoming expiration, expired), TCP, Ping and supports <b>push alerts</b>, run scheduled tasks and <b>web terminal</b>.</p>
</div>

\>> Official Forum | 官方论坛: [有点意思](https://lajilao.com/c/nezha)<br>
\>> Telegram Channel: [哪吒监控（中文通知频道）](https://t.me/nezhanews)<br>

\>> [Use Cases | 我们的用户](https://www.google.com/search?q=%22%E5%93%AA%E5%90%92%E7%9B%91%E6%8E%A7+Nezha+Monitoring%22) (Google) <br>
<sub>\>> Telegram Group: [Nezha Monitoring Global (English Only)](https://t.me/nezhamonitoring_global), [哪吒监控（中文群组）](https://t.me/nezhamonitoring)</sub>

## Sponsors / 赞助商

> 🤝 Sponsorship slot available / 赞助位待认领

## User Guide

- [English](https://nezhahq.github.io/en_US/index.html)
- [中文文档](https://nezhahq.github.io/index.html)

## 数据库配置 | Database Configuration

哪吒监控支持多种数据库后端，包括 **SQLite**（默认）、**MySQL**、**PostgreSQL** 和 **SQL Server**。

### 配置优先级

**环境变量 > 配置文件 > 命令行参数**

### SQLite（默认）

无需配置，开箱即用：
```bash
./dashboard -db data/sqlite.db
```

### MySQL

**方式一：配置文件** (`data/config.yaml`)
```yaml
database:
  type: mysql
  host: localhost
  port: 3306
  username: nezha
  password: your_password
  dbname: nezha
```

**方式二：环境变量**（推荐用于 Docker/Kubernetes）
```bash
export NZ_DATABASE_TYPE=mysql
export NZ_DATABASE_HOST=localhost
export NZ_DATABASE_PORT=3306
export NZ_DATABASE_USERNAME=nezha
export NZ_DATABASE_PASSWORD=your_password
export NZ_DATABASE_DBNAME=nezha
```

### PostgreSQL

```yaml
database:
  type: postgres
  host: localhost
  port: 5432
  username: postgres
  password: your_password
  dbname: nezha
  sslmode: disable  # 可选: disable, require, verify-ca, verify-full
```

### SQL Server

```yaml
database:
  type: sqlserver
  host: localhost
  port: 1433
  username: sa
  password: your_password
  dbname: nezha
```

### 环境变量列表

| 环境变量 | 说明 | 示例 |
|---------|------|------|
| `NZ_DATABASE_TYPE` | 数据库类型 | `sqlite`, `mysql`, `postgres`, `sqlserver` |
| `NZ_DATABASE_HOST` | 数据库主机 | `localhost`, `db.example.com` |
| `NZ_DATABASE_PORT` | 数据库端口 | `3306`, `5432`, `1433` |
| `NZ_DATABASE_USERNAME` | 用户名 | `root`, `postgres`, `sa` |
| `NZ_DATABASE_PASSWORD` | 密码 | `your_password` |
| `NZ_DATABASE_DBNAME` | 数据库名 | `nezha` |
| `NZ_DATABASE_SSLMODE` | SSL 模式 (PostgreSQL) | `disable`, `require` |
| `NZ_DATABASE_PATH` | SQLite 文件路径 | `data/sqlite.db` |

### SQLite 空间与服务监控历史

管理员可在「设置 → 数据库」查看 SQLite 文件大小、可回收空间，并选择在线压缩或重启时压缩。默认的 SQL 指标存储继续使用 `tsdb.retention_days` 控制服务及主机指标的保留时间。

如果主库是 SQLite，并希望在面板中按天清理服务探测历史，可在 `config.yaml` 中选择上游的原生历史存储，然后重启面板：

```yaml
tsdb:
  type: sqlite
```

在此模式下，数据库页面支持预估清理量和手动清理。自动清理默认关闭，可设置保留 7 至 3650 天；用于可用率图表的 15 分钟汇总至少保留 30 天。切换存储只影响之后写入的数据，已有指标仍在原存储中。需要 CPU、内存等主机历史曲线的部署应使用 SQL 或 VictoriaMetrics 指标存储。

### 面板备份与恢复

使用文件型 SQLite 时，管理员可以在面板中创建加密备份，保存到兼容 S3 的存储并按需恢复。使用默认 SQL 指标存储时，监控历史随 SQLite 一起备份和恢复。使用 VictoriaMetrics 时，其数据目录需要单独备份。

单个备份默认上限为 1 GiB。可给面板进程设置 `NZ_BACKUP_MAX_SIZE_MB` 后重启，单位为 MiB，允许范围为 64 至 65536。例如 `NZ_BACKUP_MAX_SIZE_MB=4096` 将上限设为 4 GiB。

如果备份包含面板配置，恢复时会检查它指向的 SQLite 文件和 `security` 开关。两者都与本机配置一致时才会替换数据。

MySQL、PostgreSQL 和 SQL Server 部署请使用各自的数据库工具备份和恢复，并单独备份面板配置文件。

## 安全加固 | Security Hardening

agent 以 root / SYSTEM 运行。面板一旦失守（弱口令、泄露的 JWT 或 API Token、面板漏洞），攻击者就能通过面板控制所有被监控的服务器。本 fork 增加了以下防护：

### 面板侧高危能力锁

在 `config.yaml` 中关闭不需要的能力。这些开关只能通过配置文件或环境变量设置，网页和 API 无法修改，因此即使面板账号被盗也无法重新打开：

```yaml
security:
  disable_command_execute: true   # 批量 / 计划任务执行命令、MCP exec
  disable_terminal: true          # WebSSH 终端
  disable_file_manager: true      # 文件管理、MCP 文件读写与传输
  disable_agent_config: true      # 远程查看 / 修改 agent 配置
  disable_server_transfer: true   # 服务器迁移
  disable_agent_upgrade: false    # 远程强制升级 agent
  disable_nat: true               # 内网穿透
  disable_frontend_install: true  # 在线安装第三方前端（开启后只用内置前端，已装的第三方前端自动退回内置）
```

环境变量写法去掉键名中的下划线，例如 `NZ_SECURITY_DISABLECOMMANDEXECUTE=true`。

### agent 侧（最终防线）

即使面板被完全攻破，agent 自己的开关也无法被面板远程改回。建议每台服务器的 agent 配置：

```yaml
disable_command_execute: true   # 拒绝命令、终端、文件管理、远程改配置
disable_nat: true               # 拒绝内网穿透
disable_force_update: true      # 拒绝面板强制升级
tls: true                       # 与面板之间加密传输
```

### 其他

- 空数据库初始化时不再使用 `admin/admin`，改为随机密码并打印在启动日志中；也可以用环境变量 `NZ_ADMIN_PASSWORD` 指定。
- 每次启动都会进行安全自检：弱口令、过短的密钥、过宽的配置文件权限（自动收紧为 0600）。同时列出全部用户、API Token、计划任务和内网穿透，便于发现异常。
- 面板只通过 HTTPS（或 HTTPS 反向代理）访问，最好再加 IP 白名单或 Cloudflare Access 等前置认证；使用 OAuth2 时务必设置 `dashboard_host`。

## Contributing

### Translation

<a href="https://hosted.weblate.org/engage/nezha/">
<img src="https://hosted.weblate.org/widget/nezha/multi-blue.svg" alt="Translation status" />
</a>

Is Nezha not in your language, or the translation is incorrect or incomplete? Get involved in the translations on [Hosted Weblate](https://hosted.weblate.org/engage/nezha/).

## Screenshots

| 用户前台 [@hamster1963](https://github.com/hamster1963) | 管理后台 [@nezhahq](https://github.com/nezhahq) |
|---|---|
| ![user](.github/user-frontend.20241128.png)  | ![admin](.github/admin-frontend.20241220.jpg)  |
| [hamster1963/nezha-dash](https://github.com/hamster1963/nezha-dash)  | [nezhahq/admin-frontend](https://github.com/nezhahq/admin-frontend)  |

add your theme to [service/singleton/frontend-templates.yaml](service/singleton/frontend-templates.yaml) and pin its `dist.zip` with `script/update-frontend-template.sh <path> <version>`

## Contributors

<!--GAMFC_DELIMITER-->
<a href="https://github.com/naiba" title="naiba"><img src="https://avatars.githubusercontent.com/u/29243953?v=4" width="50;" alt="naiba"/></a>
<a href="https://github.com/uubulb" title="UUBulb"><img src="https://avatars.githubusercontent.com/u/35923940?v=4" width="50;" alt="UUBulb"/></a>
<a href="https://github.com/AkkiaS7" title="Akkia"><img src="https://avatars.githubusercontent.com/u/68485070?v=4" width="50;" alt="Akkia"/></a>
<a href="https://github.com/Erope" title="卖女孩的小火柴"><img src="https://avatars.githubusercontent.com/u/44471469?v=4" width="50;" alt="卖女孩的小火柴"/></a>
<a href="https://github.com/nap0o" title="nap0o"><img src="https://avatars.githubusercontent.com/u/144927971?v=4" width="50;" alt="nap0o"/></a>
<a href="https://github.com/dysf888" title="黑歌"><img src="https://avatars.githubusercontent.com/u/47450409?v=4" width="50;" alt="黑歌"/></a>
<a href="https://github.com/xykt" title="xykt"><img src="https://avatars.githubusercontent.com/u/152045469?v=4" width="50;" alt="xykt"/></a>
<a href="https://github.com/MikoyChinese" title="MikoyChinese"><img src="https://avatars.githubusercontent.com/u/22676744?v=4" width="50;" alt="MikoyChinese"/></a>
<a href="https://github.com/weblate" title="Weblate (bot)"><img src="https://avatars.githubusercontent.com/u/1607653?v=4" width="50;" alt="Weblate (bot)"/></a>
<a href="https://github.com/JackieSung4ev" title="JackieSung4ev"><img src="https://avatars.githubusercontent.com/u/24974735?v=4" width="50;" alt="JackieSung4ev"/></a>
<a href="https://github.com/77-QiQi" title="77-QiQi"><img src="https://avatars.githubusercontent.com/u/87052253?v=4" width="50;" alt="77-QiQi"/></a>
<a href="https://github.com/cantoblanco" title="Kris"><img src="https://avatars.githubusercontent.com/u/116849421?v=4" width="50;" alt="Kris"/></a>
<a href="https://github.com/lemoeo" title="Lemoe"><img src="https://avatars.githubusercontent.com/u/18618627?v=4" width="50;" alt="Lemoe"/></a>
<a href="https://github.com/CosmosZ-code" title="CosmosZ-code"><img src="https://avatars.githubusercontent.com/u/81398224?v=4" width="50;" alt="CosmosZ-code"/></a>
<a href="https://github.com/liuyanxi975" title="刘颜溪"><img src="https://avatars.githubusercontent.com/u/24417037?v=4" width="50;" alt="刘颜溪"/></a>
<a href="https://github.com/spiritLHLS" title="spiritlhl"><img src="https://avatars.githubusercontent.com/u/103393591?v=4" width="50;" alt="spiritlhl"/></a>
<a href="https://github.com/lvgj-stack" title="Ko no dio"><img src="https://avatars.githubusercontent.com/u/38449861?v=4" width="50;" alt="Ko no dio"/></a>
<a href="https://github.com/hhhkkk520" title="Kris"><img src="https://avatars.githubusercontent.com/u/52115472?v=4" width="50;" alt="Kris"/></a>
<a href="https://github.com/iilemon" title="Sean"><img src="https://avatars.githubusercontent.com/u/33201711?v=4" width="50;" alt="Sean"/></a>
<a href="https://github.com/Moraxyc" title="Moraxyc Xu"><img src="https://avatars.githubusercontent.com/u/69713071?v=4" width="50;" alt="Moraxyc Xu"/></a>
<a href="https://github.com/rootmelo92118" title="rootmelo92118"><img src="https://avatars.githubusercontent.com/u/32770959?v=4" width="50;" alt="rootmelo92118"/></a>
<a href="https://github.com/Mmx233" title="Mmx233"><img src="https://avatars.githubusercontent.com/u/36563672?v=4" width="50;" alt="Mmx233"/></a>
<a href="https://github.com/hamster1963" title="仓鼠"><img src="https://avatars.githubusercontent.com/u/71394853?v=4" width="50;" alt="仓鼠"/></a>
<a href="https://github.com/coreff" title="Core F"><img src="https://avatars.githubusercontent.com/u/38347122?v=4" width="50;" alt="Core F"/></a>
<a href="https://github.com/Creling" title="Creling"><img src="https://avatars.githubusercontent.com/u/43109504?v=4" width="50;" alt="Creling"/></a>
<a href="https://github.com/DarcJC" title="Darc Z."><img src="https://avatars.githubusercontent.com/u/53445798?v=4" width="50;" alt="Darc Z."/></a>
<a href="https://github.com/HsukqiLee" title="Hsukqi Lee"><img src="https://avatars.githubusercontent.com/u/79034142?v=4" width="50;" alt="Hsukqi Lee"/></a>
<a href="https://github.com/MemoryShadow" title="JSker9"><img src="https://avatars.githubusercontent.com/u/31596045?v=4" width="50;" alt="JSker9"/></a>
<a href="https://github.com/ch8o" title="windingFlame"><img src="https://avatars.githubusercontent.com/u/9103372?v=4" width="50;" alt="windingFlame"/></a>
<a href="https://github.com/fscarmen" title="fscarmen"><img src="https://avatars.githubusercontent.com/u/62703343?v=4" width="50;" alt="fscarmen"/></a>
<a href="https://github.com/lyj0309" title="lyj"><img src="https://avatars.githubusercontent.com/u/50474995?v=4" width="50;" alt="lyj"/></a>
<a href="https://github.com/zhucaidan" title="zhucaidan"><img src="https://avatars.githubusercontent.com/u/47970938?v=4" width="50;" alt="zhucaidan"/></a>
<a href="https://github.com/1ridic" title="1ridic"><img src="https://avatars.githubusercontent.com/u/88495501?v=4" width="50;" alt="1ridic"/></a>
<a href="https://github.com/yanhao98" title="严浩"><img src="https://avatars.githubusercontent.com/u/37316281?v=4" width="50;" alt="严浩"/></a>
<a href="https://github.com/NikoCat233" title="NikoCat233"><img src="https://avatars.githubusercontent.com/u/139348239?v=4" width="50;" alt="NikoCat233"/></a>
<a href="https://github.com/wellcoming" title="Wel Coming"><img src="https://avatars.githubusercontent.com/u/74850890?v=4" width="50;" alt="Wel Coming"/></a>
<a href="https://github.com/adminsama" title="adminsama"><img src="https://avatars.githubusercontent.com/u/60880076?v=4" width="50;" alt="adminsama"/></a>
<a href="https://github.com/acgpiano" title="Acgpiano"><img src="https://avatars.githubusercontent.com/u/15900800?v=4" width="50;" alt="Acgpiano"/></a>
<a href="https://github.com/eya46" title="eya46"><img src="https://avatars.githubusercontent.com/u/61458340?v=4" width="50;" alt="eya46"/></a>
<a href="https://github.com/guoyongchang" title="guoyongchang"><img src="https://avatars.githubusercontent.com/u/10484506?v=4" width="50;" alt="guoyongchang"/></a>
<a href="https://github.com/hiDandelion" title="霧島拓真"><img src="https://avatars.githubusercontent.com/u/77157418?v=4" width="50;" alt="霧島拓真"/></a>
<a href="https://github.com/honeok" title="honeok"><img src="https://avatars.githubusercontent.com/u/100125733?v=4" width="50;" alt="honeok"/></a>
<a href="https://github.com/yuanweize" title="IYUANWEIZE"><img src="https://avatars.githubusercontent.com/u/30067203?v=4" width="50;" alt="IYUANWEIZE"/></a>
<a href="https://github.com/igophper" title="igophper"><img src="https://avatars.githubusercontent.com/u/34326532?v=4" width="50;" alt="igophper"/></a>
<a href="https://github.com/lvyaoting" title="lvyaoting"><img src="https://avatars.githubusercontent.com/u/166296299?v=4" width="50;" alt="lvyaoting"/></a>
<a href="https://github.com/quanljh" title="quanljh"><img src="https://avatars.githubusercontent.com/u/38105306?v=4" width="50;" alt="quanljh"/></a>
<a href="https://github.com/unclezs" title="unclezs"><img src="https://avatars.githubusercontent.com/u/42318775?v=4" width="50;" alt="unclezs"/></a>
<a href="https://github.com/xvkong233" title="虚空"><img src="https://avatars.githubusercontent.com/u/88175491?v=4" width="50;" alt="虚空"/></a>
<a href="https://github.com/ysicing" title="缘生"><img src="https://avatars.githubusercontent.com/u/8605565?v=4" width="50;" alt="缘生"/></a>
<a href="https://github.com/arkylin" title="凌"><img src="https://avatars.githubusercontent.com/u/35104502?v=4" width="50;" alt="凌"/></a>
<a href="https://github.com/yumusb" title="榆木"><img src="https://avatars.githubusercontent.com/u/43062104?v=4" width="50;" alt="榆木"/></a>
<a href="https://github.com/colour93" title="93"><img src="https://avatars.githubusercontent.com/u/64313711?v=4" width="50;" alt="93"/></a>
<a href="https://github.com/wwng2333" title=":D"><img src="https://avatars.githubusercontent.com/u/17147265?v=4" width="50;" alt=":D"/></a>
<a href="https://github.com/Es-dese" title="Esdese"><img src="https://avatars.githubusercontent.com/u/71542548?v=4" width="50;" alt="Esdese"/></a>
<a href="https://github.com/GreenTeodoro839" title="GreenTeodoro839"><img src="https://avatars.githubusercontent.com/u/77104800?v=4" width="50;" alt="GreenTeodoro839"/></a>
<a href="https://github.com/techotaku" title="Ian Li"><img src="https://avatars.githubusercontent.com/u/1948179?v=4" width="50;" alt="Ian Li"/></a>
<a href="https://github.com/KorenKrita" title="KorenKrita"><img src="https://avatars.githubusercontent.com/u/22239339?v=4" width="50;" alt="KorenKrita"/></a>
<a href="https://github.com/funnyzak" title="Leon"><img src="https://avatars.githubusercontent.com/u/2562087?v=4" width="50;" alt="Leon"/></a>
<a href="https://github.com/MartijnLindeman" title="Martijn Lindeman"><img src="https://avatars.githubusercontent.com/u/78365708?v=4" width="50;" alt="Martijn Lindeman"/></a>
<a href="https://github.com/silver-ymz" title="Mingzhuo Yin"><img src="https://avatars.githubusercontent.com/u/78400701?v=4" width="50;" alt="Mingzhuo Yin"/></a>
<a href="https://github.com/dreamingsleeping" title="Nanjing Hopefun Network Technology Co. Ltd."><img src="https://avatars.githubusercontent.com/u/13828658?v=4" width="50;" alt="Nanjing Hopefun Network Technology Co. Ltd."/></a>
<a href="https://github.com/Septrum101" title="Spetrum"><img src="https://avatars.githubusercontent.com/u/11692994?v=4" width="50;" alt="Spetrum"/></a>
<a href="https://github.com/IamTaoChen" title="Tao Chen"><img src="https://avatars.githubusercontent.com/u/42793494?v=4" width="50;" alt="Tao Chen"/></a>
<a href="https://github.com/nickfox-taterli" title="Tater Li"><img src="https://avatars.githubusercontent.com/u/19658596?v=4" width="50;" alt="Tater Li"/></a>
<a href="https://github.com/TomyJan" title="TomyJan"><img src="https://avatars.githubusercontent.com/u/67973160?v=4" width="50;" alt="TomyJan"/></a>
<a href="https://github.com/hmsjy2017" title="Tony"><img src="https://avatars.githubusercontent.com/u/42692274?v=4" width="50;" alt="Tony"/></a>
<a href="https://github.com/Zuoqiu-Yingyi" title="Yingyi / 颖逸"><img src="https://avatars.githubusercontent.com/u/49649786?v=4" width="50;" alt="Yingyi / 颖逸"/></a>
<a href="https://github.com/ace-consultoria" title="ace-consultoria"><img src="https://avatars.githubusercontent.com/u/263983342?v=4" width="50;" alt="ace-consultoria"/></a>
<a href="https://github.com/zhdsmy" title="zhdsmy"><img src="https://avatars.githubusercontent.com/u/8348149?v=4" width="50;" alt="zhdsmy"/></a>
<a href="https://github.com/milkman-wang" title="milkman"><img src="https://avatars.githubusercontent.com/u/109866905?v=4" width="50;" alt="milkman"/></a>
<a href="https://github.com/lanqing431" title="lanqing431"><img src="https://avatars.githubusercontent.com/u/359744414?v=4" width="50;" alt="lanqing431"/></a>
<a href="https://github.com/Sam5440" title="Sam5440"><img src="https://avatars.githubusercontent.com/u/47051833?v=4" width="50;" alt="Sam5440"/></a>
<a href="https://github.com/ryrenz" title="Ryrenz"><img src="https://avatars.githubusercontent.com/u/163799701?v=4" width="50;" alt="Ryrenz"/></a>
<a href="https://github.com/Mubelotix" title="Mubelotix"><img src="https://avatars.githubusercontent.com/u/42696684?v=4" width="50;" alt="Mubelotix"/></a>
<a href="https://github.com/Manoj7ar" title="Manoj Kumar"><img src="https://avatars.githubusercontent.com/u/86283161?v=4" width="50;" alt="Manoj Kumar"/></a>
<a href="https://github.com/railzen" title="Chra"><img src="https://avatars.githubusercontent.com/u/48409318?v=4" width="50;" alt="Chra"/></a>
<a href="https://github.com/Beehtrix" title="Beehtrix"><img src="https://avatars.githubusercontent.com/u/26940511?v=4" width="50;" alt="Beehtrix"/></a>

<!--GAMFC_DELIMITER_END-->

## Special Thanks
- [IPInfo](https://ipinfo.io/) for providing an accurate GeoIP Database.

## Star History

[![Star History Chart](https://star-history.dera.page/svg?repos=nezhahq/nezha&type=Timeline)](https://star-history.dera.page/#nezhahq/nezha&Timeline)
