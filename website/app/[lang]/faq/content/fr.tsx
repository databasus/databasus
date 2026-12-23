import type { Metadata } from "next";
import { OG_LOCALES, getLanguageAlternates, getLocalizedHref, getLocalizedUrl } from "@/app/i18n";
import DocsNavbarComponent from "@/app/components/DocsNavbarComponent";
import DocsSidebarComponent from "@/app/components/DocsSidebarComponent";
import DocTableOfContentComponent from "@/app/components/DocTableOfContentComponent";
import { CopyButton } from "@/app/components/CopyButton";

export const metadata: Metadata = {
  title: "FAQ - Questions fréquentes | Databasus",
  description:
    "Questions fréquentes sur Databasus, outil de sauvegarde PostgreSQL avec prise en charge de MySQL, MariaDB et MongoDB. Apprenez à sauvegarder des bases localhost, comprendre les formats de backup, les méthodes de compression et plus encore.",
  keywords: [
    "FAQ Databasus",
    "questions sauvegarde PostgreSQL",
    "sauvegarde base de données localhost",
    "formats de sauvegarde",
    "compression pg_dump",
    "compression zstd",
    "aide sauvegarde PostgreSQL",
    "guide de sauvegarde de bases de données",
  ],
  openGraph: {
    title: "FAQ - Questions fréquentes | Databasus",
    description:
      "Questions fréquentes sur Databasus, outil de sauvegarde PostgreSQL avec prise en charge de MySQL, MariaDB et MongoDB. Apprenez à sauvegarder des bases localhost, comprendre les formats de backup, les méthodes de compression et plus encore.",
    type: "article",
    url: getLocalizedUrl("fr", "faq"),
    locale: OG_LOCALES.fr,
  },
  twitter: {
    card: "summary",
    title: "FAQ - Questions fréquentes | Databasus",
    description:
      "Questions fréquentes sur Databasus, outil de sauvegarde PostgreSQL avec prise en charge de MySQL, MariaDB et MongoDB. Apprenez à sauvegarder des bases localhost, comprendre les formats de backup, les méthodes de compression et plus encore.",
  },
  alternates: {
    canonical: getLocalizedUrl("fr", "faq"),
    languages: getLanguageAlternates("faq"),
  },
  robots: "index, follow",
};

