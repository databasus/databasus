import type { Locale } from "@/app/i18n";

export const TABLE_OF_CONTENTS_LABELS: Record<Locale | "en", string> = {
  en: "On This Page",
  ru: "On This Page",
  es: "On This Page",
  pt: "On This Page",
  zh: "On This Page",
  fr: "On This Page",
  id: "Di halaman ini",
};

export const LANGUAGE_SELECTOR_LABELS: Record<Locale | "en", string> = {
  en: "Select language",
  ru: "Select language",
  es: "Select language",
  pt: "Select language",
  zh: "Select language",
  fr: "Select language",
  id: "Pilih bahasa",
};

export interface LandingLabels {
  logoAlt: string;
  docs: string;
  community: string;
  socialMedia: string;
  backups: string;
  resources: string;
  starOnGithub: string;
  postgresqlBackup: string;
  mysqlBackup: string;
  mongodbBackup: string;
  sqliteBackup: string;
  documentation: string;
  developer: string;
  privacy: string;
  termsOfUse: string;
  copyright: string;
}

export const LANDING_LABELS: Record<Locale | "en", LandingLabels> = {
  id: {
    logoAlt: "Logo Databasus",
    docs: "Dokumentasi",
    community: "Komunitas",
    socialMedia: "Media sosial",
    backups: "Backup",
    resources: "Sumber daya",
    starOnGithub: "Beri bintang di GitHub, dukunganmu sangat berarti ❤️",
    postgresqlBackup: "Backup PostgreSQL",
    mysqlBackup: "Backup MySQL dan MariaDB",
    mongodbBackup: "Backup MongoDB",
    sqliteBackup: "Backup SQLite",
    documentation: "Dokumentasi",
    developer: "Pengembang",
    privacy: "Privasi",
    termsOfUse: "Ketentuan penggunaan",
    copyright: "© 2026 Databasus Inc. Hak cipta dilindungi.",
  },
  en: {
    logoAlt: "Databasus logo",
    docs: "Docs",
    community: "Community",
    socialMedia: "Social media",
    backups: "Backups",
    resources: "Resources",
    starOnGithub: "Star on GitHub, it's really important ❤️",
    postgresqlBackup: "PostgreSQL backup",
    mysqlBackup: "MySQL and MariaDB backup",
    mongodbBackup: "MongoDB backup",
    sqliteBackup: "SQLite backup",
    documentation: "Documentation",
    developer: "Developer",
    privacy: "Privacy",
    termsOfUse: "Terms of use",
    copyright: "© 2026 Databasus Inc. All rights reserved.",
  },
  ru: {
    logoAlt: "Логотип Databasus",
    docs: "Документация",
    community: "Сообщество",
    socialMedia: "Соцсети",
    backups: "Бекапы",
    resources: "Ресурсы",
    starOnGithub: "Поддержать проект звездой  ❤️",
    postgresqlBackup: "Резервное копирование PostgreSQL",
    mysqlBackup: "Резервное копирование MySQL и MariaDB",
    mongodbBackup: "Резервное копирование MongoDB",
    sqliteBackup: "Резервное копирование SQLite",
    documentation: "Документация",
    developer: "Разработчик",
    privacy: "Конфиденциальность",
    termsOfUse: "Условия использования",
    copyright: "© 2026 Databasus Inc. Все права защищены.",
  },
  es: {
    logoAlt: "Logotipo de Databasus",
    docs: "Documentación",
    community: "Comunidad",
    socialMedia: "Redes sociales",
    backups: "Copias de seguridad",
    resources: "Recursos",
    starOnGithub: "Deje una estrella en GitHub ❤️",
    postgresqlBackup: "Copia de seguridad de PostgreSQL",
    mysqlBackup: "Copia de seguridad de MySQL y MariaDB",
    mongodbBackup: "Copia de seguridad de MongoDB",
    sqliteBackup: "Copia de seguridad de SQLite",
    documentation: "Documentación",
    developer: "Desarrollador",
    privacy: "Privacidad",
    termsOfUse: "Términos de uso",
    copyright: "© 2026 Databasus Inc. Todos los derechos reservados.",
  },
  pt: {
    logoAlt: "Logotipo do Databasus",
    docs: "Docs",
    community: "Comunidade",
    socialMedia: "Redes sociais",
    backups: "Backups",
    resources: "Recursos",
    starOnGithub: "Dê uma estrela no GitHub ❤️",
    postgresqlBackup: "Backup PostgreSQL",
    mysqlBackup: "Backup MySQL e MariaDB",
    mongodbBackup: "Backup MongoDB",
    sqliteBackup: "Backup SQLite",
    documentation: "Documentação",
    developer: "Desenvolvedor",
    privacy: "Privacidade",
    termsOfUse: "Termos de uso",
    copyright: "© 2026 Databasus Inc. Todos os direitos reservados.",
  },
  zh: {
    logoAlt: "Databasus logo",
    docs: "文档",
    community: "社区",
    socialMedia: "社交媒体",
    backups: "备份",
    resources: "资源",
    starOnGithub: "在 GitHub 上点个 Star ❤️",
    postgresqlBackup: "PostgreSQL 备份",
    mysqlBackup: "MySQL 和 MariaDB 备份",
    mongodbBackup: "MongoDB 备份",
    sqliteBackup: "SQLite 备份",
    documentation: "文档",
    developer: "开发者",
    privacy: "隐私政策",
    termsOfUse: "使用条款",
    copyright: "© 2026 Databasus Inc. 保留所有权利。",
  },
  fr: {
    logoAlt: "Logo Databasus",
    docs: "Docs",
    community: "Communauté",
    socialMedia: "Réseaux sociaux",
    backups: "Sauvegardes",
    resources: "Ressources",
    starOnGithub: "Mettez une étoile sur GitHub ❤️",
    postgresqlBackup: "Sauvegarde PostgreSQL",
    mysqlBackup: "Sauvegarde MySQL et MariaDB",
    mongodbBackup: "Sauvegarde MongoDB",
    sqliteBackup: "Sauvegarde SQLite",
    documentation: "Documentation",
    developer: "Développeur",
    privacy: "Confidentialité",
    termsOfUse: "Conditions d'utilisation",
    copyright: "© 2026 Databasus Inc. Tous droits réservés.",
  },
};
