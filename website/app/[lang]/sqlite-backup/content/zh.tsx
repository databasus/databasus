import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "SQLite 备份",
  description:
    "免费开源的 SQLite 定时备份工具，直接在你的服务器上备份。服务器上无需安装任何东西：应用持续运行时也能得到一致的副本，存放到 S3、Azure Blob Storage 或本地。通过 Slack、Discord、Telegram 接收通知。AES-256 加密。",
  keywords:
    "SQLite 备份、SQLite 备份工具、通过 SSH 备份 SQLite、SQLite 定时备份、SQLite 备份自动化、SQLite S3 备份、SQLite 云备份、SQLite WAL 备份、SQLite 备份加密、SQLite 数据库文件备份、Vaultwarden 备份、Uptime Kuma 备份、n8n 备份、自托管应用备份",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("zh", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("zh", "sqlite-backup"),
    title: "SQLite 备份",
    description:
      "免费开源的 SQLite 定时备份工具，直接在你的服务器上备份。提供一致的副本、云存储、通知和加密，服务器上无需安装任何东西。",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Databasus 控制台界面，展示 SQLite 备份管理",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.zh,
  },
  twitter: {
    card: "summary_large_image",
    title: "SQLite 备份",
    description:
      "免费开源的 SQLite 定时备份工具，直接在你的服务器上备份。提供一致的副本、云存储、通知和加密，服务器上无需安装任何东西。",
    images: ["https://databasus.com/images/index/dashboard.png"],
  },
  applicationName: "Databasus",
  appleWebApp: {
    title: "Databasus",
    capable: true,
  },
  icons: {
    icon: [
      { url: "/favicon.ico", type: "image/x-icon" },
      { url: "/favicon.svg", type: "image/svg+xml" },
    ],
    apple: "/favicon.svg",
    shortcut: "/favicon.ico",
  },
};