export default function FAQPage() {
  const startupRecoveryCommand = `docker run -d \\
  --name databasus \\
  -p 4005:4005 \\
  -v ./databasus-data:/databasus-data \\
  -e RECOVERY_DUMP_PATH=/databasus-data/recovery/backup.dbbackup \\
  -e RECOVERY_MASTER_KEY_PATH=/databasus-data/recovery/master.key \\
  --restart unless-stopped \\
  databasus/databasus:<version>`;

  return (
    <>
      {/* JSON-LD Structured Data */}
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "FAQPage",
            mainEntity: [
              {
                "@type": "Question",
                name: "Pourquoi Databasus n'utilise-t-il pas le format de dump SQL brut pour les sauvegardes logiques PostgreSQL ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Pour les sauvegardes logiques, Databasus utilise le format custom de pg_dump avec compression zstd, car des tests approfondis ont montré que c'est le plus efficace en vitesse de sauvegarde et de restauration. Le format custom avec compression zstd niveau 5 offre le meilleur équilibre entre vitesse de création du backup, vitesse de restauration et taille des fichiers.",
                },
              },
              {
                "@type": "Question",
                name: "Où Databasus est-il installé ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus est installé dans /opt/databasus/",
                },
              },
              {
                "@type": "Question",
                name: "Comment fonctionnent les sauvegardes physiques et PITR (Point-in-Time Recovery) ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus exécute les sauvegardes physiques à distance depuis son propre hôte, en se connectant à votre PostgreSQL via le protocole de réplication standard, donc rien n'est à installer sur le serveur de base de données. Les bases dans des réseaux fermés peuvent être atteintes par un tunnel SSH. Les sauvegardes physiques utilisent la pile native de PostgreSQL 17 : sauvegardes complètes via pg_basebackup, incrémentales par blocs via pg_basebackup --incremental pilotées par les résumés WAL côté serveur (summarize_wal = on), et streaming WAL continu via pg_receivewal. Les sauvegardes physiques exigent PostgreSQL 17 ou plus récent ; sur les versions antérieures, on utilise les sauvegardes logiques pg_dump. Pour restaurer à un instant donné, pg_combinebackup reconstruit un répertoire de données exécutable à partir de la sauvegarde complète et de sa chaîne d'incrémentales, puis PostgreSQL rejoue les WAL jusqu'à l'instant cible choisi, avec une restauration possible à n'importe quelle seconde entre deux sauvegardes. L'interface Databasus donne des instructions pas à pas pour restaurer vers un hôte ou une base Docker, soit avec un script prêt à l'emploi qui fait de la restauration une seule commande, soit en téléchargeant les backups et en reconstruisant vous-même la chaîne de parties complètes, incrémentales et WAL. Les incrémentales et les WAL sont optionnels : vous pouvez ne faire qu'une sauvegarde complète, et les WAL ne sont pas obligatoires. Nous utilisons les sauvegardes natives de PostgreSQL 17 parce qu'elles réutilisent la mécanique de sauvegarde éprouvée de PostgreSQL au lieu de la réinventer et offrent une perte de données quasi nulle.",
                },
              },
              {
                "@type": "Question",
                name: "Pourquoi Databasus a-t-il abandonné les sauvegardes par agent ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Une version antérieure de Databasus fournissait un agent de sauvegarde : un binaire qui tournait sur l'hôte de la base pour streamer les WAL et créer des sauvegardes physiques en local. Cette première implémentation s'est révélée être une erreur et a été supprimée. C'était une implémentation naïve qui ne faisait que copier les WAL par-dessus des sauvegardes complètes, avec un RTO long à la clé. Les utilisateurs devaient configurer à la fois Databasus et un agent séparé, alors que tout faire à distance depuis un seul endroit est bien plus simple. Comme l'agent vivait en dehors du système principal, il était difficile de couvrir tous les cas de test. Un agent ne résout en réalité qu'un seul problème : atteindre une base inaccessible de l'extérieur. Pour 99 % des utilisateurs, c'est déjà réglé en exécutant Databasus dans le réseau privé ou en se connectant via SSH. L'agent réinventait donc la roue et compliquait inutilement un problème simple. Il ne pouvait pas non plus tourner sur les bases managées comme RDS et Cloud SQL, qui interdisent les installations sur l'hôte mais exposent déjà le protocole de réplication : un chemin distant était donc nécessaire de toute façon. Il apportait enfin de nombreux cas limites : connexions interrompues, mises à jour de l'agent, collecte des journaux d'un processus séparé. Moins un système a de pièces mobiles, plus il est fiable au quotidien. Les sauvegardes physiques s'exécutent maintenant à distance depuis l'hôte Databasus. Les backups existants restent en sécurité : si vous mettez à jour depuis une version qui a encore des sauvegardes par agent, Databasus ne le fera pas silencieusement. Il vous avertit du changement et vous laisse soit rester sur la version prise en charge 3.42.0, soit supprimer vous-même les anciennes sauvegardes par agent avant la mise à jour. L'implémentation par agent reste disponible jusqu'à la version 3.42.0 et continuera de fonctionner pendant longtemps.",
                },
              },
              {
                "@type": "Question",
                name: "Comment sauvegarder Databasus lui-même ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Databasus est conçu pour rester récupérable même si son propre serveur est perdu ou corrompu. Il peut sauvegarder sa propre base interne : comptes, paramètres, identifiants chiffrés des bases de données, stockages et canaux de notification, planifications et catalogue des sauvegardes. Cette sauvegarde est activée par défaut. Une copie chiffrée avec la clé maîtresse part vers les mêmes stockages que les sauvegardes de vos bases, sans rien à configurer. Pour écarter certains stockages, excluez-les dans Databasus settings → Databasus backups. Pour choisir vous-même les stockages, désactivez-y « Back up to every storage ». Le fichier ne contient ni la clé maîtresse ni les fichiers de sauvegarde de vos bases : conservez donc la clé maîtresse séparément. Databasus vous demande de la télécharger, et elle correspond aussi au fichier . /databasus-data/secret. key sur l'hôte. Conservez-la comme les codes de récupération de l'authentification à deux facteurs : en lieu sûr, hors du serveur Databasus. La restauration exige le fichier de sauvegarde, sa clé maîtresse et exactement la même version de Databasus, patch compris. Soit vous placez les deux fichiers dans le répertoire de données monté et démarrez Databasus avec RECOVERY_DUMP_PATH et RECOVERY_MASTER_KEY_PATH sur un serveur sans comptes ni paramètres modifiés, soit vous importez le fichier et collez la clé dans Databasus settings → Databasus backups, ce qui remplace l'installation actuelle. Arrêtez l'ancienne installation avant de restaurer. L'installation restaurée lance aussitôt ses sauvegardes, ses notifications et ses écritures dans les stockages : deux installations en marche écriraient donc dans les mêmes stockages et les mêmes bases.",
                },
              },
              {
                "@type": "Question",
                name: "Comment Databasus est-il soutenu par les programmes open source d'Anthropic et d'OpenAI ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "En mars 2026, Databasus a été accepté à la fois dans Claude for Open Source d'Anthropic et Codex for Open Source d'OpenAI. Être soutenu par ces programmes est un signal de fiabilité : le projet a été évalué de manière indépendante et reconnu par des leaders du secteur comme une infrastructure open source critique méritant d'être soutenue.",
                },
              },
              {
                "@type": "Question",
                name: "Comment l’IA est-elle utilisée dans le développement de Databasus ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "L’IA nous aide à développer Databasus, de la planification et de l’implémentation aux tests et à la documentation. Les personnes définissent l’orientation et prennent les décisions finales. Une personne lit chaque ligne de code avant l’intégration d’un changement. Nous utilisons le développement guidé par les spécifications (SDD) avec OpenSpec pour convenir du comportement avant l’implémentation. Une revue indépendante à chaque étape Les hooks automatiques lancent des sessions de revue séparées avec un accès au dépôt en lecture seule. Chaque agent inspecte le code concerné et rend ses propres conclusions. L’agent chargé de l’implémentation ne peut pas approuver son propre travail. La revue commence avant l’implémentation. Des agents de planification séparés cherchent des solutions plus simples, vérifient les noms proposés et évaluent la conception. Ils vérifient aussi la cohérence entre les exigences et les tâches de vérification. Revue du code : Recherche de bugs, de cas limites oubliés, d’erreurs de gestion des échecs, de conditions de course, de fuites de ressources et de problèmes de sécurité. Revue des exigences : Recherche de l’implémentation et des tests de chaque exigence. Vérification que les tests démontrent le comportement promis. Revue d’architecture : Vérification des frontières entre modules, du sens des dépendances, de la propriété des données, des migrations et des règles d’API. Revue de la structure du code : Vérification des noms, des responsabilités des fichiers et fonctions, des commentaires et de la lisibilité. Revue des tests : Évaluation de leur capacité à détecter un comportement absent ou une régression. Vérification des attentes de conditions, du nettoyage et des preuves de vérification. Revue de la documentation et des tâches : Vérification de la cohérence avec le code, de l’achèvement des tâches et des preuves des contrôles déclarés. Les revues complètes d’implémentation s’exécutent en parallèle. Chaque spécification modifiée a son propre agent de revue des exigences. L’architecture, les tests et la documentation ont des agents séparés. Un changement portant sur deux spécifications reçoit donc cinq agents de revue complète. Les problèmes bloquants empêchent l’acceptation du travail. L’agent chargé de l’implémentation les corrige ou explique pourquoi un signalement est erroné. Un agent de suivi vérifie cette résolution et les modifications suivantes. Une revue qui n’a pas pu s’exécuter ne compte pas comme réussie. Contrôles automatiques et restaurations réelles La revue indépendante s’accompagne de contrôles automatiques stricts. golangci-lint et notre analyseur d’architecture vérifient les dépendances du backend, les frontières entre modules et les règles de migration. Les contrôles d’API valident les contrats OpenAPI et le code généré. Le frontend vérifie TypeScript, React, les imports entre couches, les styles et la localisation. Ruff et ty vérifient le formatage, les règles de code et les types Python. ShellCheck vérifie les scripts shell et actionlint, les workflows GitHub Actions. Les hooks de pré-commit vérifient les fichiers concernés du backend, du frontend et de Python sans les réécrire. L’analyse statique s’exécute aussi dans la CI. Les tests vérifient des comportements réels. Le backend est testé par l’API de l’application et les moteurs, avec de vraies bases de données en conteneurs. Les scénarios de bout en bout créent des sauvegardes, les restaurent et vérifient les données restaurées. D’autres tests couvrent les mises à niveau, les écrans du frontend et les parcours dans le navigateur avec des comparaisons visuelles. Les contrôles sont choisis selon le changement. Les suites obligatoires de publication s’exécutent sur amd64 et arm64. L’agent chargé de l’implémentation exécute les analyseurs et les tests requis avant la revue. Les agents de revue inspectent les preuves sans relancer ces commandes. Avant la publication, CodeQL et Semgrep analysent le code, Gitleaks recherche les secrets et les dépendances sont vérifiées pour détecter les vulnérabilités. Trivy analyse les images de conteneur et les Dockerfiles. Les contrôles CI obligatoires doivent réussir avant la publication.",
                },
              },
              {
                "@type": "Question",
                name: "Existe-t-il une communauté Databasus ?",
                acceptedAnswer: {
                  "@type": "Answer",
                  text: "Oui. La communauté Databasus échange sur Telegram (https://t.me/databasus_community) et Discord (https://databasus.com/discord). Vous pouvez y poser vos questions, raconter comment vous utilisez Databasus, discuter des fonctionnalités et découvrir les nouvelles versions avant tout le monde. Choisissez l'application que vous utilisez déjà.",
                },
              },
            ],
          }),
        }}
      />

      <DocsNavbarComponent lang="fr" />

      <div className="flex min-h-screen bg-[#0F1115]">
        {/* Sidebar */}
        <DocsSidebarComponent lang="fr" />

        {/* Main Content */}
        <main className="flex-1 min-w-0 px-4 py-6 sm:px-6 sm:py-8 lg:px-12">
          <div className="mx-auto max-w-4xl">
            <article className="prose prose-blue max-w-none">
              <h1 id="faq">Questions fréquentes</h1>

              <p className="text-lg text-gray-400">
                Trouvez des réponses aux questions les plus courantes sur
                Databasus : installation, configuration et stratégies de
                sauvegarde.
              </p>

              <h2 id="why-no-raw-sql-dump">
                Pourquoi Databasus n&apos;utilise-t-il pas le format de dump SQL
                brut pour les sauvegardes logiques PostgreSQL ?
              </h2>

              <p>
                Pour les sauvegardes logiques, Databasus utilise le{" "}
                <strong>format custom</strong> de <code>pg_dump</code> avec{" "}
                <strong>compression zstd au niveau 5</strong> au lieu du format
                SQL brut, parce qu&apos;il offre l&apos;équilibre le plus
                efficace entre :
              </p>

              <ul>
                <li>La vitesse de création du backup</li>
                <li>La vitesse de restauration</li>
                <li>
                  La taille des fichiers (jusqu&apos;à 20 fois plus petits que
                  le format SQL brut)
                </li>
              </ul>

              <p>
                Cette décision a été prise après des tests et des benchmarks
                approfondis de différents formats de sauvegarde PostgreSQL et
                méthodes de compression. Vous pouvez en lire plus sur ces tests
                ici :{" "}
                <a
                  href="https://dev.to/rostislav_dugin/postgresql-backups-comparing-pgdump-speed-in-different-formats-and-with-different-compression-4pmd"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  PostgreSQL backups: comparing pg_dump speed in different
                  formats and with different compression
                </a>
                .
              </p>

              <p>
                Databasus n&apos;inclura pas le format de dump SQL brut, car :
              </p>

              <ul>
                <li>la variété superflue nuit à l&apos;expérience ;</li>
                <li>elle rend le code plus difficile à maintenir ;</li>
                <li>le format actuel convient à 99 % des cas</li>
              </ul>

              <h2 id="installation-directory">
                Où Databasus est-il installé via le script .sh ?
              </h2>

              <p>
                Databasus est installé dans le répertoire{" "}
                <code>/opt/databasus/</code>.
              </p>

              <h2 id="pitr">
                Comment fonctionnent les sauvegardes physiques et PITR
                (Point-in-Time Recovery) ?
              </h2>

              <p>
                Databasus exécute les sauvegardes physiques{" "}
                <strong>à distance, depuis son propre hôte</strong>, en se
                connectant à votre PostgreSQL via le{" "}
                <strong>protocole de réplication</strong> standard, donc rien
                n&apos;est à installer sur le serveur de base de données. Si la
                base se trouve dans un réseau fermé, Databasus peut
                l&apos;atteindre par un tunnel SSH vers un hôte interne ou un
                bastion, si bien que la base n&apos;a jamais besoin d&apos;être
                exposée publiquement.
              </p>

              <div className="bg-[#1f2937]/50 border border-[#ffffff20] border-l-[3px] my-4 border-l-blue-500 rounded-lg px-4 py-4 flex items-start gap-3">
                <svg
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  className="text-blue-500 mt-0.5 shrink-0"
                >
                  <circle cx="12" cy="12" r="10" />
                  <path d="M12 16v-4M12 8h.01" />
                </svg>
                <div>
                  <p className="text-gray-300 my-0!">
                    <strong>Pourquoi c&apos;est possible maintenant :</strong>{" "}
                    pendant des années, des outils comme pgBackRest et WAL-G ont
                    dû construire leurs propres moteurs de sauvegardes
                    incrémentales par blocs, faute de moteur natif dans
                    PostgreSQL. Cela a changé avec PostgreSQL 17, où la
                    fonctionnalité a été développée par{" "}
                    <strong>Robert Haas</strong> avec l&apos;aide de{" "}
                    <strong>David Steele</strong>, l&apos;auteur de pgBackRest.
                    PostgreSQL fournit désormais nativement des sauvegardes
                    incrémentales par blocs côté serveur (
                    <code>pg_basebackup --incremental</code> et{" "}
                    <code>summarize_wal</code>), et Databasus s&apos;appuie
                    dessus au lieu d&apos;en réinventer un.
                  </p>
                </div>
              </div>

              <p>
                <strong>Comment fonctionnent les sauvegardes :</strong>
              </p>

              <ul>
                <li>
                  Les sauvegardes complètes sont créées avec{" "}
                  <code>pg_basebackup</code>, streamées directement vers
                  Databasus
                </li>
                <li>
                  Les incrémentales par blocs utilisent{" "}
                  <code>pg_basebackup --incremental</code> : les résumés WAL
                  côté serveur de PostgreSQL 17 (<code>summarize_wal = on</code>
                  ) suivent les changements pour ne transférer que les blocs
                  modifiés
                </li>
                <li>
                  Les WAL sont streamés en continu via{" "}
                  <code>pg_receivewal</code> pour garder la chaîne de
                  récupération complète entre les sauvegardes
                </li>
                <li>
                  Les sauvegardes physiques exigent{" "}
                  <strong>PostgreSQL 17 ou plus récent</strong> ; sur les
                  versions antérieures, vous utilisez les sauvegardes logiques{" "}
                  <code>pg_dump</code>
                </li>
              </ul>

              <p>
                <strong>Comment fonctionne la restauration :</strong>
              </p>

              <ul>
                <li>
                  <code>pg_combinebackup</code> reconstruit un répertoire de
                  données exécutable à partir de la sauvegarde complète et de sa
                  chaîne d&apos;incrémentales
                </li>
                <li>
                  PostgreSQL rejoue ensuite les WAL jusqu&apos;à l&apos;instant
                  cible que vous choisissez, avec une restauration possible à
                  n&apos;importe quelle seconde entre deux sauvegardes
                </li>
                <li>
                  Une fois PostgreSQL démarré, il termine la récupération, se
                  promeut en primaire et reprend un fonctionnement normal
                </li>
              </ul>

              <div className="bg-[#1f2937]/50 border border-[#ffffff20] border-l-[3px] my-4 border-l-blue-500 rounded-lg px-4 py-4 flex items-start gap-3">
                <svg
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  className="text-blue-500 mt-0.5 shrink-0"
                >
                  <circle cx="12" cy="12" r="10" />
                  <path d="M12 16v-4M12 8h.01" />
                </svg>
                <div>
                  <p className="text-gray-300 my-0!">
                    <strong>
                      Vous n&apos;avez pas à faire tout cela à la main.
                    </strong>{" "}
                    L&apos;interface Databasus vous donne des instructions pas à
                    pas pour restaurer vers un hôte ou une base Docker, soit
                    avec un script prêt à l&apos;emploi, soit en téléchargeant
                    les backups manuellement. Nous avons préparé le script pour
                    qu&apos;une restauration tienne en une seule commande, mais
                    vous pouvez aussi reconstruire vous-même la chaîne de
                    parties complètes, incrémentales et WAL si vous préférez.
                    Les incrémentales et les WAL sont d&apos;ailleurs optionnels
                    : vous pouvez ne faire qu&apos;une sauvegarde complète, sans
                    incrémentales, et les WAL ne sont pas obligatoires.
                  </p>
                </div>
              </div>

              <p>
                <strong>
                  Pourquoi nous utilisons les sauvegardes natives de PG 17 :
                </strong>
              </p>

              <ul>
                <li>
                  Elles réutilisent la mécanique de sauvegarde de PostgreSQL au
                  lieu de la réinventer, vous profitez donc d&apos;internes
                  éprouvés, avec des milliers de tests et de cas limites
                  derrière eux
                </li>
                <li>
                  Elles offrent une perte de données quasi nulle, avec une
                  restauration possible à n&apos;importe quelle seconde entre
                  deux sauvegardes
                </li>
              </ul>

              <h2 id="why-no-agent">
                Pourquoi Databasus a-t-il abandonné les sauvegardes par agent ?
              </h2>

              <p>
                Une version antérieure de Databasus fournissait un{" "}
                <strong>agent</strong> de sauvegarde : un binaire qui tournait
                sur l&apos;hôte de la base pour streamer les WAL et créer des
                sauvegardes physiques en local. Cette première implémentation
                s&apos;est révélée être une erreur, et nous l&apos;avons
                supprimée. Les sauvegardes physiques s&apos;exécutent maintenant
                à distance depuis l&apos;hôte Databasus, comme décrit ci-dessus.
              </p>

              <p>
                <strong>
                  Pourquoi l&apos;agent était la mauvaise approche :
                </strong>
              </p>

              <ul>
                <li>
                  C&apos;était une implémentation naïve qui ne faisait que
                  copier les WAL par-dessus des sauvegardes complètes, avec un
                  RTO long à la clé
                </li>
                <li>
                  Les utilisateurs devaient configurer à la fois Databasus et un
                  agent séparé, alors que tout faire à distance depuis un seul
                  endroit est bien plus simple
                </li>
                <li>
                  Comme l&apos;agent vivait en dehors du système principal, il
                  était difficile de couvrir tous les cas de test
                </li>
                <li>
                  Il n&apos;y a en réalité qu&apos;un seul problème qu&apos;un
                  agent résout : atteindre une base inaccessible de
                  l&apos;extérieur. Pour 99 % des utilisateurs, c&apos;est déjà
                  réglé en exécutant Databasus dans le réseau privé ou en se
                  connectant via SSH ; l&apos;agent réinventait donc la roue et
                  rendait un problème simple bien plus compliqué que nécessaire
                </li>
                <li>
                  Il ne pouvait pas tourner sur les bases managées comme RDS et
                  Cloud SQL, qui interdisent les installations sur l&apos;hôte
                  mais exposent déjà le protocole de réplication : un chemin
                  distant était donc nécessaire de toute façon
                </li>
                <li>
                  Il s&apos;accompagnait aussi de nombreux cas limites. Les
                  connexions interrompues, la gestion des mises à jour de
                  l&apos;agent et la collecte des journaux d&apos;un processus
                  séparé étaient toutes pénibles, et moins un système a de
                  pièces mobiles, plus il est fiable au quotidien
                </li>
              </ul>

              <p>
                <strong>
                  Nous avons veillé à ce que les backups existants restent en
                  sécurité.
                </strong>{" "}
                Si vous mettez à jour depuis une version qui a encore des
                sauvegardes par agent, Databasus ne le fera pas silencieusement
                : il vous avertit du changement et vous laisse soit rester sur
                la <strong>version 3.42.0</strong> prise en charge, soit
                supprimer vous-même les anciennes sauvegardes par agent avant la
                mise à jour. L&apos;implémentation par agent reste disponible
                jusqu&apos;à la version 3.42.0 et continuera de fonctionner
                pendant longtemps, donc rien ne casse.
              </p>

              <h2 id="ai-usage">Comment l’IA est-elle utilisée dans le développement de Databasus ?</h2>

              <p>
                L’IA nous aide à développer Databasus, de la planification et de l’implémentation aux tests et à
                la documentation. Les personnes définissent l’orientation et prennent les décisions finales.{" "}
                <strong>Une personne lit chaque ligne de code avant l’intégration d’un changement.</strong>
              </p>

              <p>
                Nous utilisons le développement guidé par les spécifications (SDD) avec{" "}
                <a href="https://github.com/databasus/databasus/tree/main/openspec">OpenSpec</a> pour convenir
                du comportement avant l’implémentation.
              </p>

              <h3 id="ai-review-hooks">Une revue indépendante à chaque étape</h3>

              <p>
                Les hooks automatiques lancent des sessions de revue séparées avec un accès au dépôt en lecture
                seule. Chaque agent inspecte le code concerné et rend ses propres conclusions. L’agent chargé de
                l’implémentation ne peut pas approuver son propre travail.
              </p>

              <p>
                La revue commence avant l’implémentation. Des agents de planification séparés cherchent des
                solutions plus simples, vérifient les noms proposés et évaluent la conception. Ils vérifient
                aussi la cohérence entre les exigences et les tâches de vérification.
              </p>

              <ul>
                <li>
                  <strong>Revue du code :</strong> Recherche de bugs, de cas limites oubliés, d’erreurs de
                  gestion des échecs, de conditions de course, de fuites de ressources et de problèmes de
                  sécurité.
                </li>
                <li>
                  <strong>Revue des exigences :</strong> Recherche de l’implémentation et des tests de chaque
                  exigence. Vérification que les tests démontrent le comportement promis.
                </li>
                <li>
                  <strong>Revue d’architecture :</strong> Vérification des frontières entre modules, du sens des
                  dépendances, de la propriété des données, des migrations et des règles d’API.
                </li>
                <li>
                  <strong>Revue de la structure du code :</strong> Vérification des noms, des responsabilités
                  des fichiers et fonctions, des commentaires et de la lisibilité.
                </li>
                <li>
                  <strong>Revue des tests :</strong> Évaluation de leur capacité à détecter un comportement
                  absent ou une régression. Vérification des attentes de conditions, du nettoyage et des preuves
                  de vérification.
                </li>
                <li>
                  <strong>Revue de la documentation et des tâches :</strong> Vérification de la cohérence avec
                  le code, de l’achèvement des tâches et des preuves des contrôles déclarés.
                </li>
              </ul>

              <p>
                Les revues complètes d’implémentation s’exécutent en parallèle. Chaque spécification modifiée a
                son propre agent de revue des exigences. L’architecture, les tests et la documentation ont des
                agents séparés. Un changement portant sur deux spécifications reçoit donc cinq agents de revue
                complète.
              </p>

              <p>
                <strong>Les problèmes bloquants empêchent l’acceptation du travail.</strong> L’agent chargé de
                l’implémentation les corrige ou explique pourquoi un signalement est erroné. Un agent de suivi
                vérifie cette résolution et les modifications suivantes. Une revue qui n’a pas pu s’exécuter ne
                compte pas comme réussie.
              </p>

              <p>
                <a href="https://github.com/databasus/databasus/blob/main/.opencode/plugins/review-gate/plugin.ts">
                  Implémentation des hooks de revue
                </a>
                {" · "}
                <a href="https://github.com/databasus/databasus/tree/main/.opencode/plugins/review-gate/prompts">
                  Instructions des agents de revue
                </a>
              </p>

              <h3 id="ai-linting">Contrôles automatiques et restaurations réelles</h3>

              <p>
                La revue indépendante s’accompagne de contrôles automatiques stricts. golangci-lint et notre
                analyseur d’architecture vérifient les dépendances du backend, les frontières entre modules et
                les règles de migration. Les contrôles d’API valident les contrats OpenAPI et le code généré. Le
                frontend vérifie TypeScript, React, les imports entre couches, les styles et la localisation.
              </p>

              <p>
                Ruff et ty vérifient le formatage, les règles de code et les types Python. ShellCheck vérifie
                les scripts shell et actionlint, les workflows GitHub Actions. Les hooks de pré-commit vérifient
                les fichiers concernés du backend, du frontend et de Python sans les réécrire. L’analyse
                statique s’exécute aussi dans la CI.
              </p>

              <p>
                <a href="https://github.com/databasus/databasus/blob/main/mise-tasks/backend/lint">
                  Analyse du backend
                </a>
                {" · "}
                <a href="https://github.com/databasus/databasus/blob/main/frontend/lint/check.sh">
                  Analyse du frontend
                </a>
                {" · "}
                <a href="https://github.com/databasus/databasus/blob/main/scripts/python_quality.py">
                  Contrôles Python
                </a>
              </p>

              <p>
                Les tests vérifient des comportements réels. Le backend est testé par l’API de l’application et
                les moteurs, avec de vraies bases de données en conteneurs. Les scénarios de bout en bout créent
                des sauvegardes, les restaurent et vérifient les données restaurées. D’autres tests couvrent les
                mises à niveau, les écrans du frontend et les parcours dans le navigateur avec des comparaisons
                visuelles.
              </p>

              <p>
                Les contrôles sont choisis selon le changement. Les suites obligatoires de publication
                s’exécutent sur amd64 et arm64. L’agent chargé de l’implémentation exécute les analyseurs et les
                tests requis avant la revue. Les agents de revue inspectent les preuves sans relancer ces
                commandes.
              </p>

              <p>
                <a href="https://github.com/databasus/databasus/blob/main/docs/testing.md">
                  Stratégie de test et commandes
                </a>
              </p>

              <p>
                Avant la publication, CodeQL et Semgrep analysent le code, Gitleaks recherche les secrets et les
                dépendances sont vérifiées pour détecter les vulnérabilités. Trivy analyse les images de
                conteneur et les Dockerfiles.
              </p>

              <p>
                <strong>Les contrôles CI obligatoires doivent réussir avant la publication.</strong>{" "}
                <a href={`${getLocalizedHref("fr", "security")}#security-and-reliability-engineering`}>
                  Sécurité et fiabilité
                </a>
                .
              </p>

              <h2 id="backup-databasus">
                Comment sauvegarder Databasus lui-même ?
              </h2>

              <p>
                Databasus est conçu pour rester récupérable même si son propre serveur est perdu ou corrompu.
                Il peut sauvegarder sa propre base interne : comptes,
                paramètres, identifiants chiffrés de vos bases de données,
                stockages et canaux de notification, planifications et catalogue
                des sauvegardes. Cette sauvegarde est activée par défaut.
              </p>

              <p>
                Une copie chiffrée avec la clé maîtresse part vers les mêmes stockages que les sauvegardes de vos bases, sans rien à configurer. Pour écarter certains stockages, excluez-les dans{" "}
                <strong>Databasus settings → Databasus backups</strong>
                . Pour choisir vous-même les stockages, désactivez-y « Back up to every storage ».
              </p>

              <p>
                Une sauvegarde Databasus ne contient ni la clé maîtresse ni les
                fichiers de sauvegarde de vos bases, qui restent dans leurs
                propres stockages. <strong>Conservez la clé maîtresse
                séparément.</strong>{" "}
                Databasus vous demande de la télécharger lors de la première
                visite, et la clé correspond aussi au fichier{" "}
                <code>./databasus-data/secret.key</code> sur l&apos;hôte.
                Conservez-la comme les codes de récupération de l&apos;authentification à deux facteurs : en lieu sûr, hors du serveur Databasus.
              </p>

              <ul>
                <li>
                  <strong>Choisissez un stockage distant.</strong> Un stockage
                  local sur le même serveur disparaît avec ce serveur.
                </li>
                <li>
                  <strong>Alertes.</strong> Databasus affiche un avertissement
                  lorsqu&apos;une sauvegarde Databasus échoue, n&apos;est
                  enregistrée que dans une partie des stockages, s&apos;arrête
                  ou prend du retard, c&apos;est-à-dire qu&apos;aucune copie
                  n&apos;a réussi 15 minutes après une exécution planifiée. Les
                  mêmes alertes partent par e-mail via le{" "}
                  <a href={`${getLocalizedHref("fr", "advanced-config")}#email-smtp`}>
                  serveur de messagerie de l&apos;instance
                  </a>{" "}
                  s&apos;il est configuré.
                </li>
              </ul>

              <h3 id="recover-databasus">
                Comment restaurer Databasus depuis une sauvegarde Databasus ?
              </h3>

              <p>
                Il vous faut deux choses : un fichier de sauvegarde Databasus (
                <code>.dbbackup</code>), téléchargé depuis l&apos;historique ou
                récupéré directement dans le stockage, et la clé maîtresse de
                l&apos;installation qui l&apos;a créé.{" "}
                <strong>
                La restauration ne fonctionne que sur exactement la même version
                de Databasus, patch compris.
                </strong>{" "}
                Pour toute autre version, Databasus refuse et indique la version
                à démarrer : restaurez sur cette version, puis mettez à niveau
                comme d&apos;habitude.
              </p>

              <p>
                <strong>Arrêtez l&apos;ancienne installation avant de restaurer.</strong>{" "}
                L&apos;installation restaurée lance aussitôt ses sauvegardes, ses
                notifications et ses écritures dans les stockages : deux
                installations en marche écriraient donc dans les mêmes stockages
                et les mêmes bases.
              </p>

              <p>
                <strong>Option 1 : fichiers au démarrage.</strong> Elle convient
                à un nouveau serveur. Placez les deux fichiers dans le
                répertoire de données monté, par exemple{" "}
                <code>./databasus-data/recovery/</code>, et démarrez
                l&apos;image de la version qui a créé la sauvegarde avec deux
                paramètres supplémentaires.
                Remplacez <code>&lt;version&gt;</code> par cette version :
              </p>

              <div className="relative my-6">
                <pre className="overflow-x-auto rounded-lg bg-gray-900 p-4 text-sm text-gray-100">
                  <code>{startupRecoveryCommand}</code>
                </pre>
                <div className="absolute right-2 top-2">
                  <CopyButton lang="fr" text={startupRecoveryCommand} />
                </div>
              </div>

              <ul>
                <li>
                  Si vous avez déjà démarré Databasus normalement sur ce serveur
                  sans créer de compte ni modifier de paramètres, inutile de
                  supprimer ses données. Arrêtez-le, ajoutez les deux fichiers
                  et les deux paramètres, puis redémarrez-le.
                </li>
                <li>
                  La restauration au démarrage ne remplace jamais une
                  installation qui a un compte, même un seul, d&apos;autres
                  données utilisateur ou des paramètres modifiés. Dans ce cas,
                  Databasus ne démarre pas. Son journal indique que la
                  restauration n&apos;a pas eu lieu, pourquoi, que
                  l&apos;installation actuelle est intacte et quoi faire
                  ensuite. Pour démarrer l&apos;installation actuelle, retirez
                  les deux paramètres, ou utilisez plutôt l&apos;import dans
                  l&apos;interface.
                </li>
                <li>
                  Après une restauration réussie, les fichiers et les paramètres
                  peuvent rester en place. Databasus mémorise le SHA-256 du
                  fichier appliqué : les redémarrages et les mises à niveau
                  suivantes l&apos;ignorent et le signalent dans le journal,
                  même si le fichier a été renommé. Un autre fichier au même
                  chemin n&apos;est pas ignoré.
                </li>
              </ul>

              <p>
                <strong>Option 2 : import dans l&apos;interface.</strong> Elle
                convient à une installation déjà en service. Sur une nouvelle
                installation, inscrivez-vous d&apos;abord. Ouvrez{" "}
                <strong>Databasus settings → Databasus backups</strong>,
                choisissez le fichier de sauvegarde, puis collez ou saisissez la
                clé maîtresse de l&apos;installation qui l&apos;a créé.
               
                Tout le contenu de l&apos;installation actuelle est remplacé :
                comptes, paramètres et catalogue des sauvegardes.
                Connectez-vous ensuite avec un compte issu de la sauvegarde.
              </p>

              <h2 id="oss-programs">
                Comment Databasus est-il soutenu par les programmes open source
                d&apos;Anthropic et d&apos;OpenAI ?
              </h2>

              <p>
                En mars 2026, Databasus a été accepté à la fois dans{" "}
                <strong>
                  <a
                    href="https://claude.com/contact-sales/claude-for-oss"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    Claude for Open Source
                  </a>
                </strong>{" "}
                d&apos;Anthropic et{" "}
                <strong>
                  <a
                    href="https://developers.openai.com/codex/community/codex-for-oss/"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    Codex for Open Source
                  </a>
                </strong>{" "}
                d&apos;OpenAI. Il est très précieux pour nous que le projet ait
                été reconnu comme un logiciel open source important pour le
                secteur par deux des plus grandes entreprises d&apos;IA au
                monde, d&apos;autant plus que les critères d&apos;éligibilité
                des deux programmes sont exigeants.
              </p>

              <p>
                Qu&apos;est-ce que cela signifie pour les utilisateurs ?
                C&apos;est une confirmation de fiabilité supplémentaire : le
                projet a été évalué de manière indépendante et reconnu par des
                leaders du secteur comme une infrastructure critique méritant
                d&apos;être soutenue. Nous en tirons une qualité de code encore
                plus élevée, des revues de sécurité plus rapides et un
                développement actif continu grâce à l&apos;accès illimité aux
                dernières IA.
              </p>

              <img
                src="/images/faq/anthropic-email.png"
                alt="Databasus accepté dans le programme Claude for Open Source d'Anthropic"
                className="my-6 rounded-lg border border-gray-700 max-w-full sm:max-w-[1000px]"
                loading="lazy"
              />

              <img
                src="/images/faq/openai-email.png"
                alt="Databasus accepté dans le programme Codex for Open Source d'OpenAI"
                className="my-6 rounded-lg border border-gray-700 max-w-full sm:max-w-[1000px]"
                loading="lazy"
              />

              <h2 id="community">Existe-t-il une communauté Databasus ?</h2>

              <p>
                Oui. La communauté Databasus échange sur{" "}
                <a
                  href="https://t.me/databasus_community"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  Telegram
                </a>{" "}
                et{" "}
                <a
                  href="/discord"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  Discord
                </a>
                . Vous pouvez y poser vos questions, raconter comment vous utilisez Databasus, discuter des fonctionnalités et découvrir les nouvelles versions avant tout le monde.
              </p>

              <p>Choisissez l&apos;application que vous utilisez déjà.</p>
            </article>
          </div>
        </main>

        {/* Table of Contents */}
        <DocTableOfContentComponent />
      </div>
    </>
  );
}
