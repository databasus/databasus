import type { en } from '@/shared/i18n/locales/en';

export const fr: typeof en = {
  language: {
    nativeName: 'Français',
  },
  common: {
    dateTimeWithRelativeTime: '{{time}} ({{relativeTime}})',
    calendar: {
      monthLevelControl: 'Choisir le mois',
      yearLevelControl: 'Choisir l’année',
      nextMonth: 'Mois suivant',
      previousMonth: 'Mois précédent',
      nextYear: 'Année suivante',
      previousYear: 'Année précédente',
      nextDecade: 'Décennie suivante',
      previousDecade: 'Décennie précédente',
      seconds: 'Secondes',
    },
    actions: {
      clear: 'Effacer',
      togglePasswordVisibility: 'Afficher ou masquer le mot de passe',
      back: 'Retour',
      cancel: 'Annuler',
      close: 'Fermer',
      continue: 'Continuer',
      copy: 'Copier',
      create: 'Créer',
      delete: 'Supprimer',
      edit: 'Modifier',
      ok: 'OK',
      remove: 'Supprimer',
      retry: 'Réessayer',
      save: 'Enregistrer',
      transfer: 'Transférer',
    },
    answers: {
      no: 'Non',
      yes: 'Oui',
    },
    fields: {
      host: 'Hôte',
      name: 'Nom',
      password: 'Mot de passe',
      port: 'Port',
      status: 'Statut',
      type: 'Type',
      username: "Nom d'utilisateur",
    },
    states: {
      enabled: 'Activé',
      loading: 'Chargement...',
    },
    messages: {
      copiedToClipboard: 'Copié dans le presse-papiers',
      addressChangedEnterSecretAgain: "L'adresse a changé. Saisissez de nouveau cette valeur.",
    },
    // Joins translated words into one list (Chinese uses 、)
    listSeparator: ', ',
    websiteLink: 'Site web de Databasus',
    confirmation: {
      title: 'Confirmation',
      actionCountdown: '{{action}} ({{seconds}})',
    },
    command: {
      or: 'ou',
      copy: 'Copier {{name}}',
      prompt: 'Copier la demande',
      copied: 'Copié',
      failed: 'Échec de la copie. Sélectionnez le texte et copiez-le manuellement.',
    },
  },
  app: {
    update: {
      downloading: 'Téléchargement',
      install: 'Mettre à jour',
      unavailable: 'Téléchargement automatique indisponible.',
      manual: 'Téléchargez le programme d’installation manuellement.',
      openFailed: 'Impossible d’ouvrir le programme d’installation.',
      reveal: 'Afficher dans le dossier',
    },
    documentTitle: 'Databasus - sauvegarde de bases de données (PostgreSQL, MySQL, MongoDB)',
    languageControl: {
      title: 'Langue : {{language}}',
    },
    theme: {
      title: 'Thème : {{theme}}',
      light: 'Clair',
      dark: 'Sombre',
      system: 'Système',
    },
    navigation: {
      menu: 'Menu de navigation',
      databases: 'Bases de données',
      storages: 'Stockages',
      notifiers: 'Canaux de notification',
      workspaceSettings: 'Paramètres',
      profile: 'Profil',
      databasusSettings: 'Paramètres de Databasus',
      users: 'Utilisateurs',
      connectAi: 'Connecter une IA',
      docs: 'Documentation',
      documentation: 'Documentation',
      community: 'Communauté',
      discord: 'Discord',
      telegram: 'Telegram',
      newVersionAvailable: 'Nouvelle version disponible',
    },
    diskUsage: {
      title: 'Espace disque',
      hint: "Pour créer des sauvegardes en local et les restaurer, il faut assez d'espace sur le disque. Une restauration demande autant d'espace libre que la taille de la sauvegarde.",
      summary: '{{used}} sur {{total}} GB utilisés ({{percent}} %)',
    },
    workspaceSelection: {
      create: 'Créer un espace de travail',
      selected: 'Espace de travail',
      createNew: '+ Nouvel espace de travail',
    },
    starButton: {
      label: 'Mettre une étoile',
      ariaLabel: 'Mettre une étoile à databasus/databasus sur GitHub',
    },
    clipboardPaste: {
      title: 'Coller depuis le presse-papiers',
      submit: 'Valider',
      description:
        "L'accès automatique au presse-papiers n'est pas disponible. Collez votre contenu ci-dessous.",
    },
    oauthCallback: {
      failedTitle: "Échec de l'authentification",
      notCompleted: "La connexion n'a pas abouti. Recommencez.",
      returnToSignIn: 'Retour à la connexion',
      completing: "Finalisation de l'authentification...",
    },
  },
  errors: {
    storageChanged: 'Les paramètres ont changé. Vérifiez-les avant de refaire le test.',
    cleanupPending:
      'Le nettoyage des fichiers est toujours en cours. Attendez sa fin ou supprimez les stockages concernés un par un, en confirmant que les fichiers restants devront être supprimés manuellement.',
    alreadyMember: "Cet utilisateur est déjà membre de l'espace de travail.",
    userNotFound: 'Aucun compte n’utilise cette adresse e-mail.',
    cannotChangeOwnRole: "Vous ne pouvez pas modifier votre propre rôle dans l'espace de travail.",
    ownerRequiresTransfer:
      "Le propriétaire ne peut être ni modifié ni retiré. Transférez d'abord la propriété à un autre membre.",
    workspaceNotEmpty:
      "L'espace de travail contient encore des bases de données. Supprimez-les d'abord, puis supprimez l'espace de travail.",
    databaseConnectionFailed: 'Impossible de se connecter à la base de données : {{detail}}',
    slotWalLimitMissing:
      "Ce serveur ne limite pas les modifications qu'il conserve pour Databasus. Définissez la limite, puis enregistrez à nouveau.",
    slotWalLimitNotSettable:
      "Databasus n'a pas pu définir la limite. Exécutez ces commandes en tant que superutilisateur, puis utilisez Vérifier à nouveau.",
    inUse:
      "Il est encore utilisé par une base de données ou par une sauvegarde ou une restauration en cours. Réessayez quand plus rien ne l'utilise.",
    backupDeletionBlocked:
      'Impossible de supprimer la sauvegarde. Réessayez. Si le problème persiste, vérifiez la protection contre la suppression et les droits d’accès au stockage.',
    backupNotCompleted: 'Seule une sauvegarde terminée peut être vérifiée.',
    alreadyRunning: "C'est déjà en cours. Attendez la fin et réessayez.",
    noExtendableChain: 'Effectuez un backup complet avant de lancer un backup incrémental.',
    noRestorableBackup: 'Aucun backup terminé ne peut être restauré.',
    targetTimeUnreachable:
      'Les backups et le WAL disponibles ne permettent pas de restaurer à l’instant demandé.',
    notRunning: "Ce n'est plus en cours : il n'y a rien à annuler.",
    databasusBackupInUse:
      "C'est le dernier stockage où Databasus garde ses propres sauvegardes, il ne peut donc pas être supprimé. Demandez à l'administrateur du serveur d'ajouter un autre stockage ou de désactiver les sauvegardes Databasus vers celui-ci.",
    storageUnavailable: 'Le stockage ne peut pas fournir ce fichier.',
    recoveryIncompatible:
      'Cette version de Databasus ne peut pas restaurer ce fichier de sauvegarde Databasus.',
    recoveryNotReady: 'Cette restauration ne permet pas cette action dans son état actuel.',
    identityProofInvalid: 'Le code de confirmation est incorrect, expiré ou déjà utilisé.',
    identityProofUnavailable:
      'Impossible d’envoyer un code de confirmation : aucun serveur de messagerie ni aucune adresse ne peut le recevoir.',
    archiveTooLarge: 'Le fichier dépasse la limite d’envoi configurée.',
    onboardingStepOutOfOrder:
      "Terminez d'abord l'étape précédente de la prise en main. Rechargez la page pour continuer.",
    instanceUnhealthy: 'L’instance présente des problèmes.',
    insufficientDiskSpace: "Le serveur Databasus n'a pas assez d'espace disque libre : {{detail}}",
    unknown: "Une erreur s'est produite. Réessayez.",
    networkUnreachable:
      'Impossible de joindre le serveur Databasus. Vérifiez votre connexion et réessayez.',
    requestFailed:
      "Le serveur n'a pas pu traiter la requête (HTTP {{status}}). Réessayez plus tard.",
    signInCodeIncorrect: 'Le code est incorrect.',
    pendingSignInNotUsable: 'Cette connexion ne peut plus aboutir. Reconnectez-vous.',
    pendingSignInNotResendable: "Cette étape de connexion n'envoie pas de code.",
    secondFactorInvalid: 'Le code est erroné ou a déjà été utilisé.',
    tooManyWrongCodes:
      "Trop de codes erronés ont été saisis pour ce compte. Vous pourrez réessayer dans moins d'une heure.",
    authenticatorAppRequired:
      "Cette instance exige une application d'authentification, elle ne peut donc pas être dissociée. Vous pouvez la remplacer.",
    authenticatorSetupNotUsable:
      "Cette configuration a expiré ou a reçu trop de codes erronés. Recommencez l'association de l'application.",
    signInCodeNotSent:
      "L'instance n'a pas pu envoyer le code de connexion. Réessayez plus tard ou prévenez un administrateur.",
    tooManySignInCodes:
      'Trop de codes de connexion ont été demandés pour ce compte au cours de la dernière heure. Réessayez plus tard.',
    signInCodeResentTooSoon:
      "Un code a été envoyé il y a moins d'une minute. Attendez une minute avant d'en demander un autre.",
    rateLimited: 'Trop de tentatives. Patientez un peu et réessayez.',
    emailNotConfigured: "L'instance n'a pas de serveur de messagerie configuré.",
    invitationNotFound: 'Invitation introuvable ou expirée.',
    publicUrlNotConfigured:
      'L’instance n’a pas d’adresse publique configurée. Définissez DATABASUS_URL pour envoyer des liens d’invitation par e-mail.',
    adminEmailMissing:
      "Votre compte n'a pas d'adresse e-mail valide à laquelle envoyer un e-mail de test.",
    invalidRequest:
      "Le serveur a refusé la requête car elle n'est pas valide. Rechargez la page et réessayez.",
    notFound: "L'élément demandé est introuvable. Il a peut-être été supprimé.",
    internal: "Une erreur interne s'est produite sur le serveur. Réessayez plus tard.",
    unauthenticated: 'Votre session a pris fin. Reconnectez-vous.',
    permissionDenied: "Vous n'avez pas l'autorisation de faire cela.",
    humanVerificationFailed: 'La vérification anti-robot a échoué. Effectuez-la et réessayez.',
    emailNotFound: 'Aucun compte ne correspond à cette adresse e-mail. Vérifiez l’adresse.',
    passwordIncorrect: 'Le mot de passe est incorrect.',
    passwordNotSet: 'Aucun mot de passe n’est défini pour ce compte.',
    passwordNotSetGoogle:
      'Aucun mot de passe n’est défini pour ce compte. Connectez-vous avec Google.',
    passwordNotSetGithub:
      'Aucun mot de passe n’est défini pour ce compte. Connectez-vous avec GitHub.',
    passwordNotSetGoogleGithub:
      'Aucun mot de passe n’est défini pour ce compte. Connectez-vous avec Google ou GitHub.',
    userDeactivated: 'Ce compte est désactivé. Demandez à un administrateur de le réactiver.',
    registrationClosed:
      'Les inscriptions sont fermées sur cette instance. Demandez une invitation à un administrateur.',
    emailTaken: 'Cette adresse e-mail est déjà utilisée.',
    invalidResetCode:
      'Le code de réinitialisation est incorrect ou a expiré. Demandez-en un nouveau.',
    oauthNotConfigured: "La connexion avec ce fournisseur n'est pas configurée sur cette instance.",
    oauthFailed:
      "Le fournisseur de connexion n'a pas confirmé votre compte. Vérifiez que votre adresse e-mail y est validée et réessayez.",
  },
  status: {
    logicalBackup: {
      inProgress: 'En cours',
      completed: 'Réussie',
      failed: 'Échouée',
      canceled: 'Annulée',
    },
    physicalBackup: {
      inProgress: 'En cours',
      completed: 'Réussie',
      error: 'Erreur',
      chainBroken: 'Chaîne rompue',
      canceled: 'Annulée',
    },
    restoreVerification: {
      verifiedSuccessful: 'Vérifiée',
      verificationFailed: 'Vérification échouée',
    },
    restore: {
      inProgress: 'En cours',
      completed: 'Réussie',
      failed: 'Échouée',
      canceled: 'Annulée',
    },
    verification: {
      pending: 'En attente',
      running: 'En cours',
      completed: 'Réussie',
      failed: 'Échouée',
      canceled: 'Annulée',
    },
    health: {
      available: 'Disponible',
      unavailable: 'Indisponible',
    },
    agent: {
      neverSeen: 'Jamais connecté',
      online: 'En ligne',
      stale: 'Réponse tardive',
      offline: 'Hors ligne',
    },
  },
  schedules: {
    hours: 'Heures',
    minutes: 'Minutes',
    timePeriod: 'AM ou PM',
    types: {
      hourly: 'Toutes les heures',
      daily: 'Tous les jours',
      weekly: 'Toutes les semaines',
      monthly: 'Tous les mois',
      cron: 'Cron',
    },
    weekdays: {
      mon: 'Lun.',
      tue: 'Mar.',
      wed: 'Mer.',
      thu: 'Jeu.',
      fri: 'Ven.',
      sat: 'Sam.',
      sun: 'Dim.',
    },
    weekday: 'Jour de la semaine',
    dayOfMonth: 'Jour du mois',
    cronExpression: 'Expression cron (UTC)',
    timeOfDay: 'Heure',
    nextRun: 'Prochaine exécution : {{time}}',
    invalidCron: 'Expression cron non valide',
    cronHelp: {
      format: 'Format cron : minute, heure, jour, mois, jour de la semaine (UTC)',
      examples: 'Exemples :',
      dailyAt2am: 'Tous les jours à 2 h 00 UTC',
      every6Hours: 'Toutes les 6 heures',
      mondaysAt3am: 'Tous les lundis à 3 h 00 UTC',
      twiceAMonth: 'Le 1er et le 15 du mois à 4 h 30 UTC',
    },
  },
  auditLogs: {
    title: "Journaux d'audit",
    open: 'Ouvrir',
    columns: {
      user: 'Utilisateur',
      message: 'Événement',
      workspace: 'Espace de travail',
      created: 'Date',
    },
    systemUser: 'Système',
    empty: "Aucune entrée d'audit trouvée.",
    loadingMore: "Chargement d'autres entrées...",
    allLoaded: 'Toutes les entrées sont chargées',
  },
  settings: {
    title: 'Paramètres de Databasus',
    externalRegistrations: {
      title: 'Autoriser les inscriptions externes',
      description:
        'Désactivé par défaut. Si l’option est activée, tout le monde peut créer un compte depuis l’écran de connexion.',
    },
    memberInvitations: {
      title: 'Autoriser les invitations par les membres',
      description:
        'Si l’option est activée, les administrateurs d’espace de travail qui n’administrent pas l’instance peuvent créer des liens d’invitation. Sinon, seuls les administrateurs de l’instance peuvent inviter de nouvelles personnes.',
    },
    memberWorkspaceCreation: {
      title: 'Les membres peuvent créer des espaces de travail',
      description:
        "Si l'option est activée, les membres (utilisateurs non administrateurs) peuvent créer des espaces de travail. Sinon, seuls les administrateurs peuvent en créer.",
    },
    twoFactorAuth: {
      title: 'Exiger la 2FA',
      description:
        'Une fois activée, chaque connexion par mot de passe, y compris celle des administrateurs, doit aussi passer la 2FA.',
      method: 'Second facteur',
      methods: {
        email: 'Code envoyé par e-mail',
        authenticatorApp: "Application d'authentification",
      },
      authenticatorAppExamples: 'Par exemple Google Authenticator, Microsoft Authenticator, etc.',
      mailServerRequired:
        "Le code envoyé par e-mail nécessite un serveur de messagerie. <mailServerLink>Configurez le SMTP</mailServerLink> d'abord.",
    },
    saving: 'Enregistrement...',
    saveChanges: 'Enregistrer les modifications',
    reset: 'Réinitialiser',
    updated: 'Paramètres enregistrés',
    readMore:
      'Pour en savoir plus sur ces paramètres, <docsLink>consultez la documentation</docsLink>',
    mailServer: {
      title: 'Serveur de messagerie',
      configured: 'Le serveur de messagerie <status>est configuré</status>.',
      notConfigured: "Le serveur de messagerie <status>n'est pas configuré</status>.",
      description:
        'Il envoie les invitations, les codes de réinitialisation du mot de passe et les codes de connexion. Les canaux de notification par e-mail ont leurs propres paramètres SMTP.',
      docs: 'La <docsLink>documentation SMTP</docsLink> explique comment connecter un serveur de messagerie.',
      sendTestEmail: 'Envoyer un e-mail de test',
      testEmailSent: 'E-mail de test envoyé à {{email}}',
      testEmailNotDelivered:
        "Le serveur de messagerie n'a pas accepté l'e-mail de test pour <email/> : <failureDetail/>",
    },
    healthcheck: {
      title: 'Vérification de disponibilité',
      openInNewTab: 'Cliquez pour ouvrir dans un nouvel onglet',
      copied: 'URL de vérification de disponibilité copiée dans le presse-papiers',
      description:
        'Utilisez cette URL pour surveiller la disponibilité de votre instance Databasus',
    },
  },
  databases: {
    types: {
      postgresql: 'PostgreSQL',
      mysql: 'MySQL',
      mariadb: 'MariaDB',
      mongodb: 'MongoDB',
      sqlite: 'SQLite',
      files: 'Fichiers',
    },
    sslModes: {
      disable: 'Désactivé',
      require: 'Requis',
      verifyCa: 'Vérifier la CA',
      verifyFull: 'Vérification complète',
    },
    physicalBackupTypes: {
      full: 'Sauvegardes complètes uniquement',
      fullIncremental: 'Complète + incrémentale',
      fullIncrementalWalStream: 'Complète + incrémentale + streaming WAL',
    },
    list: {
      addDatabase: 'Ajouter une base de données',
      searchPlaceholder: 'Rechercher une base de données',
      noSearchResults: 'Aucune base de données ne correspond à « {{query}} »',
      description: "Une base de données, c'est ce que nous sauvegardons",
      backToList: '← Retour aux bases de données',
    },
    card: {
      storage: 'Stockage : <storageName/>',
      storageWithOthers: 'Stockage : <storageName/> (+{{count}})',
      lastBackup: 'Dernière sauvegarde {{relativeTime}}',
      hasBackupError: 'Erreur de sauvegarde',
    },
    tabs: {
      config: 'Configuration',
      backups: 'Sauvegardes',
      verifications: 'Vérifications',
      monitoring: 'Surveillance',
    },
    create: {
      title: 'Ajouter une base de données à sauvegarder',
      namePlaceholder: 'Ma base préférée',
      orSetUpWithAi: 'ou configurez avec l’IA',
      creating: 'Création de la base de données...',
      finishing: 'Finalisation de la configuration de la base de données...',
      createdButNotFinished:
        "La base de données a été créée, mais sa configuration n'est pas terminée. Motif : {{reason}}",
      complete: 'Terminer',
      backupType: {
        title: 'Choisissez le type de sauvegarde',
        logical: {
          title: 'Logique',
          description: 'Recommandée pour les bases de moins de 50 GB. Plus simple à configurer.',
        },
        physical: {
          title: 'Physique',
          description:
            'Pour les bases de plus de 50 GB. Permet la restauration à un instant donné et améliore le RPO/RTO, mais demande une configuration supplémentaire.',
        },
      },
    },
    config: {
      namePlaceholder: 'Saisissez un nom...',
      removing: 'Suppression de la base de données...',
      lastBackupError: {
        title: 'Erreur de la dernière sauvegarde',
        errorLabel: 'Erreur :',
        clearedByNextBackup: 'L’erreur disparaîtra après la prochaine sauvegarde réussie.',
      },
      sections: {
        database: 'Paramètres de la base de données',
        backupConfig: 'Configuration des sauvegardes',
        healthcheck: 'Vérification de disponibilité',
        restoreVerification: 'Vérification de restauration',
        notifiers: 'Canaux de notification',
      },
      copyConfirmation:
        'Voulez-vous vraiment copier cette base de données ? Une nouvelle base de données avec les mêmes paramètres sera créée.',
      removeConfirmation:
        'Voulez-vous vraiment supprimer cette base de données ? Cette action est irréversible.',
      copied: {
        title: 'Base de données copiée !',
        description: '« {{name}} » a été créée',
      },
      connectionTestSucceeded: {
        title: 'Connexion réussie !',
        description: 'La connexion à la base de données fonctionne',
      },
    },
    actions: {
      testConnection: 'Tester la connexion',
      replace: 'Remplacer',
    },
    fields: {
      version: 'Version de {{engine}}',
      databaseName: 'Nom de la base',
      sslMode: 'Mode SSL',
      useHttps: 'Utiliser HTTPS',
      cpuCount: 'Nombre de CPU',
      backupType: 'Type de sauvegarde',
      clientCertificate: 'Certificat client',
      clientKey: 'Clé client',
      serverCaCertificate: 'Certificat CA du serveur',
      includeSchemas: 'Schémas inclus',
      includeTables: 'Tables incluses',
      excludeTables: 'Tables exclues',
      excludeWholeTables: 'Tables exclues entièrement',
      excludeTableData: 'Données de tables exclues',
      skipUserMappings: "Ignorer les correspondances d'utilisateurs",
      excludeExtensions: 'Exclure les extensions',
      restoreOwnership: 'Restaurer les propriétaires',
      restorePrivileges: 'Restaurer les privilèges',
      excludeEvents: 'Exclure les événements',
      galeraReplication: 'Réplication Galera',
      useSrvConnection: 'Connexion SRV',
      directConnection: 'Connexion directe',
      authDatabase: "Base d'authentification",
      excludeCollections: 'Collections exclues',
    },
    edit: {
      parseFromClipboard: 'Remplir depuis le presse-papiers',
      clipboardEmpty: 'Le presse-papiers est vide',
      clipboardReadFailed:
        'Impossible de lire le presse-papiers. Vérifiez les autorisations du navigateur.',
      connectionStringParsed: 'Champs remplis à partir de la chaîne de connexion',
      connectionStringParsedWithoutPassword:
        'Champs remplis à partir de la chaîne de connexion. Saisissez le mot de passe manuellement.',
      connectionStringPaste: {
        title: 'Collez la chaîne de connexion de {{provider}}',
        pasteFromClipboard: 'Coller depuis le presse-papiers',
        orEnterManually: 'ou saisissez les informations manuellement',
        neonHint: 'Dans la console Neon, cliquez sur Connect et copiez la chaîne.',
      },
      connectionTestFailed: 'Impossible de joindre la base de données : {{error}}',
      connectionTestPassed: {
        title: 'Test de connexion réussi',
        description: "Vous pouvez passer à l'étape suivante",
      },
      ipWhitelistHint:
        "Si votre base de données n'accepte que certaines adresses IP, ajoutez l'adresse IP du serveur Databasus à la liste autorisée.",
      localhostHint:
        '<docsLink>Lisez cette page</docsLink> pour savoir comment sauvegarder une base de données locale',
      advancedSettings: 'Paramètres avancés',
      placeholders: {
        host: "Saisissez l'hôte {{engine}}",
        port: 'Saisissez le port {{engine}}',
        username: "Saisissez le nom d'utilisateur {{engine}}",
        password: 'Saisissez le mot de passe {{engine}}',
        databaseName: 'Saisissez le nom de la base {{engine}}',
      },
      cpuCountTooltip:
        'Nombre de cœurs CPU utilisés pour la sauvegarde et la restauration. Une valeur plus élevée peut accélérer ces opérations, mais consomme plus de ressources.',
      includeTablesPlaceholder: 'Toutes les tables (par défaut)',
      includeTablesTooltip:
        "Seules ces tables et vues sont sauvegardées. Laissez vide pour sauvegarder toute la base. Les noms doivent correspondre exactement, majuscules comprises ; les motifs ne sont pas pris en charge. Les tables indiquées dans « Tables exclues » sont laissées de côté. Les procédures, fonctions et événements restent sauvegardés pour toute la base. Une vue n'est restaurée que si ses tables de base figurent aussi dans la liste. Vous pouvez coller une liste séparée par des virgules ou des retours à la ligne.",
      excludeTablesPlaceholder: 'Aucune table exclue',
      excludeTablesTooltip:
        'Noms des tables à exclure de la sauvegarde. Vous pouvez coller une liste séparée par des virgules ou des retours à la ligne.',
      serverCaCertificateTooltip:
        'Facultatif. Si ce certificat est fourni, celui du serveur est vérifié avec cette CA (verify-ca / verify-full).',
      copyFailed: 'Échec de la copie',
      postgresql: {
        supabaseHint:
          '<docsLink>Lisez cette page</docsLink> pour savoir comment sauvegarder une base de données Supabase',
        includeSchemasPlaceholder: 'Tous les schémas (par défaut)',
        excludeTablesTooltip:
          "Tables entièrement exclues de la sauvegarde : après une restauration, elles n'existeront pas. Utilisez 'tablename' ou 'schema.tablename'. Un nom sans schéma ne trouve que les tables du search_path par défaut, généralement 'public' ; utilisez '*.tablename' pour chercher dans tous les schémas. Les motifs glob sont acceptés (par ex. 'logs_*'). Vous pouvez coller une liste séparée par des virgules ou des retours à la ligne.",
        excludeTableDataTooltip:
          "Tables sauvegardées sans leurs lignes : après une restauration, elles existent avec leur structure, leurs index et leurs contraintes, mais vides. Utilisez 'tablename' ou 'schema.tablename'. Un nom sans schéma ne trouve que les tables du search_path par défaut, généralement 'public' ; utilisez '*.tablename' pour chercher dans tous les schémas. Les motifs glob sont acceptés (par ex. 'logs_*'). Une table indiquée dans les deux champs est entièrement exclue. Les partitions d'une table partitionnée doivent être indiquées une par une ou par un motif comme 'events_*'. Si une autre table sauvegardée a une clé étrangère vers des lignes d'une table vidée, la restauration ne pourra pas recréer cette clé étrangère. Vous pouvez coller une liste séparée par des virgules ou des retours à la ligne.",
        excludeTableDataPlaceholder: 'Aucune donnée de table exclue',
        skipUserMappingsTooltip:
          "Ne pas restaurer les correspondances d'utilisateurs (user mappings, instructions CREATE USER MAPPING). Activez cette option si le rôle de sauvegarde ne peut pas lire les identifiants de ces correspondances : sinon, elles sont exportées sans options et font échouer la restauration des FDW comme oracle_fdw.",
        excludeExtensionsTooltip:
          "Ne pas restaurer les définitions d'extensions (instructions CREATE EXTENSION). Activez cette option si vous restaurez vers un service PostgreSQL managé où le fournisseur gère les extensions.",
        restoreOwnershipTooltip:
          "Appliquer les instructions ALTER OWNER du dump pour que les objets restaurés gardent leur propriétaire d'origine. L'utilisateur de connexion doit pouvoir attribuer ces rôles, ce qui demande en général un superutilisateur.",
        restorePrivilegesTooltip:
          "Appliquer les instructions GRANT et REVOKE du dump pour que les objets restaurés gardent leurs ACL d'origine. L'utilisateur de connexion doit pouvoir accorder des droits aux rôles concernés, ce qui demande en général un superutilisateur.",
        backupTypeTooltips: {
          full: 'Sauvegardes complètes périodiques. Chaque sauvegarde se suffit à elle-même.',
          fullIncremental:
            'Sauvegardes complètes, plus des sauvegardes incrémentales qui ne stockent que les changements depuis la sauvegarde précédente. Plus légères et plus rapides.',
          fullIncrementalWalStream:
            'Ajoute un streaming WAL continu aux sauvegardes complètes et incrémentales. Seule cette option permet la restauration à un instant donné (PITR), mais elle prend plus de place et la restauration est plus lente.',
        },
      },
      mariadb: {
        skipEvents: 'Ignorer les événements',
        skipEventsTooltip:
          "Ne pas sauvegarder les événements de la base de données. Activez cette option si le planificateur d'événements est désactivé sur votre serveur MariaDB.",
        skipGaleraDisable: 'Ne pas désactiver à la restauration',
        skipGaleraDisableTooltip:
          "Par défaut, Databasus exécute SET SESSION wsrep_on=OFF pendant la restauration pour éviter les erreurs de taille de writeset Galera. Cela demande le privilège SUPER. Activez cette option pour sauter cette étape si votre fournisseur managé refuse SUPER : les grosses restaurations risquent alors d'atteindre les limites de writeset de Galera.",
      },
      mongodb: {
        srvTooltip:
          "Activez cette option pour les connexions SRV de MongoDB Atlas (mongodb+srv://). Le port n'est pas nécessaire pour une connexion SRV.",
        srvOverTunnelTooltip:
          "Indisponible via un tunnel SSH : SRV résout sa propre liste d'hôtes et contourne le port redirigé.",
        directConnectionTooltip:
          'Se connecter directement à un seul serveur, sans découverte du replica set. Utile quand le serveur est derrière un répartiteur de charge, un proxy ou un tunnel.',
        directConnectionOverTunnelTooltip:
          "Toujours activée tant que le tunnel SSH est actif : un tunnel n'expose qu'une seule adresse, la découverte du replica set est donc impossible.",
        excludeCollectionsPlaceholder: 'Aucune collection exclue',
        excludeCollectionsTooltip:
          'Noms des collections à exclure de la sauvegarde. Vous pouvez coller une liste séparée par des virgules ou des retours à la ligne.',
      },
    },
    show: {
      galeraDisableSkipped: 'Non désactivée à la restauration',
    },
    sqlite: {
      filePath: 'Fichier de la base',
      filePathTooltip:
        'Le chemin absolu du fichier de la base SQLite sur le serveur. L’utilisateur SSH doit pouvoir le lire et, en mode WAL, lire aussi ses fichiers -wal et -shm.',
      hostTooltip:
        'Le serveur qui contient le fichier de la base. Databasus s’y connecte en SSH et copie le fichier avec son propre programme : le serveur n’a pas besoin de sqlite3. Les serveurs Linux en amd64 et arm64 sont pris en charge.',
    },
    files: {
      hostTooltip:
        "Le serveur qui contient les fichiers. Databasus se connecte en SSH et les lit via SFTP, le serveur n'a donc besoin d'aucun programme supplémentaire.",
      paths: {
        label: 'Chemins',
        tooltip:
          'Chemins absolus des fichiers et dossiers à sauvegarder. Un dossier est sauvegardé avec tout son contenu. Vous pouvez coller plusieurs chemins, un par ligne.',
        add: 'Ajouter un chemin',
        remove: 'Supprimer le chemin {{number}}',
        rowLabel: 'Chemin {{number}}',
        mustBeAbsolute: 'Le chemin doit être absolu et commencer par /',
      },
      patterns: {
        label: 'Exclure',
        placeholder: 'node_modules, *.log, /srv/app/cache',
        common: {
          nodeModules: 'Dépendances JavaScript, réinstallées par npm',
          git: 'Historique du dépôt Git',
          log: 'Fichiers journaux',
          cache: 'Caches des applications',
          tmp: 'Fichiers temporaires',
          pycache: 'Fichiers Python compilés',
        },
        help: {
          open: "Fonctionnement des motifs d'exclusion",
          title: "Motifs d'exclusion",
          name: "Un nom sans barre oblique correspond à un fichier ou dossier de ce nom n'importe où : node_modules, *.log. Un * remplace n'importe quels caractères, un ? en remplace un seul.",
          wholePath: 'Un motif qui commence par / correspond à un chemin complet : /srv/app/cache.',
          anySegments:
            "Dans un chemin complet, ** correspond à n'importe quel nombre de dossiers : /srv/**/cache.",
          caseSensitive:
            'Les motifs respectent la casse. Un dossier exclu est ignoré avec tout son contenu.',
        },
        problems: {
          tooLong: 'Le motif dépasse 1024 octets',
          controlCharacter: 'Le motif contient un caractère de contrôle',
          reservedCharacter: 'Les caractères [ et \\ ne sont pas pris en charge dans les motifs',
          relativeWithSlash:
            "Un motif avec une barre oblique doit commencer par /. Écrivez {{name}} pour exclure ce nom n'importe où, ou un chemin complet comme {{wholePath}}",
          anySegmentsInName: '** ne fonctionne que dans un chemin complet qui commence par /',
          anySegmentsNotWhole: '** doit occuper un segment entier du chemin, comme /srv/**/cache',
        },
      },
      scan: {
        title: 'Décompte des fichiers',
        running: 'Décompte des fichiers...',
        stop: 'Arrêter',
        scanAgain: 'Recompter',
        stopped: 'Le décompte a été arrêté, ces chiffres sont donc incomplets.',
        failed: 'Le décompte a échoué',
        labels: {
          files: 'Fichiers',
          size: 'Taille',
          reading: 'Lecture',
        },
        result: {
          toBackUp: 'À sauvegarder',
          files: 'Fichiers',
          excluded: 'Exclu',
          excludedFiles: 'Fichiers exclus',
          excludedFolders: 'Dossiers exclus',
          unmatchedPatterns: 'Ces motifs ne correspondent à rien. Vérifiez leur orthographe :',
          unreadableTitle: 'Lecture impossible : {{count}}',
          unreadableHint:
            'La sauvegarde échouera sur ces éléments. Donnez le droit de lecture à l’utilisateur SSH ou excluez-les.',
          excludeUnreadable: 'Les exclure',
        },
      },
    },
    sshTunnel: {
      authTypes: {
        password: 'Mot de passe',
        privateKey: 'Clé privée',
      },
      title: 'Tunnel SSH',
      tooltip:
        "Pour une base de données dans un réseau fermé. Databasus se connecte à l'hôte SSH ci-dessous, et cet hôte joint la base de données avec l'hôte et le port indiqués plus haut.",
      host: 'Hôte SSH',
      hostTooltip:
        "L'hôte de la base de données indiqué plus haut est résolu par l'hôte SSH, pas par Databasus. Utilisez 127.0.0.1 si la base de données tourne sur l'hôte SSH lui-même.",
      port: 'Port SSH',
      username: 'Utilisateur SSH',
      usernamePlaceholder: "Saisissez l'utilisateur SSH",
      authType: 'Authentification SSH',
      credentials: 'Identifiants SSH',
      password: 'Mot de passe SSH',
      passwordPlaceholder: 'Saisissez le mot de passe SSH',
      privateKey: 'Clé privée SSH',
      keyPassphrase: 'Phrase secrète de la clé',
      keyPassphrasePlaceholder: 'Uniquement pour une clé chiffrée',
    },
    notifiers: {
      title: 'Canaux de notification',
      description:
        "Un canal de notification est l'endroit où les notifications sont envoyées (e-mail, Slack, Telegram, etc.)",
      multipleHint:
        'Vous pouvez choisir plusieurs canaux : les notifications seront envoyées à chacun.',
      selectPlaceholder: 'Choisissez des canaux de notification',
      createNew: 'Créer un canal de notification',
      addTitle: 'Ajouter un canal de notification',
      notifyTo: 'Notifier via',
      empty: 'Aucun canal de notification configuré',
    },
    slotWalLimit: {
      title: 'Limitez les modifications que le serveur conserve pour Databasus',
      explanation:
        "Databasus lit les modifications de votre base de données via un slot de réplication. Il fonctionne comme une file d'attente : PostgreSQL conserve chaque modification sur le disque dans des fichiers WAL jusqu'à ce que Databasus la lise. Si Databasus reste arrêté longtemps, la file grossit jusqu'à remplir le disque, et la base de données s'arrête.",
      checking: 'Vérification du serveur...',
      checkFailed:
        "Databasus n'a pas pu vérifier le serveur. Corrigez la cause, puis utilisez Vérifier à nouveau : {{reason}}",
      limitAlreadySet: 'Ce serveur a maintenant une limite. Utilisez Vérifier à nouveau.',
      recommendation:
        "Nous recommandons une limite de {{size}} : un quart de la taille de vos bases de données, au moins 10 GB. Au-delà, PostgreSQL supprime les fichiers les plus anciens au lieu de remplir le disque. La sauvegarde qui en avait besoin échoue, et la suivante repart d'une sauvegarde complète.",
      replicaWarning:
        "Cette limite s'applique à tous les slots de réplication de ce serveur. Une réplique qui prend plus de {{size}} de retard perd sa connexion et doit être reconstruite.",
      replicaAboveLimit:
        "Une réplique de ce serveur a déjà plus de {{size}} de retard, et cette limite la couperait. Vérifiez d'abord la réplique.",
      or: 'ou',
      platformLabel: "Où PostgreSQL s'exécute-t-il ?",
      platforms: {
        singleServer: 'PostgreSQL classique',
        cloudProvider: 'Fournisseur cloud',
      },
      instructions: {
        runManually:
          'Exécutez ces commandes manuellement en tant que superutilisateur, puis utilisez Vérifier à nouveau.',
        setByDatabasus:
          "Databasus exécutera ces commandes sur le serveur. Aucun redémarrage n'est nécessaire.",
        runAsSuperuser:
          'Exécutez ces commandes en tant que superutilisateur, puis utilisez Vérifier à nouveau.',
        patroni:
          "Exécutez ceci sur n'importe quel nœud Patroni, puis utilisez Vérifier à nouveau. Patroni applique le paramètre à tous les nœuds, il est donc conservé après une bascule.",
        cloudNativePg:
          "Ajoutez le paramètre à votre ressource Cluster et appliquez-la, puis utilisez Vérifier à nouveau. CloudNativePG l'applique à toutes les instances.",
        cloudProvider:
          'Réglez <code>max_slot_wal_keep_size</code> sur <code>{{value}}</code> dans les paramètres du serveur de votre fournisseur, par exemple dans le groupe de paramètres sur Amazon RDS, puis utilisez Vérifier à nouveau.',
      },
      stillMissing: "Le serveur n'a toujours pas de limite.",
      setLimit: 'Définir une limite de {{size}}',
      checkAgain: 'Vérifier à nouveau',
      formNotice: "Le serveur ne limite pas les modifications qu'il conserve pour Databasus.",
      howToSet: 'Comment définir la limite',
      settingsNotice:
        "Les sauvegardes continuent, mais ce serveur doit limiter les modifications qu'il conserve pour Databasus avant que la base de données puisse être modifiée.",
      viewerHint:
        'Les sauvegardes continuent. Un éditeur doit limiter les modifications que ce serveur conserve pour Databasus avant que la base de données puisse être modifiée.',
    },
    readOnlyUser: {
      dialogTitle: 'Créer un utilisateur en lecture seule',
      readOnly: {
        checking: "Vérification de l'utilisateur en lecture seule...",
        title: 'Créer un utilisateur en lecture seule pour Databasus ?',
        description:
          "Un utilisateur en lecture seule est un utilisateur {{databaseType}} aux droits limités : il peut lire les données de votre base, mais pas les modifier. C'est recommandé pour les sauvegardes, car :",
        noWriteCredentials:
          "<bold>Avec un utilisateur en lecture seule, aucun identifiant avec droits d'écriture n'est stocké</bold>. Même en cas de piratage, personne ne pourra corrompre vos données.",
        create: 'Oui, créer un utilisateur en lecture seule',
        skipTitle: "Ne pas créer d'utilisateur en lecture seule ?",
        skipQuestion: "Voulez-vous vraiment passer la création d'un utilisateur en lecture seule ?",
      },
      replicationOnly: {
        checking: "Vérification de l'utilisateur réservé à la réplication...",
        title: 'Créer un utilisateur réservé à la réplication pour Databasus ?',
        description:
          "Un utilisateur réservé à la réplication est un utilisateur {{databaseType}} aux droits limités : il peut lire les données de votre base, mais pas les modifier. C'est recommandé pour les sauvegardes, car :",
        noWriteCredentials:
          "<bold>Avec un utilisateur réservé à la réplication, aucun identifiant avec droits d'écriture n'est stocké</bold>. Même en cas de piratage, personne ne pourra corrompre vos données.",
        create: 'Oui, créer un utilisateur réservé à la réplication',
        skipTitle: "Ne pas créer d'utilisateur réservé à la réplication ?",
        skipQuestion:
          "Voulez-vous vraiment passer la création d'un utilisateur réservé à la réplication ?",
      },
      reasons: {
        preventsModifications:
          'il évite toute modification accidentelle des données pendant la sauvegarde',
        leastPrivilege: 'il respecte le principe du moindre privilège',
        bestPractice: "c'est une bonne pratique de sécurité",
      },
      securityNote:
        'Databasus applique une sécurité de niveau entreprise (<docsLink>en savoir plus</docsLink>). Mais aucune protection ne couvre tous les risques possibles.',
      noWritePrivileges: "L'utilisateur actuel <bold>n'a aucun privilège d'écriture</bold>.",
      noWriteRoles: "L'utilisateur actuel <bold>n'a aucun rôle d'écriture</bold>.",
      writePrivileges: "L'utilisateur actuel a les privilèges d'écriture suivants :",
      writeRoles: "L'utilisateur actuel a les rôles d'écriture suivants :",
      expand: '(afficher)',
      collapse: '(masquer)',
      skip: 'Passer',
      skipRisk:
        "Utiliser un utilisateur avec tous les droits pour les sauvegardes n'est pas recommandé et peut poser des risques de sécurité. Databasus vous recommande vivement de ne pas passer cette étape.",
      skipAdvice:
        "Une protection à 100 % n'existe pas. Mieux vaut se prémunir même contre un risque de piratage de 0,01 %. Il est donc préférable de choisir la voie sûre avec un utilisateur en lecture seule.",
      acceptRisks: "Oui, j'accepte les risques",
      continueSecurely: 'Continuer de façon sécurisée',
      forcedWalRotationUnavailable:
        "Cette source n'accorderait pas EXECUTE sur pg_switch_wal() au nouvel utilisateur, alors que le streaming WAL continu en a besoin pour garder le point de restauration proche du présent. Les sauvegardes complètes et incrémentales fonctionnent normalement avec ces identifiants.",
    },
    transfer: {
      title: 'Transférer la base de données vers un autre espace de travail',
      targetWorkspace: 'Espace de travail cible',
      selectWorkspace: 'Choisissez un espace de travail',
      storage: {
        title: 'Stockage',
        transferExisting: 'Transférer avec les stockages actuels',
        selectFromTarget: "Choisir un stockage de l'espace de travail cible",
        blocked:
          "D'autres bases de données sauvegardent dans l'un de ces stockages, ils ne peuvent donc pas être transférés avec cette base de données.",
        canTransfer: 'Le stockage peut être transféré',
        selectPlaceholder: 'Choisissez un stockage',
        createNew: 'Créer un stockage',
        addTitle: 'Ajouter un stockage',
        description:
          "Un stockage est l'endroit où les sauvegardes sont conservées (disque local, S3, etc.)",
      },
      notifiers: {
        title: 'Canaux de notification (facultatif)',
        transferWithDatabase: 'Transférer les canaux de notification avec la base de données',
        selectFromTarget: "Choisir des canaux de notification de l'espace de travail cible",
        willTransfer: 'Seront transférés :',
        willNotTransfer: "Ne seront PAS transférés (utilisés par d'autres bases de données) :",
        usedByDatabases: '{{name}} (bases de données : {{count}})',
        noneTransferred:
          "Aucun canal de notification ne sera transféré. Après le transfert, vous pourrez choisir des canaux dans l'espace de travail cible.",
        selectPlaceholder: 'Choisissez des canaux de notification (facultatif)',
      },
      submit: 'Transférer',
      transferred: {
        title: 'Base de données transférée !',
        description: '« {{name}} » a été transférée dans le nouvel espace de travail',
      },
    },
    connectionString: {
      errors: {
        empty: 'La chaîne de connexion est vide',
        unrecognizedFormat: 'Format de chaîne de connexion non reconnu',
        hostMissing: "La chaîne de connexion ne contient pas l'hôte",
        usernameMissing: "La chaîne de connexion ne contient pas le nom d'utilisateur",
        passwordMissing: 'La chaîne de connexion ne contient pas le mot de passe',
        databaseMissing: 'La chaîne de connexion ne contient pas le nom de la base de données',
        parseFailed: "Impossible d'analyser la chaîne de connexion",
        jdbc: {
          invalidFormat:
            'Format de chaîne de connexion JDBC non valide. Format attendu : {{expectedFormat}}',
          queryParametersMissing:
            'La chaîne de connexion JDBC ne contient pas les paramètres de requête (user et password)',
          usernameMissing:
            "La chaîne de connexion JDBC ne contient pas le nom d'utilisateur (paramètre user)",
          passwordMissing: 'La chaîne de connexion JDBC ne contient pas le paramètre password',
          parseFailed: "Impossible d'analyser la chaîne de connexion JDBC",
        },
        keyValue: {
          hostMissing: "La chaîne de connexion ne contient pas l'hôte. Utilisez host=hostname",
          usernameMissing:
            "La chaîne de connexion ne contient pas le nom d'utilisateur. Utilisez user=username",
          passwordMissing:
            'La chaîne de connexion ne contient pas le mot de passe. Utilisez password=yourpassword',
          databaseMissing:
            'La chaîne de connexion ne contient pas le nom de la base de données. Utilisez database=database',
          parseFailed: "Impossible d'analyser la chaîne de connexion au format clé=valeur",
        },
        libpq: {
          databaseMissing:
            'La chaîne de connexion ne contient pas le nom de la base de données. Utilisez dbname=database',
          parseFailed: "Impossible d'analyser la chaîne de connexion libpq",
        },
      },
    },
    sqliteConnectionErrors: {
      connectionFailed: {
        step: 'Connexion au serveur SSH impossible',
        hint: 'Vérifiez l’hôte et le port SSH, et que le serveur accepte les connexions de Databasus.',
      },
      badCredentials: {
        step: 'Le serveur SSH a refusé la connexion',
        hint: 'Vérifiez le nom d’utilisateur SSH et son mot de passe ou sa clé privée.',
      },
      hostPlatformUnsupported: {
        step: 'La plateforme du serveur n’est pas prise en charge',
        hint: 'Databasus sauvegarde SQLite uniquement sur des serveurs Linux à processeur amd64 ou arm64.',
      },
      readerNotStarted: {
        step: 'Databasus n’a pas pu lancer son lecteur sur le serveur',
        hint: 'Databasus dépose un petit programme dans le répertoire personnel de l’utilisateur SSH et le lance depuis cet endroit. Vérifiez que ce répertoire est accessible en écriture et n’est pas monté avec noexec.',
      },
      fileNotFound: {
        step: 'Fichier de la base introuvable',
        hint: 'Vérifiez le chemin. Il doit être absolu et désigner le fichier de la base lui-même.',
      },
      fileNotReadable: {
        step: 'L’utilisateur SSH ne peut pas lire le fichier de la base',
        hint: 'Donnez à l’utilisateur SSH le droit de lire le fichier, ou connectez-vous avec l’utilisateur de l’application à qui il appartient.',
      },
      walShmNotAccessible: {
        step: 'L’utilisateur SSH ne peut pas lire le fichier -wal ou -shm',
        hint: 'La base est en mode WAL : pour la lire, il faut aussi pouvoir lire ses fichiers -wal et -shm. Connectez-vous avec l’utilisateur de l’application, ou activez le bit setgid sur le répertoire de la base pour que ces fichiers reçoivent son groupe.',
      },
      notSqliteDatabase: {
        step: 'Ce fichier n’est pas une base SQLite',
        hint: 'Vérifiez que le chemin désigne un fichier de base SQLite 3 et non une sauvegarde, un journal ou un autre fichier.',
      },
    },
    filesConnectionErrors: {
      connectionFailed: {
        step: 'Impossible de se connecter au serveur SSH',
        hint: "Vérifiez l'hôte et le port SSH, et que le serveur accepte les connexions de Databasus.",
      },
      badCredentials: {
        step: 'Le serveur SSH a refusé la connexion',
        hint: "Vérifiez le nom d'utilisateur SSH et son mot de passe ou sa clé privée.",
      },
      sftpUnavailable: {
        step: 'Le serveur ne propose pas SFTP',
        hint: 'Activez le sous-système SFTP du serveur SSH, par exemple la ligne Subsystem sftp de sshd_config.',
      },
      fileNotFound: {
        step: 'Un chemin est introuvable',
        hint: 'Vérifiez que chaque chemin est absolu et existe sur le serveur.',
      },
      fileNotReadable: {
        step: "L'utilisateur SSH ne peut pas lire un chemin",
        hint: "Donnez à l'utilisateur SSH le droit de lecture sur ce chemin, ou connectez-vous avec un utilisateur qui l'a.",
      },
    },
    logicalConnectionErrors: {
      documentdbCollections: {
        title: 'Utilisez MongoDB pour cette base de données',
        summary:
          'Cette base de données utilise DocumentDB, qui stocke des collections MongoDB dans PostgreSQL. Une sauvegarde PostgreSQL ne peut pas restaurer ces collections : ajoutez donc la base de données à Databasus en tant que MongoDB, avec l’adresse de sa passerelle compatible MongoDB.',
      },
    },
    physicalConnectionErrors: {
      grantAsSuperuserNote:
        'Accordez-le avec la commande ci-dessous (en tant que superutilisateur).',
      applyAndRestartNote: 'Appliquez la modification ci-dessous, puis redémarrez PostgreSQL.',
      pgHbaNoEntry: {
        title: 'La réplication depuis cet hôte est refusée',
        summary:
          "PostgreSQL n'a aucune entrée pg_hba.conf qui autorise une connexion de réplication depuis Databasus. Les sauvegardes physiques passent par la réplication, qui exige une règle « host replication » : une règle « host all » ordinaire ne la couvre pas.",
        addLineNote:
          "Ajoutez la ligne ci-dessous à pg_hba.conf. Le premier « all » correspond à n'importe quel utilisateur et le second à n'importe quel hôte : pour restreindre l'accès, remplacez l'utilisateur par le rôle de réplication concerné et/ou l'hôte par une plage CIDR.",
        reloadNote:
          'Après avoir modifié pg_hba.conf, <bold>rechargez la configuration de PG</bold>.',
        managedNote:
          "Sur un PostgreSQL managé (RDS / Azure / GCP), pg_hba.conf n'est pas modifiable : activez plutôt l'accès externe ou la réplication dans la console du fournisseur.",
      },
      badCredentials: {
        title: "Nom d'utilisateur ou mot de passe incorrect",
        summary:
          "PostgreSQL a refusé les identifiants. Vérifiez le nom d'utilisateur et le mot de passe de cette base de données.",
      },
      noReplicationPrivilege: {
        title: "L'utilisateur n'a pas le droit de réplication",
        summary:
          "L'utilisateur s'est connecté, mais il n'a pas le privilège REPLICATION exigé par les sauvegardes physiques.",
        managedNote:
          'Sur AWS RDS, exécutez GRANT rds_replication TO {{username}}. Sur Azure / GCP, activez la réplication pour le rôle dans la console du fournisseur.',
      },
      noWalSwitchPrivilege: {
        title: "L'utilisateur ne peut pas forcer un changement de segment WAL",
        summary:
          "Le streaming WAL continu n'envoie un segment qu'une fois que la source l'a fermé : sur une base peu sollicitée en écriture, les WAL les plus récents restent donc sur la source jusqu'à ce que le segment de 16 MB soit plein. Forcer un changement de segment à intervalle régulier garde le point de restauration entre deux sauvegardes proche du présent, et cela demande EXECUTE sur pg_switch_wal(). Les sauvegardes complètes et incrémentales n'en ont pas besoin : elles restaurent l'état à la fin de chaque sauvegarde et ne rejouent aucun WAL archivé.",
        switchBackupTypeNote:
          'Ou passez le type de sauvegarde à <bold>Complète + incrémentale</bold>, qui ne rejoue pas de WAL archivé.',
        managedNote:
          'Sur un PostgreSQL managé (RDS / Azure / GCP), la fonction appartient au superutilisateur de la plateforme et un rôle client ne peut pas obtenir EXECUTE dessus : le streaming WAL continu y est donc indisponible. Utilisez plutôt des sauvegardes complètes + incrémentales.',
      },
      walLevelInvalid: {
        title: 'wal_level est trop bas',
        summary:
          'wal_level doit valoir « replica » ou « logical » pour les sauvegardes physiques. Sa valeur actuelle est inférieure.',
        applyNote:
          "Appliquez la modification ci-dessous, puis redémarrez PostgreSQL (wal_level ne prend effet qu'après un redémarrage).",
        managedNote:
          'Sur un PostgreSQL managé, définissez wal_level dans le groupe de paramètres du fournisseur.',
      },
      noWalSenders: {
        title: 'Aucun processus walsender disponible',
        summary:
          'max_wal_senders vaut 0 : PostgreSQL ne peut donc pas diffuser les WAL pour les sauvegardes.',
        managedNote:
          'Sur un PostgreSQL managé, définissez max_wal_senders dans le groupe de paramètres du fournisseur.',
      },
      noReplicationSlots: {
        title: 'Aucun slot de réplication disponible',
        summary:
          'max_replication_slots vaut 0 : PostgreSQL ne peut donc pas allouer de slot pour les sauvegardes.',
        managedNote:
          'Sur un PostgreSQL managé, définissez max_replication_slots dans le groupe de paramètres du fournisseur.',
      },
      walSummaryDisabled: {
        title: 'summarize_wal est désactivé',
        summary:
          'summarize_wal doit être activé pour les sauvegardes incrémentales. Il est actuellement désactivé sur ce serveur.',
        applyNote: 'Appliquez la modification ci-dessous (sans redémarrage).',
        thenNote: 'puis',
        managedNote:
          'Sur un PostgreSQL managé, définissez summarize_wal dans le groupe de paramètres du fournisseur.',
      },
      customTablespaces: {
        title: 'Les tablespaces personnalisés ne sont pas pris en charge',
        summary:
          'Ce cluster contient des tablespaces autres que pg_default / pg_global, que les sauvegardes physiques ne peuvent pas diffuser. Supprimez les tablespaces personnalisés ou passez cette base de données en sauvegardes logiques.',
      },
      physicalReplicationUnsupported: {
        title: 'Neon ne prend en charge que les sauvegardes logiques',
        summary:
          'Neon n’accepte aucune connexion de réplication physique : cette base de données ne peut donc pas être sauvegardée physiquement. Ajoutez-la de nouveau avec le type de sauvegarde « Logique ».',
      },
      systemIdentifierMismatch: {
        title: "Il s'agit d'un autre cluster",
        summary:
          "Le cluster à cette adresse n'a pas le même identifiant système que celui pour lequel cette sauvegarde a été configurée. Pointez Databasus vers le cluster d'origine ou créez une nouvelle entrée de base de données.",
      },
      connectionFailed: {
        title: 'Connexion impossible',
        summary:
          "Databasus n'a pas pu ouvrir de connexion de réplication. Vérifiez l'hôte, le port et le mode SSL, et qu'aucun pare-feu ne bloque la connexion.",
      },
    },
  },
  restores: {
    list: {
      empty: 'Aucune restauration pour le moment',
    },
    targetDatabase: {
      select: 'Choisir la base de données de destination',
      description:
        "Saisissez les informations de la base de données où la sauvegarde sera restaurée. <underline>Créez d'abord une base de données vide pour la restauration</underline>. Pendant la restauration, toutes ses données actuelles seront effacées",
      notInUseHint:
        "Assurez-vous que la base de données n'est pas utilisée en ce moment (vous ne voulez probablement pas restaurer les données dans la base d'où vient la sauvegarde)",
      submit: 'Restaurer dans cette base',
    },
    card: {
      startedAt: 'Début',
      duration: 'Durée',
      errorDetailsTooltip: "Cliquez pour voir le détail de l'erreur",
      cancelTooltip: 'Annuler la restauration',
      expectedDurationHint:
        'Une restauration prend en général 3 à 5 fois plus de temps que la sauvegarde (parfois moins, parfois plus selon le type de données)',
      expectedDurationLimit:
        "Elle peut donc prendre jusqu'à {{duration}} (en général beaucoup moins)",
    },
    errorDetails: {
      title: "Détail de l'erreur de restauration",
      copied: "Message d'erreur copié dans le presse-papiers",
      excludeExtensionsTip:
        "<bold>💡 Astuce :</bold> cette erreur survient en général lors d'une restauration vers un service PostgreSQL managé (Yandex Cloud, AWS RDS ou similaire). Essayez d'activer <bold>« Exclure les extensions »</bold> dans les paramètres avancés avant de restaurer.",
    },
    cancelConfirmation: {
      warning:
        '<bold>⚠️ Attention :</bold> si vous annulez cette restauration, votre base de données restera probablement corrompue ou incomplète. Vous devrez la recréer avant de tenter une nouvelle restauration.',
      question: 'Voulez-vous vraiment annuler ?',
      confirm: 'Oui, annuler la restauration',
    },
  },
  healthcheck: {
    attempts: {
      title: 'Vérifications de disponibilité',
      period: 'Période',
      periods: {
        today: "Aujourd'hui",
        sevenDays: '7 jours',
        thirtyDays: '30 jours',
        allTime: 'Depuis le début',
      },
      empty: 'Aucune donnée pour le moment',
    },
    config: {
      enable: 'Vérifier la disponibilité',
      isEnabled: 'Vérification activée',
      notifyWhenUnavailable: "Notifier en cas d'indisponibilité",
      checkIntervalMinutes: 'Intervalle de vérification (min)',
      attemptsBeforeDown: 'Tentatives avant indisponibilité',
      attemptRetentionDays: "Conserver l'historique (jours)",
      tooltips: {
        enable: 'Active ou désactive la vérification de disponibilité de cette base de données',
        notifyWhenUnavailable:
          'Envoyer des notifications quand la base de données devient indisponible',
        checkIntervalMinutes:
          'Fréquence de vérification de la disponibilité de la base de données (en minutes)',
        attemptsBeforeDown:
          'Nombre de tentatives échouées avant de considérer la base de données comme indisponible',
        attemptRetentionDays:
          "Nombre de jours pendant lesquels l'historique des vérifications de disponibilité est conservé",
      },
      neonConfirmationDescription:
        "Cette base de données tourne sur Neon. Neon met son calcul en veille quand personne n'est connecté et ne le facture pas pendant la veille. Une vérification par minute empêche la base de se mettre en veille : le calcul est alors facturé en continu et votre facture Neon peut augmenter.",
    },
  },
  workspaces: {
    roles: {
      owner: 'Propriétaire',
      admin: 'Administrateur',
      member: 'Membre',
      viewer: 'Lecteur',
    },
    fields: {
      name: "Nom de l'espace de travail",
      namePlaceholder: "Saisissez le nom de l'espace de travail",
    },
    create: {
      title: 'Créer un espace de travail',
      submit: "Créer l'espace de travail",
      defaultName: 'Mon espace de travail',
      description:
        "Un espace de travail regroupe :<lineBreak/>- vos bases de données ;<lineBreak/>- les stockages (disque local, S3, etc.) ;<lineBreak/>- les canaux de notification (e-mail, Slack, Telegram, etc.) ;<lineBreak/>- le contrôle d'accès (si vous travaillez en équipe).",
      nameRequired: "Saisissez un nom d'espace de travail",
      created: 'Espace de travail créé',
      permissionDenied: {
        title: 'Accès refusé',
        description:
          "Vous n'avez pas le droit de créer des espaces de travail. Demandez à l'administrateur de le créer pour vous.",
      },
    },
    settings: {
      databasusBackupInUse:
        "Les stockages de cet espace de travail reçoivent toutes les sauvegardes Databasus. Demandez d'abord à l'administrateur du serveur de désactiver les sauvegardes Databasus vers ces stockages ou d'ajouter un stockage hors de cet espace de travail.",
      title: "Paramètres de l'espace de travail",
      readOnly: "Vous n'avez pas le droit de modifier ces paramètres",
      nameRequired: "Le nom de l'espace de travail est obligatoire",
      saving: 'Enregistrement...',
      saveChanges: 'Enregistrer les modifications',
      reset: 'Réinitialiser',
      updated: 'Informations générales enregistrées',
    },
    delete: {
      dangerZone: 'Zone de danger',
      title: 'Supprimer cet espace de travail',
      description:
        "La suppression d'un espace de travail est définitive. Toutes les données et ressources associées à cet espace de travail seront supprimées pour toujours.",
      submit: "Supprimer l'espace de travail",
      deleting: 'Suppression...',
      notFound: 'Espace de travail introuvable',
      noPermission: "Vous n'avez pas le droit de supprimer cet espace de travail",
      hasDatabases:
        "Impossible de supprimer l'espace de travail. Supprimez d'abord toutes ses bases de données. Bases de données trouvées : {{count}}.",
      deleted: 'Espace de travail supprimé',
      confirmation: {
        title: "Supprimer l'espace de travail",
        question: "Voulez-vous vraiment supprimer l'espace de travail <workspaceName/> ?",
        warning:
          '<bold>Cette action est irréversible.</bold> Toutes les données et les ressources associées seront supprimées définitivement.',
        submit: "Supprimer l'espace de travail",
      },
    },
    members: {
      title: 'Utilisateurs',
      count: 'Membres : {{count}}',
      empty: 'Aucun membre',
      emptyHint: 'Cliquez sur « Ajouter un membre » pour commencer',
      fields: {
        member: 'Membre',
        role: 'Rôle',
        joined: 'Ajouté le',
        actions: 'Actions',
        user: 'Utilisateur',
        userPlaceholder: 'user@company.com',
      },
      add: {
        button: 'Ajouter',
        mode: 'Mode d’ajout',
        existingUser: 'Utilisateur existant',
        invite: 'Inviter',
        title: 'Ajouter un membre',
        submit: 'Ajouter',
        emailRequired: "L'adresse e-mail est obligatoire",
        hint: 'Ajoutez un utilisateur qui a déjà un compte sur cette instance.',
        inviteInstead: 'Aucun utilisateur trouvé. <inviteLink>Inviter par lien</inviteLink>',
        added: 'Membre ajouté',
      },
      roleChanged: 'Rôle du membre modifié',
      remove: {
        tooltip: 'Supprimer le membre',
        title: 'Supprimer le membre',
        question: 'Voulez-vous vraiment supprimer « {{email}} » de cet espace de travail ?',
        removed: 'Membre « {{email}} » supprimé',
      },
      invitations: {
        mark: 'Invitation',
        expires: 'Expire {{time}}',
        revoke: {
          title: 'Révoquer l’invitation',
          question: 'Révoquer l’invitation de « {{name}} » ? Son lien ne fonctionnera plus.',
          confirm: 'Révoquer',
          tooltip: 'Révoquer l’invitation',
          revoked: 'Invitation révoquée',
        },
        dialog: {
          hint: 'Créez un lien à usage unique pour une personne qui n’a pas encore de compte.',
          name: 'Nom temporaire',
          namePlaceholder: 'Jean',
          nameRequired: 'Saisissez un nom',
          nameHint:
            'Affiché dans la liste des membres jusqu’à ce que la personne s’inscrive avec son propre nom.',
          sendEmail: 'Envoyer l’invitation par e-mail',
          recipient: 'Destinataire',
          emailHint: 'La personne peut s’inscrire avec n’importe quelle adresse e-mail.',
          submit: 'Créer le lien',
        },
        created: {
          title: 'Lien d’invitation',
          shownOnce:
            'Copiez le lien maintenant : il n’est affiché qu’une fois. Il permet une inscription pendant 3 jours.',
          link: 'Lien d’invitation',
          emailSent: 'L’invitation a été envoyée à {{email}}.',
          emailFailed: 'L’e-mail n’a pas pu être envoyé. Envoyez le lien vous-même.',
          copyFailed: 'Impossible de copier le lien. Sélectionnez-le et copiez-le manuellement.',
        },
      },
    },
    transferOwnership: {
      button: 'Transférer la propriété',
      title: "Transférer la propriété de l'espace de travail",
      submit: 'Transférer la propriété',
      warning:
        '<bold>Attention :</bold> cette action est irréversible. Vous ne serez plus propriétaire de cet espace de travail et le nouveau propriétaire en aura le contrôle total.',
      noEligibleMembers:
        "Aucun membre à qui transférer la propriété. L'espace de travail doit compter au moins un autre membre.",
      newOwner: 'Nouveau propriétaire',
      newOwnerPlaceholder: 'Choisissez le membre qui deviendra propriétaire',
      newOwnerHint: "Le membre choisi deviendra propriétaire de l'espace de travail",
      memberRequired: 'Choisissez le membre à qui transférer la propriété',
      memberNotFound: 'Membre introuvable',
      transferred: 'Propriété transférée',
    },
    auditLogs: {
      empty: "Aucune entrée d'audit pour cet espace de travail.",
    },
  },
  users: {
    roles: {
      admin: 'Administrateur',
      member: 'Membre',
    },
    fields: {
      name: 'Nom',
      email: 'E-mail',
      yourName: 'Votre nom',
      yourEmail: 'Votre e-mail',
      confirmPassword: 'Confirmez le mot de passe',
      newPassword: 'Nouveau mot de passe',
    },
    validation: {
      emailInvalid: 'Saisissez une adresse e-mail valide',
      nameRequired: 'Le nom est obligatoire',
      emailRequired: "L'e-mail est obligatoire",
      passwordTooShort: 'Mot de passe trop court. Longueur minimale : {{minLength}}',
      passwordsDoNotMatch: 'Les mots de passe ne correspondent pas',
    },
    oauth: {
      divider: 'ou par e-mail',
      continueWithGithub: 'Continuer avec GitHub',
      continueWithGoogle: 'Continuer avec Google',
      invalidConfiguration: 'Configuration OAuth non valide',
    },
    signIn: {
      title: 'Connexion',
      submit: 'Se connecter',
      noAccount: 'Pas encore de compte ? <signUpLink>Inscrivez-vous</signUpLink>',
      emailNotFound:
        'Aucun compte ne correspond à cette adresse e-mail. Vérifiez-la ou <docsLink>retrouvez votre compte</docsLink>.',
      forgotPassword: 'Mot de passe oublié ?',
      setPassword: 'Définir un mot de passe',
      passwordRecoveryHint: 'Utilisez la récupération de mot de passe pour en définir un.',
      contactAdministratorHint: 'Contactez votre administrateur pour rétablir l’accès.',
    },
    signInCode: {
      title: 'Saisissez le code',
      description:
        'Nous avons envoyé un code à six chiffres à {{email}}. Il cesse de fonctionner 10 minutes après son envoi.',
      code: 'Code de connexion',
      submit: 'Se connecter',
      resend: 'Envoyer un autre code',
      backToSignIn: 'Retour à la connexion',
      invalidCode: 'Le code comporte 6 chiffres',
      codeResent: 'Un nouveau code est parti. Le précédent ne fonctionne plus.',
    },
    signInAuthenticatorCode: {
      title: "Saisissez le code de l'application",
      description:
        "Ouvrez votre application d'authentification et saisissez le code à six chiffres pour Databasus.",
      recoveryDescription:
        "Saisissez l'un des codes de récupération enregistrés lors de l'association de l'application.",
      submit: 'Se connecter',
      backToSignIn: 'Retour à la connexion',
    },
    signInAuthenticatorSetup: {
      title: "Associez une application d'authentification",
      description:
        "Cette instance exige une application d'authentification pour se connecter. Associez-en une maintenant pour continuer.",
      submit: 'Confirmer',
      backToSignIn: 'Retour à la connexion',
    },
    invitation: {
      title: 'Rejoindre l’espace de travail {{workspaceName}}',
      notFound: 'Invitation introuvable ou expirée',
      askForNewLink: 'Demandez un nouveau lien à la personne qui vous a invité.',
      toSignIn: 'Aller à la connexion',
    },
    signUp: {
      title: 'Inscription',
      namePlaceholder: 'Jean Dupont',
      submit: "S'inscrire",
      administersInstance:
        "Il s'agit du premier compte de cette instance : il en sera l'administrateur.",
      hasAccount: 'Vous avez déjà un compte ? <signInLink>Connectez-vous</signInLink>',
    },
    requestPasswordReset: {
      title: 'Réinitialiser le mot de passe',
      description:
        'Saisissez votre adresse e-mail et nous vous enverrons un code de réinitialisation.',
      submit: 'Envoyer le code',
      codeSent: 'Si cette adresse e-mail existe, un code de réinitialisation a été envoyé',
      rememberPassword:
        'Vous vous souvenez de votre mot de passe ? <signInLink>Connectez-vous</signInLink>',
    },
    resetPassword: {
      title: 'Réinitialiser le mot de passe',
      description: 'Saisissez le code reçu par e-mail et votre nouveau mot de passe.',
      code: 'Code de réinitialisation',
      confirmPassword: 'Confirmez le mot de passe',
      submit: 'Réinitialiser le mot de passe',
      invalidCode: 'Le code doit comporter 6 chiffres',
      succeeded: 'Mot de passe réinitialisé ! Redirection vers la connexion...',
      noCode:
        "Vous n'avez pas reçu de code ? <requestCodeLink>Demander un nouveau code</requestCodeLink>",
      backToSignIn: 'Retour à la connexion',
    },
    profile: {
      title: 'Profil',
      information: 'Informations du profil',
      userId: 'ID utilisateur',
      namePlaceholder: 'Saisissez votre nom',
      emailPlaceholder: 'Saisissez votre e-mail',
      role: 'Rôle',
      saveChanges: 'Enregistrer les modifications',
      noChanges: 'Aucune modification à enregistrer',
      updated: 'Profil mis à jour',
      signOut: 'Se déconnecter',
      apiTokens: {
        askYourAgent: 'Demandez à votre agent IA',
        orCopy: 'ou copiez le jeton',
        createdAt: 'Créé le {{date}}',
        title: 'Jetons API',
        description: 'Avec un jeton, un agent IA peut gérer Databasus directement en votre nom.',
        create: 'Créer un jeton',
        empty: 'Vous n’avez pas encore de jeton.',
        createTitle: 'Créer un jeton API',
        namePlaceholder: 'Jeton pour Claude',
        created: 'Jeton API créé',
        save: 'Ce jeton ne s’affiche qu’une seule fois.',
        copy: 'Copier le jeton',
        copied: 'Copié',
        copyFailed: 'Impossible de copier le jeton. Copiez-le manuellement.',
        unknown: 'Création du jeton non confirmée. Vérifiez la liste avant de réessayer.',
        delete: 'Supprimer le jeton',
        deleteTitle: 'Supprimer le jeton « {{name}} » ?',
        consequence: 'Les requêtes utilisant ce jeton échoueront.',
      },
      devices: {
        title: 'Appareils',
        thisDevice: 'Cet appareil',
        signedInAt: 'Connecté le {{date}}',
        activeNow: 'Actif maintenant',
        activeAgo: 'Actif {{relativeTime}}',
        signOutEverywhere: 'Se déconnecter de tous les appareils',
        signOutEverywhereTitle: 'Se déconnecter de tous les appareils ?',
        signOutEverywhereDescription:
          'Vous devrez vous reconnecter sur chaque appareil, y compris celui-ci.',
        kind: {
          iphone: 'iPhone',
          ipad: 'iPad',
          android: 'Android',
          windows: 'Windows',
          macos: 'macOS',
          linux: 'Linux',
          other: 'Autre appareil',
        },
      },
      changePassword: {
        title: 'Changer le mot de passe',
        newPasswordPlaceholder: 'Saisissez le nouveau mot de passe',
        confirmPassword: 'Confirmez le nouveau mot de passe',
        confirmPasswordPlaceholder: 'Ressaisissez le nouveau mot de passe',
        passwordsDoNotMatch: 'Les nouveaux mots de passe ne correspondent pas',
        changing: 'Changement du mot de passe...',
        submit: 'Changer le mot de passe',
        signInRequired:
          'Mot de passe modifié. Connectez-vous à nouveau avec votre nouveau mot de passe.',
      },
      authenticatorApp: {
        title: 'Authentification à deux facteurs (2FA)',
        description:
          "Avec une application associée, la connexion par mot de passe demande un code de l'application au lieu d'un code envoyé par e-mail.",
        notConnected: "Aucune application d'authentification n'est associée.",
        connectedAt: 'Associée : {{time}}.',
        recoveryCodesLeft: 'Codes de récupération inutilisés : {{count}}.',
        connect: "Associer l'application",
        replace: "Remplacer l'application",
        regenerate: 'Obtenir de nouveaux codes de récupération',
        disconnect: "Dissocier l'application",
        requiredByInstance:
          "Cette instance exige une application d'authentification : vous pouvez la remplacer, mais pas la dissocier.",
        currentCode:
          'Pour continuer, saisissez un code actuel de votre application ou un code de récupération inutilisé.',
        connectTitle: "Associer une application d'authentification",
        replaceTitle: "Remplacer l'application d'authentification",
        replaceDescription:
          "Après votre confirmation, l'ancienne application et les anciens codes de récupération cessent de fonctionner.",
        regenerateTitle: 'Nouveaux codes de récupération',
        regenerateDescription: 'Les codes de récupération précédents cessent de fonctionner.',
        disconnectTitle: "Dissocier l'application d'authentification",
        disconnectDescription:
          "La connexion par mot de passe ne demandera plus de code de l'application, et les codes de récupération cesseront de fonctionner.",
        confirm: 'Confirmer',
        done: 'Terminé',
        connected: "Application d'authentification associée",
        disconnected: "Application d'authentification dissociée",
      },
    },
    list: {
      title: 'Utilisateurs de Databasus',
      loaded: 'Utilisateurs chargés : {{count}}',
      searchPlaceholder: 'Rechercher par e-mail ou par nom...',
      empty: 'Aucun utilisateur trouvé.',
      allLoaded: 'Tous les utilisateurs sont chargés ({{count}} au total)',
      columns: {
        user: 'Utilisateur',
        systemRole: 'Rôle système',
        isActive: 'Actif',
        created: 'Créé le',
        authenticatorApp: "Application d'authentification",
      },
      authenticatorAppConnected: 'Associée',
      authenticatorAppNotConnected: 'Non associée',
      resetAuthenticatorApp: "Réinitialiser l'application",
      resetAuthenticatorAppConfirmation:
        "Réinitialiser l'application d'authentification de {{email}} ? Ses codes de récupération cesseront de fonctionner. Si l'instance exige une application, cette personne en associera une nouvelle à sa prochaine connexion.",
      authenticatorAppReset: "Application d'authentification réinitialisée",
      roleLabel: 'Rôle :',
      activeLabel: 'Actif :',
      viewAuditLogs: "Voir les journaux d'audit",
      activated: 'Utilisateur activé',
      deactivated: 'Utilisateur désactivé',
      roleChanged: "Rôle de l'utilisateur modifié",
    },
    auditLogs: {
      title: "Journaux d'audit de l'utilisateur",
      empty: "Aucune entrée d'audit pour cet utilisateur.",
    },
  },
  verification: {
    triggers: {
      afterBackup: 'Après la sauvegarde',
      manual: 'Manuelle',
      scheduled: 'Planifiée',
    },
    notificationTypes: {
      verificationSuccess: 'Vérification réussie',
      verificationFailed: 'Vérification échouée',
    },
    config: {
      scheduledVerification: 'Vérification planifiée',
      scheduledVerificationTooltip:
        "Restaure régulièrement la dernière sauvegarde dans un conteneur Postgres éphémère pour vérifier qu'elle est restaurable. <docsLink>Voir comment ça marche</docsLink>",
      interval: 'Intervalle de vérification',
      afterBackup: 'Après chaque sauvegarde',
      afterBackupHint:
        'Se lance automatiquement après chaque sauvegarde réussie. Les vérifications encore en attente dans la file sont annulées, pour que la file ne grossisse pas sans fin quand les sauvegardes vont plus vite que les vérifications.',
      afterBackupKinds: 'Types de sauvegarde',
      afterBackupKindsRequired: 'Choisissez au moins un type de sauvegarde',
      notifications: 'Notifications',
      noNotifications: 'Aucune',
    },
    runs: {
      title: 'Vérifications de restauration',
      description:
        "Chaque ligne correspond à une tentative de restauration d'une sauvegarde de cette base de données dans une copie temporaire",
      noAgentsWarning:
        'Aucun agent de vérification enregistré : ajoutez-en un dans les paramètres de Databasus, section « Agents de vérification ». <docsLink>En savoir plus</docsLink>',
      empty: 'Aucune vérification de restauration pour le moment',
      allLoaded: 'Toutes les vérifications sont chargées ({{total}} au total)',
      attempt: 'tentative {{attempt}}',
      restoreDuration: 'restauration : {{duration}}',
      durationTooltip: "Durée de restauration + vérification communiquée par l'agent.",
      walRange: 'Plage de WAL',
      restoredTo: 'Restauré à {{time}}',
      databaseCount: 'Bases de données : {{count}}',
      checksums: {
        verified: 'Sommes de contrôle des données vérifiées',
        disabledOnSource:
          "Les sommes de contrôle des données sont désactivées sur la source et n'ont pas été vérifiées",
      },
      fields: {
        createdAt: 'Créée le',
        trigger: 'Déclenchement',
        duration: 'Durée',
        restoredCluster: 'Cluster restauré',
        actions: 'Actions',
      },
      actions: {
        cancel: 'Annuler la vérification',
        viewDetails: 'Voir les détails',
      },
      details: {
        title: 'Détails de la vérification de restauration',
        cancellationReason: "Motif de l'annulation",
        diagnostic: {
          title: 'Détails de l’erreur',
          truncated:
            'Une partie centrale du contenu a été omise pour respecter la limite de 64 Ko.',
          unavailable: 'Aucun diagnostic détaillé n’a été enregistré pour cette vérification.',
          copied: 'Diagnostic copié',
          copyFailed:
            'Impossible de copier le diagnostic. Sélectionnez et copiez le texte manuellement.',
        },
        failure: 'Échec',
        sections: {
          status: 'Statut',
          timeline: 'Chronologie',
          results: 'Résultats et diagnostic',
        },
        fields: {
          attempt: 'Tentative',
          startedAt: 'Début',
          finishedAt: 'Fin',
          restoreDuration: 'Durée de restauration',
          verifyDuration: 'Durée de vérification',
          restoredDbSize: 'Taille de la base restaurée',
          schemas: 'Schémas',
          tables: 'Tables',
          pgRestoreExitCode: 'Code de sortie de pg_restore',
          restoredToAt: 'Restauré à',
          databases: 'Bases de données',
          checksums: 'Sommes de contrôle des données',
        },
        tableStats: {
          title: 'Nombre de lignes par table',
          empty: 'Aucune statistique par table.',
          schema: 'Schéma',
          table: 'Table',
          rows: 'Lignes',
        },
      },
    },
    agents: {
      title: 'Agents de vérification',
      description:
        "Les agents exécutent les vérifications de restauration pour confirmer qu'une sauvegarde est restaurable (<docsLink>en savoir plus</docsLink>)",
      empty: 'Aucun agent enregistré pour le moment.',
      columns: {
        capacity: 'Ressources',
        created: 'Créé le',
      },
      capacity: {
        cpu: '{{count}} CPU',
        ram: '{{size}} de RAM',
        disk: '{{count}} GB de disque',
        jobs: 'tâches : {{count}}',
        notReported: 'pas encore communiquées',
      },
      actions: {
        viewInstallCommands: "Voir les commandes d'installation",
        rotateToken: 'Renouveler le jeton',
      },
      deleteConfirmation: 'Supprimer cet agent ?',
      deleted: 'Agent « {{name}} » supprimé',
      copyFailed: 'Échec de la copie',
      agentId: "ID de l'agent :",
      create: {
        title: 'Créer un agent de vérification',
        tokenNotice: "Un jeton sera généré et affiché une seule fois sur l'écran suivant.",
        namePlaceholder: "Nom de l'agent",
        nameRequired: 'Le nom est obligatoire',
      },
      rotate: {
        title: 'Renouveler le jeton',
        description:
          "Renouveler le jeton de <agentName/> invalide immédiatement le jeton actuel. Un agent qui utilise encore l'ancien jeton sera refusé à son prochain heartbeat.",
      },
      token: {
        title: "Jeton de l'agent",
        tokenFor: 'Jeton pour <agentName/> :',
        shownOnce:
          'Affiché une seule fois. Conservez-le en lieu sûr : vous ne pourrez plus le récupérer.',
        confirmSaved: "J'ai enregistré le jeton",
      },
      install: {
        title: "Commandes d'installation",
        description:
          "Commandes d'installation pour <agentName/>. Remplacez <tokenPlaceholder/> par le jeton que vous avez enregistré à la création de l'agent ou lors du dernier renouvellement du jeton.",
        architecture: 'Architecture',
        stepInstall: 'Étape 1 : installation',
        stepLaunch: 'Étape 2 : lancement',
        capacityDefaults:
          "Les valeurs de ressources ci-dessous sont des valeurs de départ : ajustez <code>--max-cpu</code>, <code>--max-ram-mb</code>, <code>--max-disk-gb</code> et <code>--max-concurrent-jobs</code> à la machine qui exécute l'agent.",
        afterInstallation: "Après l'installation",
        runsInBackground: "Après <code>start</code>, l'agent tourne en arrière-plan",
        checkStatus: 'Vérifier le statut : <code>./verification-agent status</code>',
        viewLogs:
          'Voir les logs : <code>databasus-verification.log</code> dans le répertoire de travail',
        stop: "Arrêter l'agent : <code>./verification-agent stop</code>",
      },
    },
  },
  notifiers: {
    advancedSettings: 'Paramètres avancés',
    types: {
      email: 'E-mail',
      telegram: 'Telegram',
      webhook: 'Webhook',
      slack: 'Slack',
      discord: 'Discord',
      teams: 'Teams',
      mattermost: 'Mattermost',
    },
    notificationTypes: {
      all: 'Toutes',
      backupSuccess: 'Sauvegarde réussie',
      backupFailed: 'Sauvegarde échouée',
      healthcheckSuccess: 'Vérification de disponibilité réussie',
      healthcheckFailed: 'Vérification de disponibilité échouée',
      verificationSuccess: 'Vérification de restauration réussie',
      verificationFailed: 'Vérification de restauration échouée',
    },
    mattermostDeliveryModes: {
      webhook: 'Webhook entrant',
      bot: 'Compte bot',
    },
    list: {
      addNotifier: 'Ajouter un canal de notification',
      searchPlaceholder: 'Rechercher un canal de notification',
      noSearchResults: 'Aucun canal de notification ne correspond à « {{query}} »',
      description:
        "Un canal de notification est l'endroit où les notifications sont envoyées (e-mail, Slack, Telegram, etc.)",
      backToList: '← Retour aux canaux de notification',
    },
    card: {
      notifyTo: {
        email: 'Notifications par e-mail',
        telegram: 'Notifications sur Telegram',
        webhook: 'Notifications par webhook',
        slack: 'Notifications sur Slack',
        discord: 'Notifications sur Discord',
        teams: 'Notifications sur Teams',
        mattermost: 'Notifications sur Mattermost',
      },
      hasSendError: "Erreur d'envoi",
    },
    create: {
      namePlaceholder: 'Mes alertes',
    },
    config: {
      namePlaceholder: 'Saisissez un nom...',
      settingsTitle: 'Paramètres du canal de notification',
      sendError: {
        title: "Erreur d'envoi",
        errorLabel: 'Erreur :',
        clearHint: 'Pour effacer cette erreur (au choix) :',
        clearBySendingTest:
          '- envoyez une notification de test avec le bouton ci-dessous (même si vous avez déjà modifié les paramètres) ;',
        clearByNextNotification: '- attendez que la prochaine notification parte sans erreur ;',
      },
      removeConfirmation:
        'Voulez-vous vraiment supprimer ce canal de notification ? Cette action est irréversible.',
    },
    secretKeptPlaceholder: 'Enregistré - laissez vide pour le conserver',
    testNotification: {
      send: 'Envoyer une notification de test',
      notDelivered: "Le message de test n'a pas été remis : {{error}}",
      sent: {
        title: 'Notification de test envoyée !',
        description: 'La notification de test est bien partie',
      },
    },
    transfer: {
      title: 'Transférer le canal de notification vers un autre espace de travail',
      blockedByDatabases:
        "Ce canal de notification est utilisé par des bases de données. Transférez ou supprimez d'abord ces bases de données.",
      description:
        "Choisissez l'espace de travail vers lequel transférer ce canal de notification.",
      targetWorkspace: 'Espace de travail cible',
      selectWorkspace: 'Choisissez un espace de travail',
      submit: 'Transférer',
    },
    fields: {
      botToken: 'Jeton du bot',
      targetChatId: 'ID du chat',
      webhookUrl: 'URL du webhook',
      channelId: 'ID du canal',
      skipTlsVerify: 'Ignorer la vérification TLS',
      skipTls: 'Sans vérification TLS',
    },
    email: {
      validation: {
        targetEmail: 'Saisissez une adresse e-mail valide',
        smtpHost: 'Saisissez un serveur SMTP',
        smtpPort: 'Saisissez un port de 1 à 65535',
      },
      targetEmail: 'E-mail du destinataire',
      targetEmailTooltip: "L'adresse e-mail à laquelle vous voulez recevoir les messages",
      smtpHost: 'Hôte SMTP',
      smtpPort: 'Port SMTP',
      smtpUser: 'Utilisateur SMTP',
      smtpPassword: 'Mot de passe SMTP',
      smtpPasswordPlaceholder: 'mot de passe',
      from: 'Expéditeur',
      fromTooltip:
        "Facultatif. Adresse de l'expéditeur, avec ou sans nom : Acme Backups <noreply@example.com>. Si le champ est vide, l'utilisateur SMTP est utilisé s'il s'agit d'une adresse e-mail, sinon noreply@ suivi de l'hôte SMTP",
      fromAuto: '(automatique)',
      skipTlsTooltip:
        'Ne pas vérifier le certificat TLS. Activez cette option si votre serveur SMTP utilise un certificat auto-signé. Attention : cela réduit la sécurité.',
      security: 'Sécurité de la connexion',
      securityTooltip:
        "TLS chiffre la connexion dès le départ, généralement sur le port 465. STARTTLS chiffre la connexion après son ouverture et échoue si le serveur ne le propose pas. « Sans chiffrement » envoie le mot de passe et les messages en clair : ne l'utilisez qu'avec un relais de confiance sans STARTTLS.",
      securityModes: {
        tls: 'TLS',
        starttls: 'STARTTLS',
        none: 'Sans chiffrement',
      },
      heloName: 'Nom annoncé',
      heloNamePlaceholder: 'Automatique',
      heloNameTooltip:
        "Le nom sous lequel Databasus se présente au serveur de messagerie (EHLO). S'il est vide, l'hôte de DATABASUS_URL est utilisé, ou à défaut le nom de la machine.",
    },
    telegram: {
      botTokenHelpLink: "Comment obtenir le jeton d'API d'un bot Telegram ?",
      targetChatIdTooltip:
        'Le chat où vous voulez recevoir les messages (votre chat privé ou un groupe)',
      chatIdHelp: {
        toggle: "Comment obtenir l'ID d'un chat Telegram ?",
        privateChat:
          "Pour obtenir l'ID de votre chat, écrivez à <botLink>@getmyid_bot</botLink> dans Telegram. <underline>Assurez-vous d'avoir démarré une conversation avec le bot</underline>",
        group:
          "Pour obtenir l'ID d'un groupe, ajoutez votre bot et <botLink>@getmyid_bot</botLink> au groupe, puis écrivez /start (l'ID du chat s'affichera)",
      },
      botApiUrl: 'URL de la Bot API',
      botApiUrlTooltip:
        "Facultatif. Un serveur Telegram Bot API auto-hébergé ou un proxy inverse placé devant l'API Telegram. S'il est vide, l'API officielle de Telegram est utilisée. Ce serveur reçoit le jeton du bot. Avant de passer à un serveur auto-hébergé, déconnectez le bot de l'API officielle avec la méthode logOut",
      useProxy: 'Utiliser un proxy',
      useProxyTooltip: "Passer par un proxy pour les requêtes vers l'API Telegram",
      proxy: 'Proxy',
      proxyUrl: 'URL du proxy',
      proxyUrlTooltip:
        "Prend en charge http, https, socks5 et socks5h. Peut inclure un nom d'utilisateur et un mot de passe",
      sendToGroupTopic: 'Envoyer dans un sujet du groupe',
      sendToGroupTopicTooltip:
        "Activez cette option pour envoyer les messages dans un sujet précis d'un groupe",
      threadId: 'ID du sujet',
      threadIdTooltip: "L'ID du sujet où envoyer les messages",
      topicId: 'ID du sujet',
      threadIdHelp: {
        steps:
          "Pour obtenir l'ID du sujet, ouvrez-le dans votre groupe Telegram, puis appuyez sur son nom en haut de l'écran pour afficher ses informations. Copiez le lien du sujet et prenez le dernier nombre de l'URL.",
        example:
          "<bold>Exemple :</bold> si le lien du sujet est <code>https://t.me/c/2831948048/3</code>, l'ID du sujet est <code>3</code>",
        note: '<bold>Remarque :</bold> les sujets ne fonctionnent que dans les groupes, pas dans les chats privés.',
      },
    },
    webhook: {
      method: 'Méthode',
      sendOn: 'Envoyer pour',
      sendOnPlaceholder: 'Choisissez les types de notification',
      customHeaders: 'En-têtes personnalisés',
      customHeadersTooltip:
        'Ajoute des en-têtes HTTP personnalisés à la requête du webhook (par ex. Authorization, X-API-Key)',
      savedHeadersHidden:
        '*Les valeurs des en-têtes enregistrés sont masquées. Laissez une valeur vide pour la conserver',
      headers: 'En-têtes',
      headerNamePlaceholder: "Nom de l'en-tête",
      headerNameInvalid:
        "Utilisez uniquement des lettres latines, des chiffres et les caractères !#$%&'*+-.^_`|~. Les espaces sont interdits.",
      headerValuePlaceholder: "Valeur de l'en-tête",
      addHeader: 'Ajouter un en-tête',
      hiddenHeaderValue: '(masqué)',
      bodyTemplate: {
        title: 'Modèle du corps de la requête',
        headingVariable: '<variable/> : titre de la notification',
        messageVariable: '<variable/> : texte de la notification',
        invalidJsonFormat: 'Format JSON non valide',
        invalidJson: 'JSON non valide',
      },
      exampleRequest: {
        title: 'Exemple de requête',
        headers: 'En-têtes :',
      },
    },
    slack: {
      howToConnect: "Comment connecter Slack (obtenir le jeton du bot et l'ID du chat) ?",
      testFailedHint:
        "Vérifiez que le canal est public, ou que le bot a été ajouté au canal privé (via @invite) ou au groupe. Pour les messages directs, utilisez l'ID utilisateur indiqué dans le profil Slack.",
    },
    discord: {
      channelWebhookUrl: 'URL du webhook du salon',
      howTo: {
        title: "Comment obtenir l'URL du webhook Discord :",
        createChannel: '1. Créez ou choisissez un salon Discord',
        openChannelSettings: '2. Ouvrez les paramètres du salon (icône en forme de roue dentée)',
        openIntegrations: '3. Allez dans Intégrations',
        createWebhook: '4. Créez un nouveau webhook',
        copyWebhookUrl: "5. Copiez l'URL du webhook",
        privacyNote: 'Remarque : rendez le salon privé si nécessaire',
      },
    },
    teams: {
      howToConnect: 'Comment connecter Microsoft Teams ?',
      powerAutomateUrl: 'URL Power Automate',
      powerAutomateUrlLabel: 'URL Power Automate :',
      powerAutomateUrlTooltip:
        'URL HTTP de votre flux Power Automate (déclencheur When an HTTP request is received)',
    },
    mattermost: {
      howToConnect: 'Comment connecter Mattermost ?',
      connectVia: 'Connexion via',
      incomingWebhookUrl: 'URL du webhook entrant',
      serverUrl: 'URL du serveur',
      channelIdTooltip:
        'ID du canal (26 caractères), pas son nom. Ouvrez le canal, cliquez sur son nom et choisissez View Info.',
      channel: 'Canal',
      showOptionalSettings: 'Afficher les paramètres facultatifs',
      hideOptionalSettings: 'Masquer les paramètres facultatifs',
      channelOverride: 'Canal de remplacement',
      channelOverrideTooltip:
        "Publier dans ce canal plutôt que dans celui pour lequel le webhook a été créé. Mattermost l'ignore si le webhook est verrouillé sur un canal.",
      postAsUsername: "Nom de l'expéditeur",
      postAsUsernameTooltip:
        "Nécessite l'option Enable integrations to override usernames dans la console système de Mattermost, sinon ce champ est ignoré.",
      postAsIconUrl: "URL de l'icône de l'expéditeur",
      postAsIconUrlTooltip:
        "Nécessite l'option Enable integrations to override profile picture icons dans la console système de Mattermost, sinon ce champ est ignoré.",
      skipTlsTooltip:
        'Ne pas vérifier le certificat TLS. Activez cette option si votre serveur Mattermost utilise un certificat auto-signé. Attention : cela réduit la sécurité.',
      webhookHowTo: {
        title: "Comment obtenir l'URL d'un webhook entrant :",
        openIncomingWebhooks: '1. Menu principal → Integrations → Incoming Webhooks',
        addWebhook: '2. Cliquez sur Add Incoming Webhook et choisissez le canal',
        copyUrl: "3. Copiez l'URL générée",
      },
      botHowTo: {
        title: "Comment obtenir le jeton d'un bot :",
        addBotAccount: '1. Integrations → Bot Accounts → Add Bot Account',
        copyToken: '2. Copiez le jeton, affiché une seule fois après la création',
        addBotToChannel: "3. Ajoutez le bot à l'équipe et au canal",
      },
    },
  },
  backups: {
    cleanup: {
      pending: 'Suppression des anciens fichiers. Fichiers restants : {{count}}.',
      retrying: 'La suppression sera retentée pour les fichiers : {{count}}.',
      retryStatus: 'Actualiser le statut',
    },
    storageSwitch: {
      warning:
        'Changer de stockage supprime immédiatement l’ancien historique des sauvegardes et active le nouveau stockage. Les anciens fichiers sont supprimés en arrière-plan. Un stockage inaccessible retarde le nettoyage. La suppression explicite de l’ancien stockage arrête le nettoyage automatique ; les fichiers restants doivent être supprimés manuellement. Les nouvelles sauvegardes physiques commencent par une FULL.',
    },
    storageRemoval: {
      backupsDeleted:
        "Les copies des sauvegardes dans les stockages retirés seront supprimées. La synchronisation n'est pas terminée : les sauvegardes présentes uniquement dans ces stockages seront entièrement supprimées. Sauvegardes à supprimer : {{count}}.",
      copiesDeleted:
        'Les copies des sauvegardes dans les stockages retirés seront supprimées. Toutes les sauvegardes restent dans les autres stockages.',
      physicalLosses:
        "Les copies des sauvegardes et du WAL dans les stockages retirés seront supprimées. La synchronisation n'est pas terminée : ce qui se trouve uniquement dans ces stockages sera entièrement supprimé.",
      fullBackupsDeleted: 'Sauvegardes complètes à supprimer : {{count}}.',
      incrementalBackupsDeleted: 'Sauvegardes incrémentales à supprimer : {{count}}.',
      walSegmentsDeleted: 'Segments WAL à supprimer : {{count}}.',
      lostWalPeriods: 'Périodes de WAL perdu, de la plus récente à la plus ancienne :',
      walPeriod: '{{from}} – {{to}}',
      confirm: 'Retirer les stockages et enregistrer',
    },
    encryption: {
      none: 'Aucun',
      encrypted: 'Activé',
    },
    encryptionOptions: {
      none: 'Sans chiffrement',
      encrypted: 'Chiffrer les fichiers de sauvegarde',
    },
    list: {
      copies: {
        stored: 'Enregistrée dans {{storage}}',
        pending: 'En attente de copie vers {{storage}}',
        failing: 'La copie vers {{storage}} échoue et sera réessayée',
      },
      totalUsage: 'Espace utilisé : {{size}}',
      title: 'Sauvegardes',
      scheduledBackupsDisabled:
        'Les sauvegardes planifiées sont désactivées (vous pouvez les réactiver dans la configuration des sauvegardes)',
      empty: 'Aucune sauvegarde pour le moment',
      allLoaded: 'Toutes les sauvegardes sont chargées ({{count}} au total)',
      clickToSeeErrorDetails: "Cliquez pour voir le détail de l'erreur",
      errorDetailsTitle: "Détail de l'erreur de sauvegarde",
      restoreTitle: 'Restauration depuis une sauvegarde',
      columns: {
        createdAt: 'Créée le',
        created: 'Créée le',
        size: 'Taille',
        duration: 'Durée',
        actions: 'Actions',
      },
      actions: {
        cancelBackup: 'Annuler la sauvegarde',
        deleteBackup: 'Supprimer la sauvegarde',
      },
    },
    filters: {
      toggle: 'Filtres',
      allTypes: 'Tous les types',
      allStatuses: 'Tous les statuts',
      before: 'Avant le',
    },
    config: {
      backupsEnabled: 'Sauvegardes activées',
      storage: 'Stockage',
      createNewStorage: 'Créer un stockage',
      addStorageTitle: 'Ajouter un stockage',
      storageList: 'Stockages',
      addStorage: 'Ajouter un stockage',
      primaryStorage: 'Principal',
      moveStorageUp: 'Monter {{storage}}',
      moveStorageDown: 'Descendre {{storage}}',
      removeStorage: 'Retirer {{storage}}',
      unknownStorage: 'Stockage inconnu',
      noStorages: 'Aucun stockage',
      syncSummary: '{{stored}} copiées sur {{total}}',
      syncFailing: 'Copies en échec : {{count}}',
      retrySyncStatus: 'Actualiser le statut',
      storageDescription:
        "Un stockage est l'endroit où les sauvegardes sont conservées (disque local, S3, etc.)",
      encryption: 'Chiffrement',
      notifications: 'Notifications',
      noNotifications: 'Aucune',
      gfs: {
        hourly: 'Horaires : {{count}}',
        daily: 'Quotidiennes : {{count}}',
        weekly: 'Hebdomadaires : {{count}}',
        monthly: 'Mensuelles : {{count}}',
        yearly: 'Annuelles : {{count}}',
        notConfigured: 'Non configuré',
      },
    },
    logical: {
      retentionPeriods: {
        day: '1 jour',
        week: '1 semaine',
        month: '1 mois',
        threeMonths: '3 mois',
        sixMonths: '6 mois',
        year: '1 an',
        twoYears: '2 ans',
        threeYears: '3 ans',
        fourYears: '4 ans',
        fiveYears: '5 ans',
        forever: 'Sans limite',
      },
      retentionPolicyTypes: {
        gfs: 'GFS (conservation par périodes calendaires)',
        timePeriod: 'Période (N derniers jours)',
        count: 'Nombre (N dernières sauvegardes)',
      },
      notificationTypes: {
        backupSuccess: 'Sauvegarde réussie',
        backupFailed: 'Sauvegarde échouée',
      },
      list: {
        backupNow: 'Sauvegarder maintenant',
        makeBackupNow: 'Lancer une sauvegarde maintenant',
        encrypted: 'Chiffrée',
        sizeTooltip:
          "En haut : la taille du fichier de sauvegarde compressé réellement conservé dans le stockage (local, S3, etc.). En bas (en gris) : la taille d'origine de la base de données non compressée au moment de la sauvegarde. Une sauvegarde est en général environ 5 fois plus petite que la base.",
        databaseSize: '{{size}} (taille de la base)',
        filesSize: '{{size}} brut',
        filesSizeTooltip:
          'En haut : l’archive compressée conservée dans le stockage (local, S3, etc.). En bas (en gris) : la taille des fichiers avant compression. Les médias et les fichiers déjà compressés réduisent à peine.',
        deleteConfirmation: 'Voulez-vous vraiment supprimer cette sauvegarde ?',
        actions: {
          restore: 'Restaurer depuis la sauvegarde',
          verifyRestore:
            'Vérifier la restauration : un agent restaurera cette sauvegarde dans une base de données temporaire et indiquera le nombre de lignes',
          download: {
            postgresql:
              'Télécharger le fichier de sauvegarde. Il peut être restauré manuellement avec pg_restore (format custom)',
            mysql:
              'Télécharger le fichier de sauvegarde. Il peut être restauré manuellement avec le client mysql (dump SQL)',
            mariadb:
              'Télécharger le fichier de sauvegarde. Il peut être restauré manuellement avec le client mariadb (dump SQL)',
            mongodb:
              'Télécharger le fichier de sauvegarde. Il peut être restauré manuellement avec mongorestore (archive)',
            sqlite:
              'Télécharger le fichier de la base. Pour la restaurer, arrêtez l’application et mettez le fichier téléchargé à la place de son fichier de base',
            files:
              "Télécharger l'archive .tar.gz. Windows 11 et macOS l'ouvrent avec leurs outils intégrés ; sous Linux, extrayez-la avec tar -xzf en root pour conserver les propriétaires et les permissions",
            other: 'Télécharger le fichier de sauvegarde',
          },
        },
        verifyRestore: {
          title: 'Vérifier la restauration ?',
          description:
            'Un agent restaurera cette sauvegarde dans une base de données temporaire et indiquera le nombre de lignes. Selon la taille de la sauvegarde, cela peut prendre un moment. <docsLink>Comment ça marche ?</docsLink>',
          queue: "Mettre en file d'attente",
          queued: "Vérification de restauration mise en file d'attente",
        },
      },
      config: {
        interval: 'Intervalle de sauvegarde',
        encryptionTooltip:
          'Si la sauvegarde est chiffrée, les fichiers de sauvegarde dans votre stockage (S3, local, etc.) ne sont pas utilisables directement. Vous pouvez restaurer les sauvegardes via Databasus ou les télécharger déchiffrées avec le bouton « Télécharger ».',
        retentionPolicy: 'Politique de rétention',
        retention: {
          timePeriodTooltip:
            'Durée de conservation des sauvegardes. Les sauvegardes plus anciennes sont supprimées automatiquement.',
          count: 'Sauvegardes les plus récentes',
          countTooltip:
            'Ne conserve que le nombre indiqué de sauvegardes, les plus récentes. Les plus anciennes sont supprimées automatiquement.',
          countValue: 'Sauvegardes les plus récentes : {{count}}',
          showGfsHint: "Qu'est-ce que GFS (Grandfather-Father-Son) ?",
          hideGfsHint: 'Masquer',
          gfsHint: {
            summary:
              'GFS conserve les sauvegardes récentes et garde certaines anciennes plus longtemps.',
            selection:
              '<strong>Choisissez combien de sauvegardes conserver</strong> par heure, jour, semaine, mois et année. Seules les sauvegardes réussies comptent.',
            fileCount:
              '<strong>Une sauvegarde peut compter pour plusieurs réglages</strong>, le nombre total de fichiers peut donc varier.',
          },
          gfsTooltip:
            'GFS : heures et jours calendaires récents, semaines, mois et années terminés, plus une candidate protégée pour la période en cours.',
          gfsFields: {
            hourly: 'Sauvegardes horaires',
            daily: 'Sauvegardes quotidiennes',
            weekly: 'Sauvegardes hebdomadaires',
            monthly: 'Sauvegardes mensuelles',
            yearly: 'Sauvegardes annuelles',
          },
        },
        advancedSettings: 'Paramètres avancés',
        retryIfFailed: "Relancer la sauvegarde en cas d'échec",
        retryIfFailedShort: "Relance en cas d'échec",
        retryIfFailedTooltip:
          "Relancer automatiquement les sauvegardes échouées. Une sauvegarde peut échouer à cause d'une panne réseau, d'un problème de stockage ou d'une indisponibilité temporaire de la base de données.",
        maxFailedTries: 'Nombre maximal de tentatives',
        maxFailedTriesTooltip:
          'Nombre maximal de nouvelles tentatives après un échec. Vous recevrez une notification quand toutes les tentatives auront échoué.',
      },
    },
    physical: {
      types: {
        full: 'Complète',
        incremental: 'Incrémentale',
        wal: 'WAL',
      },
      retentions: {
        chains: 'Chaînes',
        fullBackups: 'Sauvegardes complètes',
        chainsAndFullBackups: 'Chaînes et sauvegardes complètes',
      },
      fullBackupsPolicies: {
        lastN: 'Nombre',
        gfs: 'GFS',
      },
      notificationTypes: {
        backupSuccess: 'Sauvegarde réussie',
        backupFailed: 'Sauvegarde échouée',
        chainBroken: 'Chaîne rompue',
        walGap: 'Trou dans les WAL',
      },
      list: {
        backUpNow: 'Sauvegarder maintenant',
        startRequirement:
          'Pour lancer une sauvegarde, activez les sauvegardes et choisissez un stockage dans la configuration des sauvegardes.',
        fullBackup: 'Sauvegarde complète',
        incrementalBackup: 'Sauvegarde incrémentale',
        restore: 'Restaurer',
        restoreFromThisBackup: 'Restaurer depuis cette sauvegarde',
        pointInTimeRestoreTitle: 'Restauration à un instant donné',
        walRange: {
          from: 'Début',
          to: 'Fin',
          segments: 'Segments',
          gap: 'Trou',
          gapBeforeTooltip:
            'Des segments WAL manquent entre cette plage et la précédente. La restauration à un instant donné ne peut pas franchir ce trou.',
        },
        deleteFullConfirmation:
          'Si vous supprimez cette sauvegarde complète, toute sa chaîne disparaît avec elle (toutes les sauvegardes incrémentales qui en dépendent). Cette action est irréversible. Continuer ?',
        deleteIncrementalConfirmation:
          'Si vous supprimez cette sauvegarde incrémentale, toutes les incrémentales suivantes qui en dépendent disparaissent avec elle. Cette action est irréversible. Continuer ?',
        actions: {
          verifyRestore:
            'Vérifier la restauration : un agent restaurera cette sauvegarde dans un cluster temporaire et le vérifiera',
        },
        verifyRestore: {
          title: 'Vérifier la restauration ?',
          description:
            "Un agent restaurera cette sauvegarde avec sa chaîne dans un cluster temporaire, vérifiera les sommes de contrôle des données et que chaque base de données s'ouvre. Selon la taille de la sauvegarde, cela peut prendre un moment. <docsLink>Comment ça marche ?</docsLink>",
          walDescription:
            "Un agent restaurera le cluster au dernier moment restaurable de cette plage de WAL dans un cluster temporaire, vérifiera les sommes de contrôle des données et que chaque base de données s'ouvre. La dernière transaction de la plage ne fait pas partie de ce moment. <docsLink>Comment ça marche ?</docsLink>",
          queue: "Mettre en file d'attente",
          queued: "Vérification de restauration mise en file d'attente",
        },
      },
      config: {
        fullBackupCadence: 'Fréquence des sauvegardes complètes',
        incrementalBackupCadence: 'Fréquence des sauvegardes incrémentales',
        incrementalMoreFrequent:
          'Les sauvegardes incrémentales doivent être plus fréquentes que les sauvegardes complètes.',
        encryptionTooltip:
          'Si les sauvegardes sont chiffrées, les fichiers dans votre stockage ne sont pas utilisables directement. Vous pouvez les restaurer via Databasus ou les télécharger déchiffrés.',
        retention: 'Rétention',
        fullBackupsOnlyRetention:
          "Cette base de données n'a que des sauvegardes complètes : la rétention s'applique donc à elles.",
        retentionOptions: {
          chains: 'Conserver les N dernières chaînes',
          chainsAndFullBackups: 'Conserver les N dernières chaînes et des sauvegardes complètes',
        },
        retentionHelp: {
          chain:
            "Une chaîne, c'est une sauvegarde complète plus les incrémentales (et les WAL reçus en streaming) qui en dépendent. Une restauration a besoin de la sauvegarde complète et de chaque incrémentale de sa chaîne.",
          chains:
            "Ne conserve que les N dernières chaînes. Quand une chaîne sort de la fenêtre, sa sauvegarde complète et toutes ses incrémentales sont supprimées : vous ne pouvez restaurer qu'à l'intérieur des chaînes conservées.",
          chainsAndFullBackups:
            "Conserve les N dernières chaînes pour restaurer à un instant récent, et garde en plus d'anciennes sauvegardes complètes autonomes selon la politique ci-dessous (GFS ou N dernières) : elles restent des points de restauration à long terme une fois leurs incrémentales supprimées.",
        },
        chainsCount: 'Chaînes',
        chainsCountTooltip:
          'Nombre de chaînes de sauvegarde les plus récentes à conserver. Une chaîne est une sauvegarde complète plus ses incrémentales.',
        fullBackups: 'Sauvegardes complètes',
        fullBackupsCount: 'Sauvegardes complètes les plus récentes',
        gfsFields: {
          hourly: 'Horaires',
          daily: 'Quotidiennes',
          weekly: 'Hebdomadaires',
          monthly: 'Mensuelles',
          yearly: 'Annuelles',
        },
        chainsKept: 'Chaînes conservées',
        fullBackupsKept: 'Sauvegardes complètes conservées',
        fullBackupsCountValue: 'Les plus récentes : {{count}}',
        gfsHint: {
          summary:
            'GFS conserve les sauvegardes complètes récentes et garde certaines anciennes plus longtemps.',
          selection:
            '<strong>Choisissez combien de sauvegardes conserver</strong> par heure, jour, semaine, mois et année. Seules les sauvegardes réussies comptent.',
          fileCount:
            '<strong>Une sauvegarde peut compter pour plusieurs réglages</strong>, le nombre total de fichiers peut donc varier.',
          scope:
            '<strong>GFS ne concerne que les sauvegardes complètes.</strong> Les incrémentales et le WAL sont gérés séparément.',
        },
        gfsTooltip:
          'GFS : sauvegardes complètes réussies des heures et jours récents et des semaines, mois et années terminés, plus la candidate actuelle.',
      },
      restore: {
        errorHints: {
          downloadInProgress:
            'Vous avez déjà un téléchargement de sauvegarde ou de restauration en cours. Attendez sa fin, puis réessayez.',
          noRestorableBackup: 'Lancez une sauvegarde complète, attendez sa fin, puis réessayez.',
          targetTimeUnreachable:
            "Impossible d'atteindre l'instant demandé : il y a un trou dans les WAL ou l'instant est hors de la plage disponible. Choisissez un autre instant ou restaurez le dernier point disponible.",
        },
        backupIntro:
          "Commande de restauration de cette sauvegarde. Une sauvegarde complète n'a besoin que de son propre fichier ; une incrémentale a aussi besoin de sa sauvegarde complète et de toutes les incrémentales qui la précèdent.",
        pointInTimeIntro:
          "Restauration à un instant donné. Choisissez l'instant cible, ou laissez le champ vide pour restaurer le dernier point disponible.",
        targetTime: 'Instant cible',
        latestAvailable: 'Dernier point disponible',
        preparing: 'Préparation de la commande de restauration...',
        linkExpiry:
          'Le lien de téléchargement est à usage unique et expire au bout de 15 minutes. Si une commande échoue avec une erreur 401, rouvrez cette fenêtre pour générer un nouveau lien.',
        copied: 'Copié',
        methods: {
          label: 'Méthode de restauration',
          script: 'Par script',
          manual: 'Manuelle',
        },
        environments: {
          host: "PostgreSQL sur l'hôte",
        },
        fields: {
          restoreDirectory: 'Répertoire de restauration',
          pgBinPath: 'Chemin des binaires PostgreSQL',
          pgBinPathPlaceholder: '{{path}} (facultatif)',
          pgImage: 'Image PostgreSQL',
        },
        scriptTitles: {
          host: "À exécuter sur l'hôte de restauration",
          docker: 'À exécuter là où Docker est disponible',
        },
        manualSteps: {
          download: "Téléchargez l'archive",
          extract: 'Extrayez-la',
          verify: 'Vérifiez le transfert',
          reconstruct: 'Reconstruisez le répertoire de données',
          checkConfig: 'Vérifiez les fichiers de configuration du cluster',
          wireUpRecovery: 'Décompressez les WAL et configurez la récupération',
          recoveryParameters: "Si la récupération s'arrête à cause de paramètres",
        },
        beforeYouRun: {
          title: 'Avant de lancer',
          host: {
            clientTools:
              "Installez les outils clients PostgreSQL {{version}}. S'ils ne sont pas dans le PATH, indiquez le chemin des binaires ci-dessus.",
            zstd: 'zstd est nécessaire pour décompresser la sauvegarde.',
            zstdWithWal: 'zstd est nécessaire pour décompresser la sauvegarde et ses WAL.',
            emptyDirectory:
              "Le répertoire de restauration doit être vide et ne pas appartenir à un cluster en cours d'utilisation.",
          },
          docker: {
            image:
              'Utilisez une image postgres:{{version}} : la version majeure doit correspondre à celle de la source.',
            hostTools:
              "L'hôte a besoin de zstd, tar et curl : le téléchargement et la décompression de la sauvegarde de base se font sur l'hôte, et seul pg_combinebackup tourne dans le conteneur. L'image postgres n'a donc besoin d'aucun outil supplémentaire.",
            hostToolsWithWal:
              "L'hôte a besoin de zstd, tar et curl : le téléchargement et la décompression de la sauvegarde de base et des WAL se font sur l'hôte, et seul pg_combinebackup tourne dans le conteneur. L'image postgres n'a donc besoin d'aucun outil supplémentaire.",
          },
        },
        afterItFinishes: {
          title: 'Une fois terminé',
          host: {
            clusterLocation: 'Le cluster se trouve dans <dataDir/>.',
            changeOwner: 'En tant que root, changez son propriétaire : <command/>.',
            start:
              'Démarrez-le en tant que postgres : <command/>, ou faites pointer data_directory vers lui.',
            walReplay:
              'PostgreSQL rejoue les WAL puis passe en mode primaire : surveillez le log pour voir la fin de la récupération.',
          },
          docker: {
            clusterLocation: "<dataDir/> sur l'hôte contient le cluster restauré.",
            volumeMount:
              "PostgreSQL {{version}} garde son répertoire de données dans <dataDir/>, sous le volume <volumeDir/>. Montez le répertoire de sortie comme racine de ce volume, comme l'attend un docker-compose avec <code>./pgdata:/var/lib/postgresql</code> :",
            dataDirectoryMount:
              "Montez le cluster (bind mount) sur le répertoire de données de l'image <dataDir/> :",
            ownership:
              "Le propriétaire doit correspondre à l'uid de postgres dans l'image (999 dans l'image officielle).",
          },
          missingConfigFiles:
            "Une sauvegarde de base ne copie que le répertoire de données. Si votre PostgreSQL source garde sa configuration en dehors (disposition Debian/Ubuntu, <configDir/>), alors <code>postgresql.conf</code>, <code>pg_hba.conf</code> et <code>pg_ident.conf</code> ne sont pas dans la sauvegarde et le serveur ne démarrera pas. Demandez leurs chemins réels à la source avec <code>psql -Atc \"SHOW config_file\"</code>, copiez les trois fichiers, puis commentez <code>data_directory</code>, <code>hba_file</code>, <code>ident_file</code>, <code>external_pid_file</code> et les lignes <code>ssl</code> / <code>ssl_*</code>, créez <code>conf.d</code> et, pour un conteneur, définissez <code>listen_addresses = '*'</code>. Si ces fichiers sont présents et que vous obtenez toujours la même erreur, c'est le répertoire monté qui est en cause, pas la configuration.",
        },
      },
      monitoring: {
        periods: {
          hour: 'Dernière heure',
          day: 'Dernier jour',
          week: 'Dernière semaine',
        },
        levels: {
          notStreaming: "L'enregistrement continu des modifications est désactivé",
          collectingData: 'Collecte des données',
          broken: 'Quelque chose ne fonctionne plus',
          needsAttention: 'Quelque chose demande votre attention',
          healthy: 'Tout va bien',
        },
        reasonLevels: {
          broken: 'En panne',
          needsAttention: 'Demande votre attention',
          info: 'Pour information',
        },
        banner: {
          collectingDataDescription:
            "Le streaming a démarré ; les premiers chiffres arrivent d'ici une minute.",
          notStreamingDescription:
            "Les sauvegardes sont désactivées ou aucun stockage n'est sélectionné. Vous pouvez l'activer dans la <configLink>configuration</configLink>.",
          cannotConfirm: "Impossible de confirmer l'état actuel",
          cannotConfirmDescription: 'Dernier état connu : {{level}}, il y a {{duration}}.',
          measuredAgo: 'Mesuré il y a {{duration}}',
          healthyHeadline: 'Toutes les modifications sont enregistrées',
          restoreUpTo:
            "Vous pouvez restaurer la base à n'importe quel moment jusqu'à {{moment}} (il y a {{age}}).",
          restoreOnlyUpTo:
            "Tant qu'une nouvelle sauvegarde complète n'est pas terminée, vous ne pouvez restaurer la base que jusqu'à {{moment}} (il y a {{age}}).",
          restoreFromUpTo:
            "Vous pouvez restaurer la base à n'importe quel moment entre {{from}} et {{moment}} (il y a {{age}}).",
          restoreFromUpToWithoutAge:
            "Vous pouvez restaurer la base à n'importe quel moment entre {{from}} et {{moment}}.",
          restoreUpToWithoutAge:
            "Vous pouvez restaurer la base à n'importe quel moment jusqu'à {{moment}}.",
          restoreOnlyUpToWithoutAge:
            "Tant qu'une nouvelle sauvegarde complète n'est pas terminée, vous ne pouvez restaurer la base que jusqu'à {{moment}}.",
          restoreNothingPending:
            "Rien ne peut être restauré tant que la première sauvegarde complète n'est pas terminée. Elle est déjà en route.",
          restoreNothing:
            "Rien ne peut encore être restauré, car aucune sauvegarde complète n'est terminée.",
          startFullBackup: 'Lancer une sauvegarde complète',
          fullBackupRequested: 'Sauvegarde complète demandée.',
          notMeasuredYet: 'Pas encore de mesure',
          refreshFailed:
            "Impossible d'actualiser les données. Les derniers chiffres reçus restent affichés, et la prochaine tentative a lieu dans 30 secondes.",
        },
        keepingUp: {
          keepingUp:
            'Databasus enregistre les modifications aussi vite que la base de données les écrit : {{writeRate}} écrits, {{archiveRate}} enregistrés.',
          fallingBehind:
            "La base de données écrit des modifications plus vite que Databasus ne les enregistre, d'environ {{differenceRate}} : {{writeRate}} contre {{archiveRate}}.",
          fallingBehindBacklog:
            "{{unsavedAmount}} ne sont pas encore enregistrés, et ce volume augmente d'environ {{growthPerHour}} par heure.",
          catchingUp:
            'Databasus enregistre le retard accumulé : il reste {{unsavedAmount}}, soit environ {{duration}}.',
          catchingUpWithoutEstimate:
            'Databasus enregistre le retard accumulé : il reste {{unsavedAmount}}.',
          idle: "La base de données n'écrit presque rien ; les nouvelles modifications arrivent dans le stockage en quelques minutes.",
          rebuildConsequence:
            "À ce rythme, Databasus commencera une nouvelle chaîne de sauvegardes à partir d'une sauvegarde complète dans environ {{duration}}.",
          limitConsequence:
            "À ce rythme, la base de données supprimera des modifications que Databasus n'a pas encore reçues dans environ {{duration}}.",
        },
        reasons: {
          systemIdentifierMismatch: {
            title: 'L’adresse mène à un autre cluster',
            whatHappened:
              'Databasus a arrêté de recevoir les modifications car l’adresse mène à un autre cluster PostgreSQL. Les sauvegardes existantes sont conservées.',
            whatToDo:
              'Rétablissez le routage vers le cluster d’origine. Databasus réessaie automatiquement et efface cette erreur après la reprise du flux vérifié. Un cluster d’une autre version majeure de PostgreSQL prise en charge, par exemple mis à niveau avec pg_upgrade, est adopté automatiquement.',
          },
          streamingStopped: {
            title: "L'enregistrement s'est arrêté",
            whatHappened: 'Databasus a cessé de recevoir des modifications il y a {{duration}}.',
            whatToDo:
              'Databasus réessaie de lui-même. Si cela dure, consultez les journaux de Databasus.',
          },
          sourceUnreachable: {
            title: 'La base de données est injoignable',
            whatHappened:
              "Databasus n'arrive pas à joindre la base de données depuis {{duration}}.",
            whatToDo:
              "Vérifiez que le serveur de la base de données fonctionne et qu'il est joignable depuis Databasus.",
          },
          walChainBroken: {
            title: 'Des modifications ont été perdues entre les sauvegardes',
            whatHappened:
              "Une partie de l'historique des modifications n'a jamais atteint le stockage, les modifications suivantes ne peuvent donc pas être restaurées.",
            whatToDo: "Lancez une sauvegarde complète dans l'onglet Sauvegardes.",
            whatToDoPending:
              "Une nouvelle sauvegarde complète est en cours. Vous pouvez la suivre dans l'onglet Sauvegardes.",
          },
          slotMissing: {
            title: 'La base de données ne conserve plus les modifications',
            whatHappened:
              'La base de données ne conserve plus de modifications pour Databasus : la réservation que Databasus y avait créée a disparu.',
            whatToDo:
              "Databasus recrée la réservation au redémarrage du streaming, mais les modifications faites entre-temps sont perdues. Lancez une sauvegarde complète dans l'onglet Sauvegardes et vérifiez que personne ne supprime la réservation sur la base de données.",
            whatToDoPending:
              'Databasus recrée la réservation au redémarrage du streaming, et une nouvelle sauvegarde complète est en cours. Vérifiez que personne ne supprime la réservation sur la base de données.',
          },
          slotLost: {
            title: 'La base de données a supprimé des modifications non enregistrées',
            whatHappened:
              "La base de données a supprimé des modifications que Databasus n'avait pas encore reçues.",
            whatToDo:
              "Databasus repart de lui-même avec une nouvelle sauvegarde complète. Pour l'éviter la prochaine fois, accélérez l'enregistrement ou laissez la base de données conserver plus de modifications.",
          },
          archiveNotAdvancing: {
            title: "Les modifications n'arrivent pas dans le stockage",
            whatHappened:
              "Aucune nouvelle modification n'est arrivée dans le stockage depuis {{duration}}, alors que la base de données continue d'écrire.",
            whatToDo:
              "Vérifiez que le stockage est joignable et qu'il lui reste de l'espace libre.",
          },
          archiveSlowerThanSource: {
            title: "L'enregistrement est trop lent",
            whatHappened:
              "La base de données écrit plus vite que Databasus n'enregistre ; le volume en attente a augmenté de {{amount}} en 10 minutes.",
            whatToDo:
              'Vérifiez le débit réseau vers le stockage, ou rapprochez le stockage de Databasus.',
          },
          slotKeepsExtraWal: {
            title: 'La base de données conserve trop de modifications',
            whatHappened:
              "Depuis {{duration}}, la base de données conserve pour Databasus plus de journal de modifications que d'habitude, et le volume continue d'augmenter.",
            whatToDo:
              "Vérifiez qu'il reste de l'espace disque sur le serveur de la base de données.",
          },
          slotLimitApproaching: {
            title: 'Des modifications non enregistrées seront bientôt supprimées',
            whatHappened:
              "À ce rythme, la base de données supprimera des modifications que Databasus n'a pas encore reçues dans environ {{duration}}.",
            whatToDo:
              "Accélérez l'enregistrement, ou augmentez <code>max_slot_wal_keep_size</code> sur la base de données.",
          },
          nearSlotRebuild: {
            title: 'Bientôt un nouveau départ',
            whatHappened:
              "Les modifications pas encore reçues par Databasus atteignent {{amount}} sur les {{limit}} à partir desquels Databasus repart d'une sauvegarde complète.",
            whatToDo:
              "Accélérez l'enregistrement, ou relevez la limite dans les paramètres de sauvegarde.",
          },
          localQueueFilling: {
            title: 'Le tampon de Databasus se remplit',
            whatHappened: 'Le tampon de Databasus contient {{amount}} sur {{limit}}.',
            whatToDo:
              'Databasus suspend la réception de lui-même quand le tampon est plein. Vérifiez le débit du stockage.',
          },
          frequentRestarts: {
            title: 'La réception redémarre souvent',
            whatHappened: 'Redémarrages de la réception au cours de la dernière heure : {{count}}.',
            whatToDo: 'Cherchez la cause dans les journaux de Databasus.',
          },
          forcedRotationRefused: {
            title: 'Les périodes calmes arrivent en retard dans le stockage',
            whatHappened:
              'La base de données refuse de fermer son fichier de modifications à temps, donc les modifications des périodes calmes arrivent plus tard dans le stockage.',
            whatToDo:
              "Accordez à l'utilisateur des sauvegardes le droit d'exécuter <code>pg_switch_wal()</code>.",
          },
        },
        notices: {
          noSlotWalLimit: {
            title: 'Aucune limite sur les modifications conservées',
            whatHappened:
              'La base de données conserve des modifications pour Databasus sans limite.',
            whatToDo:
              'Une limite protège le disque du serveur de la base de données si Databasus reste arrêté longtemps. En contrepartie, une nouvelle sauvegarde complète est nécessaire quand la limite est atteinte. Elle se règle avec <code>max_slot_wal_keep_size</code>.',
          },
          slotKeepsExtraWalSteadily: {
            title: 'La base de données conserve trop de modifications',
            whatHappened:
              "La base de données conserve pour Databasus plus de journal de modifications que d'habitude.",
            whatToDo:
              "C'est normal sous forte charge. Rien à faire tant que le volume n'augmente pas.",
          },
          noFullBackupYet: {
            title: 'Pas encore de sauvegarde complète',
            whatHappened:
              "La première sauvegarde complète n'est pas terminée, les modifications enregistrées ne peuvent donc pas encore être restaurées.",
            whatToDo: "Attendez-la, ou lancez-la dans l'onglet Sauvegardes.",
          },
        },
        figures: {
          lastSaved: 'Dernière modification enregistrée',
          waitingToBeSaved: "En attente d'enregistrement",
          notMeasured: 'Pas encore mesuré',
          averageHint: 'moy. 10 min',
        },
        restoreTimeline: {
          title: 'Ce que vous pouvez restaurer',
          restorable: 'Restaurable',
          lost: 'Non restaurable',
          notSavedYet: 'Pas encore enregistré dans le stockage',
          lostSentence:
            "Vous ne pouvez pas restaurer la base à un moment entre {{from}} et {{to}} : ces modifications n'ont jamais atteint le stockage.",
          moreLost: 'Autres périodes non restaurables : {{count}}.',
          range: '{{from}} – {{to}}',
        },
        technicalDetails: {
          title: 'Détails techniques',
        },
        path: {
          database: 'Base de données',
          databasus: 'Databasus',
          storage: 'Stockage',
          notReceivedYet: 'Pas encore reçu par Databasus',
          rebuildLimit:
            "À {{amount}}, Databasus commence une nouvelle chaîne à partir d'une sauvegarde complète",
          allowanceLeft:
            'Marge avant que la base de données ne supprime des modifications : {{amount}}',
          nothingWaiting: 'Rien en attente',
          ratesCaption:
            "Les débits sont des moyennes sur les 10 dernières minutes ; les volumes sont ceux de cet instant. Une base qui écrit par à-coups affiche un débit alors que rien n'attend.",
          waitingInBuffer: 'En attente dans le tampon',
          pauseLimit: 'La réception est suspendue à {{amount}}',
          receivingPaused: 'Réception suspendue',
          nothingSavedYet: "Rien n'est encore enregistré",
          overLimit: 'Au-delà de la limite',
          ofLimit: '{{amount}} sur {{limit}}',
          notSavedYetAmount: 'Pas encore enregistré dans le stockage : {{amount}}',
          unknownAmount: 'Inconnu',
        },
        tooltips: {
          notSavedYet:
            "Modifications écrites par la base qui ne sont pas encore dans le stockage : celles que Databasus n'a pas reçues et celles qui attendent dans sa mémoire tampon. Nom technique : WAL non archivé.",
          notReceivedYet:
            'Modifications que la base de données conserve pour Databasus parce que Databasus ne les a pas encore reçues. Nom technique : retard du slot de réplication.',
          rebuildLimit:
            'Au-delà de ce volume, Databasus supprime le slot de réplication et commence une nouvelle chaîne de sauvegardes, pour que le disque du serveur de la base de données ne se remplisse pas. Nom technique : seuil de retard du WAL.',
          allowanceLeft:
            "Ce que la base de données peut encore écrire avant de supprimer des modifications que Databasus n'a pas reçues. Nom technique : safe_wal_size, limité par max_slot_wal_keep_size.",
          waitingInBuffer:
            'Modifications reçues par Databasus mais pas encore enregistrées dans le stockage. Nom technique : file locale du WAL.',
          pauseLimit:
            "Quand le tampon atteint cette taille, Databasus suspend la réception jusqu'à ce qu'il se vide. Nom technique : seuil haut de la contre-pression.",
          lastSaved:
            'Quand le fichier de modifications le plus récent est arrivé dans le stockage. Nom technique : dernier segment WAL archivé.',
          writeRate:
            "La vitesse à laquelle la base de données écrit des modifications, en moyenne sur les 10 dernières minutes. Nom technique : débit d'écriture du WAL.",
          saveRate:
            "La vitesse à laquelle Databasus enregistre les modifications dans le stockage, en moyenne sur les 10 dernières minutes. Nom technique : débit d'archivage du WAL.",
        },
        charts: {
          keepingUpTitle: 'Databasus suit-il le rythme ?',
          unsavedTitle: "Qu'est-ce qui n'est pas encore enregistré ?",
          unsavedSubtitle: "Inclut ce que Databasus n'a pas encore reçu",
          bufferTitle: 'Tampon de Databasus',
          databaseWrites: 'Écriture de la base de données',
          savedToStorage: 'Enregistré dans le stockage',
          notSavedYet: 'Pas encore dans le stockage',
          notReceivedYet: 'Pas encore reçu par Databasus',
          waitingInBuffer: 'En attente dans le tampon',
          pauseLimit: 'La réception est suspendue ici',
          restarts: 'Redémarrages',
          pauses: 'Pauses',
          notEnoughData:
            'Pas encore assez de données pour cette période. Une période plus courte a peut-être déjà un graphique.',
          dataSince: 'Données depuis {{time}}',
          noMeasurements: 'Aucune mesure de {{from}} à {{to}}.',
          perSecond: '{{amount}}/s',
        },
        details: {
          slotStatus: 'Statut du slot (wal_status)',
          allowance: 'Marge restante (safe_wal_size)',
          noLimit: 'Aucune limite',
          averageSegmentWrite: "Écriture moyenne d'un segment",
          longestSegmentWrite: "Écriture la plus longue d'un segment",
          uploadConcurrency: 'Envois simultanés',
          walToStoredRatio: 'Rapport entre WAL et taille enregistrée',
          walSegmentSize: 'Taille du segment WAL',
          sessionStart: 'Début de la session de streaming',
          streamerState: 'État du streamer',
          sourceState: 'État de la source',
          restartsLastHour: 'Redémarrages au cours de la dernière heure',
          milliseconds: '{{value}} ms',
          notAvailable: 'Non disponible',
          streamerStates: {
            running: 'En marche',
            notRunning: 'Arrêté',
            notStarted: 'Pas encore démarré',
          },
          sourceStates: {
            reachable: 'Joignable',
            unreachable: 'Injoignable',
            slotMissing: 'Joignable, slot de réplication absent',
          },
        },
        storageRestorability: {
          title: "Jusqu'où chaque stockage seul permet de restaurer",
          upToBehind: "Jusqu'à {{moment}}, {{duration}} de retard",
          upTo: "Jusqu'à {{moment}}",
          notRestorable: 'Ce stockage seul ne permet pas encore de restaurer la base de données',
        },
        durations: {
          seconds: '{{seconds}} s',
          minutes: '{{minutes}} min',
          hoursMinutes: '{{hours}} h {{minutes}} min',
          daysHours: '{{days}} j {{hours}} h',
        },
      },
    },
  },
  instanceBackups: {
    title: 'Sauvegardes Databasus',
    description:
      'Sauvegarde Databasus lui-même : utilisateurs, paramètres, connexions aux bases de données et liste des sauvegardes. Si ce serveur tombe en panne, vous pourrez restaurer Databasus à partir de ces sauvegardes sur un autre serveur.',
    retainSeparately:
      "Pour restaurer Databasus, il vous faut un fichier de sauvegarde Databasus et la clé maîtresse qui l'a chiffré. Conservez la clé et l'accès à au moins un stockage de destination en dehors de ce serveur.",
    health: {
      notConfigured: 'Non configurées',
      initializing: 'En attente de la première copie',
      healthy: 'Protégées',
      partial: 'Partiellement protégées',
      failed: 'Échouées',
      overdue: 'En retard',
      stopped: 'Arrêtées',
      resuming: 'Reprise en cours',
    },
    status: {
      titles: {
        notConfigured: "Databasus n'est pas sauvegardé",
        initializing: 'En attente de la première sauvegarde Databasus',
        healthy: 'Databasus est sauvegardé',
        partial: "Certains stockages n'ont pas de sauvegarde Databasus récente",
        failed: 'Les sauvegardes Databasus échouent',
        overdue: 'Une sauvegarde Databasus est en retard',
        stopped: 'Les sauvegardes Databasus sont arrêtées',
        resuming: 'Les sauvegardes Databasus reprennent',
      },
      lastBackup: 'Dernière sauvegarde <time/>',
      noSuccessfulBackup: "Aucune sauvegarde n'a encore réussi.",
      storageError: '{{storage}} : {{error}}',
      refreshFailed:
        "Impossible d'actualiser le statut, il n'est peut-être plus à jour : {{reason}}",
    },
    incidents: {
      failed: 'Les sauvegardes Databasus échouent',
      partial: "Certaines destinations des sauvegardes Databasus n'ont pas de copie récente",
      overdue: 'Une sauvegarde Databasus est en retard',
      stopped: 'Les sauvegardes Databasus sont arrêtées, car aucun stockage ne les reçoit',
      since: 'Depuis {{time}}',
      mailFailed: "Impossible d'envoyer l'e-mail concernant ce problème : {{error}}",
    },
    setup: {
      description: 'Choisissez un stockage pour commencer à sauvegarder Databasus.',
      start: 'Configurer les sauvegardes',
    },
    smtp: {
      missingTitle: "Le serveur de messagerie n'est pas configuré",
      missingDescription:
        'Les e-mails sur les sauvegardes Databasus échouées ou en retard passent par le serveur de messagerie du système.',
      configure: 'Configurer le SMTP',
      addressMissing:
        "Votre compte n'a pas d'adresse e-mail capable de recevoir des alertes. Ajoutez-en une dans votre profil.",
    },
    destinations: {
      everyStorage: 'Sauvegarder vers tous les stockages',
      everyStorageDescription:
        "Y compris les stockages que les membres des espaces de travail ajouteront plus tard. C'est sûr : la sauvegarde est chiffrée avec la clé maître.",
      excludedPicker: 'Sauf ces stockages',
      excludedPickerPlaceholder: 'Sélectionnez les stockages à laisser de côté',
      picker: 'Stockages de destination',
      pickerPlaceholder: 'Sélectionnez des stockages',
      choice: '{{storage}} ({{workspace}}, {{provider}})',
      none: "Aucun stockage ne reçoit les sauvegardes Databasus, Databasus n'est donc pas sauvegardé.",
      unknownStorage: 'Stockage inconnu',
      storageInWorkspace: '<storage/> <details>(espace de travail : <workspace/>)</details>',
      lastSuccess: 'Dernière copie réussie : {{time}}',
      remove: 'Retirer {{storage}}',
      create: 'Créer un stockage',
      localWarning:
        'Un stockage local se trouve sur le même serveur : il ne protège donc pas contre la perte de ce serveur.',
    },
    createDestination: {
      title: 'Créer un stockage de destination',
      workspace: 'Espace de travail du nouveau stockage',
      newWorkspace: 'Créer un nouvel espace de travail',
      createWorkspace: "Créer l'espace de travail",
      continue: 'Continuer',
      storageStep:
        "Le stockage est créé dans l'espace de travail {{workspace}} et sélectionné comme destination.",
    },
    settings: {
      title: 'Paramètres',
      storages: 'Stockages',
      schedule: 'Planification des sauvegardes',
      retentionDays: 'Conserver les copies, jours',
      save: 'Enregistrer',
      saved: 'Paramètres des sauvegardes Databasus enregistrés',
      firstBackupRequested: 'Paramètres enregistrés. La première sauvegarde Databasus a démarré.',
      stopped:
        'Paramètres enregistrés. Les sauvegardes Databasus sont arrêtées, car aucun stockage ne les reçoit.',
    },
    history: {
      copies: 'Copies dans les stockages',
      copyWithError: '{{storage}} ({{workspace}}) : {{status}} - {{error}}',
      copyUnavailable:
        "{{storage}} ({{workspace}}) : le stockage a été supprimé, la copie n'est donc plus disponible",
      title: 'Sauvegardes récentes',
      start: 'Sauvegarder maintenant',
      started: 'Sauvegarde Databasus démarrée',
      startNeedsDestination:
        'Sélectionnez et enregistrez une destination avant de lancer une sauvegarde.',
      empty: "Il n'y a encore aucune sauvegarde Databasus.",
      copy: '{{storage}} ({{workspace}}) : {{status}}',
      showAll: 'Tout afficher',
      downloadBackup: 'Télécharger la sauvegarde du {{time}}',
      showMore: 'Afficher plus',
    },
    backupStatuses: {
      inProgress: 'En cours',
      completed: 'Réussie',
      partial: 'Partiellement réussie',
      failed: 'Échouée',
      interrupted: 'Interrompue',
    },
    copyStatuses: {
      pending: 'en attente',
      uploading: 'envoi en cours',
      retrying: 'nouvelle tentative',
      stored: 'stockée',
      failed: 'échouée',
      interrupted: 'interrompue',
      deleted: 'supprimée',
    },
  },
  setupChoice: {
    title: 'Comment souhaitez-vous commencer ?',
    continueSetup: 'Continuer la configuration de Databasus',
    recover: 'Restaurer Databasus à partir d’une sauvegarde',
    later: 'Vous pouvez aussi restaurer une sauvegarde plus tard dans les paramètres de Databasus.',
    fileHint: 'Choisissez le fichier .dbbackup dans votre stockage de sauvegardes.',
    combine: 'Comment réunir les parties d’une sauvegarde',
    saveKey:
      'Cette opération remplace aussi votre clé maîtresse actuelle. Enregistrez-la au préalable si vous devez ouvrir des sauvegardes de cette installation.',
  },
  instanceRecovery: {
    open: "Restaurer à partir d'une sauvegarde",
    form: {
      title: "Restaurer à partir d'un fichier de sauvegarde Databasus",
      description:
        "Remplace cette installation par l'état enregistré dans une sauvegarde Databasus.",
      archive: 'Fichier de sauvegarde Databasus',
      archivePlaceholder: 'Choisissez ou déposez un fichier',
      archiveHint:
        'Téléchargez-le depuis les sauvegardes récentes ou récupérez-le dans un stockage.',
      archiveClear: 'Retirer le fichier',
      archiveMissing: 'Choisissez un fichier de sauvegarde Databasus.',
      masterKey: "Clé maîtresse de l'installation d'origine",
      masterKeyDescription:
        "Collez la clé exactement telle qu'elle a été enregistrée. La clé de cette installation n'ouvre que ses propres sauvegardes.",
      masterKeyMissing: 'Saisissez la clé maîtresse.',
      upload: 'Envoyer et vérifier',
      uploading: 'Envoi du fichier...',
      preparing: 'Vérification et préparation de la sauvegarde Databasus...',
      ready:
        'Arrêtez l’ancien serveur Databasus avant de continuer. Sinon, les deux serveurs lanceront les mêmes sauvegardes.',
      snapshot: 'Instantané du {{time}}, créé par Databasus {{version}}.',
      releaseMismatch:
        'Ce fichier a été créé par Databasus {{sourceRelease}}, alors que cette installation exécute {{runningRelease}}. Restaurez-le avec Databasus {{sourceRelease}}.',
      correctAndRetry:
        "Cette installation n'a pas été modifiée. Choisissez un autre fichier ou corrigez la clé, puis réessayez.",
      applying:
        'Databasus restaure la sauvegarde et peut être indisponible quelques instants. Cette page ne signifie pas que la restauration est terminée.',
      signInWithRestored:
        'Quand la page de connexion apparaît, connectez-vous avec un compte et un mot de passe de la sauvegarde Databasus.',
    },
    apply: {
      title: 'Remplacer cette installation',
      description:
        "Les comptes, les paramètres et l'historique des sauvegardes actuels sont remplacés par l'instantané. Les jetons API personnels de l’instantané fonctionneront à nouveau, même ceux supprimés depuis. Votre session actuelle se termine, et vous vous connectez ensuite avec un compte de la sauvegarde Databasus.",
      confirmReplacement: "Je comprends que l'état actuel de cette installation sera remplacé",
      submit: 'Remplacer cette installation',
    },
    discardedCleanup:
      "Les écritures et suppressions de fichiers inachevées de l'ancienne instance ont été abandonnées au lieu d'être rejouées : {{count}}. Ces fichiers devront peut-être être nettoyés manuellement.",
    restoredSignIn:
      "Databasus a été restauré à partir d'une sauvegarde. Connectez-vous avec un compte et un mot de passe de cette sauvegarde.",
    failures: {
      archiveInvalid:
        "Le fichier n'est pas une sauvegarde Databasus valide, ou la clé maîtresse ne lui correspond pas.",
      archiveIncomplete: 'Le fichier de sauvegarde Databasus est incomplet.',
      masterKeyInvalid: 'La clé maîtresse ne déchiffre pas ce fichier de sauvegarde Databasus.',
      releaseMismatch: 'La sauvegarde Databasus a été créée par une autre version de Databasus.',
      schemaIncompatible:
        'Utilisez la version exacte de Databasus qui a créé cette sauvegarde ou choisissez-en une autre.',
      insufficientDiskSpace: 'Libérez de l’espace sur le serveur Databasus et réessayez.',
      importFailed:
        'Databasus n’a pas pu importer cette sauvegarde. Envoyez-la à nouveau ou choisissez-en une autre.',
      expired: 'La restauration a expiré. Envoyez à nouveau la sauvegarde.',
      quiescenceFailed:
        'Databasus n’a pas pu arrêter toutes les tâches. Votre installation reste intacte. Attendez la fin des tâches et renvoyez la sauvegarde.',
      interrupted: 'La restauration a été interrompue. Envoyez à nouveau la sauvegarde.',
    },
  },
  authenticatorApp: {
    setup: {
      qrCodeAlt: "QR code à scanner avec une application d'authentification",
      scan: "Scannez le QR code avec une application d'authentification, comme Google Authenticator, Microsoft Authenticator ou 1Password. Si cette page a été rechargée, scannez le code le plus récent.",
      secret: "Ou saisissez cette clé à la main dans l'application",
      copySecret: 'Copier la clé',
      secretCopied: 'Clé copiée',
      copyFailed: "Le navigateur n'a pas autorisé la copie. Saisissez la clé à la main.",
    },
    code: {
      appCode: "Code de l'application",
      recoveryCode: 'Code de récupération',
      useRecoveryCode: 'Utiliser plutôt un code de récupération',
      useAppCode: "Utiliser plutôt un code de l'application",
      invalidAppCode: 'Le code comporte 6 chiffres',
    },
    recoveryCodes: {
      title: 'Enregistrez vos codes de récupération',
      description:
        "Chaque code remplace une seule fois un code de l'application, par exemple si vous perdez votre téléphone. Ils ne s'affichent que maintenant : conservez-les en lieu sûr, par exemple dans un gestionnaire de mots de passe.",
      copy: 'Copier les codes',
      copied: 'Codes copiés',
      copyFailed: "Le navigateur n'a pas autorisé la copie. Téléchargez plutôt les codes.",
      download: 'Télécharger',
      saved: "J'ai enregistré les codes de récupération",
    },
  },
  masterKey: {
    title: 'Clé maîtresse',
    open: 'Télécharger la clé maîtresse',
    description:
      'Databasus chiffre les sauvegardes avec cette clé. Si vous perdez ce serveur, il vous faudra la clé pour déchiffrer vos sauvegardes (y compris la sauvegarde de Databasus lui-même)',
    loading: 'Récupération de la clé…',
    copy: 'Copier',
    copied: 'Copiée',
    copyFailed: "Le navigateur n'a pas autorisé la copie. Téléchargez plutôt la clé.",
    download: 'Télécharger',
    downloaded: 'Téléchargée',
    codeRequired:
      "Cette instance exige la connexion en deux étapes : confirmez l'accès à la clé avec un code envoyé par e-mail.",
    codeFailed: "Si le code n'arrive toujours pas, copiez la clé depuis le serveur à la main.",
    appCodeRequired:
      "Cette instance exige la connexion en deux étapes : confirmez l'accès avec un code de votre application d'authentification ou un code de récupération inutilisé.",
    proof: {
      sendCode: "M'envoyer un code de confirmation par e-mail",
      resendCode: 'Envoyer un nouveau code',
      code: 'Code de confirmation',
      confirm: 'Continuer',
      wrongCode: 'Le code est incorrect ou a expiré. Envoyez-en un nouveau.',
    },
    host: {
      toggle: 'Copier plutôt la clé depuis le serveur',
      location:
        'Vous pouvez aussi copier le fichier de la clé depuis le serveur : c’est <code>databasus-data/secret.key</code> dans le dossier où vous avez installé Databasus.',
    },
    onboarding: {
      title: 'Enregistrez la clé maîtresse',
      close: "Je l'ai mise en lieu sûr",
      closeIn: "Je l'ai mise en lieu sûr ({{seconds}})",
      stepOf: 'Étape {{step}} sur {{total}}',
      next: 'Suivant',
      nextIn: 'Suivant ({{seconds}})',
      open: 'Ouvrir Databasus',
      openIn: 'Ouvrir Databasus ({{seconds}})',
      stagesLabel: 'Déroulement de la restauration',
      language: {
        title: "Choisissez la langue de l'interface",
        label: "Langues de l'interface",
      },
      legend: {
        databaseBackups: 'Sauvegardes de la base de données',
        databasusBackups: 'Sauvegardes de Databasus',
      },
      scene: {
        storages: 'S3 / FTP / autres stockages',
        server: 'Serveur',
        newServer: 'Nouveau serveur',
        masterKey: 'Votre clé maîtresse',
        serverLost: 'Perdu',
        serverRestored: 'Restauré',
        databaseRunning: 'En service',
        databaseRestored: 'Restaurée',
        cloudLost: 'Indisponible',
        cloud: 'Cloud #{{number}}',
        regions: { america: 'Amérique', europe: 'Europe' },
        providerExample: 'par exemple, {{provider}}',
      },
      serverLoss: {
        title:
          'Databasus se sauvegarde lui-même, vous pouvez donc le restaurer sur un autre serveur',
        stages: {
          backups: 'Databasus sauvegarde la base de données et lui-même dans les stockages',
          serverLost: 'Le serveur Databasus tombe, la base de données continue de fonctionner',
          newServer: 'Vous démarrez un nouveau serveur',
          restore: 'Databasus se restaure depuis sa sauvegarde avec votre clé maîtresse',
          backupsContinue: 'Les sauvegardes de la base de données continuent',
        },
      },
      cloudLoss: {
        title:
          "Vous pouvez sauvegarder vers 2 stockages ou plus à la fois, pour ne pas dépendre d'un seul cloud ou d'une seule région",
        stages: {
          backups: 'Databasus sauvegarde vers les deux clouds',
          cloudLost: 'Le cloud #{{number}} tombe avec ses serveurs',
          newServer: 'Vous démarrez un nouveau serveur dans le cloud #{{number}}',
          databasusRestore: 'Databasus se restaure depuis sa sauvegarde avec votre clé maîtresse',
          databaseRestore: 'Databasus restaure la base de données',
        },
      },
    },
  },
  instanceBackupNotices: {
    label: 'Avis sur les sauvegardes Databasus',
    resuming:
      "Databasus reprend ses sauvegardes. Rien ne le protège tant qu'une nouvelle copie n'a pas réussi.",
    setup: 'Databasus ne se sauvegarde pas lui-même',
    setupDescription:
      'Choisissez un stockage pour les sauvegardes de Databasus, afin de pouvoir le restaurer si vous perdez ce serveur',
    configure: 'Configurer',
    open: 'Ouvrir les sauvegardes Databasus',
    stale: "Impossible d'actualiser le statut.",
  },
  storages: {
    refreshingSettings: 'Actualisation des paramètres du stockage…',
    multipart: {
      details: 'Détails techniques',
      initiate:
        'Impossible de lancer le second envoi. Demandez à l’administrateur de vérifier que le bucket accepte les envois en plusieurs parties.',
      part: 'Une partie du second fichier n’a pas pu être envoyée. Vérifiez la connexion et les droits d’envoi en plusieurs parties.',
      complete:
        'Impossible de terminer le second envoi. Demandez à l’administrateur de vérifier que le bucket accepte les envois en plusieurs parties.',
      read: 'Impossible de vérifier le second fichier de test. Demandez à l’administrateur de vérifier les droits de lecture et si le fichier a changé.',
    },
    lock: {
      label: 'Verrouillage des sauvegardes',
      days: 'jours',
      hint: 'Indiquez une durée uniquement si le bucket n’a pas de durée de protection par défaut. Laissez vide pour appliquer les règles du bucket sans vérifier de minimum.',
      invalid: 'Saisissez un nombre entier de jours supérieur à zéro.',
      tooLong: 'Durée trop longue. Réduisez le nombre de jours.',
      warning:
        'Même un administrateur ne peut pas supprimer les fichiers avant terme. Vider le champ ou annuler les modifications conserve les protections existantes.',
      minimum: 'Protection minimale contre la suppression en jours : {{days}}',
      rules: 'La protection suit les règles du bucket',
      failed:
        'Impossible de vérifier la durée (jours : {{days}}). Demandez à l’administrateur de vérifier la durée par défaut et les autorisations.',
      clearing:
        'Vider le champ désactive ce contrôle. Vérifiez d’abord que les règles du bucket suffisent.',
      requirements: 'Prérequis S3',
    },
    usageUnavailable: 'Impossible d’actualiser l’espace occupé par les sauvegardes.',
    cleanup: {
      title: 'Le nettoyage est toujours en cours',
      warning:
        'Nous supprimons les fichiers de sauvegarde devenus inutiles, généralement après la suppression d’une base de données ou son passage à un autre stockage. Le nettoyage se termine habituellement rapidement. Si vous supprimez ce stockage maintenant, le nettoyage automatique s’arrêtera et vous devrez supprimer manuellement les fichiers de sauvegarde restants.',
      wait: 'Attendre',
      deleteAnyway: 'Supprimer quand même',
    },
    types: {
      local: 'Stockage local',
      s3: 'S3',
      nas: 'NAS',
      azureBlob: 'Azure Blob Storage',
      ftp: 'FTP',
      sftp: 'SFTP',
    },
    s3StorageClasses: {
      default: 'Par défaut (Standard)',
      standard: 'Standard',
      standardIa: 'Standard - Infrequent Access',
      onezoneIa: 'One Zone - Infrequent Access',
      intelligentTiering: 'Intelligent Tiering',
      reducedRedundancy: 'Reduced Redundancy',
      glacierIr: 'Glacier Instant Retrieval',
    },
    azureBlobAuthMethods: {
      accountKey: 'Clé du compte',
      connectionString: 'Chaîne de connexion',
    },
    sftpAuthMethods: {
      both: 'Mot de passe et clé privée',
      password: 'Mot de passe',
      privateKey: 'Clé privée',
    },
    list: {
      searchPlaceholder: 'Rechercher un stockage',
      noSearchResults: 'Aucun stockage ne correspond à « {{query}} »',
      addStorage: 'Ajouter un stockage',
      description:
        "Un stockage est l'endroit où les sauvegardes sont conservées (disque local, S3, etc.)",
      backToList: '← Retour aux stockages',
    },
    card: {
      type: {
        local: 'Type : stockage local',
        s3: 'Type : S3',
        nas: 'Type : NAS',
        azureBlob: 'Type : Azure Blob Storage',
        ftp: 'Type : FTP',
        sftp: 'Type : SFTP',
      },
    },
    config: {
      namePlaceholder: 'Saisissez un nom...',
      settingsTitle: 'Paramètres du stockage',
      removeConfirmation:
        'Voulez-vous vraiment supprimer ce stockage ? Cette action est irréversible.',
      removeBlockedByBackups:
        "Une base de données est sauvegardée dans ce stockage ou y conserve des sauvegardes. Retirez d'abord ce stockage des paramètres de sauvegarde de cette base de données.",
      openDatabasusBackups: 'Ouvrir les sauvegardes Databasus',
    },
    actions: {
      testConnection: 'Tester la connexion',
    },
    connectionTestSucceeded: {
      title: 'Connexion réussie !',
      description: 'La connexion au stockage fonctionne',
    },
    connectionTestFailed: 'Échec du test du stockage : {{error}}',
    transfer: {
      title: 'Transférer le stockage vers un autre espace de travail',
      blockedByDatabases:
        "Ce stockage est utilisé par des bases de données. Transférez ou supprimez d'abord ces bases de données.",
      description: "Choisissez l'espace de travail vers lequel transférer ce stockage.",
      targetWorkspace: 'Espace de travail cible',
      selectWorkspace: 'Choisissez un espace de travail',
      submit: 'Transférer',
    },
    fields: {
      path: 'Chemin',
      share: 'Partage',
      domain: 'Domaine',
      useSsl: 'Utiliser SSL',
      useSslTls: 'Utiliser SSL/TLS',
      skipTls: 'Sans vérification TLS',
      skipTlsVerify: 'Ignorer la vérification TLS',
      skipHostKey: "Sans vérification de la clé d'hôte",
      authMethod: "Méthode d'authentification",
      privateKey: 'Clé privée',
      credentials: 'Identifiants',
      s3Bucket: 'Bucket S3',
      region: 'Région',
      accessKey: "Clé d'accès",
      secretKey: 'Clé secrète',
      endpoint: 'Endpoint',
      folderPrefix: 'Préfixe de dossier',
      subPath: 'Sous-chemin',
      prefix: 'Préfixe',
      blobPrefix: 'Préfixe des blobs',
      virtualHost: 'Hôte virtuel',
      storageClass: 'Classe de stockage',
      connection: 'Chaîne de connexion',
      connectionString: 'Chaîne de connexion',
      accountName: 'Nom du compte',
      accountKey: 'Clé du compte',
      containerName: 'Nom du conteneur',
      userToken: 'Jeton utilisateur',
    },
    edit: {
      namePlaceholder: 'Mon stockage',
      advancedSettings: 'Paramètres avancés',
      optionalPlaceholder: '{{example}} (facultatif)',
      usernamePlaceholder: "nom d'utilisateur",
      passwordPlaceholder: 'mot de passe',
      remotePathTooltip: 'Chemin du répertoire distant où stocker les sauvegardes (facultatif)',
      local: {
        sameMachineWarning:
          'Les sauvegardes restent sur la machine de Databasus et sont perdues si elle tombe en panne. Nous recommandons un stockage cloud, comme S3',
        subPathTooltip:
          "Dossier facultatif dans le dossier de données pour les sauvegardes de ce stockage (par ex. 'nfs/team-a'). Non modifiable après la création (sinon les sauvegardes seront perdues).",
        folderHint: 'Les sauvegardes sont stockées dans <folder/>',
        mountHint:
          'Pour les garder sur un autre disque, montez ce disque sur ce dossier. Sinon, elles restent sur le disque de Databasus.',
      },
      s3: {
        cloudflareR2Guide: 'Comment utiliser Cloudflare R2 ?',
        neonPaste: {
          title: 'Collez les identifiants de {{service}}',
          hint: "Dans Neon Console, cliquez sur Connect, choisissez Storage et copiez le bloc .env. Générez d'abord un identifiant pour que le bloc contienne les clés.",
          pasteFromClipboard: 'Coller depuis le presse-papiers',
          orEnterManually: 'ou saisissez les informations manuellement',
          clipboardEmpty: 'Le presse-papiers est vide',
          clipboardReadFailed:
            'Impossible de lire le presse-papiers. Vérifiez les autorisations du navigateur.',
          parsed: 'Champs remplis avec les identifiants Neon',
          parsedWithoutKeys:
            'Champs remplis, mais le bloc ne contient pas de clés. Générez un identifiant dans Neon Console et collez de nouveau le bloc.',
          notNeonCredentials: "Ce texte n'est pas un bloc d'identifiants Neon Object Storage",
          guide: 'Comment utiliser Neon Object Storage ?',
        },
        invalidHost: 'Saisissez l’adresse du serveur S3.',
        invalidScheme: 'Commencez l’adresse par http:// ou https://.',
        removeCredentials:
          'Supprimez @ ainsi que le nom d’utilisateur ou le mot de passe qui le précède.',
        removeSuffix: 'Supprimez le signe ? ou # et tout ce qui suit.',
        invalidPath:
          'Séparez les segments par une seule barre oblique et gardez-en au plus une à la fin. Utilisez uniquement les lettres de A à Z et de a à z, les chiffres et les caractères -._~. Un segment ne peut pas se limiter à un ou deux points.',
        disableVirtualHosting:
          'Dans « Paramètres avancés », décochez « Utiliser le style virtual-hosted ».',
        invalidRegion:
          'Saisissez une région AWS, par exemple us-east-1, ou laissez ce champ vide pour la détection automatique.',
        endpointTooltip:
          "URL d'un endpoint compatible S3 personnalisé (facultatif, laissez vide pour AWS S3)",
        prefixTooltip:
          "Préfixe facultatif pour toutes les clés d'objet (par ex. 'backups/' ou 'my_team/'). Peut ne pas fonctionner avec certains stockages compatibles S3. Non modifiable après la création (sinon les sauvegardes seront perdues).",
        useVirtualHostedStyle: 'Utiliser le style virtual-hosted',
        virtualHostTooltip:
          "Utiliser des URL de type virtual-hosted (bucket.s3.region.amazonaws.com) au lieu du type path-style (s3.region.amazonaws.com/bucket). Peut être nécessaire en cas d'erreurs COS.",
        skipTls: 'Sans vérification TLS',
        skipTlsVerifyTooltip:
          'Ne pas vérifier le certificat TLS. Activez cette option si votre stockage compatible S3 utilise un certificat auto-signé. Attention : cela réduit la sécurité.',
        storageClassTooltip:
          "Classe de stockage S3 des objets envoyés. Laissez la valeur par défaut pour Standard. Certains fournisseurs proposent des classes moins chères comme One Zone IA. N'utilisez pas Glacier/Deep Archive : les fichiers doivent être accessibles immédiatement pour les restaurations.",
      },
      nas: {
        shareWithSlashWarning:
          'Le partage doit être un nom de partage unique. Utilisez le champ « Chemin » pour les sous-répertoires (par ex. Partage : Databasus, Chemin : DB1)',
        useSslTooltip: 'Activer le chiffrement SSL/TLS pour sécuriser la connexion',
        domainTooltip:
          "Nom de domaine Windows (facultatif, laissez vide si vous n'utilisez pas l'authentification de domaine)",
        pathPlaceholder: '{{example}} (facultatif, sans barre oblique au début)',
        pathTooltip: 'Chemin du sous-répertoire dans le partage (facultatif)',
      },
      azureBlob: {
        connectionStringTooltip:
          'Chaîne de connexion Azure Storage, disponible dans le portail Azure',
        endpointTooltip:
          "URL d'endpoint personnalisée (facultatif, laissez vide pour Azure standard)",
        prefixTooltip:
          "Préfixe facultatif pour tous les noms de blobs (par ex. 'backups/' ou 'my_team/')",
      },
      ftp: {
        enableFtps: 'Activer FTPS',
        useSslTooltip:
          'Utiliser le chiffrement TLS explicite (FTPS) pour sécuriser le transfert de fichiers',
        skipCertificateVerification: 'Ignorer la vérification du certificat',
        skipTlsVerifyTooltip:
          'Ne pas vérifier le certificat TLS. Activez cette option si votre serveur FTP utilise un certificat auto-signé. Attention : cela réduit la sécurité.',
      },
      sftp: {
        savedPassword: 'Un mot de passe est enregistré. Laissez le champ vide pour le conserver.',
        savedPrivateKey: 'Une clé privée est enregistrée. Laissez le champ vide pour la conserver.',
        requiredPassword: 'Saisissez un mot de passe pour cette méthode.',
        requiredPrivateKey: 'Saisissez une clé privée pour cette méthode.',
        privateKeyTooltip:
          'Collez votre clé privée SSH (format PEM). Les clés RSA, DSA, ECDSA et Ed25519 sont prises en charge.',
        skipHostKeyVerification: "Ignorer la vérification de la clé d'hôte",
        skipHostKeyTooltip:
          "Ne pas vérifier la clé d'hôte SSH. Activez cette option si vous faites confiance au serveur. Attention : cela réduit la sécurité.",
      },
    },
  },
};
