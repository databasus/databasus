"use client";

import { useEffect, useState } from "react";
import type { Locale } from "@/app/i18n";
import { DesktopInstallation } from "./DesktopInstallation";
import { emptyReleases, fetchInstallationReleases } from "./installationReleases";
import { ServerInstallation } from "./ServerInstallation";

export type InstallationTexts = typeof INSTALLATION_TEXTS.en;

const INSTALLATION_TEXTS = {
  en: {
    title: "Install Databasus",
    servers: "For servers",
    desktops: "For desktops",
    automatedLabel: "Script",
    automatedDescription:
      "On Ubuntu or Debian, the script installs Docker and Compose if needed, sets up Databasus and starts it automatically after a reboot.",
    dockerDescription:
      "This command starts Databasus, saves your data in ./databasus-data and restarts the container after a reboot.",
    composeDescription: "Save this as docker-compose.yml, then run docker compose up -d.",
    helmDescription:
      "Install the Helm chart from the OCI registry. Choose how to access Databasus in Kubernetes.",
    aiDescription: "Send this prompt to your AI agent. It will ask for SSH access to your server.",
    prompt: "Prompt",
    withSudo: "With sudo",
    withoutSudo: "Without sudo",
    readMore: "Installation guide",
    copyFailed: "Select and copy the text manually.",
    latestRelease: "Latest release",
    chooseSystem: "Choose your system",
    suggestedSystem: "Suggested system: {system}",
    version: "Version",
    architecture: "Architecture",
    download: "Download",
    downloadFor: "Download for {system}",
    releases: "All releases",
  },
  ru: {
    title: "Установка Databasus",
    servers: "Для серверов",
    desktops: "Для компьютеров",
    automatedLabel: "Скрипт",
    automatedDescription:
      "В Ubuntu и Debian скрипт установит Docker и Compose, если их еще нет, настроит Databasus и включит автозапуск после перезагрузки.",
    dockerDescription:
      "Команда запустит Databasus, сохранит данные в ./databasus-data и включит автозапуск контейнера после перезагрузки.",
    composeDescription:
      "Сохраните конфигурацию в docker-compose.yml и выполните docker compose up -d.",
    helmDescription:
      "Установите Helm-чарт из OCI-реестра. Выберите способ доступа к Databasus в Kubernetes.",
    aiDescription: "Отправьте этот промпт ИИ-агенту. Он попросит доступ к серверу по SSH.",
    prompt: "Промпт",
    withSudo: "С sudo",
    withoutSudo: "Без sudo",
    readMore: "Инструкция по установке",
    copyFailed: "Выделите текст и скопируйте его вручную.",
    latestRelease: "Последняя версия",
    chooseSystem: "Выберите систему",
    suggestedSystem: "Рекомендуем выбрать {system}",
    version: "Версия",
    architecture: "Архитектура",
    download: "Скачать",
    downloadFor: "Скачать для {system}",
    releases: "Все версии",
  },
  es: {
    title: "Instalar Databasus",
    servers: "Para servidores",
    desktops: "Para escritorio",
    automatedLabel: "Script",
    automatedDescription:
      "En Ubuntu o Debian, el script instala Docker y Compose si hace falta, configura Databasus y activa el inicio automático al reiniciar el sistema.",
    dockerDescription:
      "Este comando inicia Databasus, guarda los datos en ./databasus-data y activa el inicio automático del contenedor al reiniciar el sistema.",
    composeDescription:
      "Guarde esta configuración en docker-compose.yml y ejecute docker compose up -d.",
    helmDescription:
      "Instale el chart de Helm desde el registro OCI. Elija cómo acceder a Databasus en Kubernetes.",
    aiDescription: "Envíe este mensaje a su agente de IA. Le pedirá acceso al servidor por SSH.",
    prompt: "Mensaje",
    withSudo: "Con sudo",
    withoutSudo: "Sin sudo",
    readMore: "Guía de instalación",
    copyFailed: "Seleccione y copie el texto manualmente.",
    latestRelease: "Última versión",
    chooseSystem: "Elija su sistema",
    suggestedSystem: "Sistema sugerido: {system}",
    version: "Versión",
    architecture: "Arquitectura",
    download: "Descargar",
    downloadFor: "Descargar para {system}",
    releases: "Todas las versiones",
  },
  pt: {
    title: "Instalar o Databasus",
    servers: "Para servidores",
    desktops: "Para computadores",
    automatedLabel: "Script",
    automatedDescription:
      "No Ubuntu ou Debian, o script instala o Docker e o Compose se necessário, configura o Databasus e ativa a inicialização automática após a reinicialização do sistema.",
    dockerDescription:
      "Este comando inicia o Databasus, salva os dados em ./databasus-data e reinicia o contêiner quando o sistema é reiniciado.",
    composeDescription:
      "Salve a configuração em docker-compose.yml e execute docker compose up -d.",
    helmDescription:
      "Instale o chart do Helm pelo registro OCI. Escolha como acessar o Databasus no Kubernetes.",
    aiDescription:
      "Envie este prompt ao seu agente de IA. Ele vai pedir acesso ao servidor por SSH.",
    prompt: "Prompt",
    withSudo: "Com sudo",
    withoutSudo: "Sem sudo",
    readMore: "Guia de instalação",
    copyFailed: "Selecione e copie o texto manualmente.",
    latestRelease: "Última versão",
    chooseSystem: "Escolha seu sistema",
    suggestedSystem: "Sistema sugerido: {system}",
    version: "Versão",
    architecture: "Arquitetura",
    download: "Baixar",
    downloadFor: "Baixar para {system}",
    releases: "Todas as versões",
  },
  fr: {
    title: "Installer Databasus",
    servers: "Pour les serveurs",
    desktops: "Pour les ordinateurs",
    automatedLabel: "Script",
    automatedDescription:
      "Sous Ubuntu ou Debian, le script installe Docker et Compose si nécessaire, configure Databasus et active son lancement automatique au redémarrage.",
    dockerDescription:
      "Cette commande lance Databasus, enregistre les données dans ./databasus-data et relance le conteneur au redémarrage.",
    composeDescription:
      "Enregistrez cette configuration dans docker-compose.yml, puis lancez docker compose up -d.",
    helmDescription:
      "Installez le chart Helm depuis le registre OCI. Choisissez le mode d’accès à Databasus dans Kubernetes.",
    aiDescription:
      "Envoyez ce message à votre agent IA. Il vous demandera un accès SSH au serveur.",
    prompt: "Message",
    withSudo: "Avec sudo",
    withoutSudo: "Sans sudo",
    readMore: "Guide d’installation",
    copyFailed: "Sélectionnez et copiez le texte manuellement.",
    latestRelease: "Dernière version",
    chooseSystem: "Choisissez votre système",
    suggestedSystem: "Système suggéré : {system}",
    version: "Version",
    architecture: "Architecture",
    download: "Télécharger",
    downloadFor: "Télécharger pour {system}",
    releases: "Toutes les versions",
  },
  zh: {
    title: "安装 Databasus",
    servers: "服务器",
    desktops: "桌面端",
    automatedLabel: "脚本",
    automatedDescription:
      "在 Ubuntu 或 Debian 上，脚本会按需安装 Docker 和 Compose，配置 Databasus 并设置开机自启。",
    dockerDescription:
      "这条命令会启动 Databasus，将数据保存在 ./databasus-data 目录下，并设置容器开机自启。",
    composeDescription: "将配置保存为 docker-compose.yml，然后运行 docker compose up -d。",
    helmDescription: "从 OCI 仓库安装 Helm Chart，选择在 Kubernetes 中访问 Databasus 的方式。",
    aiDescription: "将这段提示词发给 AI 智能体。它会请求通过 SSH 访问你的服务器。",
    prompt: "提示词",
    withSudo: "使用 sudo",
    withoutSudo: "不使用 sudo",
    readMore: "安装指南",
    copyFailed: "请手动选中并复制文本。",
    latestRelease: "最新版本",
    chooseSystem: "请选择系统",
    suggestedSystem: "推荐系统：{system}",
    version: "版本",
    architecture: "架构",
    download: "下载",
    downloadFor: "下载 {system} 版",
    releases: "所有版本",
  },
  id: {
    title: "Instal Databasus",
    servers: "Untuk server",
    desktops: "Untuk desktop",
    automatedLabel: "Skrip",
    automatedDescription:
      "Di Ubuntu atau Debian, skrip memasang Docker dan Compose jika perlu, menyiapkan Databasus, dan mengaturnya agar berjalan otomatis saat sistem dinyalakan ulang.",
    dockerDescription:
      "Perintah ini menjalankan Databasus, menyimpan data di ./databasus-data, dan menjalankan kembali kontainer saat sistem dinyalakan ulang.",
    composeDescription:
      "Simpan konfigurasi ini sebagai docker-compose.yml, lalu jalankan docker compose up -d.",
    helmDescription:
      "Instal chart Helm dari registri OCI. Pilih cara mengakses Databasus di Kubernetes.",
    aiDescription: "Kirim prompt ini ke agen AI. Agen akan meminta akses SSH ke server kamu.",
    prompt: "Prompt",
    withSudo: "Dengan sudo",
    withoutSudo: "Tanpa sudo",
    readMore: "Panduan instalasi",
    copyFailed: "Pilih dan salin teks secara manual.",
    latestRelease: "Versi terbaru",
    chooseSystem: "Pilih sistem operasi",
    suggestedSystem: "Sistem yang disarankan: {system}",
    version: "Versi",
    architecture: "Arsitektur",
    download: "Unduh",
    downloadFor: "Unduh untuk {system}",
    releases: "Semua versi",
  },
};

