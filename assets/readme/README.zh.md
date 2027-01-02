<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>PostgreSQL 备份工具</h3>
  <p>Databasus 是一款免费、开源、可自托管的 PostgreSQL 备份工具。备份可以存放到各种存储（S3、Azure Blob Storage、FTP 等），进度通知可以发到 Slack、Discord、Telegram 等渠道。专注于低 RPO/RTO 的时间点恢复</p>
  
  <!-- Badges -->
   [![PostgreSQL](https://img.shields.io/badge/PostgreSQL-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
  [![MySQL](https://img.shields.io/badge/MySQL-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
  [![MariaDB](https://img.shields.io/badge/MariaDB-003545?logo=mariadb&logoColor=white)](https://mariadb.org/)
  [![MongoDB](https://img.shields.io/badge/MongoDB-47A248?logo=mongodb&logoColor=white)](https://www.mongodb.com/)
  [![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)](https://www.sqlite.org/)
  <br />
  [![Apache 2.0 License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](../../LICENSE)
  [![Docker Pulls](https://img.shields.io/docker/pulls/databasus/databasus?color=brightgreen)](https://hub.docker.com/r/databasus/databasus)
  [![Platform](https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-lightgrey)](https://github.com/databasus/databasus)
  [![Self Hosted](https://img.shields.io/badge/self--hosted-yes-brightgreen)](https://github.com/databasus/databasus)
  [![Open Source](https://img.shields.io/badge/open%20source-❤️-red)](https://github.com/databasus/databasus)
  <br />
  [![Discord](https://img.shields.io/badge/Discord-join%20us-5865F2?logo=discord&logoColor=white)](https://databasus.com/discord)
  [![Telegram](https://img.shields.io/badge/Telegram-join%20us-26A5E4?logo=telegram&logoColor=white)](https://t.me/databasus_community)

  <p>
    <a href="../../README.md">English</a> •
    <a href="README.ru.md">Русский</a> •
    <a href="README.es.md">Español</a> •
    <a href="README.pt.md">Português</a> •
    <b>中文</b> •
    <a href="README.fr.md">Français</a> •
    <a href="README.id.md">Bahasa Indonesia</a>
  </p>

  <p>
    <a href="#-功能特性">功能特性</a> •
    <a href="#-安装">安装</a> •
    <a href="#-使用">使用</a> •
    <a href="#-许可证">许可证</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/zh/" target="_blank"><strong>🌐 Databasus 官网</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">服务器端</th>
      <th align="center">桌面端</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#方式一使用-ai-智能体安装"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#方式二自动安装脚本"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#方式三简单的-docker-run"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#方式四docker-compose-部署"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#方式五kubernetes-配合-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/zh/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/zh/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ 功能特性

### 📦 **备份类型**

- **物理备份**：对整个数据库集群做文件级复制，基于 PostgreSQL 原生的增量备份机制（阅读更多）
  - **全量**：集群的完整、自包含副本
  - **增量**：只存储自上次全量备份以来的变化，备份因此又小又快
  - **WAL 流式复制**：持续捕获数据库的写入流，支持时间点恢复（PITR）。为灾难恢复而设计，数据丢失接近于零
  - **高可用性（HA）**：支持 Patroni 和 CloudNativePG（CNPG）集群切换主节点后的时间线变化，且不留缺口：WAL 和增量备份链在新时间线上继续
- **逻辑备份**：数据库引擎专用二进制格式的原生转储（已压缩，可用于并行恢复）

### 🔄 **定时备份**

- **灵活的计划**：每小时、每天、每周、每月或 cron
- **精确到时刻**：可以指定具体时间执行备份（比如流量低谷的凌晨 4 点）
- **智能压缩**：均衡压缩让备份体积缩小 4-8 倍，运行开销约 20%

### 🧪 **恢复验证** <a href="https://databasus.com/zh/restore-verification/">(文档)</a>

Databasus 会真正执行一次恢复，确认备份可用，而不只是检查文件还在磁盘上或者校验和对得上。

- **触发方式**：每次备份之后，或者按灵活的计划（每小时、每天、每周、每月或 cron）
- **真实恢复**：启动一个数据库容器，执行恢复，并把恢复后的体积与备份做核对
- **报告**：列出每张表及其行数
- **可选通知**：通过任意已配置的通知渠道发送报告，或只发送失败告警

### 🗑️ **保留策略**

- **按时间段**：备份保留固定时长（比如 7 天、3 个月、1 年）
- **按数量**：只保留固定数量的最新备份（比如最近 30 个）
- **GFS（祖父-父亲-儿子）**：分层保留，每小时、每天、每周、每月和每年的备份各自独立保留，用于精细的长期历史（企业常见需求）
- **大小限制**：为单个备份和总存储设置容量上限，控制存储占用

### 🗄️ **多种存储目标** <a href="https://databasus.com/zh/storages/">(查看支持列表)</a>

- **本地存储**：备份留在你的 VPS 或服务器上
- **云存储**：S3、Azure Blob Storage、NAS、FTP、SFTP、Cloudflare R2、Neon Object Storage 等
- **3-2-1-1-0 规则**：支持两种不同介质上的三份副本，其中一份在异地、一份不可篡改（需在存储服务商一侧开启 Object Lock），并通过恢复验证确保零错误
- **安全**：所有数据都在你的掌控之中
- **同时使用多个存储**：每个备份都会复制到该数据库的所有存储中。你不必依赖单一云服务商或单一区域，即使丢失一个存储，你的备份也不会丢失

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **通知** <a href="https://databasus.com/zh/notifiers/">(查看支持列表)</a>

- **多种渠道**：邮件、Telegram、Slack、Discord、Teams、Mattermost、webhook
- **实时更新**：成功和失败都会通知
- **团队协作**：非常适合 DevOps 的工作流

### 🔒 **企业级安全** <a href="https://databasus.com/zh/security/">(文档)</a>

- **AES-256-GCM 加密**：为备份文件提供企业级保护
- **零信任存储**：备份是加密的，落到攻击者手里也毫无用处，因此可以放心存在 S3 之类的共享存储中
- **密钥与凭据加密**：任何敏感数据都会加密，绝不外泄，日志和错误信息里也看不到
- **只读用户**：Databasus 默认使用只读用户来备份，不会保存任何能修改你数据的东西
- **双因素验证**：登录时可以要求输入邮件验证码或身份验证器应用（TOTP）生成的验证码

### 👥 **适合团队** <a href="https://databasus.com/zh/access-management/">(文档)</a>

- **工作空间**：按项目或团队把数据库、通知渠道和存储分组管理
- **访问管理**：用基于角色的权限控制谁能查看或管理哪些数据库
- **审计日志**：记录系统里的所有活动和用户所做的变更
- **用户角色**：在工作空间内分配 viewer、member、admin 或 owner 角色
- **OpenTelemetry 日志**：把应用日志和审计日志导出到外部系统（默认同时写入本地文件）

### 🎨 **好用的界面**

- **设计师打磨的 UI**：干净直观，细节到位
- **深色与浅色主题**：挑一个顺手的
- **移动端自适应**：随时随地在任何设备上查看备份
- **服务器版**：在 VPS 上运行 Databasus，即使电脑关机，备份也会按计划执行
- **桌面版**：直接在电脑上设置备份计划、管理备份，无需单独配置服务器
- **原生支持 AI**：AI 智能体可以通过内置的 MCP 服务器或 REST API 启动备份并查看备份状态

### 💾 **支持的数据库**

- **PostgreSQL**：12 到 16（逻辑），17 到 19（逻辑和物理）
- **MySQL**：5.7、8.0、8.4、9 和 26
- **MariaDB**：5.5、10、11、12 和 13
- **MongoDB**：4.2+、5、6、7、8 和 9
- **SQLite**：3
- **托管 PostgreSQL**：[Neon](https://databasus.com/zh/faq/neon/) 和 [Supabase](https://databasus.com/zh/faq/supabase/)
- **文件和文件夹**：数据库旁边还有需要备份的内容时使用，例如代码或配置

### 🐳 **自托管且安全**

- **基于 Docker**：部署和管理都很简单
- **隐私优先**：所有数据都留在你自己的基础设施上
- **开源**：Apache 2.0 许可证，每一行代码都可以查
- **内置 SSH**：可以通过 SSH 隧道连接到你的 Databasus

### 📦 安装 <a href="https://databasus.com/zh/installation/">(文档)</a>

在服务器上安装 Databasus 有五种方式：

- AI 智能体
- 自动安装脚本（推荐）
- 简单的 Docker run
- Docker Compose 部署
- Kubernetes 配合 Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 安装

### 方式一：使用 AI 智能体安装

把这段提示词发给 AI 智能体。它会请求通过 SSH 访问你的服务器。

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### 方式二：自动安装脚本

安装脚本会：

- ✅ 安装 Docker 和 Docker Compose（如果还没装）
- ✅ 部署 Databasus
- ✅ 配置系统重启后自动启动

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### 方式三：简单的 Docker run

运行 Databasus 最简单的办法：

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_同一个镜像也发布在 GitHub 的镜像仓库上，如果 Docker Hub 对你的拉取做了限流，可以改用 `ghcr.io/databasus/databasus:latest`。_

这一条命令会：

- ✅ 启动 Databasus
- ✅ 把所有数据存到 `./databasus-data` 目录
- ✅ 系统重启后自动拉起

### 方式四：Docker Compose 部署

创建一个 `docker-compose.yml` 文件，内容如下：

```yaml
services:
  databasus:
    container_name: databasus
    image: databasus/databasus:latest
    ports:
      - "4005:4005"
    volumes:
      - ./databasus-data:/databasus-data
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "databasus", "healthcheck"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 60s
```

然后运行：

```bash
docker compose up -d
```

### 方式五：Kubernetes 配合 Helm

在 Kubernetes 上部署时，直接从 OCI 仓库安装。

_在下面任意一条命令后加上 `--set image.repository=ghcr.io/databasus/databasus`，就会从 GHCR 而不是 Docker Hub 拉取镜像。_

**使用 ClusterIP + port-forward（开发/测试）：**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**使用 LoadBalancer（云环境）：**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**使用 Ingress（按域名访问）：**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

更多选项（NodePort、TLS、Gateway API 的 HTTPRoute）见 [Helm chart README](../../deploy/helm/README.md)。

---

## 🚀 使用

1. **创建第一个账户**：访问 `http://localhost:4005` 并注册。实例上创建的第一个账户就是它的管理员
2. **添加第一个要备份的数据库**：点击 "New Database"，跟着向导走完
3. **配置计划**：可选每小时、每天、每周、每月或 cron 周期
4. **填写数据库连接**：输入数据库的凭据和连接信息
5. **选择存储**：决定备份存到哪里（本地、S3、Azure Blob Storage 等）
6. **配置保留策略**：按时间段、数量或 GFS 控制备份保留多久
7. **添加通知**（可选）：配置邮件、Telegram、Slack、Mattermost 或 webhook 通知
8. **保存并启动**：Databasus 会校验配置，然后按计划开始备份

### 🔑 重置密码 <a href="https://databasus.com/zh/password/">(文档)</a>

如果需要重置密码，可以用内置的密码重置命令：

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

把 `owner@example.com` 换成要重置密码的那个账户的邮箱地址。

如果你不记得哪个地址是该实例的管理员，可以列出管理员账户：

```bash
docker exec -it databasus ./main --list-admins
```

输出会列出每个管理员账户的邮箱、显示名称、创建日期和活动状态，并标记实例所认可的管理员。不会输出任何密码或密码哈希。

如果不想在浏览器里注册，比如要用部署脚本开通账户，可以在控制台直接创建：

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` 取 `admin` 或 `member`，密码至少 8 个字符，`--name` 可选，用来设置显示名称。如果实例上还没有任何账户，第一个账户必须使用 `--role=admin`，它就是该实例的管理员。要更换密码，请使用 `--new-password`。

### 💾 给 Databasus 自身做备份

Databasus 的设计目标是：即使自身所在的服务器丢失或损坏，也能恢复。它可以给自己做备份，并帮助你妥善保管密钥：

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**Databasus 默认会备份自身。** 新实例开箱即受保护，你无需另外考虑如何备份 Databasus 本身。

- **保存位置：** 内部数据库的副本保存到与你的数据库备份相同的存储中。
- **为什么安全：** 副本用主密钥加密，因此可以放心地和其他备份存放在一起。
- **选择存储：** 如果不想备份到某些存储，可以在 **Databasus settings → Databasus backups** 中排除它们。如果想自己选择存储，请在那里关闭 **Back up to every storage**。

**单独保存主密钥。** Databasus 会在你第一次访问时请你下载它，它也保存在 `./databasus-data/secret.key` 中。没有它，Databasus 备份和你的数据库备份都无法解密。请像保管双重验证的恢复码一样保管它：放在安全的地方，不要放在 Databasus 服务器上。

与其用同一台服务器上的本地磁盘，不如选远程存储。

参见[如何备份和恢复 Databasus](https://databasus.com/zh/faq/#backup-databasus)。

---

## 🛡️ 安全与可靠性工程

详情请参阅[完整的安全与可靠性流程](https://databasus.com/zh/security/#security-and-reliability-engineering)。

每次发布前，Databasus 都会运行自动检查，以降低漏洞、数据泄露以及备份无法恢复的风险：

- **安全扫描**检查代码、依赖和容器镜像中的已知漏洞，并查找泄露的密钥等敏感信息。
- **恢复测试**针对每个受支持的数据库引擎和主要版本，在真实数据库容器中运行完整的备份与恢复流程。
- **发布条件**要求测试、构建和安全检查全部通过。发布分析中尚未处理的 CodeQL 严重漏洞会阻止发布。

除这些发布检查外，Databasus 还会定期接受渗透测试人员和 AI 安全工具的审计。如需报告漏洞，请按照 [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme) 私下联系；安全报告会优先处理。

已修复的漏洞会以安全公告的形式发布在[仓库的 Security 页面](https://github.com/databasus/databasus/security)，已分配 CVE 的会附上编号。已发布的安全公告说明这个产品可靠、有人持续维护，并且经受过真实使用的考验。那个页面上的每一条公告，都是在攻击者发现之前就已找到并修复的漏洞。从未经过审计的工具没有什么可公布的，但这并不代表它们没有需要修复的问题，只是还没有人去找。

### S3 Object Lock 要求

仅在存储桶已启用 Object Lock 且没有默认保护期时填写天数。Databasus 会验证每个版本从开始上传起是否受到不可撤销的 COMPLIANCE 保护。留空时使用存储桶规则，删除时才检查保护。更改规则前暂停上传和连接测试，等待写入完成。显式期限可能覆盖在检查和写入之间新增的规则。

请授予读取 Object Lock 配置、保护期和 Legal Hold 状态的权限，并允许设置保护期、列出、读取和删除版本。如果上传时没有指定最短保护期，即使 S3 拒绝或不支持查询这些策略，Databasus 仍可能从目录中移除备份。未检测到的锁定可能导致部分文件留在存储桶中，备份再也无法恢复。

如果指定了最短保护天数，而 Databasus 无法确认 S3 是否已保存对象，则本次写入失败，清理任务仍在队列中。如果天数留空，Databasus 在响应丢失后可以重试并成功完成上传。若响应丢失、文件被锁定或无法安全删除可替换文件，请在保护期结束后清除测试文件。

升级前，请核对文件和待删除任务的当前存储位置。无法还原以前的地址，可能会永久删除其他存储桶中的同名版本。 迁移时，对于没有历史地址记录的现有文件和待删除任务，系统会记录当前存储位置。

---

## 📝 许可证

本项目采用 Apache 2.0 许可证，详见 [LICENSE](../../LICENSE) 文件

## 💬 社区

欢迎加入我们的开发者、DBA 和 DevOps 工程师社区。欢迎在 Telegram [@databasus_community](https://t.me/databasus_community) 和 [Discord](https://databasus.com/discord) 与我们交流。

- [PostgreSQL 官方 Wiki 中的 Databasus](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [CNCF Landscape 中的 Databasus](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
