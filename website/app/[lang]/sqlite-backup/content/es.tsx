import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "Copia de seguridad de SQLite",
  description:
    "Herramienta gratuita y de código abierto para copias de seguridad programadas de SQLite directamente desde su servidor. Sin instalar nada en él: copias consistentes mientras su aplicación sigue funcionando, guardadas en S3, Azure Blob Storage o localmente. Notificaciones por Slack, Discord, Telegram. Cifrado AES-256.",
  keywords:
    "copia de seguridad de SQLite, herramienta de copia de seguridad de SQLite, copia de seguridad de SQLite por SSH, copia de seguridad programada de SQLite, automatización de copias de seguridad de SQLite, copia de seguridad de SQLite en S3, copia de seguridad de SQLite en la nube, copia de seguridad de SQLite en modo WAL, cifrado de copias de seguridad de SQLite, copia de seguridad del archivo de base de datos SQLite, copia de seguridad de Vaultwarden, copia de seguridad de Uptime Kuma, copia de seguridad de n8n, copia de seguridad de aplicaciones autoalojadas",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("es", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("es", "sqlite-backup"),
    title: "Copia de seguridad de SQLite",
    description:
      "Herramienta gratuita y de código abierto para copias de seguridad programadas de SQLite directamente desde su servidor. Copias consistentes, almacenamiento en la nube, notificaciones y cifrado, sin instalar nada en él.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Interfaz del panel de Databasus para gestionar copias de seguridad de SQLite",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.es,
  },
  twitter: {
    card: "summary_large_image",
    title: "Copia de seguridad de SQLite",
    description:
      "Herramienta gratuita y de código abierto para copias de seguridad programadas de SQLite directamente desde su servidor. Copias consistentes, almacenamiento en la nube, notificaciones y cifrado, sin instalar nada en él.",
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
              "Herramienta gratuita y de código abierto para copias de seguridad programadas de SQLite directamente desde su servidor. Copias consistentes, almacenamiento en la nube, notificaciones y cifrado, sin instalar nada en él.",
            url: "https://databasus.com/es/sqlite-backup/",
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
              "Copias de seguridad programadas de SQLite directamente desde su servidor",
              "Nada que instalar en el servidor de la base de datos",
              "Copias consistentes mientras la aplicación sigue funcionando",
              "Bases de datos SQLite en modo WAL y en modo rollback journal",
              "Múltiples destinos de almacenamiento (S3, Azure Blob Storage, FTP, SFTP, NAS, etc.)",
              "Notificaciones en tiempo real (Slack, Telegram, Discord, Webhook, correo electrónico, etc.)",
              "Comprobación de disponibilidad de las bases de datos SQLite",
              "Autoalojado mediante Docker",
              "De código abierto y gratuito",
              "Compresión zstd en el servidor de la base de datos",
              "Cifrado AES-256-GCM de los archivos de respaldo",
              "Descarga en un clic de un archivo .db listo para usar",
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
                name: "¿Qué es Databasus y cómo realiza copias de seguridad de bases de datos SQLite?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus es una herramienta de respaldo autoalojada con licencia Apache 2.0. Se conecta al servidor donde está su base de datos SQLite, hace una copia consistente del archivo de la base de datos y la guarda en el almacenamiento que usted elija. La programación, la compresión, el cifrado AES-256-GCM, las notificaciones y la retención vienen listos para usar, así que ya no necesita tareas cron ni scripts de shell.",
                },
              },
              {
                "@type": "Question",
                name: "¿Tengo que instalar algo en el servidor?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "No. Databasus solo necesita acceso remoto al servidor. En cada respaldo lleva su propio lector, un programa pequeño que se elimina solo al terminar la copia. El servidor no necesita sqlite3, ni un agente, ni ningún otro paquete.",
                },
              },
              {
                "@type": "Question",
                name: "¿Puedo hacer un respaldo mientras mi aplicación está en marcha?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Sí. Databasus lee las páginas de la base de datos en una sola transacción de lectura, así que el respaldo es una instantánea consistente de la base de datos en un mismo momento, aunque la aplicación siga escribiendo. Una base de datos en modo WAL sigue totalmente disponible para la aplicación durante el respaldo.",
                },
              },
              {
                "@type": "Question",
                name: "¿Cómo restauro una base de datos desde un respaldo?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Descargue el respaldo con un clic. Databasus lo descifra y lo descomprime, de modo que recibe un archivo .db listo para usar que cualquier herramienta de SQLite abre al momento. Para restaurarlo, detenga la aplicación, coloque el archivo en lugar de la base de datos y vuelva a iniciar la aplicación.",
                },
              },
              {
                "@type": "Question",
                name: "¿Qué servidores se admiten?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Desde cualquier servidor Linux con acceso remoto, con arquitectura x86-64 o ARM64: un VPS, un servidor dedicado, un servidor doméstico o una Raspberry Pi. Databasus elige automáticamente el lector adecuado para la arquitectura del servidor.",
                },
              },
              {
                "@type": "Question",
                name: "¿Cómo se protegen las credenciales y los respaldos?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus implementa seguridad en varias capas: (1) Las contraseñas del servidor, las claves privadas y sus frases de contraseña se cifran con AES-256-GCM antes de almacenarse y la API nunca las devuelve; (2) Cada archivo de respaldo se cifra con una clave única derivada de la clave maestra, el ID del respaldo y una sal aleatoria; (3) Databasus solo lee el archivo de la base de datos y nunca lo modifica.",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        lang="es"
        sectionLinks={[
          { href: "#features", label: "Funciones" },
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
                Herramienta de copia de seguridad de SQLite
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                Databasus es una herramienta gratuita, de código abierto y
                autoalojada para respaldar bases de datos SQLite allí donde
                están. No hay que instalar nada en el servidor: obtenga copias consistentes
                mientras su aplicación sigue funcionando, guárdelas en S3, Azure
                Blob Storage o localmente y descargue cualquier respaldo como un
                archivo .db listo para usar
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Autoalojar con Docker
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
                  alt="Interfaz del panel de Databasus para gestionar copias de seguridad de SQLite"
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
                <span className="text-sm font-medium">Resumen</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Todo lo que necesita un respaldo fiable
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Con Databasus, respaldar SQLite se reduce a unos pocos campos en
                un formulario web: la dirección del servidor y la ruta al archivo de la
                base de datos. La programación, el almacenamiento en la nube, las
                notificaciones y el cifrado AES-256-GCM vienen incluidos. Ideal
                para aplicaciones autoalojadas, proyectos personales y servicios
                en producción que guardan sus datos en SQLite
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
                  Respaldos programados
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="Configuración de copias de seguridad programadas de SQLite"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Respalde sus bases de datos SQLite a las horas que mejor le
                  convengan a su aplicación. Elija intervalos por hora, día,
                  semana o mes, o use expresiones cron para un control preciso
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Comprobación de disponibilidad
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="Comprobaciones de disponibilidad de SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  Databasus comprueba con regularidad que el servidor responde y
                  que el archivo de la base de datos sigue en su sitio.
                  Reciba un aviso cuando el servidor o el archivo dejen de estar
                  disponibles
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  Defina la frecuencia de las comprobaciones (cada minuto, cada 5
                  minutos, etc.) y el número de fallos antes de marcar la base de
                  datos como no disponible
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Guarde las copias donde quiera
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Guarde los respaldos de SQLite localmente, en un almacenamiento
                  compatible con S3, en Azure Blob Storage, FTP, NAS u otros
                  destinos. Sus datos siguen bajo su control.{" "}
                  <a
                    href="/es/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Ver todos →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="Destinos de almacenamiento para copias de seguridad de SQLite"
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
                  Notificaciones de copias de seguridad
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Reciba avisos cuando un respaldo de SQLite termine o falle.
                  Envíe las notificaciones al chat de su equipo o a sus canales
                  personales.{" "}
                  <a
                    href="/es/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Ver todos →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="Notificaciones de copias de seguridad de SQLite"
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
                  Autoalojado con Docker
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Ejecute Databasus en su propia infraestructura. Las credenciales
                  del servidor y los datos de respaldo permanecen en servidores que usted
                  controla. Despliegue en unos 2 minutos mediante script, Docker o
                  Kubernetes
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Despliegue con Docker"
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
                  De código abierto y gratuito
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Databasus es totalmente de código abierto con licencia Apache
                  2.0. Inspeccione cada línea de código y haga un fork. Gratuito
                  para uso personal y empresarial
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="Código abierto en GitHub"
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
                    Nada que instalar en el servidor
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Databasus solo necesita acceso remoto con contraseña o clave
                    privada. Ni agentes, ni sqlite3, ni paquetes en su servidor:
                    el lector llega con cada respaldo y se elimina solo al
                    terminar la copia
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="Base de datos SQLite"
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
                    Seguridad
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Las contraseñas del servidor y las claves privadas se cifran con
                    AES-256-GCM antes de almacenarse. Cada respaldo se cifra con
                    una clave única. Databasus solo lee el archivo de la base de
                    datos y nunca lo modifica.{" "}
                    <a
                      href="/es/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      Leer más →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="Seguridad de las copias de seguridad de SQLite"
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
                    Gestión de accesos
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    para equipos
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="Gestión de accesos a copias de seguridad de SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Controle quién puede ver o gestionar las bases de datos SQLite.
                  Cree espacios de trabajo para distintos proyectos. Asigne roles
                  de lector, editor o administrador.{" "}
                  <a
                    href="/es/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Leer más →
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
                    Registros de auditoría
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    para equipos
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="Registros de auditoría de copias de seguridad de SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Registre toda la actividad: descargas de respaldos, cambios de
                  programación y de configuración. Vea quién hizo qué y cuándo,
                  para el cumplimiento normativo y la rendición de cuentas.{" "}
                  <a
                    href="/es/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Leer más →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Seguridad
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Las contraseñas del servidor y las claves privadas se cifran con
                  AES-256-GCM antes de almacenarse. Cada respaldo se cifra con una
                  clave única. Databasus solo lee el archivo de la base de datos y
                  nunca lo modifica.{" "}
                  <a
                    href="/es/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Leer más →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="Seguridad de las copias de seguridad de SQLite"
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
                    De un VPS a una Raspberry Pi
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    Databasus respalda SQLite desde cualquier servidor Linux con
                    acceso remoto: un VPS, un servidor dedicado, un servidor
                    doméstico o una Raspberry Pi. Admite tanto x86-64 como ARM64,
                    y elige automáticamente el lector adecuado para cada servidor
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
                  <span className="text-sm font-medium">Por dentro</span>
                </div>

                <h2 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-4 md:mb-6">
                  Cómo funciona
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    Databasus se conecta a su servidor por <strong>SSH</strong>{" "}
                    y copia la base de datos allí donde está. Cada respaldo sigue
                    los mismos pasos:
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      un lector pequeño llega al servidor y se elimina solo al
                      terminar la copia
                    </li>
                    <li>
                      el lector toma las páginas de la base de datos en una sola
                      transacción de lectura, así que la copia muestra la base de
                      datos en un mismo momento, incluidos los cambios recientes
                      del archivo{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>
                    </li>
                    <li>
                      la copia se comprime con{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      en el propio servidor, así que viajan menos datos por la red
                    </li>
                    <li>
                      Databasus la envía en streaming a su almacenamiento,
                      opcionalmente cifrada con AES-256-GCM
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    El respaldo es una copia exacta, byte a byte, de la base de
                    datos: tablas, índices, índices de búsqueda de texto completo,
                    identificadores de fila, el tamaño de página y el{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>{" "}
                    que su aplicación usa para sus migraciones. Descárguelo como
                    archivo .db y estará listo para usar.
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      Funciona con aplicaciones como:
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
                    alt="Base de datos SQLite"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Copias consistentes con compresión zstd, cifrado y
                    almacenamiento en la nube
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
                  <span className="text-sm font-medium">Primeros pasos</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  ¿Cómo instalarlo?
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  Databasus admite varios métodos de instalación. Despliegue en su
                  VPS, en su máquina local o en un clúster de Kubernetes en unos 2
                  minutos. La misma instalación sirve para respaldos de SQLite,
                  PostgreSQL, MySQL, MariaDB y MongoDB
                </p>
              </div>

              <InstallationComponent lang="es" />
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
                Preguntas frecuentes
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Preguntas frecuentes sobre el respaldo de bases de datos SQLite
                con Databasus. Si tiene otras preguntas, únase a nuestra
                comunidad en Telegram
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="¿Qué es Databasus y cómo realiza copias de seguridad de bases de datos SQLite?"
                answer="Databasus es una herramienta de respaldo autoalojada con licencia Apache 2.0. Se conecta al servidor donde está su base de datos SQLite, hace una copia consistente del archivo de la base de datos y la guarda en el almacenamiento que usted elija: S3, Azure Blob Storage, FTP, NAS o localmente. La programación, la compresión, el cifrado AES-256-GCM, las notificaciones (Slack, Discord, Telegram) y la retención vienen listos para usar, así que ya no necesita tareas cron ni scripts de shell."
              />
              <FaqItem
                number="2"
                question="¿Tengo que instalar algo en el servidor?"
                answer="No. Databasus solo necesita acceso remoto al servidor. En cada respaldo lleva su propio lector, un programa pequeño que se elimina solo al terminar la copia. El servidor no necesita sqlite3, ni un agente, ni ningún otro paquete, así que queda exactamente como usted lo configuró."
              />
              <FaqItem
                number="3"
                question="¿Puedo hacer un respaldo mientras mi aplicación está en marcha?"
                answer="Sí. Databasus lee las páginas de la base de datos en una sola transacción de lectura, así que el respaldo es una instantánea consistente de la base de datos en un mismo momento, aunque la aplicación siga escribiendo. Una base de datos en modo WAL sigue totalmente disponible para la aplicación durante el respaldo, y nunca tendrá que detener la aplicación para respaldarla."
              />
              <FaqItem
                number="4"
                question="¿Se admite el modo WAL?"
                answer="Sí. Databasus respalda bases de datos tanto en modo WAL como en modo rollback journal. En modo WAL, el respaldo también incluye los cambios que la aplicación ya confirmó pero que SQLite todavía no ha trasladado al archivo principal, así que la copia siempre coincide con lo que ve la aplicación."
              />
              <FaqItem
                number="5"
                question="¿Cómo restauro una base de datos desde un respaldo?"
                answer="Descargue el respaldo con un clic. Databasus lo descifra y lo descomprime, de modo que recibe un archivo .db listo para usar que cualquier herramienta de SQLite abre al momento. Para restaurarlo, detenga la aplicación, coloque el archivo en lugar de la base de datos y vuelva a iniciar la aplicación. El mismo archivo le sirve para revisar los datos o para trasladar la aplicación a otro servidor."
              />
              <FaqItem
                number="6"
                question="¿Qué servidores se admiten?"
                answer="Desde cualquier servidor Linux con acceso remoto, con arquitectura x86-64 o ARM64: un VPS, un servidor dedicado, un servidor doméstico o una Raspberry Pi. Databasus elige automáticamente el lector adecuado para la arquitectura del servidor, así que usted solo indica la dirección del servidor y la ruta al archivo de la base de datos."
              />
              <FaqItem
                number="7"
                question="¿Cómo inicia sesión Databasus en el servidor?"
                answer="Databasus inicia sesión por SSH con contraseña o con clave privada, incluida una clave protegida con frase de contraseña. Sirve cualquier usuario que pueda leer el archivo de la base de datos: no hacen falta root ni sudo."
              />
              <FaqItem
                number="8"
                question="¿Qué versiones de SQLite se admiten?"
                answer="Databasus respalda cualquier archivo de base de datos SQLite 3, incluidos los creados con versiones antiguas de SQLite. El lector lleva su propio motor de SQLite, así que no importa qué versión de SQLite haya instalada en el servidor, ni siquiera que no haya ninguna."
              />
              <FaqItem
                number="9"
                question="¿Puedo respaldar Vaultwarden, Uptime Kuma o n8n?"
                answer="Sí. Muchas aplicaciones autoalojadas guardan sus datos en SQLite: Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase y otras. Indique a Databasus dónde está el archivo de la base de datos en el host, por ejemplo en el directorio del volumen Docker de la aplicación, y lo respaldará según la programación sin detener la aplicación."
              />
              <FaqItem
                number="10"
                question="¿Qué contiene exactamente un respaldo?"
                answer="Una copia exacta, byte a byte, de la base de datos: todas las tablas, los índices y los índices de búsqueda de texto completo, los identificadores de fila, el tamaño de página, el identificador de aplicación y el número user_version que las aplicaciones usan para las migraciones de su esquema. Tras restaurarla, la aplicación ve exactamente la misma base de datos que tenía en el momento del respaldo."
              />
              <FaqItem
                number="11"
                question="¿Cómo se protegen las credenciales y los respaldos?"
                answer={
                  <>
                    Databasus implementa seguridad en varias capas:
                    <br />
                    <br />
                    <strong>1. Cifrado de credenciales:</strong> las contraseñas
                    del servidor, las claves privadas y sus frases de contraseña se cifran
                    con AES-256-GCM antes de almacenarse y la API nunca las
                    devuelve.
                    <br />
                    <br />
                    <strong>2. Cifrado de respaldos:</strong> cada archivo de
                    respaldo se cifra con una clave única derivada de la clave
                    maestra, el ID del respaldo y una sal aleatoria.
                    <br />
                    <br />
                    <strong>3. Acceso de solo lectura:</strong> Databasus solo lee
                    el archivo de la base de datos y nunca lo modifica.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="¿Qué tamaño puede tener una base de datos?"
                answer="Databasus envía la copia en streaming desde el servidor directamente a su almacenamiento, así que nunca guarda la base de datos completa en memoria ni hace copias temporales de ella. La copia se comprime con zstd en el servidor, lo que además reduce el tráfico en las bases de datos grandes."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="es" />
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