export function getAiInstallationDescription(lang: Locale | "en") {
  return INSTALLATION_TEXTS[lang].aiDescription;
}

export default function InstallationComponent({
  lang = "en",
  isGuide = false,
}: {
  lang?: Locale | "en";
  isGuide?: boolean;
}) {
  const texts = INSTALLATION_TEXTS[lang];
  const [releases, setReleases] = useState(emptyReleases);

  useEffect(() => {
    const controller = new AbortController();

    fetchInstallationReleases(controller.signal)
      .catch(() => emptyReleases)
      .then((available) => {
        if (!controller.signal.aborted) setReleases(available);
      });

    return () => controller.abort();
  }, []);

  const panels = (
    <div className="@container">
      <div className="grid items-start rounded-2xl border border-white/10 bg-[#14161b] @[660px]:grid-cols-2">
        <ServerInstallation
          texts={texts}
          lang={lang}
          versions={releases.serverVersions}
          isGuide={isGuide}
        />
        <DesktopInstallation texts={texts} releases={releases} />
      </div>
    </div>
  );

  if (isGuide) return <div data-installation-picker>{panels}</div>;

  return (
    <section id="installation" className="mx-auto max-w-[1248px] scroll-mt-24 px-4 md:px-6">
      <h2 className="mb-8 text-center text-3xl font-semibold tracking-tight md:mb-10 md:text-4xl lg:text-5xl">
        {texts.title}
      </h2>
      {panels}
    </section>
  );
}
