<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>Outil de sauvegarde PostgreSQL</h3>
  <p>Databasus est un outil gratuit, open source et auto-hébergé pour faire des backups de PostgreSQL. Créez des sauvegardes vers différents stockages (S3, Azure Blob Storage, FTP, etc.) avec des notifications sur leur progression (Slack, Discord, Telegram, etc.). Avec un focus sur le Point-in-Time Recovery à faible RPO/RTO</p>
  
  <!-- Badges -->
   [![PostgreSQL](https://img.shields.io/badge/PostgreSQL-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
  [![MySQL](https://img.shields.io/badge/MySQL-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
  [![MariaDB](https://img.shields.io/badge/MariaDB-003545?logo=mariadb&logoColor=white)](https://mariadb.org/)
  [![MongoDB](https://img.shields.io/badge/MongoDB-47A248?logo=mongodb&logoColor=white)](https://www.mongodb.com/)
  [![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)](https://www.sqlite.org/)
  <br />
  [![Apache 2.0 License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](../../LICENSE)
  [![Docker Pulls](https://img.shields.io/docker/pulls/databasus/databasus?color=brightgreen)](https://hub.docker.com/r/databasus/databasus)
  [![Platform](https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-lightgrey)](https://github.com/databasus/databasus)
  [![Self Hosted](https://img.shields.io/badge/self--hosted-yes-brightgreen)](https://github.com/databasus/databasus)
  [![Open Source](https://img.shields.io/badge/open%20source-❤️-red)](https://github.com/databasus/databasus)
  <br />
  [![Discord](https://img.shields.io/badge/Discord-join%20us-5865F2?logo=discord&logoColor=white)](https://databasus.com/discord)
  [![Telegram](https://img.shields.io/badge/Telegram-join%20us-26A5E4?logo=telegram&logoColor=white)](https://t.me/databasus_community)

  <p>
    <a href="../../README.md">English</a> •
    <a href="README.ru.md">Русский</a> •
    <a href="README.es.md">Español</a> •
    <a href="README.pt.md">Português</a> •
    <a href="README.zh.md">中文</a> •
    <b>Français</b> •
    <a href="README.id.md">Bahasa Indonesia</a>
  </p>

  <p>
    <a href="#-fonctionnalités">Fonctionnalités</a> •
    <a href="#-installation">Installation</a> •
    <a href="#-utilisation">Utilisation</a> •
    <a href="#-licence">Licence</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/fr/" target="_blank"><strong>🌐 Site de Databasus</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">Pour les serveurs</th>
      <th align="center">Pour les ordinateurs</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#option-1--installation-avec-un-agent-ia"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#option-2--script-dinstallation-automatisé"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#option-3--simple-lancement-docker"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#option-4--configuration-avec-docker-compose"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#option-5--kubernetes-avec-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/fr/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/fr/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ Fonctionnalités

### 📦 **Types de sauvegarde**

- **Physique** : copie au niveau fichier de l'ensemble du cluster, appuyée sur le mécanisme natif de sauvegardes incrémentales de PostgreSQL (en savoir plus)
  - **Complète** : une copie intégrale et autonome du cluster
  - **Incrémentale** : ne stocke que ce qui a changé depuis la sauvegarde complète précédente, les fichiers restent donc petits et rapides à produire
  - **Streaming WAL** : capture en continu le flux d'écriture de la base et rend possible la récupération à un instant donné (PITR). Conçu pour la reprise après sinistre et une perte de données quasi nulle
  - **Haute disponibilité (HA)** : prend en charge les changements de timeline après un changement de primaire dans les clusters Patroni et CloudNativePG (CNPG) sans interruption : le WAL et les chaînes incrémentales continuent sur la nouvelle timeline
- **Logique** : dump natif de la base dans le format binaire propre à son moteur (compressé, adapté à une restauration parallèle)

### 🔄 **Sauvegardes planifiées**

- **Planification souple** : toutes les heures, chaque jour, chaque semaine, chaque mois ou en cron
- **Horaires précis** : lancez les sauvegardes à l'heure de votre choix (par exemple 4 h du matin, quand le trafic est faible)
- **Compression intelligente** : des fichiers 4 à 8 fois plus petits avec une compression équilibrée (~20 % de surcoût)

### 🧪 **Vérification de restauration** <a href="https://databasus.com/fr/restore-verification/">(docs)</a>

Databasus effectue une vraie restauration pour confirmer que les sauvegardes sont exploitables, au lieu de se contenter de vérifier leur présence sur le disque ou leur somme de contrôle.

- **Déclencheurs** : après chaque sauvegarde ou selon une planification souple (toutes les heures, chaque jour, chaque semaine, chaque mois ou en cron)
- **Vraie restauration** : un conteneur de base de données est démarré, la restauration est exécutée et la taille obtenue est comparée à celle de la sauvegarde
- **Rapport** : chaque table est listée avec son nombre de lignes
- **Notifications facultatives** : envoyez le rapport, ou seulement les alertes d'échec, via n'importe quel canal configuré

### 🗑️ **Politiques de rétention**

- **Période** : conservez les sauvegardes pendant une durée fixe (7 jours, 3 mois, 1 an…)
- **Nombre** : conservez un nombre fixe de sauvegardes récentes (les 30 dernières, par exemple)
- **GFS (Grandfather-Father-Son)** : rétention par couches. Les sauvegardes horaires, quotidiennes, hebdomadaires, mensuelles et annuelles sont conservées indépendamment, pour un historique long terme finement découpé (une exigence des entreprises)
- **Limites de taille** : plafonnez la taille par sauvegarde et la taille totale pour maîtriser l'espace occupé

### 🗄️ **Plusieurs destinations de stockage** <a href="https://databasus.com/fr/storages/">(voir les stockages pris en charge)</a>

- **Stockage local** : gardez les sauvegardes sur votre VPS ou votre serveur
- **Stockage cloud** : S3, Azure Blob Storage, NAS, FTP, SFTP, Cloudflare R2, Neon Object Storage et d'autres
- **Règle 3-2-1-1-0** : prend en charge trois copies sur deux supports différents, une hors site, une immuable (activez Object Lock chez le fournisseur) et zéro erreur, ce que confirme la vérification de restauration
- **Sûr** : toutes les données restent sous votre contrôle
- **Plusieurs stockages à la fois** : chaque sauvegarde est copiée dans tous les stockages de la base. Vous ne dépendez pas d'un seul cloud ni d'une seule région, et la perte d'un stockage ne vous prive pas de vos sauvegardes

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **Notifications** <a href="https://databasus.com/fr/notifiers/">(voir les canaux pris en charge)</a>

- **Plusieurs canaux** : e-mail, Telegram, Slack, Discord, Teams, Mattermost, webhooks
- **En temps réel** : notifications de succès comme d'échec
- **Intégration d'équipe** : parfait pour les workflows DevOps

### 🔒 **Sécurité de niveau entreprise** <a href="https://databasus.com/fr/security/">(docs)</a>

- **Chiffrement AES-256-GCM** : une protection de niveau entreprise pour les fichiers de sauvegarde
- **Stockage zero-trust** : les sauvegardes sont chiffrées et restent inutilisables pour un attaquant, vous pouvez donc les déposer sans risque sur un stockage partagé comme S3, Azure Blob Storage, etc.
- **Chiffrement des secrets** : toute donnée sensible est chiffrée et n'est jamais exposée, pas même dans les logs ou les messages d'erreur
- **Utilisateur en lecture seule** : par défaut, Databasus sauvegarde via un utilisateur en lecture seule et ne conserve rien qui permette de modifier vos données
- **Authentification à deux facteurs** : la connexion peut exiger un code envoyé par e-mail ou un code d'une application d'authentification (TOTP)

### 👥 **Adapté aux équipes** <a href="https://databasus.com/fr/access-management/">(docs)</a>

- **Espaces de travail** : regroupez bases, canaux de notification et stockages par projet ou par équipe
- **Gestion des accès** : décidez qui peut consulter ou gérer telle base, avec des permissions par rôle
- **Journaux d'audit** : suivez toutes les activités du système et les modifications faites par les utilisateurs
- **Rôles utilisateurs** : attribuez les rôles lecteur, membre, administrateur ou propriétaire dans un espace de travail
- **Logs OpenTelemetry** : exportez les logs applicatifs et d'audit vers un système externe (par défaut, ils sont aussi écrits dans un fichier local)

### 🎨 **Pensé pour l'utilisateur**

- **Interface soignée par un designer** : claire, intuitive, travaillée dans le détail
- **Thèmes sombre et clair** : choisissez l'apparence qui vous convient
- **Adapté au mobile** : consultez vos sauvegardes n'importe où, depuis n'importe quel appareil
- **Version serveur** : installez Databasus sur un VPS pour que les sauvegardes planifiées s’exécutent même lorsque votre ordinateur est éteint
- **Version de bureau** : planifiez et gérez vos sauvegardes depuis votre ordinateur sans serveur dédié
- **Prise en charge native de l’IA** : les agents IA peuvent lancer des sauvegardes et vérifier leur état via le serveur MCP intégré ou l’API REST

### 💾 **Bases de données prises en charge**

- **PostgreSQL** : de 12 à 16 (logique), de 17 à 19 (logique et physique)
- **MySQL** : 5.7, 8.0, 8.4, 9 et 26
- **MariaDB** : 5.5, 10, 11, 12 et 13
- **MongoDB** : 4.2+, 5, 6, 7, 8 et 9
- **SQLite** : 3
- **PostgreSQL managé** : [Neon](https://databasus.com/fr/faq/neon/) et [Supabase](https://databasus.com/fr/faq/supabase/)
- **Fichiers et dossiers** : si quelque chose à côté de la base de données doit aussi être sauvegardé, comme du code ou des configurations

### 🐳 **Auto-hébergé et sûr**

- **Basé sur Docker** : déploiement et administration simples
- **Vos données d'abord** : tout reste sur votre infrastructure
- **Open source** : sous licence Apache 2.0, chaque ligne de code est consultable
- **SSH intégré** : connectez-vous à votre Databasus via un tunnel SSH

### 📦 Installation <a href="https://databasus.com/fr/installation/">(docs)</a>

Vous pouvez installer Databasus sur un serveur de cinq façons :

- Agent IA
- Script automatisé (recommandé)
- Simple lancement Docker
- Configuration avec Docker Compose
- Kubernetes avec Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Installation

### Option 1 : installation avec un agent IA

Envoyez ce prompt à votre agent IA. Il vous demandera un accès SSH à votre serveur.

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### Option 2 : script d'installation automatisé

Le script d'installation va :

- ✅ Installer Docker avec Docker Compose (s'ils ne sont pas déjà présents)
- ✅ Mettre en place Databasus
- ✅ Configurer le démarrage automatique au redémarrage du système

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### Option 3 : simple lancement Docker

La façon la plus rapide de lancer Databasus :

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_La même image est publiée sur le registre de GitHub : utilisez `ghcr.io/databasus/databasus:latest` si Docker Hub limite votre débit de téléchargement._

Cette unique commande va :

- ✅ Démarrer Databasus
- ✅ Stocker toutes les données dans le répertoire `./databasus-data`
- ✅ Redémarrer automatiquement au redémarrage du système

### Option 4 : configuration avec Docker Compose

Créez un fichier `docker-compose.yml` avec la configuration suivante :

```yaml
services:
  databasus:
    container_name: databasus
    image: databasus/databasus:latest
    ports:
      - "4005:4005"
    volumes:
      - ./databasus-data:/databasus-data
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "databasus", "healthcheck"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 60s
```

Puis lancez :

```bash
docker compose up -d
```

### Option 5 : Kubernetes avec Helm

Pour un déploiement Kubernetes, installez directement depuis le registre OCI.

_Ajoutez `--set image.repository=ghcr.io/databasus/databasus` à n'importe quelle commande ci-dessous pour récupérer l'image depuis GHCR au lieu de Docker Hub._

**Avec ClusterIP + port-forward (développement et tests) :**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**Avec LoadBalancer (environnements cloud) :**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**Avec Ingress (accès par nom de domaine) :**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

Pour les autres options (NodePort, TLS, HTTPRoute pour Gateway API), consultez le [README du chart Helm](../../deploy/helm/README.md).

---

## 🚀 Utilisation

1. **Créez le premier compte** : rendez-vous sur `http://localhost:4005` et inscrivez-vous. Le premier compte créé sur une instance est celui qui l'administre
2. **Ajoutez votre première base à sauvegarder** : cliquez sur "New Database" et suivez l'assistant
3. **Configurez la planification** : toutes les heures, chaque jour, chaque semaine, chaque mois ou selon un intervalle cron
4. **Renseignez la connexion** : saisissez les identifiants et les paramètres de connexion de votre base
5. **Choisissez le stockage** : indiquez où déposer vos sauvegardes (local, S3, Azure Blob Storage, etc.)
6. **Configurez la rétention** : période, nombre ou GFS, selon la durée de conservation voulue
7. **Ajoutez des notifications** (facultatif) : e-mail, Telegram, Slack, Mattermost ou webhook
8. **Enregistrez et démarrez** : Databasus valide les paramètres et lance la planification des sauvegardes

### 🔑 Réinitialiser le mot de passe <a href="https://databasus.com/fr/password/">(docs)</a>

Si vous devez réinitialiser le mot de passe, utilisez la commande intégrée :

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

Remplacez `owner@example.com` par l'adresse e-mail du compte dont vous voulez réinitialiser le mot de passe.

Si vous ne savez plus quelle adresse administre l'instance, listez les comptes administrateurs :

```bash
docker exec -it databasus ./main --list-admins
```

La sortie nomme chaque compte administrateur avec son adresse e-mail, son nom affiché, sa date de création et son état d'activité, et marque celui que l'instance reconnaît comme son administrateur. Aucun mot de passe ni empreinte de mot de passe n'est affiché.

Pour ouvrir un compte sans passer par l'inscription dans le navigateur, par exemple depuis un script de déploiement, créez-le depuis la console :

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` vaut `admin` ou `member`, le mot de passe doit compter au moins 8 caractères, et `--name` permet de définir un nom affiché. Sur une instance qui n'a encore aucun compte, le premier doit utiliser `--role=admin` et administre l'instance. Pour changer le mot de passe, utilisez `--new-password`.

### 💾 Sauvegarder Databasus lui-même

Databasus est conçu pour rester récupérable même si son propre serveur est perdu ou corrompu. Il sait se sauvegarder lui-même et vous aide à mettre la clé à l'abri :

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**Databasus se sauvegarde lui-même par défaut.** Une nouvelle installation est protégée d'emblée : vous n'avez pas à réfléchir à la sauvegarde de Databasus lui-même.

- **Où va la copie :** une copie de la base interne est enregistrée dans les mêmes stockages que les sauvegardes de vos bases.
- **Pourquoi c'est sûr :** la copie est chiffrée avec la clé maîtresse, vous pouvez donc la conserver à côté de vos autres sauvegardes.
- **Choisir les stockages :** pour écarter certains stockages, excluez-les dans **Databasus settings → Databasus backups**. Pour choisir vous-même les stockages, désactivez-y **Back up to every storage**.

**Conservez la clé maîtresse séparément.** Databasus vous demande de la télécharger lors de votre première visite, et elle est aussi enregistrée dans `./databasus-data/secret.key`. Sans elle, ni les sauvegardes Databasus ni les sauvegardes de vos bases ne peuvent être déchiffrées. Conservez-la comme les codes de récupération de l'authentification à deux facteurs : en lieu sûr, hors du serveur Databasus.

Préférez un stockage distant à un disque local sur le même serveur.

Voir [comment sauvegarder et restaurer Databasus](https://databasus.com/fr/faq/#backup-databasus).

---

## 🛡️ Ingénierie de sécurité et de fiabilité

Consultez le [processus complet de sécurité et de fiabilité](https://databasus.com/fr/security/#security-and-reliability-engineering).

Avant chaque version, Databasus lance des contrôles automatiques pour réduire les risques de vulnérabilités, de fuites de données et de sauvegardes impossibles à restaurer :

- **Analyses de sécurité :** recherche de vulnérabilités connues dans le code, les dépendances et les images de conteneurs, ainsi que de secrets exposés.
- **Tests de restauration :** cycles complets de sauvegarde et de restauration dans de vrais conteneurs de bases de données, pour chaque moteur et version majeure pris en charge.
- **Conditions de publication :** les tests, les compilations et les contrôles de sécurité doivent réussir. Les alertes critiques CodeQL ouvertes dans l’analyse de la version bloquent sa publication.

En plus de ces contrôles, Databasus est régulièrement audité par des pentesteurs et par des outils de sécurité basés sur l’IA. Signalez les vulnérabilités en privé en suivant [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme) ; ces signalements sont prioritaires.

Les vulnérabilités corrigées sont publiées sous forme d’avis, avec un CVE lorsqu’il est attribué, sur la [page Security du dépôt](https://github.com/databasus/databasus/security). Les avis publiés montrent un produit fiable, activement maintenu et éprouvé en conditions réelles. Chaque avis de cette page correspond à une faille trouvée et corrigée avant que des attaquants ne la découvrent. Les outils que personne n’audite n’ont rien à publier, ce qui ne veut pas dire qu’ils n’ont rien à corriger : personne n’a encore cherché.

### Conditions requises pour S3 Object Lock

Indiquez une durée uniquement si Object Lock est actif sans durée par défaut. Databasus vérifie la protection irréversible COMPLIANCE de chaque version dès le début de l’envoi. Un champ vide applique les règles du bucket avec vérification à la suppression. Suspendez les envois et les tests et attendez leur fin avant de modifier les règles. La durée explicite peut remplacer une règle ajoutée entre la vérification et l’écriture.

Autorisez la consultation des paramètres Object Lock, des durées de rétention et du statut Legal Hold, la définition des durées ainsi que la lecture, la liste et la suppression des versions. Si vous n’avez pas fixé de durée minimale lors de l’envoi, Databasus peut retirer la sauvegarde du catalogue même si S3 refuse ces consultations ou ne les prend pas en charge. Un verrou invisible peut laisser des fichiers dans le bucket et rendre la restauration définitivement impossible.

Si vous indiquez une durée minimale et que Databasus ne peut pas confirmer que S3 a enregistré l’objet, l’écriture échoue et le nettoyage reste en attente. Si vous laissez le champ vide et que la réponse se perd, Databasus peut réessayer et terminer le transfert. En cas de réponse perdue, de verrouillage ou de risque de supprimer un fichier remplacé, supprimez les fichiers de test après expiration.

Avant la mise à jour, vérifiez la destination des fichiers et suppressions en attente. Les anciennes destinations sont inconnues et des versions du mauvais bucket pourraient être définitivement supprimées. Pour les fichiers et les suppressions en attente sans historique des adresses, la migration enregistre la destination actuelle.

---

## 📝 Licence

Ce projet est distribué sous licence Apache 2.0 - voir le fichier [LICENSE](../../LICENSE) pour les détails

## 💬 Communauté

Rejoignez notre grande communauté de développeurs, de DBA et d'ingénieurs DevOps. Discutez avec nous sur Telegram [@databasus_community](https://t.me/databasus_community) et sur [Discord](https://databasus.com/discord).

- [Databasus sur le wiki officiel de PostgreSQL](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [Databasus dans le catalogue CNCF Landscape](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