export default function SqliteBackupPage() {
  return (
    <div className="overflow-x-hidden">
      {/* JSON-LD Structured Data */}
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "SoftwareApplication",
            name: "Databasus",
            description:
              "免费开源的 SQLite 定时备份工具，直接在你的服务器上备份。提供一致的副本、云存储、通知和加密，服务器上无需安装任何东西。",
            url: getLocalizedUrl("zh", "sqlite-backup"),
            image: "https://databasus.com/images/index/dashboard.png",
            logo: "https://databasus.com/logo.svg",
            publisher: {
              "@type": "Organization",
              name: "Databasus",
              logo: {
                "@type": "ImageObject",
                url: "https://databasus.com/logo.svg",
              },
            },
            featureList: [
              "直接在服务器上定时备份 SQLite",
              "数据库服务器上无需安装任何东西",
              "应用持续运行时生成一致的副本",
              "支持 WAL 模式和回滚日志模式的 SQLite 数据库",
              "多种存储目标（S3、Azure Blob Storage、FTP、SFTP、NAS 等）",
              "实时通知（Slack、Telegram、Discord、Webhook、邮件等）",
              "SQLite 数据库可用性监控",
              "通过 Docker 自托管",
              "开源且免费",
              "在数据库服务器上进行 zstd 压缩",
              "备份文件 AES-256-GCM 加密",
              "一键下载可直接使用的 .db 文件",
            ],
            screenshot: "https://databasus.com/images/index/dashboard.png",
            softwareVersion: "latest",
          }),
        }}
      />
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "FAQPage",
            mainEntity: [
              {
                "@type": "Question",
                name: "Databasus 是什么？它如何备份 SQLite 数据库？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus 是一款采用 Apache 2.0 许可证的自托管备份工具。它连接到存放 SQLite 数据库的服务器，生成数据库文件的一致副本，并存放到你选择的存储中。定时调度、压缩、AES-256-GCM 加密、通知和保留策略开箱即用，你不再需要 cron 任务和 Shell 脚本。",
                },
              },
              {
                "@type": "Question",
                name: "服务器上需要安装什么吗？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "不需要。Databasus 只需要能远程访问服务器。每次备份时，它会带上一个自己的小型读取程序，复制完成后读取程序会自行删除。服务器上不需要 sqlite3、代理程序或任何其他软件包。",
                },
              },
              {
                "@type": "Question",
                name: "应用运行时可以进行备份吗？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "可以。Databasus 在一个读事务中读取数据库页面，因此即使应用仍在写入，备份也是数据库在某一时刻的一致快照。备份期间，WAL 模式的数据库对应用始终完全可用。",
                },
              },
              {
                "@type": "Question",
                name: "如何从备份恢复数据库？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "一键下载备份即可。Databasus 会解密并解压，你得到的是一个可直接使用的 .db 文件，任何 SQLite 工具都能直接打开。恢复时，先停止应用，用这个文件替换原来的数据库，再启动应用。",
                },
              },
              {
                "@type": "Question",
                name: "支持哪些服务器？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "任何可以远程访问的 Linux 服务器，x86-64 或 ARM64 均可：VPS、独立服务器、家用服务器或树莓派。Databasus 会根据服务器架构自动选择合适的读取程序。",
                },
              },
              {
                "@type": "Question",
                name: "凭据和备份如何得到保护？",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus 采用多层安全机制：（1）服务器密码、私钥和密码短语在存储前使用 AES-256-GCM 加密，API 从不返回它们；（2）每个备份文件使用由主密钥、备份 ID 和随机盐派生的唯一密钥加密；（3）Databasus 只读取数据库文件，从不修改它。",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        lang="zh"
        sectionLinks={[
          { href: "#features", label: "功能" },
        ]}
      />

      <main>
        {/* HERO SECTION */}
        <section className="relative overflow-hidden pt-[60px] md:pt-[68px]">
          <div className="relative mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px] px-4 md:px-6 lg:px-0 pt-12 md:pt-[100px] pb-12 md:pb-[100px]">
            {/* Background ellipse */}
            <div className="relative">
              <div className="absolute left-1/2 -translate-x-1/2 -translate-y-1/4 w-[400px] h-[400px] md:w-[900px] md:h-[900px] bg-[#155dfc]/4 top-0 rounded-full blur-3xl -z-10" />
            </div>

            {/* Content */}
            <div className="text-center mb-8 md:mb-16">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">Databasus</span>
              </div>

              <h1 className="text-2xl sm:text-4xl sm:max-w-[400px] md:text-4xl leading-tight font-bold mb-4 md:mb-6 mx-auto md:max-w-[500px]">
                SQLite 备份工具
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus 是一款免费、开源、可自托管的 SQLite 数据库备份工具，直接在数据库所在的位置备份。服务器上无需安装任何东西：应用持续运行时也能得到一致的副本，存放到 S3、Azure Blob Storage 或本地，任何一份备份都能以可直接使用的 .db 文件下载
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  通过 Docker 自托管
                </a>

                <a
                  href="https://github.com/databasus/databasus"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 rounded-lg font-medium border border-[#ffffff20] bg-[#0C0E13] hover:opacity-70 transition-opacity order-4 sm:order-4"
                >
                  <svg
                    aria-hidden={true}
                    width="24"
                    height="24"
                    viewBox="0 0 20 20"
                    fill="none"
                    xmlns="http://www.w3.org/2000/svg"
                  >
                    <g clipPath="url(#clip0_1_2459)">
                      <path
                        fillRule="evenodd"
                        clipRule="evenodd"
                        d="M9.9702 0C4.45694 0 0 4.4898 0 10.0443C0 14.4843 2.85571 18.2427 6.81735 19.5729C7.31265 19.6729 7.49408 19.3567 7.49408 19.0908C7.49408 18.858 7.47775 18.0598 7.47775 17.2282C4.70429 17.8269 4.12673 16.0308 4.12673 16.0308C3.68102 14.8667 3.02061 14.5676 3.02061 14.5676C2.11286 13.9522 3.08673 13.9522 3.08673 13.9522C4.09367 14.0188 4.62204 14.9833 4.62204 14.9833C5.51327 16.5131 6.94939 16.0808 7.52714 15.8147C7.60959 15.1661 7.87388 14.7171 8.15449 14.4678C5.94245 14.2349 3.6151 13.3702 3.6151 9.51204C3.6151 8.41449 4.01102 7.51653 4.63837 6.81816C4.53939 6.56878 4.19265 5.53755 4.73755 4.15735C4.73755 4.15735 5.57939 3.89122 7.47755 5.18837C8.29022 4.9685 9.12832 4.85666 9.9702 4.85571C10.812 4.85571 11.6702 4.97225 12.4627 5.18837C14.361 3.89122 15.2029 4.15735 15.2029 4.15735C15.7478 5.53755 15.4008 6.56878 15.3018 6.81816C15.9457 7.51653 16.3253 8.41449 16.3253 9.51204C16.3253 13.3702 13.998 14.2182 11.7694 14.4678C12.1327 14.7837 12.4461 15.3822 12.4461 16.3302C12.4461 17.6771 12.4298 18.7582 12.4298 19.0906C12.4298 19.3567 12.6114 19.6729 13.1065 19.5731C17.0682 18.2424 19.9239 14.4843 19.9239 10.0443C19.9402 4.4898 15.4669 0 9.9702 0Z"
                        fill="white"
                      />
                    </g>
                    <defs>
                      <clipPath id="clip0_1_2459">
                        <rect width="20" height="20" fill="white" />
                      </clipPath>
                    </defs>
                  </svg>

                  <span>GitHub</span>
                </a>
              </div>
            </div>

            {/* Dashboard Screenshot */}
            <div className="relative mx-auto max-w-[1200px]">
              <div>
                <img
                  src="/images/index/dashboard.svg"
                  alt="用于管理 SQLite 备份的 Databasus 控制台界面"
                  width={980}
                  height={620}
                  className="w-full h-auto"
                  loading="eager"
                  fetchPriority="high"
                />
              </div>
            </div>
          </div>
        </section>

        {/* FEATURES OVERVIEW SECTION */}
        <section id="features" className="pb-12 md:pb-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="text-center">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">概览</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                可靠备份所需的一切
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                在 Databasus 中，备份 SQLite 只需在 Web 表单里填写几个字段：服务器地址和数据库文件路径。定时调度、云存储、通知和 AES-256-GCM 加密随之就绪。适合把数据存放在 SQLite 中的自托管应用、个人项目和生产服务
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            {/* Feature Cards Grid */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 border border-[#ffffff20] rounded-xl">
              {/* Card 1: Scheduled backups */}
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  1
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  定时备份
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="SQLite 定时备份配置"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  在最适合你的应用的时段备份 SQLite 数据库。可选择每小时、每天、每周、每月的间隔，也可以用 cron 表达式做精确控制
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  健康监控
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="SQLite 健康检查"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus 会定期检查服务器能否响应、数据库文件是否就位。服务器或文件不可用时，你会收到通知
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  可设置检查间隔（每分钟、每 5 分钟等）以及标记数据库不可用前的失败次数阈值
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  副本存放到任何地方
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  将 SQLite 备份存放在本地、S3 兼容存储、Azure Blob Storage、FTP、NAS 或其他目标。数据始终在你的掌控之中。{" "}
                  <a
                    href="/zh/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    查看全部 →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="SQLite 备份存储目标"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>
              </div>

              {/* Card 4: Notifications */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  4
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  备份通知
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  SQLite 备份完成或失败时收到提醒。将通知发送到团队群聊或个人频道。{" "}
                  <a
                    href="/zh/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    查看全部 →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="SQLite 备份通知"
                    loading="lazy"
                  />
                </div>
              </div>

              {/* Card 5: Self hosted via Docker */}
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  5
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  通过 Docker 自托管
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  在自己的基础设施上运行 Databasus。服务器凭据和备份数据都保存在你掌控的服务器上。通过脚本、Docker 或 Kubernetes 约 2 分钟即可部署完成
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Docker 部署"
                    loading="lazy"
                  />
                </div>
              </div>

              {/* Card 6: Open source and free */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  6
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  开源且免费
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus 完全开源，采用 Apache 2.0 许可证。你可以审阅每一行代码并 Fork 它。个人和企业均可免费使用
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="GitHub 开源"
                    loading="lazy"
                  />
                </div>
              </div>

              {/* Card 7: Nothing to install - Mobile/Tablet separate, Desktop merged with card 10 */}
              <div className="border-b md:border-r lg:border-r lg:border-b-0 border-[#ffffff20] col-span-1 lg:row-span-2 lg:flex lg:flex-col">
                {/* Card 7: Nothing to install */}
                <div className="p-5 md:p-6 lg:border-b lg:border-[#ffffff20]">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                    7
                  </div>

                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                    服务器上无需安装任何东西
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus 只需要使用密码或私钥的远程访问。服务器上不需要代理程序、sqlite3 或任何软件包：读取程序随每次备份送达，复制完成后自行删除
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="SQLite 数据库"
                      className="w-[75px] h-[75px]"
                      loading="lazy"
                    />
                  </div>
                </div>

                {/* Card 10: Security - Only visible on desktop, merged with card 7 */}
                <div className="hidden lg:block p-5 md:p-6">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                    10
                  </div>

                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                    安全性
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    服务器密码和私钥在存储前使用 AES-256-GCM 加密。每个备份都使用唯一密钥加密。Databasus 只读取数据库文件，从不修改它。{" "}
                    <a
                      href="/zh/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      了解更多 →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="SQLite 备份安全"
                      loading="lazy"
                    />
                  </div>
                </div>
              </div>

              {/* Card 8: Access management */}
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20]">
                    8
                  </div>
                </div>

                <div className="flex flex-wrap items-center mb-4 md:mb-5">
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold">
                    访问管理
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    面向团队
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="SQLite 备份访问管理"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  控制谁可以查看或管理 SQLite 数据库。为不同项目创建工作区。分配查看者、编辑者或管理员角色。{" "}
                  <a
                    href="/zh/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    了解更多 →
                  </a>
                </p>
              </div>

              {/* Card 9: Audit logs */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20]">
                    9
                  </div>
                </div>

                <div className="flex flex-wrap items-center mb-4 md:mb-5">
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold">
                    审计日志
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    面向团队
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="SQLite 备份审计日志"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  跟踪所有操作：备份下载、计划变更、配置更新。清楚记录谁在何时做了什么，便于合规审查和责任追溯。{" "}
                  <a
                    href="/zh/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    了解更多 →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  安全性
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  服务器密码和私钥在存储前使用 AES-256-GCM 加密。每个备份都使用唯一密钥加密。Databasus 只读取数据库文件，从不修改它。{" "}
                  <a
                    href="/zh/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    了解更多 →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="SQLite 备份安全"
                    loading="lazy"
                  />
                </div>
              </div>

              {/* Card 11: Any Linux server */}
              <div className="col-span-1 md:col-span-2 lg:col-span-2 p-5 md:p-6 flex flex-col md:flex-row gap-4 md:gap-6">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20] shrink-0">
                  11
                </div>

                <div>
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                    从 VPS 到树莓派
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus 可以从任何可以远程访问的 Linux 服务器备份 SQLite：VPS、独立服务器、家用服务器或树莓派。x86-64 和 ARM64 均受支持，Databasus 会为服务器自动选择合适的读取程序
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* HOW IT WORKS SECTION */}
        <section id="how-it-works" className="py-12 md:py-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="flex flex-col lg:flex-row gap-8 lg:gap-16">
              {/* Left side: Info */}
              <div className="w-full lg:w-[50%]">
                <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                  <span className="text-sm font-medium">工作原理</span>
                </div>

                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  它是如何工作的
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus 通过 <strong>SSH</strong> 连接到你的服务器，直接在数据库所在的位置复制它。每次备份都经过相同的步骤：
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      一个小型读取程序被送到服务器上，复制完成后自行删除
                    </li>
                    <li>
                      读取程序在一个读事务中读取数据库页面，因此副本呈现的是数据库在某一时刻的状态，也包含{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>{" "}
                      文件中的最新更改
                    </li>
                    <li>
                      副本在服务器上用{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      压缩，网络上传输的数据更少
                    </li>
                    <li>
                      Databasus 把它流式传输到你的存储，可选 AES-256-GCM 加密
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    备份是数据库的逐字节副本：表、索引、全文搜索索引、行 ID、页面大小，以及应用用于迁移的{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>
                    。以 .db 文件下载后即可直接使用。
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      适用于以下应用：
                    </p>
                    <div className="flex flex-wrap gap-2">
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        Vaultwarden
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        Uptime Kuma
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        n8n
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        Gitea
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        Grafana
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        Home Assistant
                      </span>
                      <span className="px-3 py-1 rounded border border-[#ffffff20] text-sm">
                        PocketBase
                      </span>
                    </div>
                  </div>
                </div>
              </div>

              {/* Right side: Image */}
              <div className="w-full lg:w-[50%] flex items-center">
                <div className="w-full rounded-lg border border-[#ffffff20] p-6 md:p-8 flex flex-col items-center justify-center">
                  <img
                    src="/images/index/database-sqlite.svg"
                    alt="SQLite 数据库"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    一致的副本，支持 zstd 压缩、加密和云存储
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* INSTALLATION SECTION */}
        <section id="installation" className="px-4 md:px-6 lg:px-0">
          <div className="max-w-[1000px] 2xl:max-w-[1200px] mx-auto border border-[#ffffff20] rounded-xl py-10 md:py-20 px-4 md:px-6">
            <div className="max-w-[1100px] mx-auto">
              <div className="text-center mb-8 md:mb-10">
                <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                  <span className="text-sm font-medium">开始使用</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  如何安装？
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus 支持多种安装方式。可在 VPS、本地机器或 Kubernetes 集群上约 2 分钟完成部署。同一套安装即可用于 SQLite、PostgreSQL、MySQL、MariaDB 和 MongoDB 的数据库备份
                </p>
              </div>

              <InstallationComponent lang="zh" />
            </div>
          </div>
        </section>

        {/* FAQ SECTION */}
        <section id="faq" className="py-12 md:py-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="text-center mb-8 md:mb-12">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">常见问题</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                常见问题
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                关于使用 Databasus 备份 SQLite 数据库的常见问题。如有其他问题，欢迎加入我们的 Telegram 社区
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="Databasus 是什么？它如何备份 SQLite 数据库？"
                answer="Databasus 是一款采用 Apache 2.0 许可证的自托管备份工具。它连接到存放 SQLite 数据库的服务器，生成数据库文件的一致副本，并存放到你选择的存储中：S3、Azure Blob Storage、FTP、NAS 或本地。定时调度、压缩、AES-256-GCM 加密、通知（Slack、Discord、Telegram）和保留策略开箱即用，你不再需要 cron 任务和 Shell 脚本。"
              />
              <FaqItem
                number="2"
                question="服务器上需要安装什么吗？"
                answer="不需要。Databasus 只需要能远程访问服务器。每次备份时，它会带上一个自己的小型读取程序，复制完成后读取程序会自行删除。服务器上不需要 sqlite3、代理程序或任何其他软件包，服务器会保持你配置时的样子。"
              />
              <FaqItem
                number="3"
                question="应用运行时可以进行备份吗？"
                answer="可以。Databasus 在一个读事务中读取数据库页面，因此即使应用仍在写入，备份也是数据库在某一时刻的一致快照。备份期间，WAL 模式的数据库对应用始终完全可用，备份从不需要停止应用。"
              />
              <FaqItem
                number="4"
                question="支持 WAL 模式吗？"
                answer="支持。Databasus 可以备份 WAL 模式和回滚日志模式的数据库。在 WAL 模式下，应用已经提交、但 SQLite 尚未写入主文件的更改也会进入备份，因此副本始终与应用看到的数据一致。"
              />
              <FaqItem
                number="5"
                question="如何从备份恢复数据库？"
                answer="一键下载备份即可。Databasus 会解密并解压，你得到的是一个可直接使用的 .db 文件，任何 SQLite 工具都能直接打开。恢复时，先停止应用，用这个文件替换原来的数据库，再启动应用。同一个文件也方便你查看数据，或把应用迁移到另一台服务器。"
              />
              <FaqItem
                number="6"
                question="支持哪些服务器？"
                answer="任何可以远程访问的 Linux 服务器，x86-64 或 ARM64 均可：VPS、独立服务器、家用服务器或树莓派。Databasus 会根据服务器架构自动选择合适的读取程序，你只需填写服务器地址和数据库文件路径。"
              />
              <FaqItem
                number="7"
                question="Databasus 如何登录服务器？"
                answer="Databasus 通过 SSH 用密码或私钥登录，也支持受密码短语保护的私钥。任何能读取数据库文件的用户都可以，不需要 root 或 sudo。"
              />
              <FaqItem
                number="8"
                question="支持哪些 SQLite 版本？"
                answer="Databasus 可以备份任何 SQLite 3 数据库文件，包括旧版 SQLite 创建的文件。读取程序自带 SQLite 引擎，因此服务器上安装了哪个版本的 SQLite、甚至有没有安装，都没有影响。"
              />
              <FaqItem
                number="9"
                question="可以备份 Vaultwarden、Uptime Kuma 或 n8n 吗？"
                answer="可以。许多自托管应用都把数据存放在 SQLite 中：Vaultwarden、Uptime Kuma、n8n、Gitea、Grafana、Home Assistant、PocketBase 等。把 Databasus 指向主机上的数据库文件，例如应用 Docker 卷所在的目录，它就会按计划备份，无需停止应用。"
              />
              <FaqItem
                number="10"
                question="备份具体包含什么？"
                answer="数据库的逐字节副本：所有表、索引和全文搜索索引，以及行 ID、页面大小、应用 ID 和应用用于结构迁移的 user_version 编号。恢复后，应用看到的数据库与备份时完全相同。"
              />
              <FaqItem
                number="11"
                question="凭据和备份如何得到保护？"
                answer={
                  <>
                    Databasus 采用多层安全机制：
                    <br />
                    <br />
                    <strong>1. 凭据加密：</strong>服务器密码、私钥和密码短语在存储前使用 AES-256-GCM 加密，API 从不返回它们。
                    <br />
                    <br />
                    <strong>2. 备份加密：</strong>每个备份文件使用由主密钥、备份 ID 和随机盐派生的唯一密钥加密。
                    <br />
                    <br />
                    <strong>3. 只读访问：</strong>Databasus 只读取数据库文件，从不修改它。
                  </>
                }
              />
              <FaqItem
                number="12"
                question="数据库可以有多大？"
                answer="Databasus 把副本从服务器直接流式传输到你的存储，因此从不把整个数据库放进内存，也不会生成它的临时副本。副本在服务器上用 zstd 压缩，大型数据库的传输流量也随之减少。"
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="zh" />
    </div>
  );
}

function FaqItem({
  number,
  question,
  answer,
}: {
  number: string;
  question: string;
  answer: React.ReactNode;
}) {
  return (
    <div className="rounded-lg border border-[#ffffff20] p-4 md:p-6">
      <div className="flex items-center justify-center w-6 h-6 rounded border border-[#ffffff20] text-sm font-semibold mb-3 md:mb-4">
        {number}
      </div>

      <h3 className="text-base md:text-lg font-bold mb-2 md:mb-3">
        {question}
      </h3>

      <div className="text-gray-400 text-sm md:text-base">{answer}</div>
    </div>
  );
}
