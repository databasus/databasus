// The source of truth for the set of keys. Every other dictionary is typed `typeof en`.
// Keep it one object literal: see docs/frontend-localization.md - Dictionaries.
export const en = {
  language: {
    nativeName: 'English',
  },
  common: {
    dateTimeWithRelativeTime: '{{time}} ({{relativeTime}})',
    calendar: {
      monthLevelControl: 'Choose month',
      yearLevelControl: 'Choose year',
      nextMonth: 'Next month',
      previousMonth: 'Previous month',
      nextYear: 'Next year',
      previousYear: 'Previous year',
      nextDecade: 'Next decade',
      previousDecade: 'Previous decade',
      seconds: 'Seconds',
    },
    actions: {
      clear: 'Clear',
      togglePasswordVisibility: 'Toggle password visibility',
      back: 'Back',
      cancel: 'Cancel',
      close: 'Close',
      continue: 'Continue',
      copy: 'Copy',
      create: 'Create',
      delete: 'Delete',
      edit: 'Edit',
      ok: 'OK',
      remove: 'Remove',
      retry: 'Retry',
      save: 'Save',
      transfer: 'Transfer',
    },
    answers: {
      no: 'No',
      yes: 'Yes',
    },
    fields: {
      host: 'Host',
      name: 'Name',
      password: 'Password',
      port: 'Port',
      status: 'Status',
      type: 'Type',
      username: 'Username',
    },
    states: {
      enabled: 'Enabled',
      loading: 'Loading...',
    },
    messages: {
      copiedToClipboard: 'Copied to clipboard',
      addressChangedEnterSecretAgain: 'The address changed. Enter this value again.',
    },
    // Joins translated words into one list (Chinese uses 、)
    listSeparator: ', ',
    websiteLink: 'Databasus website',
    confirmation: {
      title: 'Confirmation',
      actionCountdown: '{{action}} ({{seconds}})',
    },
    command: {
      or: 'or',
      copy: 'Copy {{name}}',
      prompt: 'Copy prompt',
      copied: 'Copied',
      failed: 'Could not copy. Select the text and copy it manually.',
    },
  },
  app: {
    update: {
      downloading: 'Downloading',
      install: 'Update now',
      unavailable: 'Automatic download unavailable.',
      manual: 'Download the installer manually.',
      openFailed: 'Could not open the installer.',
      reveal: 'Show in folder',
    },
    documentTitle: 'Databasus - databases backups (PostgreSQL, MySQL, MongoDB)',
    languageControl: {
      title: 'Language: {{language}}',
    },
    theme: {
      title: 'Theme: {{theme}}',
      light: 'Light',
      dark: 'Dark',
      system: 'System',
    },
    navigation: {
      menu: 'Navigation menu',
      databases: 'Databases',
      storages: 'Storages',
      notifiers: 'Notifiers',
      workspaceSettings: 'Settings',
      profile: 'Profile',
      databasusSettings: 'Databasus settings',
      users: 'Users',
      connectAi: 'Connect AI',
      docs: 'Docs',
      documentation: 'Documentation',
      community: 'Community',
      discord: 'Discord',
      telegram: 'Telegram',
      newVersionAvailable: 'New version available',
    },
    diskUsage: {
      title: 'Disk Usage',
      hint: 'To make backups locally and restore them, you need to have enough space on your disk. For restore, you need to have same amount of space that the backup size.',
      summary: '{{used}} of {{total}} GB used ({{percent}}%)',
    },
    workspaceSelection: {
      create: 'Create workspace',
      selected: 'Selected workspace',
      createNew: '+ Create new workspace',
    },
    starButton: {
      label: 'Star on GitHub',
      ariaLabel: 'Star databasus/databasus on GitHub',
    },
    clipboardPaste: {
      title: 'Paste from clipboard',
      submit: 'Submit',
      description: 'Automatic clipboard access is not available. Please paste your content below.',
    },
    oauthCallback: {
      failedTitle: 'Authentication Failed',
      notCompleted: 'Sign-in did not finish. Please start again.',
      returnToSignIn: 'Return to sign in',
      completing: 'Completing authentication...',
    },
  },
  errors: {
    storageChanged: 'Storage settings changed. Review them before testing again.',
    cleanupPending:
      'File cleanup is still running. Wait for it to finish, or delete the affected storages individually and acknowledge that any remaining files must be removed manually.',
    alreadyMember: 'This user is already a member of the workspace.',
    userNotFound: 'No account has this email address.',
    cannotChangeOwnRole: 'You cannot change your own role in the workspace.',
    ownerRequiresTransfer:
      'The owner cannot be changed or removed. Transfer the ownership to another member first.',
    workspaceNotEmpty:
      'The workspace still has databases. Delete them first, then delete the workspace.',
    databaseConnectionFailed: 'Could not connect to the database: {{detail}}',
    slotWalLimitMissing:
      'This server has no limit on the changes it keeps for Databasus. Set the limit, then save again.',
    slotWalLimitNotSettable:
      'Databasus could not set the limit. Run these commands as a superuser, then use Check again.',
    inUse:
      'It is still in use by a database or by a running backup or restore. Try again once nothing uses it.',
    backupDeletionBlocked:
      'Could not delete the backup. Try again. If the problem continues, check deletion protection and storage permissions.',
    backupNotCompleted: 'Only a completed backup can be verified.',
    alreadyRunning: 'This is already running. Wait for it to finish and try again.',
    noExtendableChain: 'Run a full backup before starting an incremental backup.',
    noRestorableBackup: 'There is no completed backup that can be restored.',
    targetTimeUnreachable:
      'The requested time cannot be reached with the available backups and WAL.',
    notRunning: 'It is no longer running, so there is nothing to cancel.',
    databasusBackupInUse:
      'This is the last storage where Databasus keeps its own backups, so it cannot be deleted. Ask the server administrator to add another storage or to turn off Databasus backups to this one.',
    storageUnavailable: 'The storage cannot provide this file.',
    recoveryIncompatible:
      'This Databasus backup file cannot be recovered by this Databasus release.',
    recoveryNotReady: 'This recovery cannot do that in its current state.',
    identityProofInvalid: 'The confirmation code is wrong, expired or already used.',
    identityProofUnavailable:
      'A confirmation code cannot be sent: no mail server or email address can receive it.',
    archiveTooLarge: 'The file is larger than the configured upload limit.',
    onboardingStepOutOfOrder:
      'Finish the previous onboarding step first. Reload the page to continue.',
    instanceUnhealthy: 'The instance is unhealthy.',
    insufficientDiskSpace: 'The Databasus server does not have enough free disk space: {{detail}}',
    unknown: 'Something went wrong. Please try again.',
    networkUnreachable: 'Cannot reach the Databasus server. Check your connection and try again.',
    requestFailed:
      'The server could not complete the request (HTTP {{status}}). Please try again later.',
    signInCodeIncorrect: 'The code is incorrect.',
    pendingSignInNotUsable: 'This sign-in can no longer be completed. Sign in again.',
    pendingSignInNotResendable: 'This sign-in step does not send codes.',
    secondFactorInvalid: 'The code is wrong or has already been used.',
    tooManyWrongCodes:
      'Too many wrong codes were entered for this account. Wait up to an hour and try again.',
    authenticatorAppRequired:
      'This instance requires an authenticator app, so it cannot be disconnected. You can replace it.',
    authenticatorSetupNotUsable:
      'This setup has expired or had too many wrong codes. Start connecting the app again.',
    signInCodeNotSent:
      'The instance could not send the sign-in code. Try again later or ask an administrator.',
    tooManySignInCodes:
      'Too many sign-in codes were requested for this account in the last hour. Try again later.',
    signInCodeResentTooSoon:
      'A code was sent less than a minute ago. Wait a minute before requesting another.',
    rateLimited: 'Too many attempts. Wait a little and try again.',
    emailNotConfigured: 'The instance has no mail server configured.',
    invitationNotFound: 'Invitation not found or expired.',
    publicUrlNotConfigured:
      'The instance has no public address configured. Set DATABASUS_URL to send invitation links by email.',
    adminEmailMissing: 'Your account has no valid email address to send a test email to.',
    invalidRequest: 'The server rejected the request as invalid. Reload the page and try again.',
    notFound: 'The requested item was not found. It may have been deleted.',
    internal: 'An internal server error occurred. Please try again later.',
    unauthenticated: 'Your session has ended. Sign in again.',
    permissionDenied: 'You do not have permission to do this.',
    humanVerificationFailed: 'The human verification failed. Complete the check and try again.',
    emailNotFound: 'No account was found with this email address. Check the address.',
    passwordIncorrect: 'The password is incorrect.',
    passwordNotSet: 'This account has no password.',
    passwordNotSetGoogle: 'This account has no password. Sign in with Google.',
    passwordNotSetGithub: 'This account has no password. Sign in with GitHub.',
    passwordNotSetGoogleGithub: 'This account has no password. Sign in with Google or GitHub.',
    userDeactivated: 'This account is deactivated. Ask an administrator to activate it.',
    registrationClosed:
      'Registration is closed on this instance. Ask an administrator for an invitation.',
    emailTaken: 'This email address is already in use.',
    invalidResetCode: 'The reset code is incorrect or has expired. Request a new one.',
    oauthNotConfigured: 'Sign-in with this provider is not configured on this instance.',
    oauthFailed:
      'The sign-in provider did not confirm your account. Make sure your email address there is verified and try again.',
  },
  status: {
    logicalBackup: {
      inProgress: 'In progress',
      completed: 'Successful',
      failed: 'Failed',
      canceled: 'Canceled',
    },
    physicalBackup: {
      inProgress: 'In progress',
      completed: 'Successful',
      error: 'Error',
      chainBroken: 'Chain broken',
      canceled: 'Canceled',
    },
    restoreVerification: {
      verifiedSuccessful: 'Verified',
      verificationFailed: 'Verification failed',
    },
    restore: {
      inProgress: 'In progress',
      completed: 'Successful',
      failed: 'Failed',
      canceled: 'Canceled',
    },
    verification: {
      pending: 'Pending',
      running: 'Running',
      completed: 'Successful',
      failed: 'Failed',
      canceled: 'Canceled',
    },
    health: {
      available: 'Available',
      unavailable: 'Unavailable',
    },
    agent: {
      neverSeen: 'Never seen',
      online: 'Online',
      stale: 'Stale',
      offline: 'Offline',
    },
  },
  schedules: {
    hours: 'Hours',
    minutes: 'Minutes',
    timePeriod: 'AM or PM',
    types: {
      hourly: 'Hourly',
      daily: 'Daily',
      weekly: 'Weekly',
      monthly: 'Monthly',
      cron: 'Cron',
    },
    weekdays: {
      mon: 'Mon',
      tue: 'Tue',
      wed: 'Wed',
      thu: 'Thu',
      fri: 'Fri',
      sat: 'Sat',
      sun: 'Sun',
    },
    weekday: 'Weekday',
    dayOfMonth: 'Day of month',
    cronExpression: 'Cron expression (UTC)',
    timeOfDay: 'Time of day',
    nextRun: 'Next run {{time}}',
    invalidCron: 'Invalid cron expression',
    cronHelp: {
      format: 'Cron format: minute hour day month weekday (UTC)',
      examples: 'Examples:',
      dailyAt2am: 'Daily at 2:00 AM UTC',
      every6Hours: 'Every 6 hours',
      mondaysAt3am: 'Every Monday at 3:00 AM UTC',
      twiceAMonth: '1st and 15th at 4:30 AM UTC',
    },
  },
  auditLogs: {
    title: 'Audit Logs',
    open: 'Open',
    columns: {
      user: 'User',
      message: 'Message',
      workspace: 'Workspace',
      created: 'Created',
    },
    systemUser: 'System',
    empty: 'No audit logs found.',
    loadingMore: 'Loading more logs...',
    allLoaded: 'All logs loaded',
  },
  settings: {
    title: 'Databasus settings',
    externalRegistrations: {
      title: 'Allow external registrations',
      description:
        'Off by default. When enabled, anyone can create an account from the sign-in screen.',
    },
    memberInvitations: {
      title: 'Allow member invitations',
      description:
        'When enabled, workspace admins who are not instance admins can create invitation links. If not, only instance admins can invite new people.',
    },
    memberWorkspaceCreation: {
      title: 'Members can create workspaces',
      description:
        'When enabled, members (non-admin users) can create new workspaces. If not - only admins can create workspaces.',
    },
    twoFactorAuth: {
      title: 'Require 2FA',
      description:
        'When enabled, every password sign-in, including that of administrators, also has to pass 2FA.',
      method: 'Second factor',
      methods: {
        email: 'Code sent by email',
        authenticatorApp: 'Authenticator app',
      },
      authenticatorAppExamples: 'For example, Google Authenticator, Microsoft Authenticator, etc.',
      mailServerRequired:
        'A code sent by email needs a mail server. <mailServerLink>Configure SMTP</mailServerLink> first.',
    },
    saving: 'Saving...',
    saveChanges: 'Save Changes',
    reset: 'Reset',
    updated: 'Settings updated successfully',
    readMore: 'Read more about settings you can <docsLink>here</docsLink>',
    mailServer: {
      title: 'Mail server',
      configured: 'The mail server is <status>configured</status>.',
      notConfigured: 'The mail server is <status>not configured</status>.',
      description:
        'It sends invitations, password reset codes and sign-in codes. Email notifiers have SMTP settings of their own.',
      docs: 'See <docsLink>the SMTP documentation</docsLink> for how to connect a mail server.',
      sendTestEmail: 'Send test email',
      testEmailSent: 'Test email sent to {{email}}',
      testEmailNotDelivered:
        'The mail server did not accept the test email to <email/>: <failureDetail/>',
    },
    healthcheck: {
      title: 'Health-check',
      openInNewTab: 'Click to open in new tab',
      copied: 'Health-check endpoint copied to clipboard',
      description: "Use this endpoint to monitor your Databasus system's availability",
    },
  },
  databases: {
    types: {
      postgresql: 'PostgreSQL',
      mysql: 'MySQL',
      mariadb: 'MariaDB',
      mongodb: 'MongoDB',
      sqlite: 'SQLite',
      files: 'Files',
    },
    sslModes: {
      disable: 'Disable',
      require: 'Require',
      verifyCa: 'Verify CA',
      verifyFull: 'Verify full',
    },
    physicalBackupTypes: {
      full: 'Full backups only',
      fullIncremental: 'Full + incremental',
      fullIncrementalWalStream: 'Full + incremental + WAL streaming',
    },
    list: {
      addDatabase: 'Add database',
      searchPlaceholder: 'Search database',
      noSearchResults: 'No databases found matching "{{query}}"',
      description: 'Database - is a thing we are backing up',
      backToList: '← Back to databases',
    },
    card: {
      storage: 'Storage: <storageName/>',
      storageWithOthers: 'Storage: <storageName/> and {{count}} more',
      lastBackup: 'Last backup {{relativeTime}}',
      hasBackupError: 'Has backup error',
    },
    tabs: {
      config: 'Config',
      backups: 'Backups',
      verifications: 'Verifications',
      monitoring: 'Monitoring',
    },
    create: {
      title: 'Add database for backup',
      namePlaceholder: 'My favourite DB',
      orSetUpWithAi: 'or set up with AI',
      creating: 'Creating database...',
      finishing: 'Finishing database setup...',
      createdButNotFinished:
        'The database was created, but its setup did not finish. Reason: {{reason}}',
      complete: 'Complete',
      backupType: {
        title: 'Choose backup type',
        logical: {
          title: 'Logical',
          description: 'Recommended for databases under 50 GB. Simpler to set up.',
        },
        physical: {
          title: 'Physical',
          description:
            'For databases over 50 GB. Enables point-in-time recovery and better RPO/RTO, but needs extra setup.',
        },
      },
    },
    config: {
      namePlaceholder: 'Enter name...',
      removing: 'Removing database...',
      lastBackupError: {
        title: 'Last backup error',
        errorLabel: 'The error:',
        clearedByNextBackup: 'The error clears after the next successful backup.',
      },
      sections: {
        database: 'Database settings',
        backupConfig: 'Backup config',
        healthcheck: 'Healthcheck settings',
        restoreVerification: 'Restore verification',
        notifiers: 'Notifiers settings',
      },
      copyConfirmation:
        'Are you sure you want to copy this database? A new database with the same settings will be created.',
      removeConfirmation:
        'Are you sure you want to remove this database? This action cannot be undone.',
      copied: {
        title: 'Database copied successfully!',
        description: '"{{name}}" has been created successfully',
      },
      connectionTestSucceeded: {
        title: 'Connection test successful!',
        description: 'Database connection tested successfully',
      },
    },
    actions: {
      testConnection: 'Test connection',
      replace: 'Replace',
    },
    fields: {
      version: '{{engine}} version',
      databaseName: 'DB name',
      sslMode: 'SSL mode',
      useHttps: 'Use HTTPS',
      cpuCount: 'CPU count',
      backupType: 'Backup type',
      clientCertificate: 'Client certificate',
      clientKey: 'Client key',
      serverCaCertificate: 'Server CA certificate',
      includeSchemas: 'Include schemas',
      includeTables: 'Include tables',
      excludeTables: 'Exclude tables',
      excludeWholeTables: 'Exclude whole tables',
      excludeTableData: 'Exclude table data',
      skipUserMappings: 'Skip user mappings',
      excludeExtensions: 'Exclude extensions',
      restoreOwnership: 'Restore ownership',
      restorePrivileges: 'Restore privileges',
      excludeEvents: 'Exclude events',
      galeraReplication: 'Galera replication',
      useSrvConnection: 'Use SRV connection',
      directConnection: 'Direct connection',
      authDatabase: 'Auth database',
      excludeCollections: 'Exclude collections',
    },
    edit: {
      parseFromClipboard: 'Parse from clipboard',
      clipboardEmpty: 'Clipboard is empty',
      clipboardReadFailed: 'Failed to read clipboard. Please check browser permissions.',
      connectionStringParsed: 'Connection string parsed successfully',
      connectionStringParsedWithoutPassword:
        'Connection string parsed successfully. Please enter the password manually.',
      connectionStringPaste: {
        title: 'Paste the connection string from {{provider}}',
        pasteFromClipboard: 'Paste from clipboard',
        orEnterManually: 'or enter the details manually',
        neonHint: 'In the Neon console, click Connect and copy the snippet.',
      },
      connectionTestFailed: 'The database could not be reached: {{error}}',
      connectionTestPassed: {
        title: 'Connection test passed',
        description: 'You can continue with the next step',
      },
      ipWhitelistHint:
        'If your database uses IP whitelist, make sure Databasus server IP is added to the allowed list.',
      localhostHint:
        'Please <docsLink>read this document</docsLink> to study how to backup local database',
      advancedSettings: 'Advanced settings',
      placeholders: {
        host: 'Enter {{engine}} host',
        port: 'Enter {{engine}} port',
        username: 'Enter {{engine}} username',
        password: 'Enter {{engine}} password',
        databaseName: 'Enter {{engine}} database name',
      },
      cpuCountTooltip:
        'Number of CPU cores to use for backup and restore operations. Higher values may speed up operations but use more resources.',
      includeTablesPlaceholder: 'All tables (default)',
      includeTablesTooltip:
        "Only these tables and views are backed up. Leave empty to back up the whole database. Names must match exactly, letter case included; patterns are not supported. Tables listed in 'Exclude tables' are left out. Procedures, functions and events are still backed up for the whole database. A view restores only if its base tables are listed too. You can paste a list separated by commas or new lines.",
      excludeTablesPlaceholder: 'No tables excluded',
      excludeTablesTooltip:
        'Table names to exclude from the backup. You can paste a list separated by commas or new lines.',
      serverCaCertificateTooltip:
        'Optional. When provided, the server certificate is verified against this CA (verify-ca / verify-full).',
      copyFailed: 'Failed to copy',
      postgresql: {
        supabaseHint:
          'Please <docsLink>read this document</docsLink> to study how to backup Supabase database',
        includeSchemasPlaceholder: 'All schemas (default)',
        excludeTablesTooltip:
          "Tables left out of the backup completely: after a restore they will be missing. Use 'tablename' or 'schema.tablename'. A name without a schema matches only tables on the default search path, usually 'public'; use '*.tablename' to match it in every schema. Glob patterns are supported (e.g. 'logs_*'). You can paste a list separated by commas or new lines.",
        excludeTableDataTooltip:
          "Tables backed up without their rows: after a restore they exist with their structure, indexes and constraints, but empty. Use 'tablename' or 'schema.tablename'. A name without a schema matches only tables on the default search path, usually 'public'; use '*.tablename' to match it in every schema. Glob patterns are supported (e.g. 'logs_*'). A table listed in both fields is excluded entirely. Partitions of a partitioned table need their own names or a pattern such as 'events_*'. If another backed-up table has a foreign key to rows of an emptied table, the restore fails to recreate that foreign key. You can paste a list separated by commas or new lines.",
        excludeTableDataPlaceholder: 'No table data excluded',
        skipUserMappingsTooltip:
          'Skip restoring user mappings (CREATE USER MAPPING statements). Enable this when the backup role cannot read the mapping credentials - otherwise they are dumped without options and break restore for FDWs like oracle_fdw.',
        excludeExtensionsTooltip:
          "Skip restoring extension definitions (CREATE EXTENSION statements). Enable this if you're restoring to a managed PostgreSQL service where extensions are managed by the provider.",
        restoreOwnershipTooltip:
          'Apply ALTER OWNER statements from the dump so restored objects keep their original owner. The connection user must be able to assign these roles - typically a superuser.',
        restorePrivilegesTooltip:
          'Apply GRANT and REVOKE statements from the dump so restored objects keep their original ACLs. The connection user must be able to grant to the referenced roles - typically a superuser.',
        backupTypeTooltips: {
          full: 'Periodic standalone full backups. Each backup is self-contained.',
          fullIncremental:
            'Full backups plus incremental ones that store only the changes since the previous backup. Smaller and faster.',
          fullIncrementalWalStream:
            'Adds continuous WAL streaming on top of full and incremental backups. Only this option enables point-in-time recovery (PITR), but it requires more space and slower in restore.',
        },
      },
      mariadb: {
        skipEvents: 'Skip events',
        skipEventsTooltip:
          'Skip backing up database events. Enable this if the event scheduler is disabled on your MariaDB server.',
        skipGaleraDisable: 'Skip disabling on restore',
        skipGaleraDisableTooltip:
          'By default Databasus runs SET SESSION wsrep_on=OFF during restore to avoid Galera writeset-size errors. That requires the SUPER privilege. Enable this to skip it if your managed provider denies SUPER - large restores may then hit Galera writeset limits.',
      },
      mongodb: {
        srvTooltip:
          'Enable for MongoDB Atlas SRV connections (mongodb+srv://). Port is not required for SRV connections.',
        srvOverTunnelTooltip:
          'Not available over an SSH tunnel - SRV resolves its own host list and bypasses the forwarded port.',
        directConnectionTooltip:
          'Connect directly to a single server, skipping replica set discovery. Useful when the server is behind a load balancer, proxy or tunnel.',
        directConnectionOverTunnelTooltip:
          'Forced on while the SSH tunnel is enabled - a tunnel exposes a single address, so replica set discovery cannot be used.',
        excludeCollectionsPlaceholder: 'No collections excluded',
        excludeCollectionsTooltip:
          'Collection names to exclude from the backup. You can paste a list separated by commas or new lines.',
      },
    },
    show: {
      galeraDisableSkipped: 'Skip disabling on restore',
    },
    sqlite: {
      filePath: 'Database file',
      filePathTooltip:
        'The absolute path of the SQLite database file on the server. The SSH user must be able to read it, and in WAL mode also its -wal and -shm files.',
      hostTooltip:
        'The server that holds the database file. Databasus signs in over SSH and copies the file with its own program, so the server does not need sqlite3. Linux servers on amd64 and arm64 are supported.',
    },
    files: {
      hostTooltip:
        'The server that holds the files. Databasus signs in over SSH and reads them through SFTP, so the server needs no extra program.',
      paths: {
        label: 'Paths',
        tooltip:
          'Absolute paths of the files and folders to back up. A folder is backed up with everything inside it. You can paste several paths, one per line.',
        add: 'Add path',
        remove: 'Remove path {{number}}',
        rowLabel: 'Path {{number}}',
        mustBeAbsolute: 'The path must be absolute and start with /',
      },
      patterns: {
        label: 'Exclude',
        placeholder: 'node_modules, *.log, /srv/app/cache',
        common: {
          nodeModules: 'JavaScript dependencies, installed again by npm',
          git: 'Git repository history',
          log: 'Log files',
          cache: 'Application caches',
          tmp: 'Temporary files',
          pycache: 'Compiled Python files',
        },
        help: {
          open: 'How exclusion patterns work',
          title: 'Exclusion patterns',
          name: 'A name without a slash matches a file or folder with that name anywhere: node_modules, *.log. A * matches any characters, a ? matches one.',
          wholePath: 'A pattern that starts with / matches one whole path: /srv/app/cache.',
          anySegments: 'In a whole path, ** matches any number of folders: /srv/**/cache.',
          caseSensitive:
            'Patterns are case-sensitive. An excluded folder is left out with everything inside it.',
        },
        problems: {
          tooLong: 'The pattern is longer than 1024 bytes',
          controlCharacter: 'The pattern contains a control character',
          reservedCharacter: 'The characters [ and \\ are not supported in patterns',
          relativeWithSlash:
            'A pattern with a slash must start with /. Write {{name}} to match the name anywhere, or a whole path such as {{wholePath}}',
          anySegmentsInName: '** works only in a whole path that starts with /',
          anySegmentsNotWhole: '** must fill a whole path segment, such as /srv/**/cache',
        },
      },
      scan: {
        title: 'File scan',
        running: 'Counting files...',
        stop: 'Stop',
        scanAgain: 'Scan again',
        stopped: 'The scan was stopped, so these numbers are incomplete.',
        failed: 'The scan failed',
        labels: {
          files: 'Files',
          size: 'Size',
          reading: 'Reading',
        },
        result: {
          toBackUp: 'To back up',
          files: 'Files',
          excluded: 'Excluded',
          excludedFiles: 'Excluded files',
          excludedFolders: 'Excluded folders',
          unmatchedPatterns: 'These patterns match nothing. Check them for typos:',
          unreadableTitle: 'Cannot read: {{count}}',
          unreadableHint:
            'A backup will fail on these. Give the SSH user read access, or exclude them.',
          excludeUnreadable: 'Exclude them',
        },
      },
    },
    sshTunnel: {
      authTypes: {
        password: 'Password',
        privateKey: 'Private key',
      },
      title: 'SSH tunnel',
      tooltip:
        'For a database inside a closed network. Databasus connects to the SSH host below, and that host reaches the database using the host and port above.',
      host: 'SSH host',
      hostTooltip:
        'The database host above is resolved by the SSH host, not by Databasus. Use 127.0.0.1 when the database runs on the SSH host itself.',
      port: 'SSH port',
      username: 'SSH username',
      usernamePlaceholder: 'Enter SSH username',
      authType: 'SSH auth',
      credentials: 'SSH credentials',
      password: 'SSH password',
      passwordPlaceholder: 'Enter SSH password',
      privateKey: 'SSH private key',
      keyPassphrase: 'Key passphrase',
      keyPassphrasePlaceholder: 'Only for an encrypted key',
    },
    notifiers: {
      title: 'Notifiers',
      description:
        'Notifier - is a place where notifications will be sent (email, Slack, Telegram, etc.)',
      multipleHint: 'You can select several notifiers, notifications will be sent to all of them.',
      selectPlaceholder: 'Select notifiers',
      createNew: 'Create new notifier',
      addTitle: 'Add notifier',
      notifyTo: 'Notify to',
      empty: 'No notifiers configured',
    },
    slotWalLimit: {
      title: 'Limit the changes the server keeps for Databasus',
      explanation:
        "Databasus reads your database's changes through a replication slot. It works like a queue: PostgreSQL keeps every change on disk as WAL files until Databasus reads it. If Databasus stops for a long time, the queue keeps growing until the disk is full, and the database stops.",
      checking: 'Checking the server...',
      checkFailed:
        'Databasus could not check the server. Fix the cause, then use Check again: {{reason}}',
      limitAlreadySet: 'This server now has a limit. Use Check again.',
      recommendation:
        'We recommend a limit of {{size}}: a quarter of the size of your databases, at least 10 GB. If more piles up, PostgreSQL deletes the oldest files instead of filling the disk. The backup that needed them fails, and the next one starts from a full backup.',
      replicaWarning:
        'This limit applies to every replication slot on this server. A replica that falls more than {{size}} behind loses its connection and has to be rebuilt.',
      replicaAboveLimit:
        'A replica on this server is already more than {{size}} behind, and this limit would cut it off. Check the replica first.',
      or: 'or',
      platformLabel: 'Where does PostgreSQL run?',
      platforms: {
        singleServer: 'Regular PostgreSQL',
        cloudProvider: 'Cloud provider',
      },
      instructions: {
        runManually: 'Run these commands manually as a superuser, then use Check again.',
        setByDatabasus: 'Databasus will run these commands on the server. No restart is needed.',
        runAsSuperuser: 'Run these commands as a superuser, then use Check again.',
        patroni:
          'Run this on any Patroni node, then use Check again. Patroni applies the setting to every node, so it stays after a switchover.',
        cloudNativePg:
          'Add the parameter to your Cluster resource and apply it, then use Check again. CloudNativePG applies it to every instance.',
        cloudProvider:
          "Set <code>max_slot_wal_keep_size</code> to <code>{{value}}</code> in your provider's server parameters, for example in the parameter group on Amazon RDS, then use Check again.",
      },
      stillMissing: 'The server still has no limit.',
      setLimit: 'Set {{size}} limit',
      checkAgain: 'Check again',
      formNotice: 'The server has no limit on the changes it keeps for Databasus.',
      howToSet: 'How to set the limit',
      settingsNotice:
        'Backups keep running, but this server must limit the changes it keeps for Databasus before the database can be changed.',
      viewerHint:
        'Backups keep running. An editor must limit the changes this server keeps for Databasus before the database can be changed.',
    },
    readOnlyUser: {
      dialogTitle: 'Create read-only user',
      readOnly: {
        checking: 'Checking read-only user...',
        title: 'Create a read-only user for Databasus?',
        description:
          'A read-only user is a {{databaseType}} user with limited permissions that can only read data from your database, not modify it. This is recommended for backup operations because:',
        noWriteCredentials:
          '<bold>A read-only user allows to avoid storing credentials with write access at all</bold>. Even in the worst case of hacking, nobody will be able to corrupt your data.',
        create: 'Yes, create read-only user',
        skipTitle: 'Skip read-only user creation?',
        skipQuestion: 'Are you sure you want to skip creating a read-only user?',
      },
      replicationOnly: {
        checking: 'Checking replication-only user...',
        title: 'Create a replication-only user for Databasus?',
        description:
          'A replication-only user is a {{databaseType}} user with limited permissions that can only read data from your database, not modify it. This is recommended for backup operations because:',
        noWriteCredentials:
          '<bold>A replication-only user allows to avoid storing credentials with write access at all</bold>. Even in the worst case of hacking, nobody will be able to corrupt your data.',
        create: 'Yes, create replication-only user',
        skipTitle: 'Skip replication-only user creation?',
        skipQuestion: 'Are you sure you want to skip creating a replication-only user?',
      },
      reasons: {
        preventsModifications: 'it prevents accidental data modifications during backup',
        leastPrivilege: 'it follows the principle of least privilege',
        bestPractice: "it's a security best practice",
      },
      securityNote:
        'Databasus enforce enterprise-grade security (<docsLink>read in details here</docsLink>). However, it is not possible to be covered from all possible risks.',
      noWritePrivileges: 'Current user has <bold>no write privileges</bold>.',
      noWriteRoles: 'Current user has <bold>no write roles</bold>.',
      writePrivileges: 'Current user has the following write privileges:',
      writeRoles: 'Current user has the following write roles:',
      expand: '(expand)',
      collapse: '(collapse)',
      skip: 'Skip',
      skipRisk:
        'Using a user with full permissions for backups is not recommended and may pose security risks. Databasus is highly recommending you to not skip this step.',
      skipAdvice:
        "100% protection is never possible. It's better to be safe in case of 0.01% risk of full hacking. So it is better to follow the secure way with read-only user.",
      acceptRisks: 'Yes, I accept risks',
      continueSecurely: "Let's continue with the secure way",
      forcedWalRotationUnavailable:
        'This source would not grant EXECUTE on pg_switch_wal() to the new user, which continuous WAL streaming needs to keep the recovery point close to the present. Full and incremental backups work normally with these credentials.',
    },
    transfer: {
      title: 'Transfer database to another workspace',
      targetWorkspace: 'Target workspace',
      selectWorkspace: 'Select workspace',
      storage: {
        title: 'Storage',
        transferExisting: 'Transfer with existing storages',
        selectFromTarget: 'Select storage from target workspace',
        blocked:
          'Other databases back up into one of these storages, so the storages cannot move with this database.',
        canTransfer: 'Storage can be transferred',
        selectPlaceholder: 'Select storage',
        createNew: 'Create new storage',
        addTitle: 'Add storage',
        description: 'Storage - is a place where backups will be stored (local disk, S3, etc.)',
      },
      notifiers: {
        title: 'Notifiers (optional)',
        transferWithDatabase: 'Transfer notifiers with database',
        selectFromTarget: 'Select notifiers from target workspace',
        willTransfer: 'Will be transferred:',
        willNotTransfer: 'Will NOT be transferred (used by other databases):',
        usedByDatabases: '{{name}} (used by databases: {{count}})',
        noneTransferred:
          'No notifiers will be transferred. You can select notifiers from the target workspace after transfer.',
        selectPlaceholder: 'Select notifiers (optional)',
      },
      submit: 'Transfer',
      transferred: {
        title: 'Database transferred successfully!',
        description: '"{{name}}" has been transferred to the new workspace',
      },
    },
    connectionString: {
      errors: {
        empty: 'Connection string is empty',
        unrecognizedFormat: 'Unrecognized connection string format',
        hostMissing: 'Host is missing from connection string',
        usernameMissing: 'Username is missing from connection string',
        passwordMissing: 'Password is missing from connection string',
        databaseMissing: 'Database name is missing from connection string',
        parseFailed: 'Failed to parse connection string',
        jdbc: {
          invalidFormat: 'Invalid JDBC connection string format. Expected: {{expectedFormat}}',
          queryParametersMissing:
            'JDBC connection string is missing query parameters (user and password)',
          usernameMissing: 'Username (user parameter) is missing from JDBC connection string',
          passwordMissing: 'Password parameter is missing from JDBC connection string',
          parseFailed: 'Failed to parse JDBC connection string',
        },
        keyValue: {
          hostMissing: 'Host is missing from connection string. Use host=hostname',
          usernameMissing: 'Username is missing from connection string. Use user=username',
          passwordMissing: 'Password is missing from connection string. Use password=yourpassword',
          databaseMissing: 'Database name is missing from connection string. Use database=database',
          parseFailed: 'Failed to parse key-value connection string',
        },
        libpq: {
          databaseMissing: 'Database name is missing from connection string. Use dbname=database',
          parseFailed: 'Failed to parse libpq connection string',
        },
      },
    },
    sqliteConnectionErrors: {
      connectionFailed: {
        step: 'Could not connect to the SSH server',
        hint: 'Check the SSH host and port, and that the server accepts connections from Databasus.',
      },
      badCredentials: {
        step: 'The SSH server refused the sign-in',
        hint: 'Check the SSH username and its password or private key.',
      },
      hostPlatformUnsupported: {
        step: 'The server platform is not supported',
        hint: 'Databasus backs up SQLite only on Linux servers with amd64 or arm64 processors.',
      },
      readerNotStarted: {
        step: 'Databasus could not run its reader on the server',
        hint: "Databasus puts a small program in the SSH user's home directory and runs it from there. Make sure the home directory is writable and not mounted with noexec.",
      },
      fileNotFound: {
        step: 'The database file was not found',
        hint: 'Check the path. It must be absolute and name the database file itself.',
      },
      fileNotReadable: {
        step: 'The SSH user cannot read the database file',
        hint: 'Give the SSH user read access to the file, or sign in as the user of the application that owns it.',
      },
      walShmNotAccessible: {
        step: 'The SSH user cannot read the -wal or -shm file',
        hint: 'The database is in WAL mode, so reading it also needs read access to its -wal and -shm files. Sign in as the user of the application, or set the setgid bit on the database directory so these files get its group.',
      },
      notSqliteDatabase: {
        step: 'The file is not a SQLite database',
        hint: 'Check that the path names a SQLite 3 database file, not a backup, a journal or another file.',
      },
    },
    filesConnectionErrors: {
      connectionFailed: {
        step: 'Could not connect to the SSH server',
        hint: 'Check the SSH host and port, and that the server accepts connections from Databasus.',
      },
      badCredentials: {
        step: 'The SSH server refused the sign-in',
        hint: 'Check the SSH username and its password or private key.',
      },
      sftpUnavailable: {
        step: 'The server does not offer SFTP',
        hint: 'Enable the SFTP subsystem of the SSH server, for example the Subsystem sftp line in sshd_config.',
      },
      fileNotFound: {
        step: 'A path was not found',
        hint: 'Check that every path is absolute and exists on the server.',
      },
      fileNotReadable: {
        step: 'The SSH user cannot read a path',
        hint: 'Give the SSH user read access to the path, or sign in as a user who has it.',
      },
    },
    logicalConnectionErrors: {
      documentdbCollections: {
        title: 'Use MongoDB for this database',
        summary:
          'This database uses DocumentDB, which keeps MongoDB collections inside PostgreSQL. A PostgreSQL backup cannot restore these collections, so add the database to Databasus as MongoDB, using the address of its MongoDB-compatible gateway.',
      },
    },
    physicalConnectionErrors: {
      grantAsSuperuserNote: 'Grant it with the command below (run as a superuser).',
      applyAndRestartNote: 'Apply the change below, then restart PostgreSQL.',
      pgHbaNoEntry: {
        title: 'Replication is not allowed from this host',
        summary:
          'PostgreSQL has no pg_hba.conf entry that permits a replication connection from Databasus. Physical backups stream via replication, which needs a "host replication" rule - an ordinary "host all" rule does not cover it.',
        addLineNote:
          'Add the line below to pg_hba.conf. The first "all" matches any user and the second any host - narrow the user to the specific replication role and/or the host to a CIDR range if you want to restrict it.',
        reloadNote: 'After updating pg_hba.conf, <bold>reload PG</bold>.',
        managedNote:
          'On managed PostgreSQL (RDS / Azure / GCP) you cannot edit pg_hba.conf - enable external or replication access in the provider console instead.',
      },
      badCredentials: {
        title: 'Wrong username or password',
        summary:
          'PostgreSQL rejected the credentials. Double-check the username and password for this database.',
      },
      noReplicationPrivilege: {
        title: 'User cannot run replication',
        summary:
          'The user connected but lacks the REPLICATION privilege that physical backups require.',
        managedNote:
          'On AWS RDS use GRANT rds_replication TO {{username}}; on Azure / GCP enable replication for the role in the provider console.',
      },
      noWalSwitchPrivilege: {
        title: 'User cannot force a WAL segment switch',
        summary:
          'Continuous WAL streaming only uploads a segment once the source closes it, so on a rarely-written database the newest WAL stays on the source until the 16 MB segment fills. Forcing a switch on a timer is what keeps the recovery point between backups close to the present, and it needs EXECUTE on pg_switch_wal(). Full and incremental backups do not need it: they restore to the point each backup finished and replay no archived WAL.',
        switchBackupTypeNote:
          'Or switch the backup type to <bold>Full + incremental</bold>, which does not replay archived WAL.',
        managedNote:
          'On managed PostgreSQL (RDS / Azure / GCP) the function belongs to the platform superuser and a customer role cannot be granted EXECUTE on it, so continuous WAL streaming is unavailable there - use full + incremental backups instead.',
      },
      walLevelInvalid: {
        title: 'wal_level is too low',
        summary:
          'wal_level must be "replica" or "logical" for physical backups. It is currently set lower.',
        applyNote:
          'Apply the change below, then restart PostgreSQL (wal_level only takes effect after a restart).',
        managedNote: 'On managed PostgreSQL set wal_level in the provider parameter group.',
      },
      noWalSenders: {
        title: 'No WAL sender processes available',
        summary: 'max_wal_senders is 0, so PostgreSQL cannot stream WAL for backups.',
        managedNote: 'On managed PostgreSQL set max_wal_senders in the provider parameter group.',
      },
      noReplicationSlots: {
        title: 'No replication slots available',
        summary: 'max_replication_slots is 0, so PostgreSQL cannot allocate a slot for backups.',
        managedNote:
          'On managed PostgreSQL set max_replication_slots in the provider parameter group.',
      },
      walSummaryDisabled: {
        title: 'WAL summarization is off',
        summary:
          'summarize_wal must be on for incremental backups. It is currently off on this server.',
        applyNote: 'Apply the change below (no restart needed).',
        thenNote: 'and then',
        managedNote: 'On managed PostgreSQL set summarize_wal in the provider parameter group.',
      },
      customTablespaces: {
        title: 'Custom tablespaces are not supported',
        summary:
          'This cluster has tablespaces outside pg_default / pg_global, which physical backups cannot stream. Drop the custom tablespaces, or switch this database to logical backups.',
      },
      physicalReplicationUnsupported: {
        title: 'Neon supports only logical backups',
        summary:
          'Neon accepts no physical replication connections, so this database cannot be backed up physically. Add it again with the Logical backup type.',
      },
      systemIdentifierMismatch: {
        title: 'This is a different cluster',
        summary:
          'The cluster at this address has a different system identifier than the one this backup was set up for. Point Databasus at the original cluster, or create a new database entry.',
      },
      connectionFailed: {
        title: 'Could not connect',
        summary:
          'Databasus could not open a replication connection. Check the host, port, SSL mode and that a firewall is not blocking the connection.',
      },
    },
  },
  restores: {
    list: {
      empty: 'No restores yet',
    },
    targetDatabase: {
      select: 'Select database to restore to',
      description:
        'Enter info of the database we will restore backup to. <underline>The empty database for restore should be created before the restore</underline>. During the restore, all the current data will be cleared',
      notInUseHint:
        'Make sure the database is not used right now (most likely you do not want to restore the data to the same DB where the backup was made)',
      submit: 'Restore to this DB',
    },
    card: {
      startedAt: 'Started at',
      duration: 'Duration',
      errorDetailsTooltip: 'Click to see error details',
      cancelTooltip: 'Cancel restore',
      expectedDurationHint:
        'Expected restoration time usually 3x-5x longer than the backup duration (sometimes less, sometimes more depending on data type)',
      expectedDurationLimit:
        'So it is expected to take up to {{duration}} (usually significantly faster)',
    },
    errorDetails: {
      title: 'Restore error details',
      copied: 'Error message copied to clipboard',
      excludeExtensionsTip:
        '<bold>💡 Tip:</bold> This error typically occurs when restoring to managed PostgreSQL services (like Yandex Cloud, AWS RDS or similar). Try enabling <bold>"Exclude extensions"</bold> in Advanced settings before restoring.',
    },
    cancelConfirmation: {
      warning:
        '<bold>⚠️ Warning:</bold> Cancelling this restore will likely leave your database in a corrupted or incomplete state. You will need to recreate the database before attempting another restore.',
      question: 'Are you sure you want to cancel?',
      confirm: 'Yes, cancel restore',
    },
  },
  healthcheck: {
    attempts: {
      title: 'Healthcheck attempts',
      period: 'Period',
      periods: {
        today: 'Today',
        sevenDays: '7 days',
        thirtyDays: '30 days',
        allTime: 'All time',
      },
      empty: 'No data yet',
    },
    config: {
      enable: 'Enable healthcheck',
      isEnabled: 'Is health check enabled',
      notifyWhenUnavailable: 'Notify when unavailable',
      checkIntervalMinutes: 'Check interval (minutes)',
      attemptsBeforeDown: 'Attempts before down',
      attemptRetentionDays: 'Store attempts (days)',
      tooltips: {
        enable: 'Enable or disable healthcheck monitoring for this database',
        notifyWhenUnavailable: 'Send notifications when database becomes unavailable',
        checkIntervalMinutes: 'How often to check database health (in minutes)',
        attemptsBeforeDown: 'Number of failed attempts before marking database as down',
        attemptRetentionDays: 'How many days to store health check attempt history',
      },
      neonConfirmationDescription:
        'This database runs on Neon. Neon puts its compute to sleep when nobody is connected and does not bill compute while it sleeps. A check every minute keeps the database awake, so its compute is billed around the clock and your Neon bill can grow.',
    },
  },
  workspaces: {
    roles: {
      owner: 'Owner',
      admin: 'Admin',
      member: 'Member',
      viewer: 'Viewer',
    },
    fields: {
      name: 'Workspace name',
      namePlaceholder: 'Enter workspace name',
    },
    create: {
      title: 'Create workspace',
      submit: 'Create workspace',
      defaultName: 'My workspace',
      description:
        'Workspace is a place where you group:<lineBreak/>- your databases;<lineBreak/>- storages (like local drive, S3, etc.)<lineBreak/>- notifiers (like email, Slack, Telegram, etc.);<lineBreak/>- access control (if you have team);',
      nameRequired: 'Please enter a workspace name',
      created: 'Workspace created successfully',
      permissionDenied: {
        title: 'Permission denied',
        description:
          "You don't have permission to create workspaces. Please ask the administrator to create the workspace for you.",
      },
    },
    settings: {
      databasusBackupInUse:
        'The storages of this workspace receive every Databasus backup. Ask the server administrator to turn off Databasus backups to them or to add a storage outside this workspace first.',
      title: 'Workspace settings',
      readOnly: "You don't have permission to modify these settings",
      nameRequired: 'Workspace name is required',
      saving: 'Saving...',
      saveChanges: 'Save Changes',
      reset: 'Reset',
      updated: 'Basic information updated successfully',
    },
    delete: {
      dangerZone: 'Danger Zone',
      title: 'Delete this workspace',
      description:
        'Once you delete a workspace, there is no going back. All data and resources associated with this workspace will be permanently removed.',
      submit: 'Delete workspace',
      deleting: 'Deleting...',
      notFound: 'Workspace not found',
      noPermission: 'You do not have permission to delete this workspace',
      hasDatabases:
        'Cannot delete workspace. Please remove all databases first. Databases found: {{count}}.',
      deleted: 'Workspace deleted successfully',
      confirmation: {
        title: 'Delete Workspace',
        question: 'Are you sure you want to delete the workspace <workspaceName/>?',
        warning:
          '<bold>This action cannot be undone.</bold> All data and associated resources will be permanently removed.',
        submit: 'Delete Workspace',
      },
    },
    members: {
      title: 'Users',
      count: 'Members: {{count}}',
      empty: 'No members found',
      emptyHint: 'Click "Add member" to get started',
      fields: {
        member: 'Member',
        role: 'Role',
        joined: 'Joined',
        actions: 'Actions',
        user: 'User',
        userPlaceholder: 'user@company.com',
      },
      add: {
        button: 'Add',
        mode: 'How to add',
        existingUser: 'Existing user',
        invite: 'Invite',
        title: 'Add member',
        submit: 'Add member',
        emailRequired: 'Email is required',
        hint: 'Add a user who already has an account on this instance.',
        inviteInstead: 'No user found. <inviteLink>Invite by link</inviteLink>',
        added: 'Member added successfully',
      },
      roleChanged: 'Member role updated successfully',
      remove: {
        tooltip: 'Remove member',
        title: 'Remove member',
        question: 'Are you sure you want to remove "{{email}}" from this workspace?',
        removed: 'Member "{{email}}" removed successfully',
      },
      invitations: {
        mark: 'Invitation',
        expires: 'Expires {{time}}',
        revoke: {
          title: 'Revoke invitation',
          question: 'Revoke the invitation for "{{name}}"? Its link will stop working.',
          confirm: 'Revoke',
          tooltip: 'Revoke invitation',
          revoked: 'Invitation revoked',
        },
        dialog: {
          hint: 'Create a one-time link for a person who has no account yet.',
          name: 'Temporary name',
          namePlaceholder: 'John',
          nameRequired: 'Enter a name',
          nameHint: 'Shown in the member list until the person signs up with their own name.',
          sendEmail: 'Send the invitation by email',
          recipient: 'Recipient',
          emailHint: 'The person can sign up with any email address.',
          submit: 'Create link',
        },
        created: {
          title: 'Invitation link',
          shownOnce:
            'Copy the link now: it is shown only once. It works for one sign-up within 3 days.',
          link: 'Invitation link',
          emailSent: 'The invitation was sent to {{email}}.',
          emailFailed: 'The email could not be sent. Send the link yourself.',
          copyFailed: 'Could not copy the link. Select and copy it manually.',
        },
      },
    },
    transferOwnership: {
      button: 'Transfer ownership',
      title: 'Transfer workspace ownership',
      submit: 'Transfer ownership',
      warning:
        '<bold>Warning:</bold> This action cannot be undone. You will lose ownership of this workspace and the new owner will have full control.',
      noEligibleMembers:
        'No members available to transfer ownership to. You need to have at least one other member in the workspace to transfer ownership.',
      newOwner: 'Select new owner',
      newOwnerPlaceholder: 'Select a member to transfer ownership to',
      newOwnerHint: 'The selected member will become the workspace owner',
      memberRequired: 'Please select a member to transfer ownership to',
      memberNotFound: 'Selected member not found',
      transferred: 'Ownership transferred successfully',
    },
    auditLogs: {
      empty: 'No audit logs found for this workspace.',
    },
  },
  users: {
    roles: {
      admin: 'Admin',
      member: 'Member',
    },
    fields: {
      name: 'Name',
      email: 'Email',
      yourName: 'Your name',
      yourEmail: 'Your email',
      confirmPassword: 'Confirm password',
      newPassword: 'New Password',
    },
    validation: {
      emailInvalid: 'Enter a valid email address',
      nameRequired: 'Name is required',
      emailRequired: 'Email is required',
      passwordTooShort: 'Password must be at least {{minLength}} characters long',
      passwordsDoNotMatch: 'Passwords do not match',
    },
    oauth: {
      divider: 'or continue',
      continueWithGithub: 'Continue with GitHub',
      continueWithGoogle: 'Continue with Google',
      invalidConfiguration: 'Invalid OAuth configuration',
    },
    signIn: {
      title: 'Sign in',
      submit: 'Sign in',
      noAccount: "Don't have an account? <signUpLink>Sign up</signUpLink>",
      emailNotFound:
        'No account was found with this email address. Check it or <docsLink>find your account</docsLink>.',
      forgotPassword: 'Forgot password?',
      setPassword: 'Set a password',
      passwordRecoveryHint: 'Use password recovery to set a password.',
      contactAdministratorHint: 'Contact your administrator to restore access.',
    },
    signInCode: {
      title: 'Enter the code',
      description:
        'We sent a six-digit code to {{email}}. It stops working 10 minutes after it was sent.',
      code: 'Sign-in code',
      submit: 'Sign in',
      resend: 'Send another code',
      backToSignIn: 'Back to sign in',
      invalidCode: 'Code must be 6 digits',
      codeResent: 'A new code is on its way. The previous one no longer works.',
    },
    signInAuthenticatorCode: {
      title: 'Enter the app code',
      description: 'Open your authenticator app and enter the six-digit code for Databasus.',
      recoveryDescription: 'Enter one of the recovery codes you saved when you connected the app.',
      submit: 'Sign in',
      backToSignIn: 'Back to sign in',
    },
    signInAuthenticatorSetup: {
      title: 'Connect an authenticator app',
      description:
        'This instance requires an authenticator app for signing in. Connect one now to continue.',
      submit: 'Confirm',
      backToSignIn: 'Back to sign in',
    },
    invitation: {
      title: 'Join the {{workspaceName}} workspace',
      notFound: 'Invitation not found or expired',
      askForNewLink: 'Ask the person who invited you for a new link.',
      toSignIn: 'Go to sign in',
    },
    signUp: {
      title: 'Sign up',
      namePlaceholder: 'John Doe',
      submit: 'Sign up',
      administersInstance: 'This is the first account on this instance, so it will administer it.',
      hasAccount: 'Already have an account? <signInLink>Sign in</signInLink>',
    },
    requestPasswordReset: {
      title: 'Reset password',
      description: "Enter your email address and we'll send you a reset code.",
      submit: 'Send reset code',
      codeSent: 'If the email exists, a reset code has been sent',
      rememberPassword: 'Remember your password? <signInLink>Sign in</signInLink>',
    },
    resetPassword: {
      title: 'Reset Password',
      description: 'Enter the code sent to your email and your new password.',
      code: 'Reset Code',
      confirmPassword: 'Confirm Password',
      submit: 'Reset password',
      invalidCode: 'Code must be 6 digits',
      succeeded: 'Password reset successfully! Redirecting to sign in...',
      noCode: "Didn't receive a code? <requestCodeLink>Request new code</requestCodeLink>",
      backToSignIn: 'Back to sign in',
    },
    profile: {
      title: 'Profile',
      information: 'Profile Information',
      userId: 'User ID',
      namePlaceholder: 'Enter your name',
      emailPlaceholder: 'Enter your email',
      role: 'Role',
      saveChanges: 'Save changes',
      noChanges: 'No changes to save',
      updated: 'Profile updated successfully',
      signOut: 'Sign out',
      apiTokens: {
        askYourAgent: 'Ask your agent',
        orCopy: 'or copy',
        createdAt: 'Created on {{date}}',
        title: 'API tokens',
        description: 'A token lets an AI agent manage Databasus directly on your behalf.',
        create: 'Create token',
        empty: 'You have no tokens yet.',
        createTitle: 'Create API token',
        namePlaceholder: 'Token for my Claude',
        created: 'API token created',
        save: 'This token is shown only once.',
        copy: 'Copy token',
        copied: 'Copied',
        copyFailed: 'Could not copy the token. Copy it manually.',
        unknown: "We couldn't confirm token creation. Check the list before trying again.",
        delete: 'Delete token',
        deleteTitle: 'Delete token "{{name}}"?',
        consequence: 'Requests using this token will fail.',
      },
      devices: {
        title: 'Devices',
        thisDevice: 'This device',
        signedInAt: 'Signed in on {{date}}',
        activeNow: 'Active now',
        activeAgo: 'Active {{relativeTime}}',
        signOutEverywhere: 'Sign out on all devices',
        signOutEverywhereTitle: 'Sign out on all devices?',
        signOutEverywhereDescription:
          'You will need to sign in again on every device, including this one.',
        kind: {
          iphone: 'iPhone',
          ipad: 'iPad',
          android: 'Android',
          windows: 'Windows',
          macos: 'macOS',
          linux: 'Linux',
          other: 'Other device',
        },
      },
      changePassword: {
        title: 'Change Password',
        newPasswordPlaceholder: 'Enter new password',
        confirmPassword: 'Confirm New Password',
        confirmPasswordPlaceholder: 'Confirm new password',
        passwordsDoNotMatch: 'New passwords do not match',
        changing: 'Changing password...',
        submit: 'Change password',
        signInRequired: 'Password changed. Sign in again with your new password.',
      },
      authenticatorApp: {
        title: 'Two-factor authentication (2FA)',
        description:
          'With an app connected, a password sign-in asks for a code from the app instead of an emailed code.',
        notConnected: 'No authenticator app is connected.',
        connectedAt: 'Connected: {{time}}.',
        recoveryCodesLeft: 'Unused recovery codes: {{count}}.',
        connect: 'Connect app',
        replace: 'Replace app',
        regenerate: 'Get new recovery codes',
        disconnect: 'Disconnect app',
        requiredByInstance:
          'This instance requires an authenticator app, so you can replace the app but not disconnect it.',
        currentCode: 'To continue, enter a current code from your app or an unused recovery code.',
        connectTitle: 'Connect an authenticator app',
        replaceTitle: 'Replace the authenticator app',
        replaceDescription:
          'After you confirm, the old app and the old recovery codes stop working.',
        regenerateTitle: 'New recovery codes',
        regenerateDescription: 'The previous recovery codes stop working.',
        disconnectTitle: 'Disconnect the authenticator app',
        disconnectDescription:
          'Password sign-in will no longer ask for an app code, and the recovery codes stop working.',
        confirm: 'Confirm',
        done: 'Done',
        connected: 'Authenticator app connected',
        disconnected: 'Authenticator app disconnected',
      },
    },
    list: {
      title: 'Databasus users',
      loaded: 'Users loaded: {{count}}',
      searchPlaceholder: 'Search by email or name...',
      empty: 'No users found.',
      allLoaded: 'All users loaded ({{count}} total)',
      columns: {
        user: 'User',
        systemRole: 'System role',
        isActive: 'Is active?',
        created: 'Created',
        authenticatorApp: 'Authenticator app',
      },
      authenticatorAppConnected: 'Connected',
      authenticatorAppNotConnected: 'Not connected',
      resetAuthenticatorApp: 'Reset app',
      resetAuthenticatorAppConfirmation:
        'Reset the authenticator app of {{email}}? Their recovery codes stop working. If the instance requires an app, they connect a new one at their next sign-in.',
      authenticatorAppReset: 'Authenticator app reset',
      roleLabel: 'Role:',
      activeLabel: 'Active:',
      viewAuditLogs: 'View audit logs',
      activated: 'User activated successfully',
      deactivated: 'User deactivated successfully',
      roleChanged: 'User role changed successfully',
    },
    auditLogs: {
      title: 'User Audit Logs',
      empty: 'No audit logs found for this user.',
    },
  },
  verification: {
    triggers: {
      afterBackup: 'After backup',
      manual: 'Manual',
      scheduled: 'Scheduled',
    },
    notificationTypes: {
      verificationSuccess: 'Verification success',
      verificationFailed: 'Verification failed',
    },
    config: {
      scheduledVerification: 'Scheduled verification',
      scheduledVerificationTooltip:
        'Periodically restore the latest backup into an ephemeral Postgres container to verify it is restorable. <docsLink>Read here how it works</docsLink>',
      interval: 'Verification interval',
      afterBackup: 'After backup',
      afterBackupHint:
        'Runs automatically after each successful backup. If there are pending in the queue, they are canceled to not cause infinite queue when backups are faster than verifications.',
      afterBackupKinds: 'Backup types',
      afterBackupKindsRequired: 'Choose at least one backup type',
      notifications: 'Notifications',
      noNotifications: 'None',
    },
    runs: {
      title: 'Restore verifications',
      description:
        'Each row is one attempt to restore a backup of this database into a temporary copy',
      noAgentsWarning:
        'No verification agents registered - please add it in Databasus settings tab in "Verification agents" section. <docsLink>Learn more</docsLink>',
      empty: 'No restore checks yet',
      allLoaded: 'All restore checks loaded ({{total}} total)',
      attempt: 'attempt {{attempt}}',
      restoreDuration: 'restore {{duration}}',
      durationTooltip: 'Restore + verify time reported by the agent.',
      walRange: 'WAL range',
      restoredTo: 'Restored to {{time}}',
      databaseCount: 'Databases: {{count}}',
      checksums: {
        verified: 'Data checksums verified',
        disabledOnSource: 'Data checksums are off on the source and were not checked',
      },
      fields: {
        createdAt: 'Created at',
        trigger: 'Trigger',
        duration: 'Duration',
        restoredCluster: 'Restored cluster',
        actions: 'Actions',
      },
      actions: {
        cancel: 'Cancel verification',
        viewDetails: 'View details',
      },
      details: {
        title: 'Restore check details',
        cancellationReason: 'Cancellation reason',
        diagnostic: {
          title: 'Error details',
          truncated: 'The middle of this output was omitted to fit the 64 KB limit.',
          unavailable: 'No detailed diagnostic was recorded for this verification.',
          copied: 'Diagnostic copied',
          copyFailed: 'Could not copy the diagnostic. Select and copy the text manually.',
        },
        failure: 'Failure',
        sections: {
          status: 'Status',
          timeline: 'Timeline',
          results: 'Results & diagnostics',
        },
        fields: {
          attempt: 'Attempt',
          startedAt: 'Started at',
          finishedAt: 'Finished at',
          restoreDuration: 'Restore duration',
          verifyDuration: 'Verify duration',
          restoredDbSize: 'Restored DB size',
          schemas: 'Schemas',
          tables: 'Tables',
          pgRestoreExitCode: 'pg_restore exit code',
          restoredToAt: 'Restored to',
          databases: 'Databases',
          checksums: 'Data checksums',
        },
        tableStats: {
          title: 'Per-table row counts',
          empty: 'No per-table stats reported.',
          schema: 'Schema',
          table: 'Table',
          rows: 'Rows',
        },
      },
    },
    agents: {
      title: 'Verification agents',
      description:
        'Agents that run restore verifications to confirm a backup is restorable (<docsLink>read more</docsLink>)',
      empty: 'No agents registered yet.',
      columns: {
        capacity: 'Capacity',
        created: 'Created',
      },
      capacity: {
        cpu: '{{count}} CPU',
        ram: '{{size}} RAM',
        disk: '{{count}} GB disk',
        jobs: 'jobs: {{count}}',
        notReported: 'not yet reported',
      },
      actions: {
        viewInstallCommands: 'View install commands',
        rotateToken: 'Rotate token',
      },
      deleteConfirmation: 'Delete this agent?',
      deleted: 'Agent "{{name}}" deleted',
      copyFailed: 'Failed to copy',
      agentId: 'Agent ID:',
      create: {
        title: 'Create verification agent',
        tokenNotice: 'A token will be generated and shown exactly once on the next screen.',
        namePlaceholder: 'Agent name',
        nameRequired: 'Name is required',
      },
      rotate: {
        title: 'Rotate token',
        description:
          'Rotating the token for <agentName/> invalidates the existing token immediately. Any worker still using the old token will be rejected on its next heartbeat.',
      },
      token: {
        title: 'Agent token',
        tokenFor: 'Token for <agentName/>:',
        shownOnce: "Shown once. Store it securely - you won't be able to retrieve it again.",
        confirmSaved: "I've saved the token",
      },
      install: {
        title: 'Install commands',
        description:
          'Install commands for <agentName/>. Replace <tokenPlaceholder/> with the token you saved when you created or last rotated this agent.',
        architecture: 'Architecture',
        stepInstall: 'Step 1 - Install',
        stepLaunch: 'Step 2 - Launch',
        capacityDefaults:
          'The capacity values below are starting defaults - tune <code>--max-cpu</code>, <code>--max-ram-mb</code>, <code>--max-disk-gb</code> and <code>--max-concurrent-jobs</code> to the machine running the agent.',
        afterInstallation: 'After installation',
        runsInBackground: 'The agent runs in the background after <code>start</code>',
        checkStatus: 'Check status: <code>./verification-agent status</code>',
        viewLogs: 'View logs: <code>databasus-verification.log</code> in the working directory',
        stop: 'Stop the agent: <code>./verification-agent stop</code>',
      },
    },
  },
  notifiers: {
    advancedSettings: 'Advanced settings',
    types: {
      email: 'Email',
      telegram: 'Telegram',
      webhook: 'Webhook',
      slack: 'Slack',
      discord: 'Discord',
      teams: 'Teams',
      mattermost: 'Mattermost',
    },
    notificationTypes: {
      all: 'All',
      backupSuccess: 'Backup success',
      backupFailed: 'Backup failed',
      healthcheckSuccess: 'Healthcheck success',
      healthcheckFailed: 'Healthcheck failed',
      verificationSuccess: 'Verification success',
      verificationFailed: 'Verification failed',
    },
    mattermostDeliveryModes: {
      webhook: 'Incoming webhook',
      bot: 'Bot account',
    },
    list: {
      addNotifier: 'Add notifier',
      searchPlaceholder: 'Search notifier',
      noSearchResults: 'No notifiers found matching "{{query}}"',
      description:
        'Notifier - is a place where notifications will be sent (email, Slack, Telegram, etc.)',
      backToList: '← Back to notifiers',
    },
    card: {
      notifyTo: {
        email: 'Notify to Email',
        telegram: 'Notify to Telegram',
        webhook: 'Notify to Webhook',
        slack: 'Notify to Slack',
        discord: 'Notify to Discord',
        teams: 'Notify to Teams',
        mattermost: 'Notify to Mattermost',
      },
      hasSendError: 'Has send error',
    },
    create: {
      namePlaceholder: 'Chat with me',
    },
    config: {
      namePlaceholder: 'Enter name...',
      settingsTitle: 'Notifier settings',
      sendError: {
        title: 'Send error',
        errorLabel: 'The error:',
        clearHint: 'To clean this error (choose any):',
        clearBySendingTest:
          '- send test notification via button below (even if you updated settings);',
        clearByNextNotification: '- wait until the next notification is sent without errors;',
      },
      removeConfirmation:
        'Are you sure you want to remove this notifier? This action cannot be undone.',
    },
    secretKeptPlaceholder: 'Saved - leave empty to keep',
    testNotification: {
      send: 'Send test notification',
      notDelivered: 'The test message was not delivered: {{error}}',
      sent: {
        title: 'Test notification sent!',
        description: 'Test notification sent successfully',
      },
    },
    transfer: {
      title: 'Transfer notifier to another workspace',
      blockedByDatabases:
        'This notifier is used by some databases. Please transfer or remove related databases first.',
      description: 'Select a workspace to transfer this notifier to.',
      targetWorkspace: 'Target workspace',
      selectWorkspace: 'Select workspace',
      submit: 'Transfer',
    },
    fields: {
      botToken: 'Bot token',
      targetChatId: 'Target chat ID',
      webhookUrl: 'Webhook URL',
      channelId: 'Channel ID',
      skipTlsVerify: 'Skip TLS verify',
      skipTls: 'Skip TLS',
    },
    email: {
      validation: {
        targetEmail: 'Enter a valid email address',
        smtpHost: 'Enter an SMTP host',
        smtpPort: 'Enter a port from 1 to 65535',
      },
      targetEmail: 'Target email',
      targetEmailTooltip: 'The email where you want to receive the message',
      smtpHost: 'SMTP host',
      smtpPort: 'SMTP port',
      smtpUser: 'SMTP user',
      smtpPassword: 'SMTP password',
      smtpPasswordPlaceholder: 'password',
      from: 'From',
      fromTooltip:
        'Optional. Sender address, with or without a name: Acme Backups <noreply@example.com>. If empty, the SMTP user is used when it is an email address, otherwise noreply@ and the SMTP host',
      fromAuto: '(auto)',
      skipTlsTooltip:
        'Skip TLS certificate verification. Enable this if your SMTP server uses a self-signed certificate. Warning: this reduces security.',
      security: 'Connection security',
      securityTooltip:
        'TLS encrypts the connection from the start and is usual on port 465. STARTTLS upgrades the connection and fails if the server does not offer it. None sends the password and messages unencrypted - use it only for a trusted relay without STARTTLS.',
      securityModes: {
        tls: 'TLS',
        starttls: 'STARTTLS',
        none: 'None (unencrypted)',
      },
      heloName: 'Greeting name',
      heloNamePlaceholder: 'Automatic',
      heloNameTooltip:
        'The name Databasus introduces itself with to the mail server (EHLO). If empty, the host from DATABASUS_URL is used, or the machine host name.',
    },
    telegram: {
      botTokenHelpLink: 'How to get Telegram bot API token?',
      targetChatIdTooltip:
        'The chat where you want to receive the message (it can be your private chat or a group)',
      chatIdHelp: {
        toggle: 'How to get Telegram chat ID?',
        privateChat:
          'To get your chat ID, message <botLink>@getmyid_bot</botLink> in Telegram. <underline>Make sure you started chat with the bot</underline>',
        group:
          'If you want to get chat ID of a group, add your bot with <botLink>@getmyid_bot</botLink> to the group and write /start (you will see chat ID)',
      },
      botApiUrl: 'Bot API URL',
      botApiUrlTooltip:
        'Optional. A self-hosted Telegram Bot API server or a reverse proxy in front of the Telegram API. If empty, the official Telegram API is used. This server receives the bot token. A bot has to log out of the official API before it works with a self-hosted server',
      useProxy: 'Use proxy',
      useProxyTooltip: 'Use a proxy for Telegram API requests',
      proxy: 'Proxy',
      proxyUrl: 'Proxy URL',
      proxyUrlTooltip: 'Supports http, https, socks5, socks5h. May include username and password',
      sendToGroupTopic: 'Send to group topic',
      sendToGroupTopicTooltip: 'Enable this to send messages to a specific thread in a group chat',
      threadId: 'Thread ID',
      threadIdTooltip: 'The ID of the thread where messages should be sent',
      topicId: 'Topic ID',
      threadIdHelp: {
        steps:
          'To get the thread ID, go to the thread in your Telegram group, tap on the thread name at the top, then tap “Thread Info”. Copy the thread link and take the last number from the URL.',
        example:
          '<bold>Example:</bold> If the thread link is <code>https://t.me/c/2831948048/3</code>, the thread ID is <code>3</code>',
        note: '<bold>Note:</bold> Thread functionality only works in group chats, not in private chats.',
      },
    },
    webhook: {
      method: 'Method',
      sendOn: 'Send on',
      sendOnPlaceholder: 'Select notification types',
      customHeaders: 'Custom headers',
      customHeadersTooltip:
        'Add custom HTTP headers to the webhook request (e.g., Authorization, X-API-Key)',
      savedHeadersHidden: '*Saved header values are hidden. Leave a value empty to keep it',
      headers: 'Headers',
      headerNamePlaceholder: 'Header name',
      headerNameInvalid:
        "Use only Latin letters, digits and the characters !#$%&'*+-.^_`|~. Spaces are not allowed.",
      headerValuePlaceholder: 'Header value',
      addHeader: 'Add header',
      hiddenHeaderValue: '(hidden)',
      bodyTemplate: {
        title: 'Body template',
        headingVariable: '<variable/> - notification title',
        messageVariable: '<variable/> - notification message',
        invalidJsonFormat: 'Invalid JSON format',
        invalidJson: 'Invalid JSON',
      },
      exampleRequest: {
        title: 'Example request',
        headers: 'Headers:',
      },
    },
    slack: {
      howToConnect: 'How to connect Slack (how to get bot token and chat ID)?',
      testFailedHint:
        'Make sure channel is public or bot is added to the private channel (via @invite) or group. For direct messages use User ID from Slack profile.',
    },
    discord: {
      channelWebhookUrl: 'Channel webhook URL',
      howTo: {
        title: 'How to get Discord webhook URL:',
        createChannel: '1. Create or select a Discord channel',
        openChannelSettings: '2. Go to channel settings (gear icon)',
        openIntegrations: '3. Navigate to Integrations',
        createWebhook: '4. Create a new webhook',
        copyWebhookUrl: '5. Copy the webhook URL',
        privacyNote: 'Note: make sure make channel private if needed',
      },
    },
    teams: {
      howToConnect: 'How to connect Microsoft Teams?',
      powerAutomateUrl: 'Power Automate URL',
      powerAutomateUrlLabel: 'Power Automate URL:',
      powerAutomateUrlTooltip:
        'HTTP endpoint from your Power Automate flow (When an HTTP request is received)',
    },
    mattermost: {
      howToConnect: 'How to connect Mattermost?',
      connectVia: 'Connect via',
      incomingWebhookUrl: 'Incoming webhook URL',
      serverUrl: 'Server URL',
      channelIdTooltip:
        '26-character channel ID, not the channel name. Open the channel, click its name and choose View Info.',
      channel: 'Channel',
      showOptionalSettings: 'Show optional settings',
      hideOptionalSettings: 'Hide optional settings',
      channelOverride: 'Channel override',
      channelOverrideTooltip:
        'Post to this channel instead of the one the webhook was created for. Mattermost ignores it when the webhook is locked to a channel.',
      postAsUsername: 'Post as username',
      postAsUsernameTooltip:
        'Requires Enable integrations to override usernames in the Mattermost system console, otherwise it is ignored.',
      postAsIconUrl: 'Post as icon URL',
      postAsIconUrlTooltip:
        'Requires Enable integrations to override profile picture icons in the Mattermost system console, otherwise it is ignored.',
      skipTlsTooltip:
        'Skip TLS certificate verification. Enable this if your Mattermost server uses a self-signed certificate. Warning: this reduces security.',
      webhookHowTo: {
        title: 'How to get an incoming webhook URL:',
        openIncomingWebhooks: '1. Main menu - Integrations - Incoming Webhooks',
        addWebhook: '2. Add Incoming Webhook, pick the channel',
        copyUrl: '3. Copy the generated URL',
      },
      botHowTo: {
        title: 'How to get a bot token:',
        addBotAccount: '1. Integrations - Bot Accounts - Add Bot Account',
        copyToken: '2. Copy the token shown once after creation',
        addBotToChannel: '3. Add the bot to the team and to the channel',
      },
    },
  },
  backups: {
    cleanup: {
      pending: 'Deleting old files. Files remaining: {{count}}.',
      retrying: 'Deletion will be retried for files: {{count}}.',
      retryStatus: 'Retry status',
    },
    storageSwitch: {
      warning:
        'Switching storage immediately removes the old backup history and activates the new storage. Old files are deleted in the background. Unreachable storage delays cleanup. Explicitly deleting the old storage stops automatic cleanup; any remaining files must be removed manually. New physical backups start with a FULL.',
    },
    storageRemoval: {
      backupsDeleted:
        'Copies of backups in the removed storages will be deleted. Sync has not finished, so backups stored only in these storages will be deleted completely. Backups to delete: {{count}}.',
      copiesDeleted:
        'Copies of backups in the removed storages will be deleted. Every backup stays in the remaining storages.',
      physicalLosses:
        'Copies of backups and WAL in the removed storages will be deleted. Sync has not finished, so whatever is stored only in these storages will be deleted completely.',
      fullBackupsDeleted: 'Full backups to delete: {{count}}.',
      incrementalBackupsDeleted: 'Incremental backups to delete: {{count}}.',
      walSegmentsDeleted: 'WAL segments to delete: {{count}}.',
      lostWalPeriods: 'Periods of lost WAL, newest first:',
      walPeriod: '{{from}} - {{to}}',
      confirm: 'Remove storages and save',
    },
    encryption: {
      none: 'None',
      encrypted: 'Enabled',
    },
    encryptionOptions: {
      none: 'None',
      encrypted: 'Encrypt backup files',
    },
    list: {
      copies: {
        stored: 'Stored in {{storage}}',
        pending: 'Waiting to be copied to {{storage}}',
        failing: 'Copying to {{storage}} fails and is retried',
      },
      totalUsage: 'Total usage: {{size}}',
      title: 'Backups',
      scheduledBackupsDisabled:
        'Scheduled backups are disabled (you can enable it back in the backup configuration)',
      empty: 'No backups yet',
      allLoaded: 'All backups loaded ({{count}} total)',
      clickToSeeErrorDetails: 'Click to see error details',
      errorDetailsTitle: 'Backup error details',
      restoreTitle: 'Restore from backup',
      columns: {
        createdAt: 'Created at',
        created: 'Created',
        size: 'Size',
        duration: 'Duration',
        actions: 'Actions',
      },
      actions: {
        cancelBackup: 'Cancel backup',
        deleteBackup: 'Delete backup',
      },
    },
    filters: {
      toggle: 'Filters',
      allTypes: 'All types',
      allStatuses: 'All statuses',
      before: 'Before',
    },
    config: {
      backupsEnabled: 'Backups enabled',
      storage: 'Storage',
      createNewStorage: 'Create new storage',
      addStorageTitle: 'Add storage',
      storageList: 'Storages',
      addStorage: 'Add storage',
      primaryStorage: 'Primary',
      moveStorageUp: 'Move {{storage}} up',
      moveStorageDown: 'Move {{storage}} down',
      removeStorage: 'Remove {{storage}}',
      unknownStorage: 'Unknown storage',
      noStorages: 'No storage',
      syncSummary: 'Copied {{stored}} of {{total}}',
      syncFailing: 'Copies failing: {{count}}',
      retrySyncStatus: 'Retry status',
      storageDescription:
        'Storage - is a place where backups will be stored (local disk, S3, etc.)',
      encryption: 'Encryption',
      notifications: 'Notifications',
      noNotifications: 'None',
      gfs: {
        hourly: 'Hourly: {{count}}',
        daily: 'Daily: {{count}}',
        weekly: 'Weekly: {{count}}',
        monthly: 'Monthly: {{count}}',
        yearly: 'Yearly: {{count}}',
        notConfigured: 'Not configured',
      },
    },
    logical: {
      retentionPeriods: {
        day: '1 day',
        week: '1 week',
        month: '1 month',
        threeMonths: '3 months',
        sixMonths: '6 months',
        year: '1 year',
        twoYears: '2 years',
        threeYears: '3 years',
        fourYears: '4 years',
        fiveYears: '5 years',
        forever: 'Forever',
      },
      retentionPolicyTypes: {
        gfs: 'GFS (calendar retention)',
        timePeriod: 'Time period (last N days)',
        count: 'Count (N last backups)',
      },
      notificationTypes: {
        backupSuccess: 'Backup success',
        backupFailed: 'Backup failed',
      },
      list: {
        backupNow: 'Backup now',
        makeBackupNow: 'Make backup right now',
        encrypted: 'Encrypted',
        sizeTooltip:
          'Top: the compressed backup file size we actually store in the storage (local, S3, etc.). Bottom (grayed): the original uncompressed database size at backup time. Backups are usually compressed ~5x.',
        databaseSize: '{{size}} (DB size)',
        filesSize: '{{size}} raw',
        filesSizeTooltip:
          'Top: the compressed archive we store in the storage (local, S3, etc.). Bottom (grayed): the size of the files before compression. Media and already compressed files barely shrink.',
        deleteConfirmation: 'Are you sure you want to delete this backup?',
        actions: {
          restore: 'Restore from backup',
          verifyRestore:
            'Verify restore - queue an agent to restore this backup to a temporary database and report row counts',
          download: {
            postgresql:
              'Download backup file. It can be restored manually via pg_restore (from custom format)',
            mysql:
              'Download backup file. It can be restored manually via mysql client (from SQL dump)',
            mariadb:
              'Download backup file. It can be restored manually via mariadb client (from SQL dump)',
            mongodb:
              'Download backup file. It can be restored manually via mongorestore (from archive)',
            sqlite:
              'Download the database file. To restore it, stop the application and put the downloaded file in place of its database file',
            files:
              'Download the .tar.gz archive. Windows 11 and macOS open it with their built-in tools; on Linux, extract it with tar -xzf as root to keep owners and permissions',
            other: 'Download backup file',
          },
        },
        verifyRestore: {
          title: 'Verify restore?',
          description:
            'An agent will restore this backup to a temporary database and report row counts. This may take a while depending on backup size. <docsLink>How it works?</docsLink>',
          queue: 'Queue check',
          queued: 'Restore check queued',
        },
      },
      config: {
        interval: 'Backup interval',
        encryptionTooltip:
          "If backup is encrypted, backup files in your storage (S3, local, etc.) cannot be used directly. You can restore backups through Databasus or download them unencrypted via the 'Download' button.",
        retentionPolicy: 'Retention policy',
        retention: {
          timePeriodTooltip:
            'How long to keep the backups. Backups older than this period are automatically deleted.',
          count: 'Most recent backups',
          countTooltip:
            'Keep only the specified number of most recent backups. Older backups beyond this count are automatically deleted.',
          countValue: 'Most recent backups: {{count}}',
          showGfsHint: 'What is GFS (Grandfather-Father-Son)?',
          hideGfsHint: 'Hide',
          gfsHint: {
            summary: 'GFS keeps recent backups and saves some older ones for longer.',
            selection:
              '<strong>Choose how many backups to keep</strong> by hour, day, week, month and year. Only successful backups count.',
            fileCount:
              '<strong>One backup can count toward several settings</strong>, so the total number of files may vary.',
          },
          gfsTooltip:
            'GFS: recent calendar hours/days and completed weeks/months/years, plus a protected current candidate.',
          gfsFields: {
            hourly: 'Hourly backups',
            daily: 'Daily backups',
            weekly: 'Weekly backups',
            monthly: 'Monthly backups',
            yearly: 'Yearly backups',
          },
        },
        advancedSettings: 'Advanced settings',
        retryIfFailed: 'Retry backup if failed',
        retryIfFailedShort: 'Retry if failed',
        retryIfFailedTooltip:
          'Automatically retry failed backups. Backups can fail due to network failures, storage issues or temporary database unavailability.',
        maxFailedTries: 'Max failed tries count',
        maxFailedTriesTooltip:
          'Maximum number of retry attempts for failed backups. You will receive a notification when all tries have failed.',
      },
    },
    physical: {
      types: {
        full: 'Full',
        incremental: 'Incremental',
        wal: 'WAL',
      },
      retentions: {
        chains: 'Chains',
        fullBackups: 'Full backups',
        chainsAndFullBackups: 'Chains and full backups',
      },
      fullBackupsPolicies: {
        lastN: 'Count',
        gfs: 'GFS',
      },
      notificationTypes: {
        backupSuccess: 'Backup success',
        backupFailed: 'Backup failed',
        chainBroken: 'Chain broken',
        walGap: 'WAL gap',
      },
      list: {
        backUpNow: 'Back up now',
        startRequirement:
          'To start a backup, turn on backups and choose a storage in the backup configuration.',
        fullBackup: 'Full backup',
        incrementalBackup: 'Incremental backup',
        restore: 'Restore',
        restoreFromThisBackup: 'Restore from this backup',
        pointInTimeRestoreTitle: 'Point-in-time restore',
        walRange: {
          from: 'From',
          to: 'To',
          segments: 'Segments',
          gap: 'Gap',
          gapBeforeTooltip:
            'WAL segments are missing between this range and the previous one. Point-in-time restore cannot replay across the gap.',
        },
        deleteFullConfirmation:
          'Deleting this full backup removes its entire chain (all incrementals that depend on it). This cannot be undone. Continue?',
        deleteIncrementalConfirmation:
          'Deleting this incremental backup removes all later incrementals that depend on it. This cannot be undone. Continue?',
        actions: {
          verifyRestore:
            'Verify restore - queue an agent to restore this backup into a temporary cluster and check it',
        },
        verifyRestore: {
          title: 'Verify restore?',
          description:
            'An agent will restore this backup with its chain into a temporary cluster, check the data checksums and that every database opens. This may take a while depending on backup size. <docsLink>How it works?</docsLink>',
          walDescription:
            'An agent will restore the cluster to the last restorable moment of this WAL range in a temporary cluster, check the data checksums and that every database opens. The last transaction of the range is not part of that moment. <docsLink>How it works?</docsLink>',
          queue: 'Queue check',
          queued: 'Restore check queued',
        },
      },
      config: {
        fullBackupCadence: 'Full backup cadence',
        incrementalBackupCadence: 'Incremental backup cadence',
        incrementalMoreFrequent: 'Incremental backups must run more frequently than full backups.',
        encryptionTooltip:
          'If backups are encrypted, the files in your storage cannot be used directly. You can restore them through Databasus or download them unencrypted.',
        retention: 'Retention',
        fullBackupsOnlyRetention:
          'This database keeps full backups only, so retention applies to full backups.',
        retentionOptions: {
          chains: 'Keep last N chains',
          chainsAndFullBackups: 'Keep last N chains and full backups',
        },
        retentionHelp: {
          chain:
            'A chain is one full backup plus the incrementals (and streamed WAL) that depend on it. Restoring needs the full backup and every incremental in its chain.',
          chains:
            'Keeps only the last N chains. When a chain rolls off, its full backup and all its incrementals are deleted - you can restore only within the kept chains.',
          chainsAndFullBackups:
            'Keeps the last N chains for recent point-in-time recovery, and additionally retains older standalone full backups by the policy below (GFS or last N) for long-term restore points after their incrementals are gone.',
        },
        chainsCount: 'Chains',
        chainsCountTooltip:
          'Number of most recent backup chains to keep. A chain is a full backup plus its incrementals.',
        fullBackups: 'Full backups',
        fullBackupsCount: 'Most recent full backups',
        gfsFields: {
          hourly: 'Hourly',
          daily: 'Daily',
          weekly: 'Weekly',
          monthly: 'Monthly',
          yearly: 'Yearly',
        },
        chainsKept: 'Chains kept',
        fullBackupsKept: 'Full backups kept',
        fullBackupsCountValue: 'Most recent: {{count}}',
        gfsHint: {
          summary: 'GFS keeps recent full backups and saves some older ones for longer.',
          selection:
            '<strong>Choose how many backups to keep</strong> by hour, day, week, month and year. Only successful backups count.',
          fileCount:
            '<strong>One backup can count toward several settings</strong>, so the total number of files may vary.',
          scope:
            '<strong>GFS applies only to full backups.</strong> Incremental backups and WAL are managed separately.',
        },
        gfsTooltip:
          'GFS: successful full backups for recent calendar hours/days and completed weeks/months/years, plus a protected current candidate.',
      },
      restore: {
        errorHints: {
          downloadInProgress:
            'You already have a backup download or restore stream running. Wait for it to finish, then try again.',
          noRestorableBackup: 'Run a full backup, wait for it to complete, then try again.',
          targetTimeUnreachable:
            'The requested target time cannot be reached - there is a WAL gap or the time is out of the available range. Pick a different time or restore the latest available point.',
        },
        backupIntro:
          'Restore command for this backup. A full backup needs only its own file; an incremental one also needs its full backup and all earlier incrementals.',
        pointInTimeIntro:
          'Point-in-time restore. Pick a target time, or leave it empty to restore the latest available point.',
        targetTime: 'Target time',
        latestAvailable: 'Latest available',
        preparing: 'Preparing restore command...',
        linkExpiry:
          'The download link is single-use and expires in 15 minutes. If a command fails with a 401, reopen this dialog to mint a fresh one.',
        copied: 'Copied',
        methods: {
          label: 'Restore method',
          script: 'Via script',
          manual: 'Manual',
        },
        environments: {
          host: 'Host PostgreSQL',
        },
        fields: {
          restoreDirectory: 'Restore directory',
          pgBinPath: 'PostgreSQL bin path',
          pgBinPathPlaceholder: '{{path}} (optional)',
          pgImage: 'PostgreSQL image',
        },
        scriptTitles: {
          host: 'Run on your restore host',
          docker: 'Run where Docker is available',
        },
        manualSteps: {
          download: 'Download the bundle',
          extract: 'Extract it',
          verify: 'Verify the transfer',
          reconstruct: 'Reconstruct the data directory',
          checkConfig: "Check the cluster's configuration files",
          wireUpRecovery: 'Decompress WAL and wire up recovery',
          recoveryParameters: 'If recovery stops on parameter settings',
        },
        beforeYouRun: {
          title: 'Before you run',
          host: {
            clientTools:
              'Install the PostgreSQL {{version}} client tools - set the bin path above if they are not on PATH.',
            zstd: 'zstd is required to decompress the backup.',
            zstdWithWal: 'zstd is required to decompress the backup and its WAL.',
            emptyDirectory: 'The restore directory must be empty and not an in-use cluster.',
          },
          docker: {
            image: 'Use a postgres:{{version}} image - the major version must match the source.',
            hostTools:
              'The host needs zstd, tar and curl: the download and all decompression - the base backup - run on the host, and only pg_combinebackup runs in the container, so the postgres image needs no extra tools.',
            hostToolsWithWal:
              'The host needs zstd, tar and curl: the download and all decompression - the base backup and the WAL - run on the host, and only pg_combinebackup runs in the container, so the postgres image needs no extra tools.',
          },
        },
        afterItFinishes: {
          title: 'After it finishes',
          host: {
            clusterLocation: 'The cluster is at <dataDir/>.',
            changeOwner: 'Own it as root: <command/>.',
            start: 'Start it as postgres: <command/>, or point data_directory at it.',
            walReplay:
              'PostgreSQL replays WAL and promotes - watch the log for recovery completion.',
          },
          docker: {
            clusterLocation: '<dataDir/> on the host is the restored cluster.',
            volumeMount:
              'PostgreSQL {{version}} keeps its data directory at <dataDir/>, under the volume <volumeDir/>. Mount the output dir as that volume root - this is what a docker-compose <code>./pgdata:/var/lib/postgresql</code> expects:',
            dataDirectoryMount: "Bind-mount the cluster at the image's data directory <dataDir/>:",
            ownership:
              'Ownership must match the postgres uid inside the image (999 in the official one).',
          },
          missingConfigFiles:
            'A base backup copies only the data directory. If your source PostgreSQL keeps its configuration outside it - the Debian/Ubuntu layout, <configDir/> - then <code>postgresql.conf</code>, <code>pg_hba.conf</code> and <code>pg_ident.conf</code> are not in the backup and the server will not start. Ask the source for their real paths with <code>psql -Atc "SHOW config_file"</code>, copy all three in, then comment out <code>data_directory</code>, <code>hba_file</code>, <code>ident_file</code>, <code>external_pid_file</code> and the <code>ssl</code> / <code>ssl_*</code> lines, create <code>conf.d</code>, and set <code>listen_addresses = \'*\'</code> for a container. If those files are present and you still get the same error, it is the mounted directory that is wrong, not the configuration.',
        },
      },
      monitoring: {
        periods: {
          hour: 'Last hour',
          day: 'Last day',
          week: 'Last week',
        },
        levels: {
          notStreaming: 'Continuous saving of changes is off',
          collectingData: 'Collecting data',
          broken: 'Something is broken',
          needsAttention: 'Something needs attention',
          healthy: 'Everything is in order',
        },
        reasonLevels: {
          broken: 'Broken',
          needsAttention: 'Needs attention',
          info: 'For your information',
        },
        banner: {
          collectingDataDescription: 'Streaming started; the first numbers appear within a minute.',
          notStreamingDescription:
            'Backups are disabled or no storage is selected. <configLink>Open the configuration</configLink> to turn it on.',
          cannotConfirm: 'Cannot confirm the current state',
          cannotConfirmDescription: 'Last known state: {{level}}, {{duration}} ago.',
          measuredAgo: 'Measured {{duration}} ago',
          healthyHeadline: 'All changes are being saved',
          restoreUpTo: 'You can restore the database to any moment up to {{moment}} ({{age}} ago).',
          restoreOnlyUpTo:
            'Until a new full backup finishes, you can restore the database only up to {{moment}} ({{age}} ago).',
          restoreFromUpTo:
            'You can restore the database to any moment from {{from}} up to {{moment}} ({{age}} ago).',
          restoreFromUpToWithoutAge:
            'You can restore the database to any moment from {{from}} up to {{moment}}.',
          restoreUpToWithoutAge: 'You can restore the database to any moment up to {{moment}}.',
          restoreOnlyUpToWithoutAge:
            'Until a new full backup finishes, you can restore the database only up to {{moment}}.',
          restoreNothingPending:
            'Nothing can be restored until the first full backup finishes. It is on its way.',
          restoreNothing: 'Nothing can be restored yet, because no full backup has finished.',
          startFullBackup: 'Start full backup',
          fullBackupRequested: 'Full backup requested.',
          notMeasuredYet: 'Not measured yet',
          refreshFailed:
            'Could not refresh the data. The last received numbers stay on screen, and the next attempt runs in 30 seconds.',
        },
        keepingUp: {
          keepingUp:
            'Databasus saves changes as fast as the database writes them: {{writeRate}} written, {{archiveRate}} saved.',
          fallingBehind:
            'The database writes changes faster than Databasus saves them, by about {{differenceRate}}: {{writeRate}} against {{archiveRate}}.',
          fallingBehindBacklog:
            '{{unsavedAmount}} is not saved yet, and that grows by about {{growthPerHour}} an hour.',
          catchingUp:
            'Databasus is saving a backlog: {{unsavedAmount}} is left, about {{duration}} to go.',
          catchingUpWithoutEstimate: 'Databasus is saving a backlog: {{unsavedAmount}} is left.',
          idle: 'The database writes almost nothing; new changes reach storage within minutes.',
          rebuildConsequence:
            'At this pace Databasus will start a new backup chain from a full backup in about {{duration}}.',
          limitConsequence:
            'At this pace the database will drop changes Databasus has not received yet in about {{duration}}.',
        },
        reasons: {
          systemIdentifierMismatch: {
            title: 'The address leads to another cluster',
            whatHappened:
              'Databasus stopped receiving changes because the address leads to a different PostgreSQL cluster. Existing backups are preserved.',
            whatToDo:
              'Restore routing to the original cluster. Databasus retries automatically and clears this error after verified streaming resumes. A cluster of another supported PostgreSQL major, such as one upgraded with pg_upgrade, is taken over automatically.',
          },
          streamingStopped: {
            title: 'Saving has stopped',
            whatHappened: 'Databasus stopped receiving changes {{duration}} ago.',
            whatToDo: 'Databasus retries by itself. If this lasts, check the Databasus logs.',
          },
          sourceUnreachable: {
            title: 'The database is unreachable',
            whatHappened: 'Databasus has not been able to reach the database for {{duration}}.',
            whatToDo: 'Check that the database server is running and reachable from Databasus.',
          },
          walChainBroken: {
            title: 'Changes were lost between backups',
            whatHappened:
              'Part of the change history never reached storage, so the changes made after it cannot be restored.',
            whatToDo: 'Start a full backup on the Backups tab.',
            whatToDoPending:
              'A new full backup is on its way. You can watch it on the Backups tab.',
          },
          slotMissing: {
            title: 'The database stopped keeping changes',
            whatHappened:
              'The database no longer keeps changes for Databasus: the reservation Databasus made on it is gone.',
            whatToDo:
              'Databasus restores the reservation when streaming restarts, but the changes made in between are lost. Start a full backup on the Backups tab, and check that nobody removes the reservation on the database.',
            whatToDoPending:
              'Databasus restores the reservation when streaming restarts, and a new full backup is on its way. Check that nobody removes the reservation on the database.',
          },
          slotLost: {
            title: 'The database deleted unsaved changes',
            whatHappened: 'The database deleted changes Databasus had not received yet.',
            whatToDo:
              'Databasus starts over with a new full backup by itself. To avoid this next time, make saving faster or let the database keep more changes.',
          },
          archiveNotAdvancing: {
            title: 'Changes do not reach storage',
            whatHappened:
              'No new changes have reached storage for {{duration}} while the database keeps writing.',
            whatToDo: 'Check that the storage is reachable and has free space.',
          },
          archiveSlowerThanSource: {
            title: 'Saving is too slow',
            whatHappened:
              'The database writes faster than Databasus saves; the backlog grew by {{amount}} in 10 minutes.',
            whatToDo:
              'Check the network speed to the storage, or move the storage closer to Databasus.',
          },
          slotKeepsExtraWal: {
            title: 'The database keeps extra changes',
            whatHappened:
              'For {{duration}} the database has kept more of its change log than usual for Databasus, and the amount keeps growing.',
            whatToDo: 'Make sure the database server has free disk space.',
          },
          slotLimitApproaching: {
            title: 'Unsaved changes will soon be deleted',
            whatHappened:
              'At this pace the database will delete changes Databasus has not received yet in about {{duration}}.',
            whatToDo:
              'Make saving faster, or raise <code>max_slot_wal_keep_size</code> on the database.',
          },
          nearSlotRebuild: {
            title: 'Close to starting over',
            whatHappened:
              'Changes not received by Databasus yet reached {{amount}} of the {{limit}} at which Databasus starts over from a full backup.',
            whatToDo: 'Make saving faster, or raise the limit in the backup settings.',
          },
          localQueueFilling: {
            title: 'The Databasus buffer is filling up',
            whatHappened: 'The Databasus buffer holds {{amount}} of {{limit}}.',
            whatToDo:
              'Databasus pauses receiving by itself when the buffer is full. Check the speed of the storage.',
          },
          frequentRestarts: {
            title: 'Receiving restarts often',
            whatHappened: 'Restarts of receiving in the last hour: {{count}}.',
            whatToDo: 'Check the Databasus logs for the cause.',
          },
          forcedRotationRefused: {
            title: 'Quiet periods reach storage late',
            whatHappened:
              'The database refuses to close its change file on time, so changes from quiet periods reach storage later.',
            whatToDo: 'Grant the backup user permission to run <code>pg_switch_wal()</code>.',
          },
        },
        notices: {
          noSlotWalLimit: {
            title: 'No limit on kept changes',
            whatHappened: 'The database keeps changes for Databasus without a limit.',
            whatToDo:
              "A limit protects the database server's disk if Databasus stays down for long. The cost is a new full backup when the limit is hit. Set it with <code>max_slot_wal_keep_size</code>.",
          },
          slotKeepsExtraWalSteadily: {
            title: 'The database keeps extra changes',
            whatHappened: 'The database keeps more of its change log than usual for Databasus.',
            whatToDo:
              'This is normal under heavy load. Nothing to do while the amount does not grow.',
          },
          noFullBackupYet: {
            title: 'No full backup yet',
            whatHappened:
              'The first full backup has not finished, so saved changes cannot be restored yet.',
            whatToDo: 'Wait for it, or start it on the Backups tab.',
          },
        },
        figures: {
          lastSaved: 'Last change saved',
          waitingToBeSaved: 'Waiting to be saved',
          notMeasured: 'Not measured yet',
          averageHint: 'avg. 10 min',
        },
        restoreTimeline: {
          title: 'What you can restore',
          restorable: 'Can be restored',
          lost: 'Cannot be restored',
          notSavedYet: 'Not saved to storage yet',
          lostSentence:
            'You cannot restore the database to moments between {{from}} and {{to}}: these changes never reached storage.',
          moreLost: 'More stretches that cannot be restored: {{count}}.',
          range: '{{from}} – {{to}}',
        },
        technicalDetails: {
          title: 'Technical details',
        },
        path: {
          database: 'Database',
          databasus: 'Databasus',
          storage: 'Storage',
          notReceivedYet: 'Not received by Databasus yet',
          rebuildLimit: 'At {{amount}} Databasus starts a new chain from a full backup',
          allowanceLeft: 'Room before the database drops changes: {{amount}}',
          nothingWaiting: 'Nothing waiting',
          ratesCaption:
            'Speeds are averages over the last 10 minutes; amounts are right now. A database that writes in bursts shows a speed while nothing waits.',
          waitingInBuffer: 'Waiting in the buffer',
          pauseLimit: 'Receiving pauses at {{amount}}',
          receivingPaused: 'Receiving paused',
          nothingSavedYet: 'Nothing saved yet',
          overLimit: 'Over the limit',
          ofLimit: '{{amount}} of {{limit}}',
          notSavedYetAmount: 'Not saved to storage yet: {{amount}}',
          unknownAmount: 'Unknown',
        },
        tooltips: {
          notSavedYet:
            'Changes the database has written that are not in storage yet: those Databasus has not received plus those waiting in its buffer. Technical name: unarchived WAL.',
          notReceivedYet:
            'Changes the database keeps for Databasus because Databasus has not received them yet. Technical name: replication slot lag.',
          rebuildLimit:
            "Past this amount Databasus drops the replication slot and starts a new backup chain, so the database server's disk does not fill up. Technical name: WAL lag threshold.",
          allowanceLeft:
            'How much more the database can write before it deletes changes Databasus has not received. Technical name: safe_wal_size, limited by max_slot_wal_keep_size.',
          waitingInBuffer:
            'Changes Databasus has received but not saved to storage yet. Technical name: local WAL queue.',
          pauseLimit:
            'When the buffer reaches this size, Databasus pauses receiving until it drains. Technical name: back pressure high watermark.',
          lastSaved:
            'When the newest change file reached storage. Technical name: newest archived WAL segment.',
          writeRate:
            'How fast the database writes changes, over the last 10 minutes. Technical name: WAL write rate.',
          saveRate:
            'How fast Databasus saves changes to storage, over the last 10 minutes. Technical name: WAL archive rate.',
        },
        charts: {
          keepingUpTitle: 'Is Databasus keeping up?',
          unsavedTitle: 'How much is not saved yet?',
          unsavedSubtitle: 'Not received by Databasus yet is part of it',
          bufferTitle: 'Databasus buffer',
          databaseWrites: 'Database writes',
          savedToStorage: 'Saved to storage',
          notSavedYet: 'Not saved to storage yet',
          notReceivedYet: 'Not received by Databasus yet',
          waitingInBuffer: 'Waiting in the buffer',
          pauseLimit: 'Receiving pauses here',
          restarts: 'Restarts',
          pauses: 'Pauses',
          notEnoughData:
            'Not enough data for this period yet. A shorter period may already have a chart.',
          dataSince: 'Data since {{time}}',
          noMeasurements: 'No measurements from {{from}} to {{to}}.',
          perSecond: '{{amount}}/s',
        },
        details: {
          slotStatus: 'Slot status (wal_status)',
          allowance: 'Remaining allowance (safe_wal_size)',
          noLimit: 'No limit',
          averageSegmentWrite: 'Average segment write',
          longestSegmentWrite: 'Longest segment write',
          uploadConcurrency: 'Uploads at once',
          walToStoredRatio: 'WAL to stored size ratio',
          walSegmentSize: 'WAL segment size',
          sessionStart: 'Streaming session start',
          streamerState: 'Streamer state',
          sourceState: 'Source state',
          restartsLastHour: 'Restarts in the last hour',
          milliseconds: '{{value}} ms',
          notAvailable: 'Not available',
          streamerStates: {
            running: 'Running',
            notRunning: 'Not running',
            notStarted: 'Not started yet',
          },
          sourceStates: {
            reachable: 'Reachable',
            unreachable: 'Unreachable',
            slotMissing: 'Reachable, replication slot missing',
          },
        },
        storageRestorability: {
          title: 'How far each storage alone can restore',
          upToBehind: 'Up to {{moment}}, {{duration}} behind',
          upTo: 'Up to {{moment}}',
          notRestorable: 'The database cannot be restored from this storage alone yet',
        },
        durations: {
          seconds: '{{seconds}} s',
          minutes: '{{minutes}} min',
          hoursMinutes: '{{hours}} h {{minutes}} min',
          daysHours: '{{days}} d {{hours}} h',
        },
      },
    },
  },
  instanceBackups: {
    title: 'Databasus backups',
    description:
      'Saves Databasus itself: users, settings, database connections and the list of backups. If this server breaks, you can recover Databasus from these backups on another server.',
    retainSeparately:
      'To recover, you need a Databasus backup file and the master key that encrypted it. Keep the key and access to at least one destination storage outside this server.',
    health: {
      notConfigured: 'Not configured',
      initializing: 'Waiting for the first copy',
      healthy: 'Protected',
      partial: 'Partially protected',
      failed: 'Failed',
      overdue: 'Overdue',
      stopped: 'Stopped',
      resuming: 'Resuming',
    },
    status: {
      titles: {
        notConfigured: 'Databasus is not backed up',
        initializing: 'Waiting for the first Databasus backup',
        healthy: 'Databasus is backed up',
        partial: 'Some storages have no fresh Databasus backup',
        failed: 'Databasus backups are failing',
        overdue: 'A Databasus backup is overdue',
        stopped: 'Databasus backups are stopped',
        resuming: 'Databasus backups are resuming',
      },
      lastBackup: 'Last backup <time/>',
      noSuccessfulBackup: 'There is no successful backup yet.',
      storageError: '{{storage}}: {{error}}',
      refreshFailed: 'The status could not be refreshed, so it may be out of date: {{reason}}',
    },
    incidents: {
      failed: 'Databasus backups are failing',
      partial: 'Some Databasus backup destinations have no fresh copy',
      overdue: 'A Databasus backup is overdue',
      stopped: 'Databasus backups are stopped because no storage receives them',
      since: 'Since {{time}}',
      mailFailed: 'The email about this problem could not be sent: {{error}}',
    },
    setup: {
      description: 'Choose a storage to start backing up Databasus.',
      start: 'Set up backups',
    },
    smtp: {
      missingTitle: 'The mail server is not configured',
      missingDescription:
        'Emails about failed and overdue Databasus backups need the system mail server.',
      configure: 'Configure SMTP',
      addressMissing:
        'Your account has no email address that can receive alerts. Add one in your profile.',
    },
    destinations: {
      everyStorage: 'Back up to every storage',
      everyStorageDescription:
        'Including storages that workspace members add later. This is safe: the backup is encrypted with the master key.',
      excludedPicker: 'Except these storages',
      excludedPickerPlaceholder: 'Select storages to leave out',
      picker: 'Destination storages',
      pickerPlaceholder: 'Select storages',
      choice: '{{storage}} ({{workspace}}, {{provider}})',
      none: 'No storage receives Databasus backups, so Databasus is not backed up.',
      unknownStorage: 'Unknown storage',
      storageInWorkspace: '<storage/> <details>(workspace: <workspace/>)</details>',
      lastSuccess: 'Last successful copy: {{time}}',
      remove: 'Remove {{storage}}',
      create: 'Create a storage',
      localWarning:
        'A local storage is on the same server, so it does not protect against losing this server.',
    },
    createDestination: {
      title: 'Create a destination storage',
      workspace: 'Workspace of the new storage',
      newWorkspace: 'Create a new workspace',
      createWorkspace: 'Create workspace',
      continue: 'Continue',
      storageStep:
        'The storage is created in the {{workspace}} workspace and selected as a destination.',
    },
    settings: {
      title: 'Settings',
      storages: 'Storages',
      schedule: 'Backup schedule',
      retentionDays: 'Keep copies, days',
      save: 'Save',
      saved: 'Databasus backup settings saved',
      firstBackupRequested: 'Settings saved. The first Databasus backup has started.',
      stopped: 'Settings saved. Databasus backups are stopped because no storage receives them.',
    },
    history: {
      copies: 'Copies in storages',
      copyWithError: '{{storage}} ({{workspace}}): {{status}} - {{error}}',
      copyUnavailable:
        '{{storage}} ({{workspace}}): the storage was deleted, so the copy is unavailable',
      title: 'Recent backups',
      start: 'Back up now',
      started: 'Databasus backup started',
      startNeedsDestination: 'Select and save a destination before starting a backup.',
      empty: 'There are no Databasus backups yet.',
      copy: '{{storage}} ({{workspace}}): {{status}}',
      showAll: 'Show all',
      downloadBackup: 'Download the backup of {{time}}',
      showMore: 'Show more',
    },
    backupStatuses: {
      inProgress: 'In progress',
      completed: 'Successful',
      partial: 'Partially successful',
      failed: 'Failed',
      interrupted: 'Interrupted',
    },
    copyStatuses: {
      pending: 'waiting',
      uploading: 'uploading',
      retrying: 'retrying',
      stored: 'stored',
      failed: 'failed',
      interrupted: 'interrupted',
      deleted: 'deleted',
    },
  },
  setupChoice: {
    title: 'How would you like to start?',
    continueSetup: 'Continue Databasus setup',
    recover: 'Recover Databasus from backup',
    later: 'You can also recover from a backup later in Databasus settings.',
    fileHint: 'Choose the .dbbackup file from your backup storage.',
    combine: 'How to combine a split backup',
    saveKey:
      'This also replaces your current master key. Save it first if you need to open backups from this installation.',
  },
  instanceRecovery: {
    open: 'Recover from backup',
    form: {
      title: 'Recover from a Databasus backup file',
      description: 'Replaces this installation with the state saved in a Databasus backup.',
      archive: 'Databasus backup file',
      archivePlaceholder: 'Choose or drop a file',
      archiveHint: 'Download it from Recent backups or take it from a storage.',
      archiveClear: 'Remove the file',
      archiveMissing: 'Choose a Databasus backup file.',
      masterKey: 'Master key of the source installation',
      masterKeyDescription:
        'Paste it exactly as it was saved. The key of this installation opens only its own backups.',
      masterKeyMissing: 'Enter the master key.',
      upload: 'Upload and check',
      uploading: 'Uploading the file...',
      preparing: 'Checking and preparing the Databasus backup...',
      ready:
        'Stop the old Databasus server before continuing. Otherwise both servers will run the same backups.',
      snapshot: 'Snapshot of {{time}}, made by Databasus {{version}}.',
      releaseMismatch:
        'This file was made by Databasus {{sourceRelease}}, and this installation runs {{runningRelease}}. Recover it with Databasus {{sourceRelease}}.',
      correctAndRetry:
        'This installation was not changed. Choose another file or correct the key and try again.',
      applying:
        'Databasus is restoring the backup and may be unavailable for a moment. This page does not mean the recovery has finished.',
      signInWithRestored:
        'When the sign-in page appears, sign in with an account and password from the Databasus backup.',
    },
    apply: {
      title: 'Replace this installation',
      description:
        'Current accounts, settings and backup history are replaced by the snapshot. Personal API tokens from the snapshot will work again, including those deleted since then. Your current session ends, and you sign in with an account from the Databasus backup.',
      confirmReplacement: 'I understand that the current state of this installation is replaced',
      submit: 'Replace this installation',
    },
    discardedCleanup:
      'Unfinished file writes and deletions of the old instance were discarded instead of repeated: {{count}}. Their files may need manual cleanup.',
    restoredSignIn:
      'Databasus was recovered from a backup. Sign in with an account and password from that backup.',
    failures: {
      archiveInvalid:
        'The file is not a valid Databasus backup or the master key does not match it.',
      archiveIncomplete: 'The Databasus backup file is incomplete.',
      masterKeyInvalid: 'The master key does not decrypt this Databasus backup file.',
      releaseMismatch: 'The Databasus backup was made by another Databasus release.',
      schemaIncompatible:
        'This backup requires the Databasus build that created it. Use that build or choose another backup.',
      insufficientDiskSpace: 'Free up space on the Databasus server and try again.',
      importFailed:
        'Databasus could not import this backup. Upload it again or choose another backup.',
      expired: 'The recovery expired. Upload the backup again.',
      quiescenceFailed:
        'Databasus could not stop all running tasks. Your installation is unchanged. Wait for the tasks to finish, then upload the backup again.',
      interrupted: 'Recovery was interrupted. Upload the backup again.',
    },
  },
  authenticatorApp: {
    setup: {
      qrCodeAlt: 'QR code to scan with an authenticator app',
      scan: 'Scan the QR code with an authenticator app, such as Google Authenticator, Microsoft Authenticator or 1Password. If this page was reloaded, scan the newest code.',
      secret: 'Or enter this key in the app by hand',
      copySecret: 'Copy key',
      secretCopied: 'Key copied',
      copyFailed: 'The browser did not allow copying. Type the key by hand.',
    },
    code: {
      appCode: 'Code from the app',
      recoveryCode: 'Recovery code',
      useRecoveryCode: 'Use a recovery code instead',
      useAppCode: 'Use a code from the app instead',
      invalidAppCode: 'Code must be 6 digits',
    },
    recoveryCodes: {
      title: 'Save your recovery codes',
      description:
        'Each code replaces an app code once, for example if you lose your phone. They are shown only now, so keep them somewhere safe, such as a password manager.',
      copy: 'Copy codes',
      copied: 'Codes copied',
      copyFailed: 'The browser did not allow copying. Download the codes instead.',
      download: 'Download',
      saved: "I've saved the recovery codes",
    },
  },
  masterKey: {
    title: 'Master key',
    open: 'Download master key',
    description:
      'Databasus encrypts backups with this key. If you lose this server, you will need the key to decrypt your backups (including the backup of Databasus itself)',
    loading: 'Getting the key…',
    copy: 'Copy',
    copied: 'Copied',
    copyFailed: 'The browser did not allow copying. Download the key instead.',
    download: 'Download',
    downloaded: 'Downloaded',
    codeRequired:
      'This instance requires two-factor sign-in, so confirm access to the key with a code sent to your email.',
    codeFailed: 'If the code keeps failing to arrive, copy the key from the server by hand.',
    appCodeRequired:
      'This instance requires two-factor sign-in, so confirm access with a code from your authenticator app or an unused recovery code.',
    proof: {
      sendCode: 'Email me a confirmation code',
      resendCode: 'Send a new code',
      code: 'Confirmation code',
      confirm: 'Continue',
      wrongCode: 'The code is wrong or has expired. Send a new one.',
    },
    host: {
      toggle: 'Copy the key from the server instead',
      location:
        'You can also copy the key file from the server: it is <code>databasus-data/secret.key</code> in the folder where you installed Databasus.',
    },
    onboarding: {
      title: 'Save the master key',
      close: "I've saved it in a safe place",
      closeIn: "I've saved it in a safe place ({{seconds}})",
      stepOf: 'Step {{step}} of {{total}}',
      next: 'Next',
      nextIn: 'Next ({{seconds}})',
      open: 'Open Databasus',
      openIn: 'Open Databasus ({{seconds}})',
      stagesLabel: 'How recovery goes',
      language: {
        title: 'Choose the interface language',
        label: 'Interface languages',
      },
      legend: {
        databaseBackups: 'Database backups',
        databasusBackups: 'Databasus backups',
      },
      scene: {
        storages: 'S3 / FTP / other storages',
        server: 'Server',
        newServer: 'New server',
        masterKey: 'Your master key',
        serverLost: 'Lost',
        serverRestored: 'Restored',
        databaseRunning: 'Running',
        databaseRestored: 'Restored',
        cloudLost: 'Unavailable',
        cloud: 'Cloud #{{number}}',
        regions: { america: 'America', europe: 'Europe' },
        providerExample: 'for example, {{provider}}',
      },
      serverLoss: {
        title: 'Databasus backs itself up, so you can restore it on another server',
        stages: {
          backups: 'Databasus backs up the database and itself to the storages',
          serverLost: 'The Databasus server goes down, the database keeps running',
          newServer: 'You start a new server',
          restore: 'Databasus restores itself from its backup with your master key',
          backupsContinue: 'Database backups continue',
        },
      },
      cloudLoss: {
        title:
          "You can back up to 2 or more storages at once, so you don't depend on one cloud or region",
        stages: {
          backups: 'Databasus backs up to both clouds',
          cloudLost: 'Cloud #{{number}} goes down with its servers',
          newServer: 'You start a new server in cloud #{{number}}',
          databasusRestore: 'Databasus restores itself from its backup with your master key',
          databaseRestore: 'Databasus restores the database',
        },
      },
    },
  },
  instanceBackupNotices: {
    label: 'Databasus backup notice',
    resuming: 'Databasus is resuming its backups. It stays unprotected until a new copy succeeds.',
    setup: 'Databasus does not back itself up',
    setupDescription:
      'Choose a storage for Databasus backups, so you can restore Databasus if you lose this server',
    configure: 'Configure',
    open: 'Open Databasus backups',
    stale: 'The status could not be refreshed.',
  },
  storages: {
    refreshingSettings: 'Refreshing storage settings…',
    multipart: {
      details: 'Technical details',
      initiate:
        'The storage could not start the second upload. Ask your storage administrator to check that the bucket allows multipart uploads.',
      part: 'The storage could not receive part of the second file. Check the connection and permissions to upload parts.',
      complete:
        'The storage could not finish the second upload. Ask your storage administrator to check that the bucket allows multipart uploads.',
      read: 'The second test file could not be verified. Ask your storage administrator to check read access and whether the file changed.',
    },
    lock: {
      label: 'Backup lock',
      days: 'days',
      hint: 'Set days only if the bucket has no default protection period. Leave empty to use bucket rules without checking a minimum.',
      invalid: 'Enter a whole number of days greater than zero.',
      tooLong: 'This period is too long. Enter fewer days.',
      warning:
        'Even administrators cannot delete protected files early. Clearing this setting or cancelling edits leaves existing locks in place.',
      minimum: 'Minimum deletion protection in days: {{days}}',
      rules: 'Deletion protection follows bucket rules',
      failed:
        'Could not verify protection for the requested period (days: {{days}}). Ask your storage administrator to check bucket defaults and permissions.',
      clearing:
        'Clearing the days field stops this check. First verify that bucket rules provide enough protection.',
      requirements: 'S3 requirements',
    },
    usageUnavailable: 'Could not refresh backup usage.',
    cleanup: {
      title: 'Cleanup is still running',
      warning:
        'We are deleting backup files that are no longer needed, usually because a database was deleted or switched to another storage. Cleanup normally finishes quickly. If you delete this storage now, automatic cleanup will stop and you will need to delete any remaining backup files manually.',
      wait: 'Wait',
      deleteAnyway: 'Delete anyway',
    },
    types: {
      local: 'Local storage',
      s3: 'S3',
      nas: 'NAS',
      azureBlob: 'Azure Blob Storage',
      ftp: 'FTP',
      sftp: 'SFTP',
    },
    s3StorageClasses: {
      default: 'Default (Standard)',
      standard: 'Standard',
      standardIa: 'Standard - Infrequent Access',
      onezoneIa: 'One Zone - Infrequent Access',
      intelligentTiering: 'Intelligent Tiering',
      reducedRedundancy: 'Reduced Redundancy',
      glacierIr: 'Glacier Instant Retrieval',
    },
    azureBlobAuthMethods: {
      accountKey: 'Account key',
      connectionString: 'Connection string',
    },
    sftpAuthMethods: {
      both: 'Password and private key',
      password: 'Password',
      privateKey: 'Private key',
    },
    list: {
      searchPlaceholder: 'Search storages...',
      noSearchResults: 'No storages found matching "{{query}}"',
      addStorage: 'Add storage',
      description: 'Storage - is a place where backups will be stored (local disk, S3, etc.)',
      backToList: '← Back to storages',
    },
    card: {
      type: {
        local: 'Type: local storage',
        s3: 'Type: S3',
        nas: 'Type: NAS',
        azureBlob: 'Type: Azure Blob Storage',
        ftp: 'Type: FTP',
        sftp: 'Type: SFTP',
      },
    },
    config: {
      namePlaceholder: 'Enter name...',
      settingsTitle: 'Storage settings',
      removeConfirmation:
        'Are you sure you want to remove this storage? This action cannot be undone.',
      removeBlockedByBackups:
        "A database backs up to this storage or keeps backups in it. Remove the storage from that database's backup settings first.",
      openDatabasusBackups: 'Open Databasus backups',
    },
    actions: {
      testConnection: 'Test connection',
    },
    connectionTestSucceeded: {
      title: 'Connection test successful!',
      description: 'Storage connection tested successfully',
    },
    connectionTestFailed: 'Storage test failed: {{error}}',
    transfer: {
      title: 'Transfer storage to another workspace',
      blockedByDatabases:
        'This storage is used by some databases. Please transfer or remove related databases first.',
      description: 'Select a workspace to transfer this storage to.',
      targetWorkspace: 'Target workspace',
      selectWorkspace: 'Select workspace',
      submit: 'Transfer',
    },
    fields: {
      path: 'Path',
      share: 'Share',
      domain: 'Domain',
      useSsl: 'Use SSL',
      useSslTls: 'Use SSL/TLS',
      skipTls: 'Skip TLS',
      skipTlsVerify: 'Skip TLS verify',
      skipHostKey: 'Skip host key',
      authMethod: 'Auth method',
      privateKey: 'Private key',
      credentials: 'Credentials',
      s3Bucket: 'S3 Bucket',
      region: 'Region',
      accessKey: 'Access key',
      secretKey: 'Secret key',
      endpoint: 'Endpoint',
      folderPrefix: 'Folder prefix',
      subPath: 'Sub-path',
      prefix: 'Prefix',
      blobPrefix: 'Blob prefix',
      virtualHost: 'Virtual host',
      storageClass: 'Storage class',
      connection: 'Connection',
      connectionString: 'Connection string',
      accountName: 'Account name',
      accountKey: 'Account key',
      containerName: 'Container name',
      userToken: 'User Token',
    },
    edit: {
      namePlaceholder: 'My Storage',
      advancedSettings: 'Advanced settings',
      optionalPlaceholder: '{{example}} (optional)',
      usernamePlaceholder: 'username',
      passwordPlaceholder: 'password',
      remotePathTooltip: 'Remote directory path for storing backups (optional)',
      local: {
        sameMachineWarning:
          'Backups stay on the Databasus machine and are lost if it fails. We recommend cloud storage such as S3',
        subPathTooltip:
          "Optional folder inside the data folder for the backups of this storage (e.g. 'nfs/team-a'). Cannot be changed after creation (otherwise backups will be lost).",
        folderHint: 'Backups are stored in <folder/>',
        mountHint:
          'To keep them on another disk, mount that disk at this folder. Otherwise they stay on the Databasus disk.',
      },
      s3: {
        cloudflareR2Guide: 'How to use with Cloudflare R2?',
        neonPaste: {
          title: 'Paste the credentials from {{service}}',
          hint: 'In Neon Console, click Connect, choose Storage and copy the .env block. Generate a credential first, so the block holds the keys.',
          pasteFromClipboard: 'Paste from clipboard',
          orEnterManually: 'or enter the details manually',
          clipboardEmpty: 'Clipboard is empty',
          clipboardReadFailed: 'Failed to read clipboard. Please check browser permissions.',
          parsed: 'Fields filled from the Neon credentials',
          parsedWithoutKeys:
            'Fields filled, but the block holds no keys. Generate a credential in Neon Console and paste the block again.',
          notNeonCredentials: 'The text is not a Neon Object Storage credentials block',
          guide: 'How to use with Neon Object Storage?',
        },
        invalidHost: 'Enter the S3 server address.',
        invalidScheme: 'Start the address with http:// or https://.',
        removeCredentials: 'Remove @ and any username or password before it.',
        removeSuffix: 'Remove ? or # and everything after it.',
        invalidPath:
          'Use one slash between path parts and at most one at the end. Use only English letters, digits and -._~. A path part cannot be just . or ..',
        disableVirtualHosting: 'Turn off “Use virtual-hosted style” in Advanced settings.',
        invalidRegion:
          'Enter an AWS region such as us-east-1, or leave Region blank for automatic detection.',
        endpointTooltip: 'Custom S3-compatible endpoint URL (optional, leave empty for AWS S3)',
        prefixTooltip:
          "Optional prefix for all object keys (e.g., 'backups/' or 'my_team/'). May not work with some S3-compatible storages. Cannot be changed after creation (otherwise backups will be lost).",
        useVirtualHostedStyle: 'Use virtual-hosted style',
        virtualHostTooltip:
          'Use virtual-hosted-style URLs (bucket.s3.region.amazonaws.com) instead of path-style (s3.region.amazonaws.com/bucket). May be required if you see COS errors.',
        skipTls: 'Skip TLS',
        skipTlsVerifyTooltip:
          'Skip TLS certificate verification. Enable this if your S3-compatible storage uses a self-signed certificate. Warning: this reduces security.',
        storageClassTooltip:
          'S3 storage class for uploaded objects. Leave as default for Standard. Some providers offer cheaper classes like One Zone IA. Do not use Glacier/Deep Archive - files must be immediately accessible for restores.',
      },
      nas: {
        shareWithSlashWarning:
          'Share must be a single share name. Use the Path field for subdirectories (e.g. Share: Databasus, Path: DB1)',
        useSslTooltip: 'Enable SSL/TLS encryption for secure connection',
        domainTooltip:
          'Windows domain name (optional, leave empty if not using domain authentication)',
        pathPlaceholder: '{{example}} (optional, no leading slash)',
        pathTooltip: 'Subdirectory path within the share (optional)',
      },
      azureBlob: {
        connectionStringTooltip: 'Azure Storage connection string from Azure Portal',
        endpointTooltip: 'Custom endpoint URL (optional, leave empty for standard Azure)',
        prefixTooltip: "Optional prefix for all blob names (e.g., 'backups/' or 'my_team/')",
      },
      ftp: {
        enableFtps: 'Enable FTPS',
        useSslTooltip: 'Use explicit TLS encryption (FTPS) for secure file transfer',
        skipCertificateVerification: 'Skip certificate verification',
        skipTlsVerifyTooltip:
          'Skip TLS certificate verification. Enable this if your FTP server uses a self-signed certificate. Warning: this reduces security.',
      },
      sftp: {
        savedPassword: 'A password is saved. Leave blank to keep it.',
        savedPrivateKey: 'A private key is saved. Leave blank to keep it.',
        requiredPassword: 'Enter a password for this method.',
        requiredPrivateKey: 'Enter a private key for this method.',
        privateKeyTooltip:
          'Paste your SSH private key (PEM format). Supports RSA, DSA, ECDSA, and Ed25519 keys.',
        skipHostKeyVerification: 'Skip host key verification',
        skipHostKeyTooltip:
          'Skip SSH host key verification. Enable this if you trust the server. Warning: this reduces security.',
      },
    },
  },
};
