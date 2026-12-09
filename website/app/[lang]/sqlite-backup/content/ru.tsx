import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "Резервное копирование SQLite",
  description:
    "Бесплатный open source инструмент для регулярных бекапов SQLite прямо с вашего сервера. Ставить туда ничего не нужно: консистентные копии, пока приложение работает, хранение в S3, Azure Blob Storage или локально. Уведомления в Slack, Discord, Telegram. Шифрование AES-256.",
  keywords:
    "резервное копирование SQLite, инструмент для бекапа SQLite, бекап SQLite по SSH, бекап SQLite по расписанию, автоматизация бекапов SQLite, бекап SQLite в S3, облачный бекап SQLite, бекап SQLite в режиме WAL, шифрование бекапов SQLite, бекап файла базы SQLite, бекап Vaultwarden, бекап Uptime Kuma, бекап n8n, бекап self-hosted приложений",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("ru", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("ru", "sqlite-backup"),
    title: "Резервное копирование SQLite",
    description:
      "Бесплатный open source инструмент для регулярных бекапов SQLite прямо с вашего сервера. Консистентные копии, облачные хранилища, уведомления и шифрование, и ставить туда ничего не нужно.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Интерфейс Databasus для управления резервным копированием SQLite",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.ru,
  },
  twitter: {
    card: "summary_large_image",
    title: "Резервное копирование SQLite",
    description:
      "Бесплатный open source инструмент для регулярных бекапов SQLite прямо с вашего сервера. Консистентные копии, облачные хранилища, уведомления и шифрование, и ставить туда ничего не нужно.",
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
              "Бесплатный open source инструмент для регулярных бекапов SQLite прямо с вашего сервера. Консистентные копии, облачные хранилища, уведомления и шифрование, и ставить туда ничего не нужно.",
            url: "https://databasus.com/ru/sqlite-backup/",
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
              "Бекапы SQLite по расписанию прямо с вашего сервера",
              "На сервер с базой ничего не нужно ставить",
              "Консистентные копии, пока приложение работает",
              "Базы SQLite в режимах WAL и rollback journal",
              "Множество хранилищ (S3, Azure Blob Storage, FTP, SFTP, NAS и др.)",
              "Мгновенные уведомления (Slack, Telegram, Discord, Webhook, email и др.)",
              "Мониторинг доступности баз SQLite",
              "Self-hosted через Docker",
              "Открытый код, бесплатно",
              "Сжатие zstd прямо на сервере с базой",
              "Шифрование файлов бекапов AES-256-GCM",
              "Скачивание готового .db-файла в один клик",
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
                name: "Что такое Databasus и как он делает бекапы SQLite?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus — это self-hosted инструмент резервного копирования с лицензией Apache 2.0. Он подключается к серверу, где лежит база SQLite, делает консистентную копию файла базы и сохраняет ее в выбранное хранилище. Расписания, сжатие, шифрование AES-256-GCM, уведомления и политика хранения работают из коробки, так что cron-задачи и shell-скрипты больше не нужны.",
                },
              },
              {
                "@type": "Question",
                name: "Нужно ли что-то устанавливать на сервер?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Нет. Databasus нужен только удаленный доступ к серверу. Для каждого бекапа он приносит свою небольшую программу чтения, и она удаляет себя, когда копия готова. На сервере не нужны sqlite3, агент или какие-либо пакеты.",
                },
              },
              {
                "@type": "Question",
                name: "Можно ли делать бекап, пока приложение работает?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Да. Databasus читает страницы базы в одной транзакции чтения, поэтому бекап — это консистентный снимок базы на один момент, даже если приложение продолжает писать. База в режиме WAL во время бекапа остается полностью доступной приложению.",
                },
              },
              {
                "@type": "Question",
                name: "Как восстановить базу из бекапа?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Скачайте бекап в один клик. Databasus сам расшифрует и распакует его, и вы получите готовый .db-файл, который сразу откроет любой инструмент для SQLite. Чтобы восстановить базу, остановите приложение, положите файл на место базы и запустите приложение снова.",
                },
              },
              {
                "@type": "Question",
                name: "Какие серверы поддерживаются?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Любой Linux-сервер с удаленным доступом, на x86-64 или ARM64: VPS, выделенный сервер, домашний сервер или Raspberry Pi. Программу чтения под архитектуру сервера Databasus подбирает сам.",
                },
              },
              {
                "@type": "Question",
                name: "Как защищены реквизиты и бекапы?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "В Databasus несколько уровней защиты: (1) Пароли от сервера, приватные ключи и passphrase шифруются AES-256-GCM перед сохранением и никогда не возвращаются через API; (2) Каждый файл бекапа шифруется уникальным ключом, полученным из мастер-ключа, ID бекапа и случайной соли; (3) Databasus только читает файл базы и никогда его не меняет.",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        lang="ru"
        sectionLinks={[
          { href: "#features", label: "Возможности" },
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
                Резервное копирование SQLite
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus — бесплатный self-hosted инструмент с открытым исходным
                кодом для бекапа баз SQLite прямо там, где они лежат. На сервер
                ничего не нужно ставить: Databasus делает консистентные копии, пока приложение
                работает, хранит их в S3, Azure Blob Storage или локально, а любой
                бекап скачивается готовым .db-файлом
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Установить через Docker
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
                  alt="Интерфейс Databasus для управления бекапами SQLite"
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
                <span className="text-sm font-medium">Обзор</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Все, что нужно для надежных бекапов
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Чтобы настроить бекап SQLite в Databasus, достаточно заполнить
                пару полей: адрес сервера и путь к файлу базы. Расписания, облачные
                хранилища, уведомления и шифрование AES-256-GCM уже есть.
                Подходит для self-hosted приложений, пет-проектов и продакшен-
                сервисов, которые хранят данные в SQLite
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
                  Бекапы по расписанию
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="Настройка бекапов SQLite по расписанию"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Делайте бекапы SQLite в то время, которое удобно вашему
                  приложению. Выбирайте интервалы: каждый час, день, неделю,
                  месяц — или задавайте cron-выражения для точного контроля
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Мониторинг доступности
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="Проверки доступности SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus регулярно проверяет, что сервер отвечает, а файл
                  базы на месте. Получайте уведомления, когда сервер или
                  файл становятся недоступны
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  Задавайте интервал проверок (каждую минуту, каждые 5 минут и т.
                  д.) и порог сбоев, после которого база считается недоступной
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Храните копии где угодно
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Держите бекапы SQLite локально, в S3-совместимом хранилище,
                  Azure Blob Storage, FTP, на NAS или в других местах. Ваши данные
                  остаются под вашим контролем.{" "}
                  <a
                    href="/ru/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Смотреть все →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="Хранилища для бекапов SQLite"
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
                  Уведомления о бекапах
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Узнавайте, когда бекап SQLite завершился или упал с ошибкой.
                  Отправляйте уведомления в чат команды или в личные
                  каналы.{" "}
                  <a
                    href="/ru/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Смотреть все →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="Уведомления о бекапах SQLite"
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
                  Self-hosted через Docker
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Запускайте Databasus на собственной инфраструктуре. Реквизиты
                  серверов и данные бекапов остаются на серверах, которые вы
                  контролируете. Установка занимает около 2-х минут: скрипт,
                  Docker или Kubernetes
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Установка через Docker"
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
                  Открытый код, бесплатно
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus полностью открыт под лицензией Apache 2.0. Изучайте
                  каждую строку кода и делайте форки. Бесплатен
                  для личного и корпоративного использования
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="Открытый исходный код на GitHub"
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
                    На сервер ничего не нужно ставить
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus нужен только удаленный доступ с паролем или
                    приватным ключом. Ни агента, ни sqlite3, ни других пакетов на сервере:
                    программа чтения приходит вместе с каждым бекапом и удаляет
                    себя, когда копия готова
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="База данных SQLite"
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
                    Безопасность
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Пароли от серверов и приватные ключи шифруются AES-256-GCM перед
                    сохранением. Каждый бекап шифруется уникальным ключом.
                    Databasus только читает файл базы и никогда его не
                    меняет.{" "}
                    <a
                      href="/ru/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      Подробнее →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="Безопасность бекапов SQLite"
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
                    Управление доступом
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    для команд
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="Управление доступом к бекапам SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Определяйте, кто может просматривать базы SQLite и управлять
                  ими. Создавайте рабочие пространства для разных проектов.
                  Назначайте роли: просмотр, редактирование или администрирование.{" "}
                  <a
                    href="/ru/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Подробнее →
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
                    Журнал аудита
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    для команд
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="Журнал аудита бекапов SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Отслеживайте все действия: скачивание бекапов, изменение
                  расписаний, обновление настроек. Видно, кто что и когда сделал —
                  для комплаенса и прозрачности.{" "}
                  <a
                    href="/ru/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Подробнее →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Безопасность
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Пароли от серверов и приватные ключи шифруются AES-256-GCM перед
                  сохранением. Каждый бекап шифруется уникальным ключом.
                  Databasus только читает файл базы и никогда его не
                  меняет.{" "}
                  <a
                    href="/ru/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Подробнее →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="Безопасность бекапов SQLite"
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
                    От VPS до Raspberry Pi
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus делает бекапы SQLite с любого Linux-сервера с
                    удаленным доступом: VPS, выделенного сервера, домашнего сервера
                    или Raspberry Pi. Поддерживаются x86-64 и ARM64, а программу
                    чтения под сервер Databasus подбирает сам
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
                  <span className="text-sm font-medium">Под капотом</span>
                </div>

                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  Как это работает
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus подключается к вашему серверу по{" "}
                    <strong>SSH</strong> и копирует базу прямо там, где она
                    лежит. Каждый бекап проходит одни и те же шаги:
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      на сервер приходит небольшая программа чтения, которая
                      удаляет себя, когда копия готова
                    </li>
                    <li>
                      программа читает страницы базы в одной транзакции чтения,
                      поэтому копия показывает базу на один момент, включая свежие
                      изменения в файле{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>
                    </li>
                    <li>
                      копия сжимается{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      прямо на сервере, поэтому по сети уходит меньше данных
                    </li>
                    <li>
                      Databasus передает ее потоком в ваше хранилище, при
                      необходимости шифруя AES-256-GCM
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    Бекап — побайтовая копия базы: таблицы, индексы, индексы
                    полнотекстового поиска, идентификаторы строк, размер страницы
                    и номер{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>
                    , по которому приложение ведет свои миграции. Скачайте бекап
                    .db-файлом, и он сразу готов к работе.
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      Подходит для таких приложений:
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
                    alt="База данных SQLite"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Консистентные копии со сжатием zstd, шифрованием и
                    облачными хранилищами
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
                  <span className="text-sm font-medium">Начало работы</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  Как установить?
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus поддерживает несколько способов установки. Разверните
                  его на VPS, локальной машине или в кластере Kubernetes примерно
                  за 2 минуты. Одна и та же установка работает для бекапов
                  SQLite, PostgreSQL, MySQL, MariaDB и MongoDB
                </p>
              </div>

              <InstallationComponent lang="ru" />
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
                Частые вопросы
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Частые вопросы о бекапах баз SQLite с Databasus. Если остались
                другие вопросы, присоединяйтесь к нашему сообществу в Telegram
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="Что такое Databasus и как он делает бекапы SQLite?"
                answer="Databasus — это self-hosted инструмент резервного копирования с лицензией Apache 2.0. Он подключается к серверу, где лежит база SQLite, делает консистентную копию файла базы и сохраняет ее в выбранное хранилище: S3, Azure Blob Storage, FTP, NAS или локально. Расписания, сжатие, шифрование AES-256-GCM, уведомления (Slack, Discord, Telegram) и политика хранения работают из коробки, так что cron-задачи и shell-скрипты больше не нужны."
              />
              <FaqItem
                number="2"
                question="Нужно ли что-то устанавливать на сервер?"
                answer="Нет. Databasus нужен только удаленный доступ к серверу. Для каждого бекапа он приносит свою небольшую программу чтения, и она удаляет себя, когда копия готова. На сервере не нужны sqlite3, агент или какие-либо пакеты. Сервер остается ровно таким, каким вы его настроили."
              />
              <FaqItem
                number="3"
                question="Можно ли делать бекап, пока приложение работает?"
                answer="Да. Databasus читает страницы базы в одной транзакции чтения, поэтому бекап — это консистентный снимок базы на один момент, даже если приложение продолжает писать. База в режиме WAL во время бекапа остается полностью доступной приложению. Останавливать приложение ради бекапа не нужно."
              />
              <FaqItem
                number="4"
                question="Поддерживается ли режим WAL?"
                answer="Да. Databasus делает бекапы баз и в режиме WAL, и в режиме rollback journal. В режиме WAL в бекап попадают и те изменения, которые приложение уже зафиксировало, а SQLite еще не перенес в основной файл, поэтому копия всегда совпадает с тем, что видит приложение."
              />
              <FaqItem
                number="5"
                question="Как восстановить базу из бекапа?"
                answer="Скачайте бекап в один клик. Databasus сам расшифрует и распакует его, и вы получите готовый .db-файл, который сразу откроет любой инструмент для SQLite. Чтобы восстановить базу, остановите приложение, положите файл на место базы и запустите приложение снова. Тот же файл пригодится, чтобы посмотреть данные или перенести приложение на другой сервер."
              />
              <FaqItem
                number="6"
                question="Какие серверы поддерживаются?"
                answer="Любой Linux-сервер с удаленным доступом, на x86-64 или ARM64: VPS, выделенный сервер, домашний сервер или Raspberry Pi. Программу чтения под архитектуру сервера Databasus подбирает сам, так что вы указываете только адрес сервера и путь к файлу базы."
              />
              <FaqItem
                number="7"
                question="Как Databasus входит на сервер?"
                answer="Databasus входит по SSH с паролем или приватным ключом, в том числе с ключом, защищенным passphrase. Подойдет любой пользователь, который может читать файл базы: root и sudo не нужны."
              />
              <FaqItem
                number="8"
                question="Какие версии SQLite поддерживаются?"
                answer="Databasus делает бекап любого файла базы SQLite 3, в том числе созданного старыми версиями SQLite. В программу чтения встроен собственный движок SQLite, поэтому неважно, какая версия SQLite стоит на сервере и стоит ли она там вообще."
              />
              <FaqItem
                number="9"
                question="Можно ли делать бекап Vaultwarden, Uptime Kuma или n8n?"
                answer="Да. Многие self-hosted приложения хранят данные в SQLite: Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase и другие. Укажите Databasus путь к файлу базы на хосте, например в каталоге Docker-тома приложения, и он будет делать бекапы по расписанию без остановки приложения."
              />
              <FaqItem
                number="10"
                question="Что именно входит в бекап?"
                answer="Побайтовая копия базы: все таблицы, индексы и индексы полнотекстового поиска, идентификаторы строк, размер страницы, идентификатор приложения и номер user_version, по которому приложения ведут миграции схемы. После восстановления приложение видит ровно ту же базу, что была на момент бекапа."
              />
              <FaqItem
                number="11"
                question="Как защищены реквизиты и бекапы?"
                answer={
                  <>
                    В Databasus несколько уровней защиты:
                    <br />
                    <br />
                    <strong>1. Шифрование реквизитов:</strong> пароли от
                    сервера, приватные ключи и passphrase шифруются AES-256-GCM перед
                    сохранением и никогда не возвращаются через API.
                    <br />
                    <br />
                    <strong>2. Шифрование бекапов:</strong> каждый файл бекапа
                    шифруется уникальным ключом, полученным из мастер-ключа, ID
                    бекапа и случайной соли.
                    <br />
                    <br />
                    <strong>3. Доступ только на чтение:</strong> Databasus только
                    читает файл базы и никогда его не меняет.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="Насколько большой может быть база?"
                answer="Databasus передает копию потоком с сервера прямо в хранилище, поэтому никогда не держит всю базу в памяти и не делает ее временных копий. Копия сжимается zstd прямо на сервере, а это заметно сокращает трафик для больших баз."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="ru" />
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
