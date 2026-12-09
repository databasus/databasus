import type { Metadata } from "next";
import LandingFooterComponent from "@/app/components/LandingFooterComponent";
import LandingHeaderComponent from "@/app/components/LandingHeaderComponent";
import { OG_LOCALES, getLanguageAlternates, getLocalizedUrl } from "@/app/i18n";
import InstallationComponent from "@/app/components/InstallationComponent";

export const metadata: Metadata = {
  title: "Backup SQLite",
  description:
    "Ferramenta gratuita e open source para backups agendados de SQLite direto do seu servidor. Nada para instalar nele: cópias consistentes enquanto o seu app continua rodando, guardadas no S3, no Azure Blob Storage ou localmente. Notificações via Slack, Discord, Telegram. Criptografia AES-256.",
  keywords:
    "backup SQLite, ferramenta de backup SQLite, backup SQLite via SSH, backup SQLite agendado, automação de backup SQLite, backup SQLite S3, backup SQLite na nuvem, backup SQLite WAL, criptografia de backup SQLite, backup de arquivo de banco de dados SQLite, backup Vaultwarden, backup Uptime Kuma, backup n8n, backup de aplicativos auto-hospedados",
  robots: "index, follow",
  alternates: {
    canonical: getLocalizedUrl("pt", "sqlite-backup"),
    languages: getLanguageAlternates("sqlite-backup"),
  },
  openGraph: {
    type: "website",
    url: getLocalizedUrl("pt", "sqlite-backup"),
    title: "Backup SQLite",
    description:
      "Ferramenta gratuita e open source para backups agendados de SQLite direto do seu servidor. Cópias consistentes, armazenamento em nuvem, notificações e criptografia, sem instalar nada nele.",
    images: [
      {
        url: "https://databasus.com/images/index/dashboard.png",
        alt: "Interface do Databasus para gestão de backups SQLite",
        width: 980,
        height: 573,
      },
    ],
    siteName: "Databasus",
    locale: OG_LOCALES.pt,
  },
  twitter: {
    card: "summary_large_image",
    title: "Backup SQLite",
    description:
      "Ferramenta gratuita e open source para backups agendados de SQLite direto do seu servidor. Cópias consistentes, armazenamento em nuvem, notificações e criptografia, sem instalar nada nele.",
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
              "Ferramenta gratuita e open source para backups agendados de SQLite direto do seu servidor. Cópias consistentes, armazenamento em nuvem, notificações e criptografia, sem instalar nada nele.",
            url: getLocalizedUrl("pt", "sqlite-backup"),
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
              "Backups agendados de SQLite direto do seu servidor",
              "Nada para instalar no servidor do banco de dados",
              "Cópias consistentes enquanto o aplicativo continua rodando",
              "Bancos de dados SQLite nos modos WAL e rollback journal",
              "Vários destinos de armazenamento (S3, Azure Blob Storage, FTP, SFTP, NAS etc.)",
              "Notificações em tempo real (Slack, Telegram, Discord, Webhook, e-mail etc.)",
              "Monitoramento da disponibilidade do banco de dados SQLite",
              "Auto-hospedado via Docker",
              "Open source e gratuito",
              "Compressão zstd no servidor do banco de dados",
              "Criptografia AES-256-GCM dos arquivos de backup",
              "Download de um arquivo .db pronto para uso com um clique",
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
                name: "O que é o Databasus e como ele faz backup de bancos de dados SQLite?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "O Databasus é uma ferramenta de backup auto-hospedada com licença Apache 2.0. Ele se conecta ao servidor onde está o seu banco de dados SQLite, faz uma cópia consistente do arquivo e a guarda no armazenamento que você escolher. Agendamento, compressão, criptografia AES-256-GCM, notificações e retenção já vêm prontos, então você não precisa mais de tarefas cron nem de scripts shell.",
                },
              },
              {
                "@type": "Question",
                name: "Preciso instalar algo no servidor?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Não. O Databasus só precisa de acesso remoto ao servidor. A cada backup ele leva um pequeno leitor próprio, que se apaga assim que a cópia termina. O servidor não precisa de sqlite3, de agente nem de qualquer outro pacote.",
                },
              },
              {
                "@type": "Question",
                name: "Posso fazer backup com o meu aplicativo rodando?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Sim. O Databasus lê as páginas do banco de dados em uma única transação de leitura, então o backup é um retrato consistente do banco em um só momento, mesmo enquanto o aplicativo continua gravando. Um banco de dados no modo WAL fica totalmente disponível para o aplicativo durante o backup.",
                },
              },
              {
                "@type": "Question",
                name: "Como restauro o banco de dados a partir de um backup?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Baixe o backup com um clique. O Databasus descriptografa e descomprime o arquivo, e você recebe um arquivo .db pronto para uso, que qualquer ferramenta SQLite abre na hora. Para restaurar, pare o aplicativo, coloque o arquivo no lugar do banco de dados e inicie o aplicativo de novo.",
                },
              },
              {
                "@type": "Question",
                name: "Quais servidores são suportados?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "De qualquer servidor Linux com acesso remoto, em x86-64 ou ARM64: um VPS, um servidor dedicado, um servidor doméstico ou um Raspberry Pi. O Databasus escolhe automaticamente o leitor certo para a arquitetura do servidor.",
                },
              },
              {
                "@type": "Question",
                name: "Como as credenciais e os backups são protegidos?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "O Databasus aplica segurança em várias camadas: (1) Senhas do servidor, chaves privadas e passphrases são criptografadas com AES-256-GCM antes de serem armazenadas e nunca são devolvidas pela API; (2) Cada arquivo de backup é criptografado com uma chave única derivada da chave mestra, do ID do backup e de um salt aleatório; (3) O Databasus só lê o arquivo do banco de dados e nunca o altera.",
                },
              },
            ],
          }),
        }}
      />

      <LandingHeaderComponent
        lang="pt"
        sectionLinks={[
          { href: "#features", label: "Funcionalidades" },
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
                Ferramenta de backup SQLite
              </h1>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[720px] mx-auto mb-6 md:mb-10 px-2">
                O Databasus é uma ferramenta gratuita, open source e
                auto-hospedada para fazer backup de bancos de dados SQLite no
                próprio servidor onde eles estão. Nada para instalar nele: você
                recebe cópias
                consistentes enquanto o seu app continua rodando, guarda tudo no
                S3, no Azure Blob Storage ou localmente e baixa qualquer backup
                como um arquivo .db pronto para uso
              </p>

              <div className="flex flex-col sm:flex-row sm:flex-wrap items-center justify-center gap-2 sm:gap-2 max-w-[400px] mx-auto pb-0 sm:pb-[50px] lg:pb-0">
                <a
                  href="#installation"
                  className="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2 sm:px-5 sm:py-2.5 bg-white rounded-lg text-black font-medium hover:opacity-70 transition-opacity order-3"
                >
                  Auto-hospedagem via Docker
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
                  alt="Interface do Databasus para gestão de backups SQLite"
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
                <span className="text-sm font-medium">Visão geral</span>
              </div>

              <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                Tudo o que um backup confiável precisa
              </h2>

              <p className="text-sm sm:text-lg text-gray-200 max-w-[650px] mx-auto mb-8 md:mb-10">
                Com o Databasus, o backup de SQLite cabe em poucos campos de um
                formulário web: o endereço do servidor e o caminho do arquivo do
                banco de dados. Agendamento, armazenamento em nuvem, notificações e
                criptografia AES-256-GCM já vêm junto. Ideal para aplicativos
                auto-hospedados, projetos pessoais e serviços em produção que
                guardam os dados em SQLite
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
                  Backups agendados
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/backup-step-1.svg"
                    alt="Configuração de backups SQLite agendados"
                    className="w-full h-full object-contain rounded-lg"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Faça backup dos bancos de dados SQLite nos horários que
                  combinam com o seu app. Escolha intervalos por hora, diários,
                  semanais, mensais ou use expressões cron para controlar o
                  horário com precisão
                </p>
              </div>

              {/* Card 2: Configurable health checks */}
              <div className="border-b lg:border-r border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  2
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Monitoramento de disponibilidade
                </h3>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-healthcheck.svg"
                    alt="Verificações de disponibilidade do SQLite"
                    className="w-full h-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base mb-3">
                  O Databasus verifica regularmente se o servidor responde e se
                  o arquivo do banco de dados está no lugar. Seja
                  notificado quando o servidor ou o arquivo ficar indisponível
                </p>

                <p className="text-gray-400 text-sm md:text-base">
                  Defina intervalos de verificação (a cada minuto, a cada 5
                  minutos etc.) e limites de falhas antes de marcar o banco de
                  dados como indisponível
                </p>
              </div>

              {/* Card 3: Many destinations to store */}
              <div className="border-b md:border-r lg:border-r-0 border-[#ffffff20] p-5 md:p-6 col-span-1">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  3
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Guarde as cópias onde quiser
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Mantenha os backups SQLite localmente, em armazenamento
                  compatível com S3, no Azure Blob Storage, em FTP, NAS ou em
                  outros destinos. Os seus dados ficam sob o seu controle.{" "}
                  <a
                    href="/pt/storages"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Ver todos →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-destinations.svg"
                    alt="Destinos de armazenamento de backups SQLite"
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
                  Notificações de backup
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4 md:mb-5">
                  Receba alertas quando os backups SQLite terminarem ou falharem.
                  Envie notificações para o chat da sua equipe ou para canais
                  pessoais.{" "}
                  <a
                    href="/pt/notifiers"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Ver todos →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-notifications.svg"
                    alt="Notificações de backups SQLite"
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
                  Auto-hospedado via Docker
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Execute o Databasus na sua própria infraestrutura. As
                  credenciais do servidor e os dados de backup ficam em servidores que
                  você controla. Instale em cerca de 2 minutos via script, Docker
                  ou Kubernetes
                </p>

                <div className="flex">
                  <img
                    src="/images/index/feature-deploy.svg"
                    alt="Instalação via Docker"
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
                  Open source e gratuito
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  O Databasus é totalmente open source com licença Apache 2.0.
                  Inspecione cada linha de código e faça fork. Gratuito
                  para uso pessoal e empresarial
                </p>
                <div>
                  <img
                    src="/images/index/feature-github.svg"
                    alt="Open source no GitHub"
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
                    Nada para instalar no servidor
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    O Databasus só precisa de acesso remoto com senha ou chave
                    privada. Sem agente, sem sqlite3 e sem pacotes no seu
                    servidor: o leitor chega junto com cada backup e se apaga
                    quando a cópia termina
                  </p>

                  <div>
                    <img
                      src="/images/index/database-sqlite.svg"
                      alt="Banco de dados SQLite"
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
                    Segurança
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base mb-4">
                    Senhas do servidor e chaves privadas são criptografadas com
                    AES-256-GCM antes de serem armazenadas. Cada backup é
                    criptografado com uma chave única. O Databasus só lê o
                    arquivo do banco de dados e nunca o altera.{" "}
                    <a
                      href="/pt/security"
                      className="text-blue-500 hover:text-blue-600 font-medium"
                    >
                      Saiba mais →
                    </a>
                  </p>

                  <div>
                    <img
                      src="/images/index/feature-encryption.svg"
                      alt="Segurança dos backups SQLite"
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
                    Gestão de acesso
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    para equipes
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-access-management.svg"
                    alt="Gestão de acesso a backups SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Controle quem pode ver ou administrar os bancos de dados
                  SQLite. Crie espaços de trabalho para projetos diferentes.
                  Atribua papéis de visualizador, editor ou administrador.{" "}
                  <a
                    href="/pt/access-management#settings"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Saiba mais →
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
                    Logs de auditoria
                  </h3>

                  <div className="px-2 py-1 rounded border border-[#ffffff20] text-sm font-medium ml-2">
                    para equipes
                  </div>
                </div>

                <div className="mb-4 md:mb-5">
                  <img
                    src="/images/index/feature-audit-logs.svg"
                    alt="Logs de auditoria de backups SQLite"
                    className="w-full"
                    loading="lazy"
                  />
                </div>

                <p className="text-gray-400 text-sm md:text-base">
                  Acompanhe todas as atividades: downloads de backups, mudanças
                  de agendamento, alterações de configuração. Veja quem fez o
                  quê e quando, para compliance e prestação de contas.{" "}
                  <a
                    href="/pt/access-management#audit-logs"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Saiba mais →
                  </a>
                </p>
              </div>

              {/* Card 10: Security - Mobile/Tablet only */}
              <div className="border-b border-[#ffffff20] p-5 md:p-6 col-span-1 lg:hidden">
                <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
                  10
                </div>

                <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
                  Segurança
                </h3>

                <p className="text-gray-400 text-sm md:text-base mb-4">
                  Senhas do servidor e chaves privadas são criptografadas com
                  AES-256-GCM antes de serem armazenadas. Cada backup é
                  criptografado com uma chave única. O Databasus só lê o arquivo
                  do banco de dados e nunca o altera.{" "}
                  <a
                    href="/pt/security"
                    className="text-blue-500 hover:text-blue-600 font-medium"
                  >
                    Saiba mais →
                  </a>
                </p>

                <div>
                  <img
                    src="/images/index/feature-encryption.svg"
                    alt="Segurança dos backups SQLite"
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
                    Do VPS ao Raspberry Pi
                  </h3>

                  <p className="text-gray-400 text-sm md:text-base">
                    O Databasus faz backup de SQLite em qualquer servidor Linux
                    com acesso remoto: um VPS, um servidor dedicado, um
                    servidor doméstico ou um Raspberry Pi. x86-64 e ARM64 são
                    suportados, e o Databasus escolhe automaticamente o leitor
                    certo para o servidor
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
                  Como funciona
                </h2>

                <div className="space-y-4 text-gray-200 text-sm sm:text-base">
                  <p>
                    O Databasus se conecta ao seu servidor via{" "}
                    <strong>SSH</strong> e copia o banco de dados no próprio
                    servidor. Cada backup passa pelas mesmas etapas:
                  </p>

                  <ul className="list-disc list-inside space-y-2 text-gray-400">
                    <li>
                      um pequeno leitor chega ao servidor e se apaga quando a
                      cópia termina
                    </li>
                    <li>
                      o leitor lê as páginas do banco de dados em uma única
                      transação de leitura, então a cópia mostra o banco em um só
                      momento, incluindo as alterações recentes do arquivo{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        -wal
                      </code>
                    </li>
                    <li>
                      a cópia é comprimida com{" "}
                      <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                        zstd
                      </code>{" "}
                      no próprio servidor, então menos dados trafegam pela rede
                    </li>
                    <li>
                      o Databasus envia a cópia em streaming para o seu
                      armazenamento, com criptografia AES-256-GCM opcional
                    </li>
                  </ul>

                  <p className="text-gray-400">
                    O backup é uma cópia byte a byte do banco de dados: tabelas,
                    índices, índices de busca de texto completo, IDs de linha, o
                    tamanho de página e o{" "}
                    <code className="bg-[#1f2937] px-1.5 py-0.5 rounded text-sm">
                      user_version
                    </code>{" "}
                    que o seu app usa nas migrações. Baixe como arquivo .db e ele
                    já está pronto para uso.
                  </p>

                  <div className="pt-2">
                    <p className="text-white font-medium mb-2">
                      Funciona com apps como:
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
                    alt="Banco de dados SQLite"
                    className="w-[120px] h-[120px] md:w-[150px] md:h-[150px] mb-4"
                    loading="lazy"
                  />
                  <p className="text-center text-gray-400 text-sm md:text-base">
                    Cópias consistentes com compressão zstd, criptografia e
                    armazenamento em nuvem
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
                  <span className="text-sm font-medium">Comece agora</span>
                </div>

                <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-4 md:mb-6">
                  Como instalar?
                </h2>

                <p className="text-sm sm:text-base md:text-lg text-gray-200 max-w-[550px] mx-auto">
                  O Databasus suporta vários métodos de instalação. Instale no seu
                  VPS, na sua máquina local ou em um cluster Kubernetes em cerca
                  de 2 minutos. A mesma instalação funciona para backups de
                  SQLite, PostgreSQL, MySQL, MariaDB e MongoDB
                </p>
              </div>

              <InstallationComponent lang="pt" />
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
                Perguntas frequentes
              </h2>

              <p className="text-base md:text-lg text-gray-200 max-w-[600px] mx-auto">
                Perguntas comuns sobre backup de bancos de dados SQLite com o
                Databasus. Se tiver outras dúvidas, junte-se à nossa comunidade
                no Telegram
              </p>
            </div>
          </div>

          <div className="mx-auto w-full max-w-[1000px] 2xl:max-w-[1200px]">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-8">
              <FaqItem
                number="1"
                question="O que é o Databasus e como ele faz backup de bancos de dados SQLite?"
                answer="O Databasus é uma ferramenta de backup auto-hospedada com licença Apache 2.0. Ele se conecta ao servidor onde está o seu banco de dados SQLite, faz uma cópia consistente do arquivo e a guarda no armazenamento que você escolher: S3, Azure Blob Storage, FTP, NAS ou localmente. Agendamento, compressão, criptografia AES-256-GCM, notificações (Slack, Discord, Telegram) e retenção já vêm prontos, então você não precisa mais de tarefas cron nem de scripts shell."
              />
              <FaqItem
                number="2"
                question="Preciso instalar algo no servidor?"
                answer="Não. O Databasus só precisa de acesso remoto ao servidor. A cada backup ele leva um pequeno leitor próprio, que se apaga assim que a cópia termina. O servidor não precisa de sqlite3, de agente nem de qualquer outro pacote, então ele continua exatamente como você o configurou."
              />
              <FaqItem
                number="3"
                question="Posso fazer backup com o meu aplicativo rodando?"
                answer="Sim. O Databasus lê as páginas do banco de dados em uma única transação de leitura, então o backup é um retrato consistente do banco em um só momento, mesmo enquanto o aplicativo continua gravando. Um banco de dados no modo WAL fica totalmente disponível para o aplicativo durante o backup, e você nunca precisa parar o app para fazer backup."
              />
              <FaqItem
                number="4"
                question="O modo WAL é suportado?"
                answer="Sim. O Databasus faz backup de bancos de dados nos modos WAL e rollback journal. No modo WAL, as alterações que o aplicativo já confirmou, mas que o SQLite ainda não transferiu para o arquivo principal, também entram no backup, então a cópia sempre corresponde ao que o aplicativo vê."
              />
              <FaqItem
                number="5"
                question="Como restauro o banco de dados a partir de um backup?"
                answer="Baixe o backup com um clique. O Databasus descriptografa e descomprime o arquivo, e você recebe um arquivo .db pronto para uso, que qualquer ferramenta SQLite abre na hora. Para restaurar, pare o aplicativo, coloque o arquivo no lugar do banco de dados e inicie o aplicativo de novo. O mesmo arquivo serve para consultar dados ou para levar o app para outro servidor."
              />
              <FaqItem
                number="6"
                question="Quais servidores são suportados?"
                answer="De qualquer servidor Linux com acesso remoto, em x86-64 ou ARM64: um VPS, um servidor dedicado, um servidor doméstico ou um Raspberry Pi. O Databasus escolhe automaticamente o leitor certo para a arquitetura do servidor, então você só informa o endereço do servidor e o caminho do arquivo do banco de dados."
              />
              <FaqItem
                number="7"
                question="Como o Databasus entra no servidor?"
                answer="O Databasus entra via SSH com senha ou com chave privada, inclusive uma chave protegida por passphrase. Serve qualquer usuário que consiga ler o arquivo do banco de dados: root e sudo não são necessários."
              />
              <FaqItem
                number="8"
                question="Quais versões do SQLite são suportadas?"
                answer="O Databasus faz backup de qualquer arquivo de banco de dados SQLite 3, inclusive arquivos criados por versões antigas do SQLite. O leitor traz o próprio motor SQLite, então não importa qual versão do SQLite está instalada no servidor, nem se ela está instalada."
              />
              <FaqItem
                number="9"
                question="Posso fazer backup do Vaultwarden, do Uptime Kuma ou do n8n?"
                answer="Sim. Muitos aplicativos auto-hospedados guardam os dados em SQLite: Vaultwarden, Uptime Kuma, n8n, Gitea, Grafana, Home Assistant, PocketBase e outros. Indique ao Databasus o arquivo do banco de dados no host, por exemplo no diretório do volume Docker do app, e ele faz o backup no horário agendado sem parar o app."
              />
              <FaqItem
                number="10"
                question="O que exatamente um backup contém?"
                answer="Uma cópia byte a byte do banco de dados: todas as tabelas, índices e índices de busca de texto completo, os IDs de linha, o tamanho de página, o ID do aplicativo e o número user_version que os apps usam nas migrações de esquema. Depois de uma restauração, o aplicativo vê exatamente o mesmo banco de dados que tinha no momento do backup."
              />
              <FaqItem
                number="11"
                question="Como as credenciais e os backups são protegidos?"
                answer={
                  <>
                    O Databasus aplica segurança em várias camadas:
                    <br />
                    <br />
                    <strong>1. Criptografia de credenciais:</strong> senhas do
                    servidor, chaves privadas e passphrases são criptografadas com
                    AES-256-GCM antes de serem armazenadas e nunca são devolvidas
                    pela API.
                    <br />
                    <br />
                    <strong>2. Criptografia de backups:</strong> cada arquivo de
                    backup é criptografado com uma chave única derivada da chave
                    mestra, do ID do backup e de um salt aleatório.
                    <br />
                    <br />
                    <strong>3. Acesso somente leitura:</strong> o Databasus só lê
                    o arquivo do banco de dados e nunca o altera.
                  </>
                }
              />
              <FaqItem
                number="12"
                question="Qual o tamanho máximo do banco de dados?"
                answer="O Databasus envia a cópia em streaming direto do servidor para o seu armazenamento, então nunca mantém o banco de dados inteiro na memória nem faz cópias temporárias dele. A cópia é comprimida com zstd no próprio servidor, o que também reduz o tráfego de bancos de dados grandes."
              />
            </div>
          </div>
        </section>
      </main>

      <LandingFooterComponent lang="pt" />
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
