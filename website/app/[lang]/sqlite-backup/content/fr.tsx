import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "Sauvegarde SQLite",
  description:
    "Outil gratuit et open source pour les backups planifiés de SQLite, directement depuis votre serveur. Rien à y installer : des copies cohérentes pendant que votre application tourne, stockées dans S3, Azure Blob Storage ou en local. Notifications via Slack, Discord, Telegram. Chiffrement AES-256.",
  keywords:
    "sauvegarde SQLite, outil de sauvegarde SQLite, sauvegarde SQLite via SSH, sauvegarde SQLite planifiée, automatisation sauvegarde SQLite, sauvegarde SQLite S3, sauvegarde SQLite cloud, sauvegarde SQLite WAL, chiffrement sauvegarde SQLite, sauvegarde fichier base SQLite, sauvegarde Vaultwarden, sauvegarde Uptime Kuma, sauvegarde n8n, sauvegarde application auto-hébergée",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("fr", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("fr", "sqlite-backup"),
    title: "Sauvegarde SQLite",
    description:
      "Outil gratuit et open source pour les backups planifiés de SQLite, directement depuis votre serveur. Copies cohérentes, stockage cloud, notifications et chiffrement, sans rien y installer.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Interface du tableau de bord Databasus pour la gestion des sauvegardes SQLite",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.fr,
  },
  twitter: {
    card: "summary_large_image",
    title: "Sauvegarde SQLite",
    description:
      "Outil gratuit et open source pour les backups planifiés de SQLite, directement depuis votre serveur. Copies cohérentes, stockage cloud, notifications et chiffrement, sans rien y installer.",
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
              "Outil gratuit et open source pour les backups planifiés de SQLite, directement depuis votre serveur. Copies cohérentes, stockage cloud, notifications et chiffrement, sans rien y installer.",
            url: getLocalizedUrl("fr", "sqlite-backup"),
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
              "Sauvegardes SQLite planifiées, directement depuis votre serveur",
              "Rien à installer sur le serveur de la base",
              "Copies cohérentes pendant que l'application tourne",
              "Bases SQLite en mode WAL et en mode rollback journal",
              "Plusieurs destinations de stockage (S3, Azure Blob Storage, FTP, SFTP, NAS, etc.)",
              "Notifications en temps réel (Slack, Telegram, Discord, Webhook, email, etc.)",
              "Surveillance de la disponibilité des bases SQLite",
              "Auto-hébergé via Docker",
              "Open source et gratuit",
              "Compression zstd sur le serveur de la base",
              "Chiffrement AES-256-GCM des fichiers de backup",
              "Téléchargement en un clic d'un fichier .db prêt à l'emploi",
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
                name: "Qu'est-ce que Databasus et comment sauvegarde-t-il les bases de données SQLite ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus est un outil de sauvegarde auto-hébergé sous licence Apache 2.0. Il se connecte au serveur qui héberge votre base SQLite, fait une copie cohérente du fichier de la base et la range dans le stockage de votre choix. Planification, compression, chiffrement AES-256-GCM, notifications et rétention fonctionnent d'emblée : plus besoin de tâches cron ni de scripts shell.",
                },
              },
              {
                "@type": "Question",
                name: "Faut-il installer quelque chose sur le serveur ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Non. Databasus a seulement besoin d'un accès distant au serveur. À chaque backup, il apporte son propre petit lecteur, et ce lecteur se supprime une fois la copie terminée. Le serveur n'a besoin ni de sqlite3, ni d'un agent, ni d'aucun autre paquet.",
                },
              },
              {
                "@type": "Question",
                name: "Puis-je lancer un backup pendant que mon application tourne ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Oui. Databasus lit les pages de la base dans une seule transaction de lecture : le backup est donc un instantané cohérent de la base à un moment précis, même si l'application continue d'écrire. Une base en mode WAL reste entièrement disponible pour l'application pendant le backup.",
                },
              },
              {
                "@type": "Question",
                name: "Comment restaurer une base à partir d'un backup ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Téléchargez le backup en un clic. Databasus le déchiffre et le décompresse : vous obtenez un fichier .db prêt à l'emploi, que n'importe quel outil SQLite ouvre immédiatement. Pour restaurer, arrêtez l'application, remplacez la base par ce fichier et relancez l'application.",
                },
              },
              {
                "@type": "Question",
                name: "Quels serveurs sont pris en charge ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "N'importe quel serveur Linux accessible à distance, en x86-64 comme en ARM64 : un VPS, un serveur dédié, un serveur à la maison ou un Raspberry Pi. Databasus choisit automatiquement le lecteur adapté à l'architecture du serveur.",
                },
              },
              {
                "@type": "Question",
                name: "Comment les identifiants et les backups sont-ils protégés ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus applique une sécurité à plusieurs niveaux : (1) Les mots de passe du serveur, les clés privées et leurs passphrases sont chiffrés avec AES-256-GCM avant stockage et ne sont jamais renvoyés par l'API ; (2) Chaque fichier de backup est chiffré avec une clé unique dérivée de la clé maître, de l'ID du backup et d'un sel aléatoire ; (3) Databasus lit seulement le fichier de la base et ne le modifie jamais.",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        lang="fr"
        sectionLinks={[
          { href: "#features", label: "Fonctionnalités" },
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
                Outil de sauvegarde SQLite
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus est un outil gratuit, open source et auto-hébergé pour
                sauvegarder les bases SQLite là où elles se trouvent. Rien à
                installer sur votre serveur : vous obtenez des copies cohérentes pendant que votre
                application tourne, vous les stockez dans S3, Azure Blob Storage
                ou en local, et chaque backup se télécharge sous forme de fichier
                .db prêt à l&apos;emploi
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Auto-hébergement via Docker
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
                  alt="Interface du tableau de bord Databasus pour la gestion des sauvegardes SQLite"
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
                <span className="text-sm font-medium">Aperçu</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Tout ce qu&apos;il faut pour des backups fiables
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Avec Databasus, sauvegarder une base SQLite revient à remplir
                quelques champs d&apos;un formulaire web : l&apos;adresse du
                serveur et le chemin du fichier de la base. La planification, le stockage
                cloud, les notifications et le chiffrement AES-256-GCM sont
                inclus. Idéal pour les applications auto-hébergées, les projets
                perso et les services en production qui stockent leurs données
                dans SQLite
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
                  Backups planifiés
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="Configuration des sauvegardes SQLite planifiées"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Sauvegardez vos bases SQLite aux heures qui conviennent à votre
                  application. Choisissez un intervalle horaire, quotidien,
                  hebdomadaire ou mensuel, ou utilisez des expressions cron pour
                  un contrôle précis des horaires
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Surveillance de la disponibilité
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="Vérifications de disponibilité SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus vérifie régulièrement que le serveur répond et que le
                  fichier de la base est bien en place. Vous êtes prévenu
                  dès que le serveur ou le fichier devient indisponible
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  Définissez la fréquence des vérifications (toutes les minutes,
                  toutes les 5 minutes, etc.) et le nombre d&apos;échecs avant de
                  marquer la base comme indisponible
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Stockez vos copies où vous voulez
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Conservez vos backups SQLite en local, dans un stockage
                  compatible S3, Azure Blob Storage, FTP, un NAS ou d&apos;autres
                  destinations. Vos données restent sous votre contrôle.{" "}
                  <a
                    href="/fr/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Voir tout →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="Destinations de stockage des sauvegardes SQLite"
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
                  Notifications de backup
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Recevez des alertes quand les backups SQLite se terminent ou
                  échouent. Envoyez les notifications dans le chat de votre équipe
                  ou vos canaux personnels.{" "}
                  <a
                    href="/fr/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Voir tout →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="Notifications de sauvegarde SQLite"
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
                  Auto-hébergé via Docker
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Exécutez Databasus sur votre propre infrastructure. Les
                  identifiants du serveur et les données de backup restent sur des
                  serveurs que vous contrôlez. Déployez en 2 minutes environ via
                  script, Docker ou Kubernetes
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Déploiement Docker"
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
                  Open source et gratuit
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus est entièrement open source sous licence Apache 2.0.
                  Inspectez chaque ligne de code et forkez-le. Gratuit
                  pour un usage personnel comme en entreprise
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
                    Rien à installer sur le serveur
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus a seulement besoin d&apos;un accès distant par mot
                    de passe ou par clé privée. Ni agent, ni sqlite3, ni paquet sur
                    votre serveur : le lecteur arrive avec chaque backup et se
                    supprime une fois la copie terminée
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="Base de données SQLite"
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
                    Sécurité
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Les mots de passe du serveur et les clés privées sont chiffrés avec
                    AES-256-GCM avant stockage. Chaque backup est chiffré avec une
                    clé unique. Databasus lit seulement le fichier de la base et ne
                    le modifie jamais.{" "}
                    <a
                      href="/fr/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      En savoir plus →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="Sécurité des sauvegardes SQLite"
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
                    Gestion des accès
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    pour les équipes
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="Gestion des accès aux sauvegardes SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Contrôlez qui peut consulter ou gérer les bases SQLite. Créez
                  des espaces de travail pour différents projets. Attribuez les
                  rôles lecteur, éditeur ou administrateur.{" "}
                  <a
                    href="/fr/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    En savoir plus →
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
                    Journaux d&apos;audit
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    pour les équipes
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="Journaux d'audit des sauvegardes SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Suivez toutes les activités : téléchargements de backups,
                  changements de planification, mises à jour de configuration.
                  Sachez qui a fait quoi et quand, pour la conformité et la
                  traçabilité.{" "}
                  <a
                    href="/fr/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    En savoir plus →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Sécurité
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Les mots de passe du serveur et les clés privées sont chiffrés avec
                  AES-256-GCM avant stockage. Chaque backup est chiffré avec une
                  clé unique. Databasus lit seulement le fichier de la base et ne
                  le modifie jamais.{" "}
                  <a
                    href="/fr/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    En savoir plus →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="Sécurité des sauvegardes SQLite"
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
                    Du VPS au Raspberry Pi
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus sauvegarde SQLite depuis n&apos;importe quel serveur
                    Linux accessible à distance : un VPS, un serveur dédié, un serveur à
                    la maison ou un Raspberry Pi. Les architectures x86-64 et ARM64
                    sont prises en charge, et Databasus choisit automatiquement le
                    lecteur adapté au serveur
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
                  <span className="text-sm font-medium">Sous le capot</span>
                </div>

                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  Comment ça marche
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus se connecte à votre serveur en <strong>SSH</strong>{" "}
                    et copie la base là où elle se trouve. Chaque backup suit les
                    mêmes étapes :
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      un petit lecteur arrive sur le serveur et se supprime une fois
                      la copie terminée
                    </li>
                    <li>
                      le lecteur prend les pages de la base dans une seule
                      transaction de lecture : la copie montre la base à un instant
                      précis, y compris les changements récents du fichier{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>
                    </li>
                    <li>
                      la copie est compressée avec{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      directement sur le serveur, donc moins de données transitent
                      par le réseau
                    </li>
                    <li>
                      Databasus l&apos;envoie en flux vers votre stockage, avec un
                      chiffrement AES-256-GCM optionnel
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    Le backup est une copie octet par octet de la base : tables,
                    index, index de recherche plein texte, identifiants de ligne,
                    taille de page et{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>{" "}
                    que votre application utilise pour ses migrations.
                    Téléchargez-le sous forme de fichier .db : il est prêt à
                    l&apos;emploi.
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      Fonctionne avec des applications comme :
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
                    alt="Base de données SQLite"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Copies cohérentes avec compression zstd, chiffrement et
                    stockage cloud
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
                  <span className="text-sm font-medium">Premiers pas</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  Comment installer ?
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus propose plusieurs méthodes d&apos;installation.
                  Déployez sur votre VPS, votre machine locale ou un cluster
                  Kubernetes en 2 minutes environ. La même installation couvre les
                  sauvegardes SQLite, PostgreSQL, MySQL, MariaDB et MongoDB
                </p>
              </div>

              <InstallationComponent lang="fr" />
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
                Questions fréquentes
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Questions fréquentes sur la sauvegarde des bases SQLite avec
                Databasus. Pour toute autre question, rejoignez notre communauté
                sur Telegram
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="Qu'est-ce que Databasus et comment sauvegarde-t-il les bases de données SQLite ?"
                answer="Databasus est un outil de sauvegarde auto-hébergé sous licence Apache 2.0. Il se connecte au serveur qui héberge votre base SQLite, fait une copie cohérente du fichier de la base et la range dans le stockage de votre choix : S3, Azure Blob Storage, FTP, NAS ou en local. Planification, compression, chiffrement AES-256-GCM, notifications (Slack, Discord, Telegram) et rétention fonctionnent d'emblée : plus besoin de tâches cron ni de scripts shell."
              />
              <FaqItem
                number="2"
                question="Faut-il installer quelque chose sur le serveur ?"
                answer="Non. Databasus a seulement besoin d'un accès distant au serveur. À chaque backup, il apporte son propre petit lecteur, et ce lecteur se supprime une fois la copie terminée. Le serveur n'a besoin ni de sqlite3, ni d'un agent, ni d'aucun autre paquet : il reste exactement tel que vous l'avez configuré."
              />
              <FaqItem
                number="3"
                question="Puis-je lancer un backup pendant que mon application tourne ?"
                answer="Oui. Databasus lit les pages de la base dans une seule transaction de lecture : le backup est donc un instantané cohérent de la base à un moment précis, même si l'application continue d'écrire. Une base en mode WAL reste entièrement disponible pour l'application pendant le backup, et vous n'avez jamais besoin d'arrêter l'application pour sauvegarder."
              />
              <FaqItem
                number="4"
                question="Le mode WAL est-il pris en charge ?"
                answer="Oui. Databasus sauvegarde les bases en mode WAL comme en mode rollback journal. En mode WAL, les changements que l'application a validés mais que SQLite n'a pas encore reportés dans le fichier principal font aussi partie du backup : la copie correspond toujours à ce que voit l'application."
              />
              <FaqItem
                number="5"
                question="Comment restaurer une base à partir d'un backup ?"
                answer="Téléchargez le backup en un clic. Databasus le déchiffre et le décompresse : vous obtenez un fichier .db prêt à l'emploi, que n'importe quel outil SQLite ouvre immédiatement. Pour restaurer, arrêtez l'application, remplacez la base par ce fichier et relancez l'application. Le même fichier sert aussi à examiner les données ou à migrer l'application vers un autre serveur."
              />
              <FaqItem
                number="6"
                question="Quels serveurs sont pris en charge ?"
                answer="N'importe quel serveur Linux accessible à distance, en x86-64 comme en ARM64 : un VPS, un serveur dédié, un serveur à la maison ou un Raspberry Pi. Databasus choisit automatiquement le lecteur adapté à l'architecture du serveur : il vous suffit d'indiquer l'adresse du serveur et le chemin du fichier de la base."
              />
              <FaqItem
                number="7"
                question="Comment Databasus se connecte-t-il au serveur ?"
                answer="Databasus se connecte en SSH avec un mot de passe ou une clé privée, y compris une clé protégée par une passphrase. N'importe quel utilisateur capable de lire le fichier de la base convient : ni root ni sudo ne sont nécessaires."
              />
              <FaqItem
                number="8"
                question="Quelles versions de SQLite sont prises en charge ?"
                answer="Databasus sauvegarde n'importe quel fichier de base SQLite 3, y compris ceux créés par d'anciennes versions de SQLite. Le lecteur embarque son propre moteur SQLite : la version de SQLite installée sur le serveur, ou son absence, n'a aucune importance."
              />
              <FaqItem
                number="9"
                question="Puis-je sauvegarder Vaultwarden, Uptime Kuma ou n8n ?"
                answer="Oui. De nombreuses applications auto-hébergées stockent leurs données dans SQLite : Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase et d'autres. Indiquez à Databasus le fichier de la base sur l'hôte, par exemple dans le répertoire du volume Docker de l'application, et il le sauvegarde selon la planification sans arrêter l'application."
              />
              <FaqItem
                number="10"
                question="Que contient exactement un backup ?"
                answer="Une copie octet par octet de la base : chaque table, chaque index et chaque index de recherche plein texte, les identifiants de ligne, la taille de page, l'identifiant d'application et le numéro user_version que les applications utilisent pour leurs migrations de schéma. Après une restauration, l'application retrouve exactement la base qu'elle avait au moment du backup."
              />
              <FaqItem
                number="11"
                question="Comment les identifiants et les backups sont-ils protégés ?"
                answer={
                  <>
                    Databasus applique une sécurité à plusieurs niveaux :
                    <br />
                    <br />
                    <strong>1. Chiffrement des identifiants :</strong> les mots de
                    passe du serveur, les clés privées et leurs passphrases sont chiffrés
                    avec AES-256-GCM avant stockage et ne sont jamais renvoyés par
                    l&apos;API.
                    <br />
                    <br />
                    <strong>2. Chiffrement des backups :</strong> chaque fichier
                    de backup est chiffré avec une clé unique dérivée de la clé
                    maître, de l&apos;ID du backup et d&apos;un sel aléatoire.
                    <br />
                    <br />
                    <strong>3. Accès en lecture seule :</strong> Databasus lit
                    seulement le fichier de la base et ne le modifie jamais.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="Quelle taille peut atteindre une base ?"
                answer="Databasus envoie la copie en flux, directement du serveur vers votre stockage : il ne garde jamais toute la base en mémoire et n'en fait aucune copie temporaire. La copie est compressée avec zstd sur le serveur, ce qui réduit aussi le trafic pour les grosses bases."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="fr" />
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
