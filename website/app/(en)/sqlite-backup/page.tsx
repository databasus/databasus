import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { getLanguageAlternates } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "SQLite backup",
  description:
    "Free and open source tool for SQLite scheduled backups straight from your server. Nothing to install there: consistent copies while your app keeps running, stored in S3, Azure Blob Storage or locally. Notifications via Slack, Discord, Telegram. AES-256 encryption.",
  keywords:
    "SQLite backup, SQLite backup tool, SQLite backup over SSH, SQLite scheduled backup, SQLite backup automation, SQLite S3 backup, SQLite cloud backup, SQLite WAL backup, SQLite backup encryption, SQLite database file backup, Vaultwarden backup, Uptime Kuma backup, n8n backup, self-hosted app backup",
  robots: "index, follow",
  alternates: {
    canonical: "https://databasus.com/sqlite-backup",
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: "https://databasus.com/sqlite-backup",
    title: "SQLite backup",
    description:
      "Free and open source tool for SQLite scheduled backups straight from your server. Consistent copies, cloud storage, notifications and encryption, with nothing to install there.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Databasus dashboard interface showing SQLite backup management",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: "en_US",
  },
  twitter: {
    card: "summary_large_image",
    title: "SQLite backup",
    description:
      "Free and open source tool for SQLite scheduled backups straight from your server. Consistent copies, cloud storage, notifications and encryption, with nothing to install there.",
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
              "Free and open source tool for SQLite scheduled backups straight from your server. Consistent copies, cloud storage, notifications and encryption, with nothing to install there.",
            url: "https://databasus.com/sqlite-backup",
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
              "Scheduled SQLite backups straight from your server",
              "Nothing to install on the database server",
              "Consistent copies while the application keeps running",
              "SQLite databases in WAL and rollback journal modes",
              "Multiple storage destinations (S3, Azure Blob Storage, FTP, SFTP, NAS, etc.)",
              "Real-time notifications (Slack, Telegram, Discord, Webhook, email, etc.)",
              "SQLite database availability monitoring",
              "Self-hosted via Docker",
              "Open source and free",
              "zstd compression on the database server",
              "AES-256-GCM encryption for backup files",
              "One-click download of a ready-to-use .db file",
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
                name: "What is Databasus and how does it back up SQLite databases?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus is an Apache 2.0 licensed, self-hosted backup tool. It connects to the server that holds your SQLite database, makes a consistent copy of the database file and stores it in the storage you choose. Scheduling, compression, AES-256-GCM encryption, notifications and retention work out of the box, so you no longer need cron jobs and shell scripts.",
                },
              },
              {
                "@type": "Question",
                name: "Do I need to install anything on the server?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "No. Databasus only needs remote access to the server. For each backup it brings its own small reader, and the reader removes itself when the copy is done. The server does not need sqlite3, an agent or any other package.",
                },
              },
              {
                "@type": "Question",
                name: "Can I make a backup while my application is running?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Yes. Databasus reads the database pages in a single read transaction, so the backup is a consistent snapshot of the database at one moment, even while the application keeps writing. A database in WAL mode stays fully available to the application during the backup.",
                },
              },
              {
                "@type": "Question",
                name: "How do I restore a database from a backup?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Download the backup in one click. Databasus decrypts and decompresses it, so you get a ready-to-use .db file that any SQLite tool opens right away. To restore, stop the application, put the file in place of the database and start the application again.",
                },
              },
              {
                "@type": "Question",
                name: "Which servers are supported?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Any Linux server with remote access, on x86-64 or ARM64: a VPS, a dedicated server, a home server or a Raspberry Pi. Databasus picks the right reader for the server's architecture automatically.",
                },
              },
              {
                "@type": "Question",
                name: "How are credentials and backups protected?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus implements multi-layer security: (1) Server passwords, private keys and passphrases are encrypted with AES-256-GCM before storage and never returned by the API; (2) Each backup file is encrypted with a unique key derived from master key, backup ID and random salt; (3) Databasus only reads the database file and never changes it.",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        sectionLinks={[
          { href: "#features", label: "Features" },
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
                SQLite backup tool
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus is a free, open source and self-hosted tool to back up
                SQLite databases right where they live. Nothing to install on
                your server: get consistent copies while your app keeps running, store them in S3,
                Azure Blob Storage or locally and download any backup as a
                ready-to-use .db file
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Self-host via Docker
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
                  alt="Databasus dashboard interface for SQLite backup management"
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
                <span className="text-sm font-medium">Overview</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Everything a reliable backup needs
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Databasus turns SQLite backups into a few fields in a web form:
                the server address and the path to the database file. Scheduling,
                cloud storage, notifications and AES-256-GCM encryption come with
                it. Ideal for self-hosted apps, side projects and production
                services that keep their data in SQLite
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
                  Backups on schedule
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="SQLite scheduled backups configuration"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Back up SQLite databases at the times that suit your app.
                  Choose hourly, daily, weekly, monthly intervals or use cron
                  expressions for precise timing control
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Health monitoring
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="SQLite health checks"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus regularly checks that the server answers and the
                  database file is in place. Get notified when the server or
                  the file becomes unavailable
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  Set check intervals (every minute, 5 minutes, etc.) and failure
                  thresholds before marking the database as unavailable
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Store copies anywhere
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Keep SQLite backups locally, in S3-compatible storage, Azure
                  Blob Storage, FTP, NAS or other destinations. Your data stays
                  under your control.{" "}
                  <a
                    href="/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    View all →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="SQLite backup storage destinations"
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
                  Backup notifications
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Get alerts when SQLite backups complete or fail. Send
                  notifications to your team chat or personal channels.{" "}
                  <a
                    href="/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    View all →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="SQLite backup notifications"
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
                  Self hosted via Docker
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Run Databasus on your own infrastructure. Server credentials
                  and backup data stay on servers you control. Deploy in about 2
                  minutes via script, Docker or Kubernetes
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Docker deployment"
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
                  Open source and free
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus is fully open source with Apache 2.0 license. Inspect
                  every line of code and fork it. Free for personal
                  and enterprise use
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="GitHub open source"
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
                    Nothing to install on the server
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus only needs remote access with a password or a
                    private key. No agent, no sqlite3 and no packages on your server: the
                    reader arrives with each backup and removes itself when the
                    copy is done
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="SQLite database"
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
                    Security
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Server passwords and private keys are encrypted with AES-256-GCM
                    before storage. Each backup is encrypted with a unique key.
                    Databasus only reads the database file and never changes
                    it.{" "}
                    <a
                      href="/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      Read more →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="SQLite backup security"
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
                    Access management
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    for teams
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="SQLite backup access management"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Control who can view or manage SQLite databases. Create
                  workspaces for different projects. Assign viewer, editor or
                  admin roles.{" "}
                  <a
                    href="/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Read more →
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
                    Audit logs
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    for teams
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="SQLite backup audit logs"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Track all activities: backup downloads, schedule changes,
                  configuration updates. See who did what and when for compliance
                  and accountability.{" "}
                  <a
                    href="/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Read more →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Security
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Server passwords and private keys are encrypted with AES-256-GCM
                  before storage. Each backup is encrypted with a unique key.
                  Databasus only reads the database file and never changes
                  it.{" "}
                  <a
                    href="/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Read more →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="SQLite backup security"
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
                    From a VPS to a Raspberry Pi
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus backs up SQLite from any Linux server with remote
                    access: a VPS, a dedicated server, a home server or a
                    Raspberry Pi. x86-64 and ARM64 are both supported, and
                    Databasus picks the right reader for the server
                    automatically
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
                  <span className="text-sm font-medium">Under the hood</span>
                </div>

                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  How it works
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus connects to your server over <strong>SSH</strong>{" "}
                    and copies the database right where it lives. Each backup
                    goes through the same steps:
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      a small reader arrives on the server and removes itself when
                      the copy is done
                    </li>
                    <li>
                      the reader takes the database pages in one read transaction,
                      so the copy shows the database at a single moment, recent
                      changes in the{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>{" "}
                      file included
                    </li>
                    <li>
                      the copy is compressed with{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      on the server, so less data travels over the network
                    </li>
                    <li>
                      Databasus streams it to your storage, optionally encrypted
                      with AES-256-GCM
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    The backup is a byte-exact copy of the database: tables,
                    indexes, full-text search indexes, row IDs, the page size and
                    the{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>{" "}
                    your app uses for its migrations. Download it as a .db file
                    and it is ready to use.
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      Works with apps like:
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
                    alt="SQLite database"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Consistent copies with zstd compression, encryption and
                    cloud storage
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
                  <span className="text-sm font-medium">Get started</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  How to install?
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus supports multiple installation methods. Deploy on your
                  VPS, local machine or Kubernetes cluster in about 2 minutes.
                  Same installation works for SQLite, PostgreSQL, MySQL, MariaDB
                  and MongoDB backups
                </p>
              </div>

              <InstallationComponent />
            </div>
          </div>
        </section>

        {/* FAQ SECTION */}
        <section id="faq" className="py-12 md:py-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="text-center mb-8 md:mb-12">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">FAQ</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Frequently asked questions
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Common questions about backing up SQLite databases with
                Databasus. If you have other questions, join our community on
                Telegram
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="What is Databasus and how does it back up SQLite databases?"
                answer="Databasus is an Apache 2.0 licensed, self-hosted backup tool. It connects to the server that holds your SQLite database, makes a consistent copy of the database file and stores it in the storage you choose: S3, Azure Blob Storage, FTP, NAS or locally. Scheduling, compression, AES-256-GCM encryption, notifications (Slack, Discord, Telegram) and retention work out of the box, so you no longer need cron jobs and shell scripts."
              />
              <FaqItem
                number="2"
                question="Do I need to install anything on the server?"
                answer="No. Databasus only needs remote access to the server. For each backup it brings its own small reader, and the reader removes itself when the copy is done. The server does not need sqlite3, an agent or any other package, so your server stays exactly as you configured it."
              />
              <FaqItem
                number="3"
                question="Can I make a backup while my application is running?"
                answer="Yes. Databasus reads the database pages in a single read transaction, so the backup is a consistent snapshot of the database at one moment, even while the application keeps writing. A database in WAL mode stays fully available to the application during the backup, and you never need to stop the app for a backup."
              />
              <FaqItem
                number="4"
                question="Is WAL mode supported?"
                answer="Yes. Databasus backs up databases in both WAL and rollback journal modes. In WAL mode, changes that the application has committed but SQLite has not yet moved into the main file are part of the backup too, so the copy always matches what the application sees."
              />
              <FaqItem
                number="5"
                question="How do I restore a database from a backup?"
                answer="Download the backup in one click. Databasus decrypts and decompresses it, so you get a ready-to-use .db file that any SQLite tool opens right away. To restore, stop the application, put the file in place of the database and start the application again. The same file is handy for inspecting data or moving the app to another server."
              />
              <FaqItem
                number="6"
                question="Which servers are supported?"
                answer="Any Linux server with remote access, on x86-64 or ARM64: a VPS, a dedicated server, a home server or a Raspberry Pi. Databasus picks the right reader for the server's architecture automatically, so you only enter the server address and the path to the database file."
              />
              <FaqItem
                number="7"
                question="How does Databasus sign in to the server?"
                answer="Databasus signs in over SSH with a password or with a private key, including a key protected by a passphrase. Any user that can read the database file will do: root and sudo are not required."
              />
              <FaqItem
                number="8"
                question="Which SQLite versions are supported?"
                answer="Databasus backs up any SQLite 3 database file, including files created by old SQLite versions. The reader carries its own SQLite engine, so the SQLite version installed on the server, or its absence, does not matter."
              />
              <FaqItem
                number="9"
                question="Can I back up Vaultwarden, Uptime Kuma or n8n?"
                answer="Yes. Many self-hosted apps keep their data in SQLite: Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase and others. Point Databasus to the database file on the host, for example in the directory of the app's Docker volume, and it backs it up on schedule without stopping the app."
              />
              <FaqItem
                number="10"
                question="What exactly does a backup contain?"
                answer="A byte-exact copy of the database: every table, index and full-text search index, row IDs, the page size, the application ID and the user_version number that apps use for their schema migrations. After a restore, the application sees exactly the same database it had at backup time."
              />
              <FaqItem
                number="11"
                question="How are credentials and backups protected?"
                answer={
                  <>
                    Databasus implements multi-layer security:
                    <br />
                    <br />
                    <strong>1. Credential encryption:</strong> Server passwords,
                    private keys and passphrases are encrypted with AES-256-GCM
                    before storage and never returned by the API.
                    <br />
                    <br />
                    <strong>2. Backup encryption:</strong> Each backup file is
                    encrypted with a unique key derived from master key, backup
                    ID and random salt.
                    <br />
                    <br />
                    <strong>3. Read-only access:</strong> Databasus only reads
                    the database file and never changes it.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="How large can a database be?"
                answer="Databasus streams the copy from the server straight to your storage, so it never holds the whole database in memory or makes temporary copies of it. The copy is compressed with zstd on the server, which also cuts the traffic for large databases."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent />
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
