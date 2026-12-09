import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedHref, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "Backup SQLite",
  description:
    "Tool gratis dan open source untuk backup SQLite terjadwal langsung dari server. Tidak ada yang perlu dipasang di sana: salinan konsisten dibuat selagi aplikasi tetap berjalan, lalu disimpan di S3, Azure Blob Storage, atau secara lokal. Notifikasi melalui Slack, Discord, Telegram. Enkripsi AES-256.",
  keywords:
    "backup SQLite, tool backup SQLite, backup SQLite melalui SSH, backup SQLite terjadwal, otomatisasi backup SQLite, backup SQLite S3, backup SQLite cloud, backup SQLite WAL, enkripsi backup SQLite, backup file database SQLite, backup Vaultwarden, backup Uptime Kuma, backup n8n, backup aplikasi self-hosted",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("id", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("id", "sqlite-backup"),
    title: "Backup SQLite",
    description:
      "Tool gratis dan open source untuk backup SQLite terjadwal langsung dari server. Salinan konsisten, penyimpanan cloud, notifikasi, dan enkripsi, tanpa memasang apa pun di sana.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Antarmuka dashboard Databasus yang menampilkan pengelolaan backup SQLite",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.id,
  },
  twitter: {
    card: "summary_large_image",
    title: "Backup SQLite",
    description:
      "Tool gratis dan open source untuk backup SQLite terjadwal langsung dari server. Salinan konsisten, penyimpanan cloud, notifikasi, dan enkripsi, tanpa memasang apa pun di sana.",
    images: ["https://databasus.com/images/index/dashboard.png"],
  },
  applicationName: "Databasus",
  appleWebApp: { title: "Databasus", capable: true },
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
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "SoftwareApplication",
            name: "Databasus",
            description:
              "Tool gratis dan open source untuk backup SQLite terjadwal langsung dari server. Salinan konsisten, penyimpanan cloud, notifikasi, dan enkripsi, tanpa memasang apa pun di sana.",
            url: getLocalizedUrl("id", "sqlite-backup"),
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
              "Backup SQLite terjadwal langsung dari server",
              "Tidak ada yang perlu dipasang di server database",
              "Salinan konsisten selagi aplikasi tetap berjalan",
              "Database SQLite dalam mode WAL dan rollback journal",
              "Banyak tujuan penyimpanan (S3, Azure Blob Storage, FTP, SFTP, NAS, dll.)",
              "Notifikasi real-time (Slack, Telegram, Discord, Webhook, email, dll.)",
              "Pemantauan ketersediaan database SQLite",
              "Self-hosted melalui Docker",
              "Open source dan gratis",
              "Kompresi zstd di server database",
              "Enkripsi AES-256-GCM untuk file backup",
              "Unduh file .db siap pakai dengan satu klik",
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
                name: "Apa itu Databasus dan bagaimana cara melakukan backup database SQLite?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus adalah tool backup self-hosted berlisensi Apache 2.0. Databasus terhubung ke server tempat database SQLite berada, membuat salinan konsisten dari file database, lalu menyimpannya di penyimpanan pilihanmu. Penjadwalan, kompresi, enkripsi AES-256-GCM, notifikasi, dan retensi langsung tersedia, sehingga cron job dan skrip shell tidak diperlukan lagi.",
                },
              },
              {
                "@type": "Question",
                name: "Apakah ada yang perlu dipasang di server?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Tidak. Databasus hanya memerlukan akses jarak jauh ke server. Untuk setiap backup, Databasus membawa reader kecil miliknya sendiri, dan reader itu menghapus dirinya sendiri setelah salinan selesai. Server tidak memerlukan sqlite3, agen, atau paket lain.",
                },
              },
              {
                "@type": "Question",
                name: "Bisakah backup dibuat selagi aplikasi berjalan?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Bisa. Databasus membaca halaman-halaman database dalam satu transaksi baca, sehingga backup menjadi snapshot konsisten database pada satu momen, meskipun aplikasi terus menulis. Database dalam mode WAL tetap sepenuhnya tersedia bagi aplikasi selama backup berlangsung.",
                },
              },
              {
                "@type": "Question",
                name: "Bagaimana cara memulihkan database dari backup?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Unduh backup dengan satu klik. Databasus mendekripsi dan mendekompresinya, sehingga kamu mendapat file .db siap pakai yang langsung bisa dibuka tool SQLite mana pun. Untuk restore, hentikan aplikasi, letakkan file tersebut menggantikan database, lalu jalankan aplikasi kembali.",
                },
              },
              {
                "@type": "Question",
                name: "Server apa saja yang didukung?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Server Linux apa pun dengan akses jarak jauh, baik x86-64 maupun ARM64: VPS, server dedicated, server rumahan, atau Raspberry Pi. Databasus otomatis memilih reader yang sesuai dengan arsitektur server.",
                },
              },
              {
                "@type": "Question",
                name: "Bagaimana kredensial dan backup dilindungi?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus menerapkan keamanan berlapis: (1) Password server, private key, dan passphrase dienkripsi dengan AES-256-GCM sebelum disimpan dan tidak pernah dikembalikan oleh API; (2) Setiap file backup dienkripsi dengan kunci unik yang diturunkan dari master key, ID backup, dan salt acak; (3) Databasus hanya membaca file database dan tidak pernah mengubahnya.",
                },
              },
            ],
          }),
        }}
      />
      <LandingHeaderComponent lang="id" sectionLinks={[{ href: "#features", label: "Fitur" }]} />
      <main>
        <section className="relative overflow-hidden pt-[60px] md:pt-[68px]">
          <div className="relative mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px] px-4 md:px-6 lg:px-0 pt-12 md:pt-[100px] pb-12 md:pb-[100px]">
            <div className="relative">
              <div className="absolute left-1/2 -translate-x-1/2 -translate-y-1/4 w-[400px] h-[400px] md:w-[900px] md:h-[900px] bg-[#155dfc]/4 top-0 rounded-full blur-3xl -z-10" />
            </div>
            <div className="text-center mb-8 md:mb-16">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">Databasus</span>
              </div>
              <h1 className="text-2xl sm:text-4xl sm:max-w-[400px] md:text-4xl leading-tight font-bold mb-4 md:mb-6 mx-auto md:max-w-[500px]">
                Tool backup SQLite
              </h1>
              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus adalah tool gratis, open source, dan self-hosted untuk backup database
                SQLite langsung di tempatnya. Tidak ada yang perlu dipasang di server: salinan konsisten dibuat
                selagi aplikasi tetap berjalan, disimpan di S3, Azure Blob Storage, atau secara lokal,
                dan setiap backup bisa diunduh sebagai file .db siap pakai
              </p>
              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Self-host melalui Docker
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
            <div className="relative mx-auto max-w-[1200px]">
              <div>
                <img
                  src="/images/index/dashboard.svg"
                  alt="Antarmuka dashboard Databasus untuk mengelola backup SQLite"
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
        <section id="features" className="pb-12 md:pb-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="text-center">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">Ringkasan</span>
              </div>
              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Semua yang dibutuhkan backup andal
              </h2>
              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Dengan Databasus, backup SQLite cukup diatur lewat beberapa kolom di formulir web:
                alamat server dan path ke file database. Penjadwalan, penyimpanan cloud, notifikasi, dan
                enkripsi AES-256-GCM sudah termasuk. Cocok untuk aplikasi self-hosted, proyek
                sampingan, dan layanan production yang menyimpan datanya di SQLite
              </p>
            </div>
          </div>
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 border border-[#ffffff20] rounded-xl">
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  1
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Backup terjadwal
                </h3>
                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="Konfigurasi backup SQLite terjadwal"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>
                <p className="text-gray-400 text-sm md:text-base">
                  Jalankan backup SQLite pada waktu yang paling cocok untuk aplikasimu. Pilih interval
                  per jam, harian, mingguan, bulanan, atau gunakan ekspresi cron untuk pengaturan
                  waktu yang presisi
                </p>
              </div>
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Pemantauan ketersediaan
                </h3>
                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="Pemeriksaan ketersediaan SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>
                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus rutin memeriksa bahwa server merespons dan file database
                  masih ada di tempatnya. Terima notifikasi saat server atau file tidak lagi tersedia
                </p>
                <p className="text-gray-400 text-sm md:text-base">
                  Atur interval pemeriksaan (setiap menit, 5 menit, dan lainnya) serta ambang
                  kegagalan sebelum database ditandai tidak tersedia
                </p>
              </div>
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Simpan salinan di mana saja
                </h3>
                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Simpan backup SQLite secara lokal, di penyimpanan kompatibel S3, Azure Blob Storage,
                  FTP, NAS, atau tujuan lain. Data tetap dalam kendalimu.{" "}
                  <a
                    href={getLocalizedHref("id", "storages")}
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Lihat semua →
                  </a>
                </p>
                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="Tujuan penyimpanan backup SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>
              </div>
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  4
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Notifikasi backup
                </h3>
                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Terima pemberitahuan saat backup SQLite selesai atau gagal. Kirim notifikasi ke chat
                  tim atau kanal pribadi.{" "}
                  <a
                    href={getLocalizedHref("id", "notifiers")}
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Lihat semua →
                  </a>
                </p>
                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="Notifikasi backup SQLite"
                    loading="lazy"
                  />
                </div>
              </div>
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  5
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Self-hosted melalui Docker
                </h3>
                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Jalankan Databasus di infrastruktur sendiri. Kredensial server dan data backup tetap
                  berada di server yang kamu kendalikan. Deploy dalam sekitar 2 menit melalui skrip,
                  Docker, atau Kubernetes
                </p>
                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Deployment Docker"
                    loading="lazy"
                  />
                </div>
              </div>
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  6
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Open source dan gratis
                </h3>
                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus sepenuhnya open source dengan lisensi Apache 2.0. Periksa setiap baris
                  kode dan buat fork. Gratis untuk penggunaan pribadi maupun
                  perusahaan
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="Open source di GitHub"
                    loading="lazy"
                  />
                </div>
              </div>
              <div className="border-b md:border-r lg:border-r lg:border-b-0 border-[#ffffff20] col-span-1 lg:row-span-2 lg:flex lg:flex-col">
                <div className="p-5 md:p-6 lg:border-b lg:border-[#ffffff20]">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                    7
                  </div>
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                    Tidak ada yang perlu dipasang di server
                  </h3>
                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus hanya memerlukan akses jarak jauh dengan password atau private key. Tanpa agen,
                    tanpa sqlite3, dan tanpa paket di server: reader dikirim bersama setiap backup dan
                    menghapus dirinya sendiri setelah salinan selesai
                  </p>
                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="Database SQLite"
                      className="w-[75px] h-[75px]"
                      loading="lazy"
                    />
                  </div>
                </div>
                <div className="hidden lg:block p-5 md:p-6">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                    10
                  </div>
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">Keamanan</h3>
                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Password server dan private key dienkripsi dengan AES-256-GCM sebelum disimpan.
                    Setiap backup dienkripsi dengan kunci unik. Databasus hanya membaca file database
                    dan tidak pernah mengubahnya.{" "}
                    <a
                      href={getLocalizedHref("id", "security")}
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      Baca selengkapnya →
                    </a>
                  </p>
                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="Keamanan backup SQLite"
                      loading="lazy"
                    />
                  </div>
                </div>
              </div>
              <div className="border-b md:border-r lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20]">
                    8
                  </div>
                </div>
                <div className="flex flex-wrap items-center mb-4 md:mb-5">
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold">Pengelolaan akses</h3>
                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    untuk tim
                  </div>
                </div>
                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="Pengelolaan akses backup SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>
                <p className="text-gray-400 text-sm md:text-base">
                  Atur siapa yang bisa melihat atau mengelola database SQLite. Buat ruang kerja untuk
                  proyek berbeda. Tetapkan role viewer, editor, atau admin.{" "}
                  <a
                    href={`${getLocalizedHref("id", "access-management")}#settings`}
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Baca selengkapnya →
                  </a>
                </p>
              </div>
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20]">
                    9
                  </div>
                </div>
                <div className="flex flex-wrap items-center mb-4 md:mb-5">
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold">Log audit</h3>
                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    untuk tim
                  </div>
                </div>
                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="Log audit backup SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>
                <p className="text-gray-400 text-sm md:text-base">
                  Lacak semua aktivitas: unduhan backup, perubahan jadwal, dan pembaruan konfigurasi.
                  Lihat siapa melakukan apa dan kapan untuk kepatuhan dan akuntabilitas.{" "}
                  <a
                    href={`${getLocalizedHref("id", "access-management")}#audit-logs`}
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Baca selengkapnya →
                  </a>
                </p>
              </div>
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>
                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">Keamanan</h3>
                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Password server dan private key dienkripsi dengan AES-256-GCM sebelum disimpan. Setiap
                  backup dienkripsi dengan kunci unik. Databasus hanya membaca file database dan
                  tidak pernah mengubahnya.{" "}
                  <a
                    href={getLocalizedHref("id", "security")}
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Baca selengkapnya →
                  </a>
                </p>
                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="Keamanan backup SQLite"
                    loading="lazy"
                  />
                </div>
              </div>
              <div className="col-span-1 md:col-span-2 lg:col-span-2 p-5 md:p-6 flex flex-col md:flex-row gap-4 md:gap-6">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold border border-[#ffffff20] shrink-0">
                  11
                </div>
                <div>
                  <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                    Dari VPS hingga Raspberry Pi
                  </h3>
                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus melakukan backup SQLite dari server Linux apa pun dengan akses jarak
                    jauh: VPS, server dedicated, server rumahan, atau Raspberry Pi. x86-64 dan
                    ARM64 sama-sama didukung, dan Databasus otomatis memilih reader yang sesuai
                    dengan server
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>
        <section id="how-it-works" className="py-12 md:py-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="flex flex-col lg:flex-row gap-8 lg:gap-16">
              <div className="w-full lg:w-[50%]">
                <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                  <span className="text-sm font-medium">Di balik layar</span>
                </div>
                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  Cara kerjanya
                </h2>
                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus terhubung ke server melalui <strong>SSH</strong> dan menyalin database
                    langsung di tempatnya berada. Setiap backup melewati langkah yang sama:
                  </p>
                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      reader kecil dikirim ke server dan menghapus dirinya sendiri setelah salinan
                      selesai
                    </li>
                    <li>
                      reader mengambil halaman-halaman database dalam satu transaksi baca, sehingga
                      salinan menunjukkan database pada satu momen, termasuk perubahan terbaru di
                      file{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">-wal</code>
                    </li>
                    <li>
                      salinan dikompresi dengan{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">zstd</code> di
                      server, sehingga data yang melewati jaringan lebih sedikit
                    </li>
                    <li>
                      Databasus mengalirkannya ke penyimpanan, dengan opsi enkripsi AES-256-GCM
                    </li>
                  </ul>
                  <p className="text-gray-400">
                    Backup adalah salinan database yang persis sama hingga tiap byte: tabel, indeks,
                    indeks pencarian full-text, ID baris, ukuran halaman, dan{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">user_version</code>{" "}
                    yang dipakai aplikasi untuk migrasinya. Unduh sebagai file .db dan file itu
                    langsung siap dipakai.
                  </p>
                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">Bekerja dengan aplikasi seperti:</p>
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
              <div className="w-full lg:w-[50%] flex items-center">
                <div className="w-full rounded-lg border border-[#ffffff20] p-6 md:p-8 flex flex-col items-center justify-center">
                  <img
                    src="/images/index/database-sqlite.svg"
                    alt="Database SQLite"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Salinan konsisten dengan kompresi zstd, enkripsi, dan penyimpanan cloud
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>
        <section id="installation" className="px-4 md:px-6 lg:px-0">
          <div className="max-w-[1000px] 2xl:max-w-[1200px] mx-auto border border-[#ffffff20] rounded-xl py-10 md:py-20 px-4 md:px-6">
            <div className="max-w-[1100px] mx-auto">
              <div className="text-center mb-8 md:mb-10">
                <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                  <span className="text-sm font-medium">Mulai menggunakan</span>
                </div>
                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  Bagaimana cara instalasinya?
                </h2>
                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus mendukung beberapa metode instalasi. Deploy di VPS, mesin lokal, atau
                  cluster Kubernetes dalam sekitar 2 menit. Instalasi yang sama bisa digunakan untuk
                  backup SQLite, PostgreSQL, MySQL, MariaDB, dan MongoDB
                </p>
              </div>
              <InstallationComponent lang="id" />
            </div>
          </div>
        </section>
        <section id="faq" className="py-12 md:py-20 px-4 md:px-6 lg:px-0">
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="text-center mb-8 md:mb-12">
              <div className="inline-flex items-center justify-center px-3 md:px-4 py-1 md:py-1.5 rounded-lg border border-[#ffffff20] mb-4 md:mb-6">
                <span className="text-sm font-medium">FAQ</span>
              </div>
              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Pertanyaan yang sering diajukan
              </h2>
              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Pertanyaan umum tentang backup database SQLite dengan Databasus. Jika ada pertanyaan
                lain, bergabunglah dengan komunitas kami di Telegram
              </p>
            </div>
          </div>
          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="Apa itu Databasus dan bagaimana cara melakukan backup database SQLite?"
                answer="Databasus adalah tool backup self-hosted berlisensi Apache 2.0. Databasus terhubung ke server tempat database SQLite berada, membuat salinan konsisten dari file database, lalu menyimpannya di penyimpanan pilihanmu: S3, Azure Blob Storage, FTP, NAS, atau secara lokal. Penjadwalan, kompresi, enkripsi AES-256-GCM, notifikasi (Slack, Discord, Telegram), dan retensi langsung tersedia, sehingga cron job dan skrip shell tidak diperlukan lagi."
              />
              <FaqItem
                number="2"
                question="Apakah ada yang perlu dipasang di server?"
                answer="Tidak. Databasus hanya memerlukan akses jarak jauh ke server. Untuk setiap backup, Databasus membawa reader kecil miliknya sendiri, dan reader itu menghapus dirinya sendiri setelah salinan selesai. Server tidak memerlukan sqlite3, agen, atau paket lain, sehingga konfigurasi server tetap persis seperti yang kamu atur."
              />
              <FaqItem
                number="3"
                question="Bisakah backup dibuat selagi aplikasi berjalan?"
                answer="Bisa. Databasus membaca halaman-halaman database dalam satu transaksi baca, sehingga backup menjadi snapshot konsisten database pada satu momen, meskipun aplikasi terus menulis. Database dalam mode WAL tetap sepenuhnya tersedia bagi aplikasi selama backup berlangsung, dan aplikasi tidak perlu dihentikan untuk backup."
              />
              <FaqItem
                number="4"
                question="Apakah mode WAL didukung?"
                answer="Ya. Databasus melakukan backup database dalam mode WAL maupun rollback journal. Dalam mode WAL, perubahan yang sudah di-commit aplikasi tetapi belum dipindahkan SQLite ke file utama juga ikut masuk ke backup, sehingga salinan selalu sama dengan yang dilihat aplikasi."
              />
              <FaqItem
                number="5"
                question="Bagaimana cara memulihkan database dari backup?"
                answer="Unduh backup dengan satu klik. Databasus mendekripsi dan mendekompresinya, sehingga kamu mendapat file .db siap pakai yang langsung bisa dibuka tool SQLite mana pun. Untuk restore, hentikan aplikasi, letakkan file tersebut menggantikan database, lalu jalankan aplikasi kembali. File yang sama juga praktis untuk memeriksa data atau memindahkan aplikasi ke server lain."
              />
              <FaqItem
                number="6"
                question="Server apa saja yang didukung?"
                answer="Server Linux apa pun dengan akses jarak jauh, baik x86-64 maupun ARM64: VPS, server dedicated, server rumahan, atau Raspberry Pi. Databasus otomatis memilih reader yang sesuai dengan arsitektur server, jadi cukup masukkan alamat server dan path ke file database."
              />
              <FaqItem
                number="7"
                question="Bagaimana Databasus masuk ke server?"
                answer="Databasus masuk melalui SSH dengan password atau private key, termasuk key yang dilindungi passphrase. User mana pun yang bisa membaca file database sudah cukup: root dan sudo tidak diperlukan."
              />
              <FaqItem
                number="8"
                question="Versi SQLite apa saja yang didukung?"
                answer="Databasus melakukan backup file database SQLite 3 apa pun, termasuk file yang dibuat oleh versi SQLite lama. Reader membawa engine SQLite sendiri, sehingga versi SQLite yang terpasang di server, atau bahkan tidak adanya SQLite di sana, tidak berpengaruh."
              />
              <FaqItem
                number="9"
                question="Bisakah melakukan backup Vaultwarden, Uptime Kuma, atau n8n?"
                answer="Bisa. Banyak aplikasi self-hosted menyimpan datanya di SQLite: Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase, dan lainnya. Arahkan Databasus ke file database di host, misalnya di direktori volume Docker milik aplikasi, dan Databasus akan mem-backup-nya sesuai jadwal tanpa menghentikan aplikasi."
              />
              <FaqItem
                number="10"
                question="Apa saja isi sebuah backup?"
                answer="Salinan database yang persis sama hingga tiap byte: semua tabel, indeks, dan indeks pencarian full-text, ID baris, ukuran halaman, ID aplikasi, serta nomor user_version yang dipakai aplikasi untuk migrasi skemanya. Setelah restore, aplikasi melihat database yang sama persis dengan saat backup dibuat."
              />
              <FaqItem
                number="11"
                question="Bagaimana kredensial dan backup dilindungi?"
                answer={
                  <>
                    Databasus menerapkan keamanan berlapis:
                    <br />
                    <br />
                    <strong>1. Enkripsi kredensial:</strong> Password server, private key, dan passphrase
                    dienkripsi dengan AES-256-GCM sebelum disimpan dan tidak pernah dikembalikan oleh
                    API.
                    <br />
                    <br />
                    <strong>2. Enkripsi backup:</strong> Setiap file backup dienkripsi dengan kunci
                    unik yang diturunkan dari master key, ID backup, dan salt acak.
                    <br />
                    <br />
                    <strong>3. Akses hanya baca:</strong> Databasus hanya membaca file database dan
                    tidak pernah mengubahnya.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="Seberapa besar database yang bisa di-backup?"
                answer="Databasus mengalirkan salinan dari server langsung ke penyimpanan, sehingga tidak pernah menampung seluruh database di memori atau membuat salinan sementaranya. Salinan dikompresi dengan zstd di server, yang juga mengurangi lalu lintas data untuk database besar."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="id" />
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
      <h3 className="text-base md:text-lg font-bold mb-2 md:mb-3">{question}</h3>
      <div className="text-gray-400 text-sm md:text-base">{answer}</div>
    </div>
  );
}
