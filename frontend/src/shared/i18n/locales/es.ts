import type { en } from '@/shared/i18n/locales/en';

export const es: typeof en = {
  language: {
    nativeName: 'Español',
  },
  common: {
    dateTimeWithRelativeTime: '{{time}} ({{relativeTime}})',
    calendar: {
      monthLevelControl: 'Elegir mes',
      yearLevelControl: 'Elegir año',
      nextMonth: 'Mes siguiente',
      previousMonth: 'Mes anterior',
      nextYear: 'Año siguiente',
      previousYear: 'Año anterior',
      nextDecade: 'Década siguiente',
      previousDecade: 'Década anterior',
      seconds: 'Segundos',
    },
    actions: {
      clear: 'Limpiar',
      togglePasswordVisibility: 'Mostrar u ocultar contraseña',
      back: 'Atrás',
      cancel: 'Cancelar',
      close: 'Cerrar',
      continue: 'Continuar',
      copy: 'Copiar',
      create: 'Crear',
      delete: 'Eliminar',
      edit: 'Editar',
      ok: 'Aceptar',
      remove: 'Eliminar',
      retry: 'Reintentar',
      save: 'Guardar',
      transfer: 'Transferir',
    },
    answers: {
      no: 'No',
      yes: 'Sí',
    },
    fields: {
      host: 'Host',
      name: 'Nombre',
      password: 'Contraseña',
      port: 'Puerto',
      status: 'Estado',
      type: 'Tipo',
      username: 'Usuario',
    },
    states: {
      enabled: 'Activado',
      loading: 'Cargando...',
    },
    messages: {
      copiedToClipboard: 'Copiado al portapapeles',
      addressChangedEnterSecretAgain: 'La dirección cambió. Introduzca este valor de nuevo.',
    },
    // Joins translated words into one list (Chinese uses 、)
    listSeparator: ', ',
    websiteLink: 'Sitio web de Databasus',
    confirmation: {
      title: 'Confirmación',
      actionCountdown: '{{action}} ({{seconds}})',
    },
    command: {
      or: 'o',
      copy: 'Copiar {{name}}',
      prompt: 'Copiar solicitud',
      copied: 'Copiado',
      failed: 'No se pudo copiar. Seleccione el texto y cópielo manualmente.',
    },
  },
  app: {
    update: {
      downloading: 'Descargando',
      install: 'Actualizar ahora',
      unavailable: 'La descarga automática no está disponible.',
      manual: 'Descarga el instalador manualmente.',
      openFailed: 'No se pudo abrir el instalador.',
      reveal: 'Mostrar en la carpeta',
    },
    documentTitle: 'Databasus - copias de seguridad de bases de datos (PostgreSQL, MySQL, MongoDB)',
    languageControl: {
      title: 'Idioma: {{language}}',
    },
    theme: {
      title: 'Tema: {{theme}}',
      light: 'Claro',
      dark: 'Oscuro',
      system: 'Sistema',
    },
    navigation: {
      menu: 'Menú de navegación',
      databases: 'Bases de datos',
      storages: 'Almacenamientos',
      notifiers: 'Canales de notificación',
      workspaceSettings: 'Ajustes',
      profile: 'Perfil',
      databasusSettings: 'Ajustes de Databasus',
      users: 'Usuarios',
      connectAi: 'Conectar IA',
      docs: 'Documentación',
      documentation: 'Documentación',
      community: 'Comunidad',
      discord: 'Discord',
      telegram: 'Telegram',
      newVersionAvailable: 'Nueva versión disponible',
    },
    diskUsage: {
      title: 'Uso del disco',
      hint: 'Para crear copias de seguridad en local y restaurarlas, necesita suficiente espacio en el disco. Para restaurar una copia hace falta tanto espacio libre como el que ocupa la copia.',
      summary: 'En uso: {{used}} de {{total}} GB ({{percent}}%)',
    },
    workspaceSelection: {
      create: 'Crear espacio de trabajo',
      selected: 'Espacio de trabajo actual',
      createNew: '+ Nuevo espacio de trabajo',
    },
    starButton: {
      label: 'Dar estrella en GitHub',
      ariaLabel: 'Dar una estrella a databasus/databasus en GitHub',
    },
    clipboardPaste: {
      title: 'Pegar desde el portapapeles',
      submit: 'Aplicar',
      description:
        'El acceso automático al portapapeles no está disponible. Pegue el contenido a continuación.',
    },
    oauthCallback: {
      failedTitle: 'Error de autenticación',
      notCompleted: 'No se completó el inicio de sesión. Empiece de nuevo.',
      returnToSignIn: 'Volver al inicio de sesión',
      completing: 'Completando la autenticación...',
    },
  },
  errors: {
    storageChanged: 'La configuración cambió. Revísela antes de repetir la prueba.',
    cleanupPending:
      'La limpieza de archivos sigue en curso. Espera a que termine o elimina los almacenamientos afectados de forma individual, aceptando que tendrás que eliminar manualmente los archivos restantes.',
    alreadyMember: 'Este usuario ya es miembro del espacio de trabajo.',
    userNotFound: 'Ninguna cuenta usa esta dirección de correo electrónico.',
    cannotChangeOwnRole: 'No puede cambiar su propio rol en el espacio de trabajo.',
    ownerRequiresTransfer:
      'No se puede cambiar ni quitar al propietario. Primero transfiera la propiedad a otro miembro.',
    workspaceNotEmpty:
      'El espacio de trabajo todavía tiene bases de datos. Elimínelas primero y después elimine el espacio de trabajo.',
    databaseConnectionFailed: 'No se pudo conectar a la base de datos: {{detail}}',
    slotWalLimitMissing:
      'Este servidor no tiene un límite para los cambios que guarda para Databasus. Establece el límite y vuelve a guardar.',
    slotWalLimitNotSettable:
      'Databasus no pudo establecer el límite. Ejecuta estos comandos como superusuario y luego usa Comprobar de nuevo.',
    inUse:
      'Todavía lo usa una base de datos o una copia de seguridad o restauración en curso. Inténtelo de nuevo cuando nada lo use.',
    backupDeletionBlocked:
      'No se pudo eliminar la copia de seguridad. Inténtelo de nuevo. Si el problema continúa, revise la protección contra eliminación y los permisos de almacenamiento.',
    backupNotCompleted: 'Solo se puede verificar una copia de seguridad completada.',
    alreadyRunning: 'Esto ya está en curso. Espere a que termine e inténtelo de nuevo.',
    noExtendableChain: 'Realiza un backup completo antes de iniciar uno incremental.',
    noRestorableBackup: 'No hay ningún backup completado que se pueda restaurar.',
    targetTimeUnreachable:
      'Los backups y el WAL disponibles no permiten restaurar al momento solicitado.',
    notRunning: 'Ya no está en curso, así que no hay nada que cancelar.',
    databasusBackupInUse:
      'Este es el último almacenamiento donde Databasus guarda sus propias copias de seguridad, así que no se puede eliminar. Pida al administrador del servidor que añada otro almacenamiento o que desactive las copias de seguridad de Databasus en este.',
    storageUnavailable: 'El almacenamiento no puede proporcionar este archivo.',
    recoveryIncompatible:
      'Esta versión de Databasus no puede recuperar este archivo de copia de seguridad de Databasus.',
    recoveryNotReady: 'Esta recuperación no admite esa acción en su estado actual.',
    identityProofInvalid: 'El código de confirmación es incorrecto, ha caducado o ya se usó.',
    identityProofUnavailable:
      'No se puede enviar un código de confirmación: no hay un servidor de correo ni una dirección que pueda recibirlo.',
    archiveTooLarge: 'El archivo supera el límite de carga configurado.',
    onboardingStepOutOfOrder:
      'Termine primero el paso anterior de la configuración inicial. Recargue la página para continuar.',
    instanceUnhealthy: 'La instancia presenta problemas.',
    insufficientDiskSpace:
      'El servidor de Databasus no tiene suficiente espacio libre en disco: {{detail}}',
    unknown: 'Algo salió mal. Inténtelo de nuevo.',
    networkUnreachable:
      'No se puede conectar con el servidor de Databasus. Compruebe su conexión e inténtelo de nuevo.',
    requestFailed:
      'El servidor no pudo completar la solicitud (HTTP {{status}}). Inténtelo de nuevo más tarde.',
    signInCodeIncorrect: 'El código no es correcto.',
    pendingSignInNotUsable:
      'Este inicio de sesión ya no puede completarse. Vuelva a iniciar sesión.',
    pendingSignInNotResendable: 'Este paso del inicio de sesión no envía códigos.',
    secondFactorInvalid: 'El código es incorrecto o ya se ha usado.',
    tooManyWrongCodes:
      'Se han introducido demasiados códigos incorrectos para esta cuenta. Podrá volver a intentarlo en menos de una hora.',
    authenticatorAppRequired:
      'Esta instancia exige una aplicación de autenticación, así que no se puede desconectar. Sí puede sustituirla.',
    authenticatorSetupNotUsable:
      'Esta configuración ha caducado o ha recibido demasiados códigos incorrectos. Vuelva a conectar la aplicación desde el principio.',
    signInCodeNotSent:
      'La instancia no ha podido enviar el código de acceso. Inténtelo más tarde o avise a un administrador.',
    tooManySignInCodes:
      'Se han pedido demasiados códigos de acceso para esta cuenta en la última hora. Inténtelo más tarde.',
    signInCodeResentTooSoon:
      'Se envió un código hace menos de un minuto. Espere un minuto antes de pedir otro.',
    rateLimited: 'Demasiados intentos. Espere un poco e inténtelo de nuevo.',
    emailNotConfigured: 'La instancia no tiene un servidor de correo configurado.',
    invitationNotFound: 'Invitación no encontrada o caducada.',
    publicUrlNotConfigured:
      'La instancia no tiene una dirección pública configurada. Define DATABASUS_URL para enviar enlaces de invitación por correo.',
    adminEmailMissing:
      'Su cuenta no tiene una dirección de correo válida a la que enviar un correo de prueba.',
    invalidRequest:
      'El servidor rechazó la solicitud por no ser válida. Recargue la página e inténtelo de nuevo.',
    notFound: 'No se encontró el elemento solicitado. Es posible que se haya eliminado.',
    internal: 'Se produjo un error interno en el servidor. Inténtelo de nuevo más tarde.',
    unauthenticated: 'Su sesión ha terminado. Vuelva a iniciar sesión.',
    permissionDenied: 'No tiene permiso para hacer esto.',
    humanVerificationFailed: 'La verificación humana falló. Complétela e inténtelo de nuevo.',
    emailNotFound:
      'No se encontró ninguna cuenta con este correo electrónico. Revise la dirección.',
    passwordIncorrect: 'La contraseña es incorrecta.',
    passwordNotSet: 'Esta cuenta no tiene contraseña.',
    passwordNotSetGoogle: 'Esta cuenta no tiene contraseña. Inicie sesión con Google.',
    passwordNotSetGithub: 'Esta cuenta no tiene contraseña. Inicie sesión con GitHub.',
    passwordNotSetGoogleGithub:
      'Esta cuenta no tiene contraseña. Inicie sesión con Google o GitHub.',
    userDeactivated: 'Esta cuenta está desactivada. Pida a un administrador que la active.',
    registrationClosed:
      'El registro está cerrado en esta instancia. Pida una invitación a un administrador.',
    emailTaken: 'Esta dirección de correo electrónico ya está en uso.',
    invalidResetCode:
      'El código de restablecimiento no es correcto o ha caducado. Solicite uno nuevo.',
    oauthNotConfigured:
      'El inicio de sesión con este proveedor no está configurado en esta instancia.',
    oauthFailed:
      'El proveedor de inicio de sesión no confirmó su cuenta. Compruebe que su correo electrónico está verificado allí e inténtelo de nuevo.',
  },
  status: {
    logicalBackup: {
      inProgress: 'En curso',
      completed: 'Correcta',
      failed: 'Fallida',
      canceled: 'Cancelada',
    },
    physicalBackup: {
      inProgress: 'En curso',
      completed: 'Correcta',
      error: 'Error',
      chainBroken: 'Cadena rota',
      canceled: 'Cancelada',
    },
    restoreVerification: {
      verifiedSuccessful: 'Verificada',
      verificationFailed: 'Verificación fallida',
    },
    restore: {
      inProgress: 'En curso',
      completed: 'Correcta',
      failed: 'Fallida',
      canceled: 'Cancelada',
    },
    verification: {
      pending: 'Pendiente',
      running: 'En ejecución',
      completed: 'Correcta',
      failed: 'Fallida',
      canceled: 'Cancelada',
    },
    health: {
      available: 'Disponible',
      unavailable: 'No disponible',
    },
    agent: {
      neverSeen: 'Nunca conectado',
      online: 'En línea',
      stale: 'Con retraso',
      offline: 'Desconectado',
    },
  },
  schedules: {
    hours: 'Horas',
    minutes: 'Minutos',
    timePeriod: 'AM o PM',
    types: {
      hourly: 'Cada hora',
      daily: 'Diario',
      weekly: 'Semanal',
      monthly: 'Mensual',
      cron: 'Cron',
    },
    weekdays: {
      mon: 'Lun',
      tue: 'Mar',
      wed: 'Mié',
      thu: 'Jue',
      fri: 'Vie',
      sat: 'Sáb',
      sun: 'Dom',
    },
    weekday: 'Día de la semana',
    dayOfMonth: 'Día del mes',
    cronExpression: 'Expresión cron (UTC)',
    timeOfDay: 'Hora del día',
    nextRun: 'Próxima ejecución: {{time}}',
    invalidCron: 'Expresión cron no válida',
    cronHelp: {
      format: 'Formato cron: minuto, hora, día, mes, día de la semana (UTC)',
      examples: 'Ejemplos:',
      dailyAt2am: 'Todos los días a las 2:00 UTC',
      every6Hours: 'Cada 6 horas',
      mondaysAt3am: 'Todos los lunes a las 3:00 UTC',
      twiceAMonth: 'Los días 1 y 15 a las 4:30 UTC',
    },
  },
  auditLogs: {
    title: 'Registros de auditoría',
    open: 'Abrir',
    columns: {
      user: 'Usuario',
      message: 'Mensaje',
      workspace: 'Espacio de trabajo',
      created: 'Fecha',
    },
    systemUser: 'Sistema',
    empty: 'No hay registros de auditoría.',
    loadingMore: 'Cargando más registros...',
    allLoaded: 'Todos los registros cargados',
  },
  settings: {
    title: 'Ajustes de Databasus',
    externalRegistrations: {
      title: 'Permitir registros externos',
      description:
        'Desactivado por defecto. Si está activado, cualquier persona puede crear una cuenta desde la pantalla de inicio de sesión.',
    },
    memberInvitations: {
      title: 'Permitir invitaciones de miembros',
      description:
        'Si está activado, los administradores de espacios de trabajo que no administran la instancia pueden crear enlaces de invitación. Si no, solo los administradores de la instancia pueden invitar a personas nuevas.',
    },
    memberWorkspaceCreation: {
      title: 'Los miembros pueden crear espacios de trabajo',
      description:
        'Si está activado, los miembros (usuarios que no son administradores) pueden crear espacios de trabajo. Si no, solo pueden crearlos los administradores.',
    },
    twoFactorAuth: {
      title: 'Exigir 2FA',
      description:
        'Si se activa, cada inicio de sesión con contraseña, también el de los administradores, tiene que pasar además la 2FA.',
      method: 'Segundo factor',
      methods: {
        email: 'Código por correo',
        authenticatorApp: 'Aplicación de autenticación',
      },
      authenticatorAppExamples: 'Por ejemplo, Google Authenticator, Microsoft Authenticator, etc.',
      mailServerRequired:
        'El código por correo necesita un servidor de correo. <mailServerLink>Configure SMTP</mailServerLink> primero.',
    },
    saving: 'Guardando...',
    saveChanges: 'Guardar cambios',
    reset: 'Restablecer',
    updated: 'Ajustes guardados',
    readMore: 'Más información sobre los ajustes <docsLink>en la documentación</docsLink>',
    mailServer: {
      title: 'Servidor de correo',
      configured: 'El servidor de correo <status>está configurado</status>.',
      notConfigured: 'El servidor de correo <status>no está configurado</status>.',
      description:
        'Envía las invitaciones, los códigos para restablecer la contraseña y los códigos de acceso. Los canales de notificación por correo tienen su propia configuración SMTP.',
      docs: 'La <docsLink>documentación de SMTP</docsLink> explica cómo conectar un servidor de correo.',
      sendTestEmail: 'Enviar correo de prueba',
      testEmailSent: 'Correo de prueba enviado a {{email}}',
      testEmailNotDelivered:
        'El servidor de correo no aceptó el correo de prueba para <email/>: <failureDetail/>',
    },
    healthcheck: {
      title: 'Comprobación de disponibilidad',
      openInNewTab: 'Abrir en una pestaña nueva',
      copied: 'Endpoint de comprobación de disponibilidad copiado al portapapeles',
      description:
        'Use este endpoint para supervisar la disponibilidad de su instancia de Databasus',
    },
  },
  databases: {
    types: {
      postgresql: 'PostgreSQL',
      mysql: 'MySQL',
      mariadb: 'MariaDB',
      mongodb: 'MongoDB',
      sqlite: 'SQLite',
      files: 'Archivos',
    },
    sslModes: {
      disable: 'Desactivado',
      require: 'Obligatorio',
      verifyCa: 'Verificación de CA',
      verifyFull: 'Verificación completa',
    },
    physicalBackupTypes: {
      full: 'Solo copias completas',
      fullIncremental: 'Completas + incrementales',
      fullIncrementalWalStream: 'Completas + incrementales + streaming de WAL',
    },
    list: {
      addDatabase: 'Añadir base de datos',
      searchPlaceholder: 'Buscar base de datos',
      noSearchResults: 'No se encontraron bases de datos que coincidan con "{{query}}"',
      description: 'Una base de datos es lo que protegemos con copias de seguridad',
      backToList: '← Volver a las bases de datos',
    },
    card: {
      storage: 'Almacenamiento: <storageName/>',
      storageWithOthers: 'Almacenamiento: <storageName/> y {{count}} más',
      lastBackup: 'Última copia de seguridad {{relativeTime}}',
      hasBackupError: 'Error en la copia de seguridad',
    },
    tabs: {
      config: 'Configuración',
      backups: 'Copias de seguridad',
      verifications: 'Verificaciones',
      monitoring: 'Monitorización',
    },
    create: {
      title: 'Añadir una base de datos para copias de seguridad',
      namePlaceholder: 'Mi base de datos favorita',
      orSetUpWithAi: 'o configure con IA',
      creating: 'Creando la base de datos...',
      finishing: 'Terminando de configurar la base de datos...',
      createdButNotFinished:
        'La base de datos se creó, pero su configuración no terminó. Motivo: {{reason}}',
      complete: 'Finalizar',
      backupType: {
        title: 'Elija el tipo de copia de seguridad',
        logical: {
          title: 'Lógica',
          description:
            'Recomendada para bases de datos de menos de 50 GB. Más fácil de configurar.',
        },
        physical: {
          title: 'Física',
          description:
            'Para bases de datos de más de 50 GB. Permite la recuperación a un punto en el tiempo (PITR) y mejora el RPO/RTO, pero requiere configuración adicional.',
        },
      },
    },
    config: {
      namePlaceholder: 'Introduzca un nombre...',
      removing: 'Eliminando la base de datos...',
      lastBackupError: {
        title: 'Error en la última copia de seguridad',
        errorLabel: 'Error:',
        clearedByNextBackup:
          'El error desaparecerá cuando la siguiente copia de seguridad termine sin errores.',
      },
      sections: {
        database: 'Ajustes de la base de datos',
        backupConfig: 'Configuración de copias de seguridad',
        healthcheck: 'Comprobación de disponibilidad',
        restoreVerification: 'Verificación de restauración',
        notifiers: 'Canales de notificación',
      },
      copyConfirmation:
        '¿Seguro que desea copiar esta base de datos? Se creará una base de datos nueva con los mismos ajustes.',
      removeConfirmation:
        '¿Seguro que desea eliminar esta base de datos? Esta acción no se puede deshacer.',
      copied: {
        title: 'Base de datos copiada',
        description: 'Base de datos "{{name}}" creada',
      },
      connectionTestSucceeded: {
        title: 'La conexión funciona',
        description: 'Conexión con la base de datos comprobada',
      },
    },
    actions: {
      testConnection: 'Probar conexión',
      replace: 'Reemplazar',
    },
    fields: {
      version: 'Versión de {{engine}}',
      databaseName: 'Nombre de la BD',
      sslMode: 'Modo SSL',
      useHttps: 'Usar HTTPS',
      cpuCount: 'Número de CPU',
      backupType: 'Tipo de copia de seguridad',
      clientCertificate: 'Certificado de cliente',
      clientKey: 'Clave de cliente',
      serverCaCertificate: 'Certificado CA del servidor',
      includeSchemas: 'Incluir esquemas',
      includeTables: 'Incluir tablas',
      excludeTables: 'Excluir tablas',
      excludeWholeTables: 'Excluir tablas completas',
      excludeTableData: 'Excluir datos de tablas',
      skipUserMappings: 'Omitir user mappings',
      excludeExtensions: 'Excluir extensiones',
      restoreOwnership: 'Restaurar propietarios',
      restorePrivileges: 'Restaurar privilegios',
      excludeEvents: 'Excluir eventos',
      galeraReplication: 'Replicación de Galera',
      useSrvConnection: 'Usar conexión SRV',
      directConnection: 'Conexión directa',
      authDatabase: 'Base de datos de autenticación',
      excludeCollections: 'Excluir colecciones',
    },
    edit: {
      parseFromClipboard: 'Rellenar desde el portapapeles',
      clipboardEmpty: 'El portapapeles está vacío',
      clipboardReadFailed: 'No se pudo leer el portapapeles. Revise los permisos del navegador.',
      connectionStringParsed: 'Campos rellenados a partir de la cadena de conexión',
      connectionStringParsedWithoutPassword:
        'Campos rellenados a partir de la cadena de conexión. Introduzca la contraseña manualmente.',
      connectionStringPaste: {
        title: 'Pegue la cadena de conexión de {{provider}}',
        pasteFromClipboard: 'Pegar desde el portapapeles',
        orEnterManually: 'o introduzca los datos manualmente',
        neonHint: 'En la consola de Neon, pulse Connect y copie la cadena.',
      },
      connectionTestFailed: 'No se pudo acceder a la base de datos: {{error}}',
      connectionTestPassed: {
        title: 'Conexión comprobada',
        description: 'Puede pasar al siguiente paso',
      },
      ipWhitelistHint:
        'Si su base de datos solo acepta conexiones desde una lista de IP permitidas, añada a esa lista la IP del servidor de Databasus.',
      localhostHint:
        '<docsLink>Lea este artículo</docsLink> para saber cómo hacer copias de seguridad de una base de datos local',
      advancedSettings: 'Ajustes avanzados',
      placeholders: {
        host: 'Introduzca el host de {{engine}}',
        port: 'Introduzca el puerto de {{engine}}',
        username: 'Introduzca el usuario de {{engine}}',
        password: 'Introduzca la contraseña de {{engine}}',
        databaseName: 'Introduzca el nombre de la base de datos de {{engine}}',
      },
      cpuCountTooltip:
        'Número de núcleos de CPU que se usan para crear y restaurar copias de seguridad. Un valor más alto puede acelerar el proceso, pero consume más recursos.',
      includeTablesPlaceholder: 'Todas las tablas (predeterminado)',
      includeTablesTooltip:
        'Solo se incluirán en la copia de seguridad estas tablas y vistas. Déjelo vacío para incluir toda la base de datos. Los nombres deben coincidir exactamente, incluidas mayúsculas y minúsculas; no se admiten patrones. Las tablas indicadas en «Excluir tablas» quedan fuera. Los procedimientos, las funciones y los eventos se siguen copiando para toda la base de datos. Una vista solo se restaura si sus tablas base también están en la lista. Puede pegar una lista separada por comas o por saltos de línea.',
      excludeTablesPlaceholder: 'Ninguna tabla excluida',
      excludeTablesTooltip:
        'Tablas que no se incluirán en la copia de seguridad. Puede pegar una lista separada por comas o por saltos de línea.',
      serverCaCertificateTooltip:
        'Opcional. Si se indica, el certificado del servidor se verifica con esta CA (verify-ca / verify-full).',
      copyFailed: 'No se pudo copiar',
      postgresql: {
        supabaseHint:
          '<docsLink>Lea este artículo</docsLink> para saber cómo hacer copias de seguridad de una base de datos de Supabase',
        includeSchemasPlaceholder: 'Todos los esquemas (predeterminado)',
        excludeTablesTooltip:
          "Tablas que quedan fuera de la copia de seguridad por completo: después de restaurar no existirán. Use 'tablename' o 'schema.tablename'. Un nombre sin esquema solo encuentra tablas del search_path predeterminado, normalmente 'public'; use '*.tablename' para buscar en todos los esquemas. Se admiten patrones glob (p. ej., 'logs_*'). Puede pegar una lista separada por comas o por saltos de línea.",
        excludeTableDataTooltip:
          "Tablas que se guardan en la copia de seguridad sin sus filas: después de restaurar existen con su estructura, índices y restricciones, pero vacías. Use 'tablename' o 'schema.tablename'. Un nombre sin esquema solo encuentra tablas del search_path predeterminado, normalmente 'public'; use '*.tablename' para buscar en todos los esquemas. Se admiten patrones glob (p. ej., 'logs_*'). Una tabla indicada en ambos campos se excluye por completo. Las particiones de una tabla particionada necesitan su propio nombre o un patrón como 'events_*'. Si otra tabla de la copia tiene una clave foránea hacia filas de una tabla vaciada, la restauración no podrá recrear esa clave foránea. Puede pegar una lista separada por comas o por saltos de línea.",
        excludeTableDataPlaceholder: 'No se excluyen datos de tablas',
        skipUserMappingsTooltip:
          'No restaura los user mappings (sentencias CREATE USER MAPPING). Active esta opción si el rol de la copia de seguridad no puede leer sus credenciales: si no, se vuelcan sin opciones y rompen la restauración con FDW como oracle_fdw.',
        excludeExtensionsTooltip:
          'No restaura las definiciones de extensiones (sentencias CREATE EXTENSION). Active esta opción si restaura en un servicio de PostgreSQL gestionado en el que el proveedor administra las extensiones.',
        restoreOwnershipTooltip:
          'Aplica las sentencias ALTER OWNER del volcado para que los objetos restaurados conserven su propietario original. El usuario de la conexión debe poder asignar esos roles; normalmente, un superusuario.',
        restorePrivilegesTooltip:
          'Aplica las sentencias GRANT y REVOKE del volcado para que los objetos restaurados conserven sus ACL originales. El usuario de la conexión debe poder conceder permisos a los roles referenciados; normalmente, un superusuario.',
        backupTypeTooltips: {
          full: 'Copias completas periódicas e independientes. Cada copia se basta por sí misma.',
          fullIncremental:
            'Copias completas más incrementales, que guardan solo los cambios desde la copia anterior. Ocupan menos y son más rápidas.',
          fullIncrementalWalStream:
            'Añade streaming continuo de WAL a las copias completas e incrementales. Es la única opción que permite la recuperación a un punto en el tiempo (PITR), pero ocupa más espacio y la restauración es más lenta.',
        },
      },
      mariadb: {
        skipEvents: 'Omitir eventos',
        skipEventsTooltip:
          'No incluye los eventos de la base de datos en la copia de seguridad. Active esta opción si el programador de eventos está desactivado en su servidor MariaDB.',
        skipGaleraDisable: 'No desactivar al restaurar',
        skipGaleraDisableTooltip:
          'Por defecto, Databasus ejecuta SET SESSION wsrep_on=OFF durante la restauración para evitar errores de tamaño de writeset en Galera. Esto requiere el privilegio SUPER. Active esta opción para saltarse ese paso si su proveedor gestionado no concede SUPER; en ese caso, las restauraciones grandes pueden toparse con los límites de writeset de Galera.',
      },
      mongodb: {
        srvTooltip:
          'Active esta opción para las conexiones SRV de MongoDB Atlas (mongodb+srv://). Las conexiones SRV no necesitan puerto.',
        srvOverTunnelTooltip:
          'No disponible a través de un túnel SSH: SRV resuelve su propia lista de hosts y no pasa por el puerto redirigido.',
        directConnectionTooltip:
          'Se conecta directamente a un único servidor, sin descubrir el replica set. Útil si el servidor está detrás de un balanceador de carga, un proxy o un túnel.',
        directConnectionOverTunnelTooltip:
          'Siempre activado mientras el túnel SSH esté activo: un túnel expone una sola dirección, así que no se puede descubrir el replica set.',
        excludeCollectionsPlaceholder: 'Ninguna colección excluida',
        excludeCollectionsTooltip:
          'Colecciones que no se incluirán en la copia de seguridad. Puede pegar una lista separada por comas o por saltos de línea.',
      },
    },
    show: {
      galeraDisableSkipped: 'No desactivar al restaurar',
    },
    sqlite: {
      filePath: 'Archivo de la base de datos',
      filePathTooltip:
        'La ruta absoluta del archivo de la base de datos SQLite en el servidor. El usuario SSH debe poder leerlo y, en modo WAL, también sus archivos -wal y -shm.',
      hostTooltip:
        'El servidor que guarda el archivo de la base de datos. Databasus inicia sesión por SSH y copia el archivo con su propio programa, así que el servidor no necesita sqlite3. Se admiten servidores Linux con amd64 y arm64.',
    },
    files: {
      hostTooltip:
        'El servidor que guarda los archivos. Databasus inicia sesión por SSH y los lee mediante SFTP, por lo que el servidor no necesita ningún programa adicional.',
      paths: {
        label: 'Rutas',
        tooltip:
          'Rutas absolutas de los archivos y carpetas que se respaldan. Una carpeta se respalda con todo su contenido. Puede pegar varias rutas, una por línea.',
        add: 'Agregar ruta',
        remove: 'Quitar la ruta {{number}}',
        rowLabel: 'Ruta {{number}}',
        mustBeAbsolute: 'La ruta debe ser absoluta y empezar por /',
      },
      patterns: {
        label: 'Excluir',
        placeholder: 'node_modules, *.log, /srv/app/cache',
        common: {
          nodeModules: 'Dependencias de JavaScript, npm las vuelve a instalar',
          git: 'Historial del repositorio Git',
          log: 'Archivos de registro',
          cache: 'Cachés de aplicaciones',
          tmp: 'Archivos temporales',
          pycache: 'Archivos compilados de Python',
        },
        help: {
          open: 'Cómo funcionan los patrones de exclusión',
          title: 'Patrones de exclusión',
          name: 'Un nombre sin barra coincide con un archivo o carpeta con ese nombre en cualquier lugar: node_modules, *.log. Un * sustituye cualquier carácter y un ? sustituye uno.',
          wholePath: 'Un patrón que empieza por / coincide con una ruta completa: /srv/app/cache.',
          anySegments:
            'En una ruta completa, ** coincide con cualquier número de carpetas: /srv/**/cache.',
          caseSensitive:
            'Los patrones distinguen mayúsculas y minúsculas. Una carpeta excluida se omite con todo su contenido.',
        },
        problems: {
          tooLong: 'El patrón supera los 1024 bytes',
          controlCharacter: 'El patrón contiene un carácter de control',
          reservedCharacter: 'Los caracteres [ y \\ no se admiten en los patrones',
          relativeWithSlash:
            'Un patrón con barra debe empezar por /. Escriba {{name}} para excluir ese nombre en cualquier lugar, o una ruta completa como {{wholePath}}',
          anySegmentsInName: '** solo funciona en una ruta completa que empieza por /',
          anySegmentsNotWhole: '** debe ocupar un segmento completo de la ruta, como /srv/**/cache',
        },
      },
      scan: {
        title: 'Recuento de archivos',
        running: 'Contando archivos...',
        stop: 'Detener',
        scanAgain: 'Contar de nuevo',
        stopped: 'El recuento se detuvo, así que estas cifras están incompletas.',
        failed: 'El recuento falló',
        labels: {
          files: 'Archivos',
          size: 'Tamaño',
          reading: 'Leyendo',
        },
        result: {
          toBackUp: 'Se respaldará',
          files: 'Archivos',
          excluded: 'Excluido',
          excludedFiles: 'Archivos excluidos',
          excludedFolders: 'Carpetas excluidas',
          unmatchedPatterns:
            'Estos patrones no coinciden con nada. Revise si tienen errores de escritura:',
          unreadableTitle: 'Sin acceso de lectura: {{count}}',
          unreadableHint:
            'La copia fallará en estos elementos. Dé permiso de lectura al usuario SSH o exclúyalos.',
          excludeUnreadable: 'Excluirlos',
        },
      },
    },
    sshTunnel: {
      authTypes: {
        password: 'Contraseña',
        privateKey: 'Clave privada',
      },
      title: 'Túnel SSH',
      tooltip:
        'Para una base de datos dentro de una red cerrada. Databasus se conecta al host SSH de abajo, y ese host llega a la base de datos con el host y el puerto indicados arriba.',
      host: 'Host SSH',
      hostTooltip:
        'El host de la base de datos indicado arriba lo resuelve el host SSH, no Databasus. Use 127.0.0.1 si la base de datos se ejecuta en el propio host SSH.',
      port: 'Puerto SSH',
      username: 'Usuario SSH',
      usernamePlaceholder: 'Introduzca el usuario SSH',
      authType: 'Autenticación SSH',
      credentials: 'Credenciales SSH',
      password: 'Contraseña SSH',
      passwordPlaceholder: 'Introduzca la contraseña SSH',
      privateKey: 'Clave privada SSH',
      keyPassphrase: 'Frase de contraseña de la clave',
      keyPassphrasePlaceholder: 'Solo para claves cifradas',
    },
    notifiers: {
      title: 'Canales de notificación',
      description:
        'Un canal de notificación es el lugar adonde se envían las notificaciones (correo electrónico, Slack, Telegram, etc.)',
      multipleHint:
        'Puede elegir varios canales de notificación: las notificaciones se enviarán a todos ellos.',
      selectPlaceholder: 'Seleccione canales de notificación',
      createNew: 'Crear canal de notificación',
      addTitle: 'Añadir canal de notificación',
      notifyTo: 'Notificar a',
      empty: 'No hay canales de notificación configurados',
    },
    slotWalLimit: {
      title: 'Limita los cambios que el servidor guarda para Databasus',
      explanation:
        'Databasus lee los cambios de tu base de datos a través de un slot de replicación. Funciona como una cola: PostgreSQL guarda cada cambio en disco como archivos WAL hasta que Databasus lo lee. Si Databasus se detiene durante mucho tiempo, la cola crece hasta llenar el disco, y la base de datos se detiene.',
      checking: 'Comprobando el servidor...',
      checkFailed:
        'Databasus no pudo comprobar el servidor. Corrige la causa y usa Comprobar de nuevo: {{reason}}',
      limitAlreadySet: 'Este servidor ya tiene un límite. Usa Comprobar de nuevo.',
      recommendation:
        'Recomendamos un límite de {{size}}: una cuarta parte del tamaño de tus bases de datos, como mínimo 10 GB. Si se acumula más, PostgreSQL borra los archivos más antiguos en lugar de llenar el disco. La copia de seguridad que los necesitaba falla, y la siguiente empieza con una copia completa.',
      replicaWarning:
        'Este límite se aplica a todos los slots de replicación de este servidor. Una réplica que se retrase más de {{size}} pierde su conexión y hay que reconstruirla.',
      replicaAboveLimit:
        'Una réplica de este servidor ya va más de {{size}} por detrás, y este límite la desconectaría. Revisa primero la réplica.',
      or: 'o',
      platformLabel: '¿Dónde se ejecuta PostgreSQL?',
      platforms: {
        singleServer: 'PostgreSQL normal',
        cloudProvider: 'Proveedor en la nube',
      },
      instructions: {
        runManually:
          'Ejecuta estos comandos manualmente como superusuario y luego usa Comprobar de nuevo.',
        setByDatabasus:
          'Databasus ejecutará estos comandos en el servidor. No hace falta reiniciar.',
        runAsSuperuser: 'Ejecuta estos comandos como superusuario y luego usa Comprobar de nuevo.',
        patroni:
          'Ejecuta esto en cualquier nodo de Patroni y luego usa Comprobar de nuevo. Patroni aplica el ajuste a todos los nodos, así que se mantiene tras un cambio de primario.',
        cloudNativePg:
          'Añade el parámetro a tu recurso Cluster y aplícalo, luego usa Comprobar de nuevo. CloudNativePG lo aplica a todas las instancias.',
        cloudProvider:
          'Establece <code>max_slot_wal_keep_size</code> en <code>{{value}}</code> en los parámetros del servidor de tu proveedor, por ejemplo en el grupo de parámetros de Amazon RDS, y luego usa Comprobar de nuevo.',
      },
      stillMissing: 'El servidor sigue sin límite.',
      setLimit: 'Establecer límite de {{size}}',
      checkAgain: 'Comprobar de nuevo',
      formNotice: 'El servidor no tiene un límite para los cambios que guarda para Databasus.',
      howToSet: 'Cómo establecer el límite',
      settingsNotice:
        'Las copias de seguridad siguen funcionando, pero este servidor debe limitar los cambios que guarda para Databasus antes de poder modificar la base de datos.',
      viewerHint:
        'Las copias de seguridad siguen funcionando. Un editor debe limitar los cambios que este servidor guarda para Databasus antes de poder modificar la base de datos.',
    },
    readOnlyUser: {
      dialogTitle: 'Crear usuario de solo lectura',
      readOnly: {
        checking: 'Comprobando el usuario de solo lectura...',
        title: '¿Crear un usuario de solo lectura para Databasus?',
        description:
          'Un usuario de solo lectura es un usuario de {{databaseType}} con permisos limitados: puede leer los datos de su base de datos, pero no modificarlos. Es lo recomendado para las copias de seguridad porque:',
        noWriteCredentials:
          '<bold>Con un usuario de solo lectura no se guardan credenciales con permisos de escritura</bold>. Aunque ocurra lo peor y alguien hackee el sistema, nadie podrá dañar sus datos.',
        create: 'Sí, crear usuario de solo lectura',
        skipTitle: '¿Omitir la creación del usuario de solo lectura?',
        skipQuestion: '¿Seguro que desea no crear un usuario de solo lectura?',
      },
      replicationOnly: {
        checking: 'Comprobando el usuario de solo replicación...',
        title: '¿Crear un usuario de solo replicación para Databasus?',
        description:
          'Un usuario de solo replicación es un usuario de {{databaseType}} con permisos limitados: puede leer los datos de su base de datos, pero no modificarlos. Es lo recomendado para las copias de seguridad porque:',
        noWriteCredentials:
          '<bold>Con un usuario de solo replicación no se guardan credenciales con permisos de escritura</bold>. Aunque ocurra lo peor y alguien hackee el sistema, nadie podrá dañar sus datos.',
        create: 'Sí, crear usuario de solo replicación',
        skipTitle: '¿Omitir la creación del usuario de solo replicación?',
        skipQuestion: '¿Seguro que desea no crear un usuario de solo replicación?',
      },
      reasons: {
        preventsModifications:
          'evita modificaciones accidentales de los datos durante la copia de seguridad',
        leastPrivilege: 'sigue el principio de mínimo privilegio',
        bestPractice: 'es una buena práctica de seguridad',
      },
      securityNote:
        'Databasus aplica seguridad de nivel empresarial (<docsLink>más detalles aquí</docsLink>). Aun así, no es posible cubrir todos los riesgos.',
      noWritePrivileges: 'El usuario actual <bold>no tiene privilegios de escritura</bold>.',
      noWriteRoles: 'El usuario actual <bold>no tiene roles de escritura</bold>.',
      writePrivileges: 'El usuario actual tiene estos privilegios de escritura:',
      writeRoles: 'El usuario actual tiene estos roles de escritura:',
      expand: '(mostrar)',
      collapse: '(ocultar)',
      skip: 'Omitir',
      skipRisk:
        'No se recomienda usar un usuario con todos los permisos para las copias de seguridad: supone riesgos de seguridad. Databasus le recomienda encarecidamente no omitir este paso.',
      skipAdvice:
        'La protección al 100% no existe. Más vale prevenir, aunque el riesgo de un hackeo completo sea del 0,01%. Por eso es mejor seguir el camino seguro con un usuario de solo lectura.',
      acceptRisks: 'Sí, acepto los riesgos',
      continueSecurely: 'Continuar por el camino seguro',
      forcedWalRotationUnavailable:
        'El servidor de origen no concedería al nuevo usuario EXECUTE sobre pg_switch_wal(), que el streaming continuo de WAL necesita para mantener el punto de recuperación cerca del presente. Las copias completas e incrementales funcionan con normalidad con estas credenciales.',
    },
    transfer: {
      title: 'Transferir la base de datos a otro espacio de trabajo',
      targetWorkspace: 'Espacio de trabajo de destino',
      selectWorkspace: 'Seleccione un espacio de trabajo',
      storage: {
        title: 'Almacenamiento',
        transferExisting: 'Transferir con los almacenamientos actuales',
        selectFromTarget: 'Elegir un almacenamiento del espacio de trabajo de destino',
        blocked:
          'Otras bases de datos guardan copias de seguridad en uno de estos almacenamientos, por lo que no pueden transferirse con esta base de datos.',
        canTransfer: 'El almacenamiento se puede transferir',
        selectPlaceholder: 'Seleccione un almacenamiento',
        createNew: 'Crear almacenamiento',
        addTitle: 'Añadir almacenamiento',
        description:
          'Un almacenamiento es el lugar donde se guardan las copias de seguridad (disco local, S3, etc.)',
      },
      notifiers: {
        title: 'Canales de notificación (opcional)',
        transferWithDatabase: 'Transferir los canales de notificación con la base de datos',
        selectFromTarget: 'Elegir canales de notificación del espacio de trabajo de destino',
        willTransfer: 'Se transferirán:',
        willNotTransfer: 'NO se transferirán (los usan otras bases de datos):',
        usedByDatabases: '{{name}} (bases de datos que lo usan: {{count}})',
        noneTransferred:
          'No se transferirá ningún canal de notificación. Después de la transferencia podrá elegir canales del espacio de trabajo de destino.',
        selectPlaceholder: 'Seleccione canales de notificación (opcional)',
      },
      submit: 'Transferir',
      transferred: {
        title: 'Base de datos transferida',
        description: 'Base de datos "{{name}}" transferida al nuevo espacio de trabajo',
      },
    },
    connectionString: {
      errors: {
        empty: 'La cadena de conexión está vacía',
        unrecognizedFormat: 'Formato de cadena de conexión no reconocido',
        hostMissing: 'Falta el host en la cadena de conexión',
        usernameMissing: 'Falta el usuario en la cadena de conexión',
        passwordMissing: 'Falta la contraseña en la cadena de conexión',
        databaseMissing: 'Falta el nombre de la base de datos en la cadena de conexión',
        parseFailed: 'No se pudo analizar la cadena de conexión',
        jdbc: {
          invalidFormat:
            'Formato de cadena de conexión JDBC no válido. Formato esperado: {{expectedFormat}}',
          queryParametersMissing:
            'Faltan los parámetros de consulta (user y password) en la cadena de conexión JDBC',
          usernameMissing: 'Falta el usuario (parámetro user) en la cadena de conexión JDBC',
          passwordMissing: 'Falta el parámetro password en la cadena de conexión JDBC',
          parseFailed: 'No se pudo analizar la cadena de conexión JDBC',
        },
        keyValue: {
          hostMissing: 'Falta el host en la cadena de conexión. Use host=hostname',
          usernameMissing: 'Falta el usuario en la cadena de conexión. Use user=username',
          passwordMissing:
            'Falta la contraseña en la cadena de conexión. Use password=yourpassword',
          databaseMissing:
            'Falta el nombre de la base de datos en la cadena de conexión. Use database=database',
          parseFailed: 'No se pudo analizar la cadena de conexión en formato clave=valor',
        },
        libpq: {
          databaseMissing:
            'Falta el nombre de la base de datos en la cadena de conexión. Use dbname=database',
          parseFailed: 'No se pudo analizar la cadena de conexión de libpq',
        },
      },
    },
    sqliteConnectionErrors: {
      connectionFailed: {
        step: 'No se pudo conectar al servidor SSH',
        hint: 'Compruebe el host y el puerto SSH, y que el servidor acepte conexiones desde Databasus.',
      },
      badCredentials: {
        step: 'El servidor SSH rechazó el inicio de sesión',
        hint: 'Compruebe el usuario SSH y su contraseña o clave privada.',
      },
      hostPlatformUnsupported: {
        step: 'La plataforma del servidor no es compatible',
        hint: 'Databasus solo hace copias de seguridad de SQLite en servidores Linux con procesadores amd64 o arm64.',
      },
      readerNotStarted: {
        step: 'Databasus no pudo ejecutar su lector en el servidor',
        hint: 'Databasus coloca un pequeño programa en el directorio personal del usuario SSH y lo ejecuta desde allí. Compruebe que el directorio admita escritura y no esté montado con noexec.',
      },
      fileNotFound: {
        step: 'No se encontró el archivo de la base de datos',
        hint: 'Compruebe la ruta. Debe ser absoluta y apuntar al propio archivo de la base de datos.',
      },
      fileNotReadable: {
        step: 'El usuario SSH no puede leer el archivo de la base de datos',
        hint: 'Dé al usuario SSH permiso de lectura sobre el archivo o inicie sesión con el usuario de la aplicación propietaria.',
      },
      walShmNotAccessible: {
        step: 'El usuario SSH no puede leer el archivo -wal o -shm',
        hint: 'La base de datos está en modo WAL, así que para leerla también hace falta permiso de lectura sobre sus archivos -wal y -shm. Inicie sesión con el usuario de la aplicación o active el bit setgid en el directorio de la base de datos para que esos archivos reciban su grupo.',
      },
      notSqliteDatabase: {
        step: 'El archivo no es una base de datos SQLite',
        hint: 'Compruebe que la ruta apunte a un archivo de base de datos SQLite 3 y no a una copia, un journal u otro archivo.',
      },
    },
    filesConnectionErrors: {
      connectionFailed: {
        step: 'No se pudo conectar al servidor SSH',
        hint: 'Compruebe el host y el puerto SSH, y que el servidor acepte conexiones de Databasus.',
      },
      badCredentials: {
        step: 'El servidor SSH rechazó el inicio de sesión',
        hint: 'Compruebe el usuario SSH y su contraseña o clave privada.',
      },
      sftpUnavailable: {
        step: 'El servidor no ofrece SFTP',
        hint: 'Active el subsistema SFTP del servidor SSH, por ejemplo la línea Subsystem sftp de sshd_config.',
      },
      fileNotFound: {
        step: 'No se encontró una ruta',
        hint: 'Compruebe que cada ruta sea absoluta y exista en el servidor.',
      },
      fileNotReadable: {
        step: 'El usuario SSH no puede leer una ruta',
        hint: 'Dé al usuario SSH permiso de lectura sobre la ruta, o inicie sesión con un usuario que lo tenga.',
      },
    },
    logicalConnectionErrors: {
      documentdbCollections: {
        title: 'Use MongoDB para esta base de datos',
        summary:
          'Esta base de datos usa DocumentDB, que guarda colecciones de MongoDB dentro de PostgreSQL. Una copia de PostgreSQL no puede restaurar esas colecciones, así que agregue la base de datos a Databasus como MongoDB, con la dirección de su gateway compatible con MongoDB.',
      },
    },
    physicalConnectionErrors: {
      grantAsSuperuserNote: 'Concédalo con el comando de abajo (ejecútelo como superusuario).',
      applyAndRestartNote: 'Aplique el cambio de abajo y reinicie PostgreSQL.',
      pgHbaNoEntry: {
        title: 'No se permite la replicación desde este host',
        summary:
          'pg_hba.conf no tiene ninguna entrada que permita a Databasus una conexión de replicación. Las copias físicas se transmiten por replicación, y eso requiere una regla "host replication": una regla "host all" normal no la cubre.',
        addLineNote:
          'Añada la línea de abajo a pg_hba.conf. El primer "all" admite cualquier usuario y el segundo, cualquier host. Si quiere restringir el acceso, limite el usuario al rol de replicación concreto y/o el host a un rango CIDR.',
        reloadNote:
          'Después de modificar pg_hba.conf, <bold>recargue la configuración de PG</bold>.',
        managedNote:
          'En PostgreSQL gestionado (RDS / Azure / GCP) no se puede editar pg_hba.conf: habilite el acceso externo o de replicación en la consola del proveedor.',
      },
      badCredentials: {
        title: 'Usuario o contraseña incorrectos',
        summary:
          'PostgreSQL rechazó las credenciales. Compruebe el usuario y la contraseña de esta base de datos.',
      },
      noReplicationPrivilege: {
        title: 'El usuario no puede usar la replicación',
        summary:
          'El usuario se conectó, pero no tiene el privilegio REPLICATION que requieren las copias físicas.',
        managedNote:
          'En AWS RDS use GRANT rds_replication TO {{username}}; en Azure / GCP habilite la replicación para el rol en la consola del proveedor.',
      },
      noWalSwitchPrivilege: {
        title: 'El usuario no puede forzar el cambio de segmento WAL',
        summary:
          'El streaming continuo de WAL solo sube un segmento cuando el origen lo cierra, así que en una base de datos con pocas escrituras el WAL más reciente se queda en el origen hasta que se llena el segmento de 16 MB. Forzar el cambio con un temporizador es lo que mantiene el punto de recuperación entre copias cerca del presente, y para eso hace falta EXECUTE sobre pg_switch_wal(). Las copias completas e incrementales no lo necesitan: se restauran al momento en que terminó cada copia y no reproducen WAL archivado.',
        switchBackupTypeNote:
          'O cambie el tipo de copia de seguridad a <bold>Completas + incrementales</bold>, que no reproduce WAL archivado.',
        managedNote:
          'En PostgreSQL gestionado (RDS / Azure / GCP) la función pertenece al superusuario de la plataforma y no se puede conceder EXECUTE sobre ella a un rol de cliente, así que allí no está disponible el streaming continuo de WAL: use copias completas e incrementales.',
      },
      walLevelInvalid: {
        title: 'wal_level es demasiado bajo',
        summary:
          'Para las copias físicas, wal_level debe ser "replica" o "logical". Ahora tiene un valor inferior.',
        applyNote:
          'Aplique el cambio de abajo y reinicie PostgreSQL (wal_level solo surte efecto tras un reinicio).',
        managedNote:
          'En PostgreSQL gestionado, configure wal_level en el grupo de parámetros del proveedor.',
      },
      noWalSenders: {
        title: 'No hay procesos WAL sender disponibles',
        summary:
          'max_wal_senders es 0, así que PostgreSQL no puede transmitir WAL para las copias de seguridad.',
        managedNote:
          'En PostgreSQL gestionado, configure max_wal_senders en el grupo de parámetros del proveedor.',
      },
      noReplicationSlots: {
        title: 'No hay slots de replicación disponibles',
        summary:
          'max_replication_slots es 0, así que PostgreSQL no puede reservar un slot para las copias de seguridad.',
        managedNote:
          'En PostgreSQL gestionado, configure max_replication_slots en el grupo de parámetros del proveedor.',
      },
      walSummaryDisabled: {
        title: 'summarize_wal está desactivado',
        summary:
          'Las copias incrementales necesitan summarize_wal activado. Ahora está desactivado en este servidor.',
        applyNote: 'Aplique el cambio de abajo (no hace falta reiniciar).',
        thenNote: 'y después',
        managedNote:
          'En PostgreSQL gestionado, configure summarize_wal en el grupo de parámetros del proveedor.',
      },
      customTablespaces: {
        title: 'No se admiten tablespaces personalizados',
        summary:
          'Este clúster tiene tablespaces fuera de pg_default / pg_global, y las copias físicas no pueden transmitirlos. Elimine los tablespaces personalizados o cambie esta base de datos a copias lógicas.',
      },
      physicalReplicationUnsupported: {
        title: 'Neon solo admite copias lógicas',
        summary:
          'Neon no acepta conexiones de replicación física, así que esta base de datos no admite copias físicas. Agréguela de nuevo con el tipo de copia «Lógica».',
      },
      systemIdentifierMismatch: {
        title: 'Es un clúster distinto',
        summary:
          'El clúster de esta dirección tiene un identificador de sistema distinto del clúster para el que se configuró esta copia de seguridad. Apunte Databasus al clúster original o cree una nueva entrada de base de datos.',
      },
      connectionFailed: {
        title: 'No se pudo conectar',
        summary:
          'Databasus no pudo abrir una conexión de replicación. Compruebe el host, el puerto y el modo SSL, y que ningún cortafuegos bloquee la conexión.',
      },
    },
  },
  restores: {
    list: {
      empty: 'Todavía no hay restauraciones',
    },
    targetDatabase: {
      select: 'Elegir la base de datos de destino',
      description:
        'Introduzca los datos de la base de datos en la que se restaurará la copia de seguridad. <underline>La base de datos vacía debe crearse antes de la restauración</underline>. Durante la restauración se borrarán todos sus datos actuales',
      notInUseHint:
        'Asegúrese de que nadie esté usando la base de datos ahora mismo (lo más probable es que no quiera restaurar los datos en la misma BD de la que se hizo la copia)',
      submit: 'Restaurar en esta BD',
    },
    card: {
      startedAt: 'Inicio',
      duration: 'Duración',
      errorDetailsTooltip: 'Haga clic para ver los detalles del error',
      cancelTooltip: 'Cancelar restauración',
      expectedDurationHint:
        'La restauración suele tardar de 3 a 5 veces más que la copia de seguridad (a veces menos, a veces más, según el tipo de datos)',
      expectedDurationLimit: 'Así que puede tardar hasta {{duration}} (normalmente bastante menos)',
    },
    errorDetails: {
      title: 'Detalles del error de restauración',
      copied: 'Mensaje de error copiado al portapapeles',
      excludeExtensionsTip:
        '<bold>💡 Consejo:</bold> este error suele aparecer al restaurar en servicios de PostgreSQL gestionados (como Yandex Cloud, AWS RDS o similares). Pruebe a activar <bold>"Excluir extensiones"</bold> en los ajustes avanzados antes de restaurar.',
    },
    cancelConfirmation: {
      warning:
        '<bold>⚠️ Advertencia:</bold> si cancela esta restauración, lo más probable es que la base de datos quede dañada o incompleta. Tendrá que volver a crearla antes de intentar otra restauración.',
      question: '¿Seguro que desea cancelar?',
      confirm: 'Sí, cancelar la restauración',
    },
  },
  healthcheck: {
    attempts: {
      title: 'Comprobaciones de disponibilidad',
      period: 'Periodo',
      periods: {
        today: 'Hoy',
        sevenDays: '7 días',
        thirtyDays: '30 días',
        allTime: 'Todo',
      },
      empty: 'Todavía no hay datos',
    },
    config: {
      enable: 'Activar comprobación de disponibilidad',
      isEnabled: 'Comprobación de disponibilidad activada',
      notifyWhenUnavailable: 'Notificar si no está disponible',
      checkIntervalMinutes: 'Intervalo de comprobación (minutos)',
      attemptsBeforeDown: 'Intentos antes de marcar caída',
      attemptRetentionDays: 'Guardar historial (días)',
      tooltips: {
        enable: 'Activa o desactiva la comprobación de disponibilidad de esta base de datos',
        notifyWhenUnavailable:
          'Envía notificaciones cuando la base de datos deja de estar disponible',
        checkIntervalMinutes:
          'Con qué frecuencia se comprueba la disponibilidad de la base de datos (en minutos)',
        attemptsBeforeDown:
          'Número de intentos fallidos antes de marcar la base de datos como no disponible',
        attemptRetentionDays:
          'Cuántos días se guarda el historial de comprobaciones de disponibilidad',
      },
      neonConfirmationDescription:
        'Esta base de datos funciona en Neon. Neon suspende su cómputo cuando nadie está conectado y no lo cobra mientras está suspendido. Una comprobación por minuto mantiene la base de datos activa, así que el cómputo se cobra todo el día y tu factura de Neon puede aumentar.',
    },
  },
  workspaces: {
    roles: {
      owner: 'Propietario',
      admin: 'Administrador',
      member: 'Miembro',
      viewer: 'Lector',
    },
    fields: {
      name: 'Nombre del espacio de trabajo',
      namePlaceholder: 'Introduzca el nombre del espacio de trabajo',
    },
    create: {
      title: 'Crear espacio de trabajo',
      submit: 'Crear espacio de trabajo',
      defaultName: 'Mi espacio de trabajo',
      description:
        'Un espacio de trabajo agrupa:<lineBreak/>- sus bases de datos;<lineBreak/>- almacenamientos (disco local, S3, etc.);<lineBreak/>- canales de notificación (correo electrónico, Slack, Telegram, etc.);<lineBreak/>- control de acceso (si trabaja en equipo).',
      nameRequired: 'Introduzca un nombre para el espacio de trabajo',
      created: 'Espacio de trabajo creado',
      permissionDenied: {
        title: 'Permiso denegado',
        description:
          'No tiene permiso para crear espacios de trabajo. Pida a un administrador que lo cree por usted.',
      },
    },
    settings: {
      databasusBackupInUse:
        'Los almacenamientos de este espacio de trabajo reciben todas las copias de seguridad de Databasus. Pida antes al administrador del servidor que desactive las copias de seguridad de Databasus en ellos o que añada un almacenamiento fuera de este espacio de trabajo.',
      title: 'Ajustes del espacio de trabajo',
      readOnly: 'No tiene permiso para modificar estos ajustes',
      nameRequired: 'El nombre del espacio de trabajo es obligatorio',
      saving: 'Guardando...',
      saveChanges: 'Guardar cambios',
      reset: 'Restablecer',
      updated: 'Información básica guardada',
    },
    delete: {
      dangerZone: 'Zona de peligro',
      title: 'Eliminar este espacio de trabajo',
      description:
        'Un espacio de trabajo eliminado no se puede recuperar. Todos sus datos y recursos asociados se eliminarán de forma permanente.',
      submit: 'Eliminar espacio de trabajo',
      deleting: 'Eliminando...',
      notFound: 'No se encontró el espacio de trabajo',
      noPermission: 'No tiene permiso para eliminar este espacio de trabajo',
      hasDatabases:
        'No se puede eliminar el espacio de trabajo. Elimine primero todas sus bases de datos. Bases de datos encontradas: {{count}}.',
      deleted: 'Espacio de trabajo eliminado',
      confirmation: {
        title: 'Eliminar espacio de trabajo',
        question: '¿Seguro que desea eliminar el espacio de trabajo <workspaceName/>?',
        warning:
          '<bold>Esta acción no se puede deshacer.</bold> Todos los datos y recursos asociados se eliminarán de forma permanente.',
        submit: 'Eliminar espacio de trabajo',
      },
    },
    members: {
      title: 'Usuarios',
      count: 'Miembros: {{count}}',
      empty: 'No hay miembros',
      emptyHint: 'Haga clic en "Añadir miembro" para empezar',
      fields: {
        member: 'Miembro',
        role: 'Rol',
        joined: 'Miembro desde',
        actions: 'Acciones',
        user: 'Usuario',
        userPlaceholder: 'user@company.com',
      },
      add: {
        button: 'Añadir',
        mode: 'Forma de añadir',
        existingUser: 'Usuario existente',
        invite: 'Invitar',
        title: 'Añadir miembro',
        submit: 'Añadir miembro',
        emailRequired: 'El correo electrónico es obligatorio',
        hint: 'Añada a un usuario que ya tenga una cuenta en esta instancia.',
        inviteInstead: 'No se encontró ningún usuario. <inviteLink>Invitar con enlace</inviteLink>',
        added: 'Miembro añadido',
      },
      roleChanged: 'Rol del miembro actualizado',
      remove: {
        tooltip: 'Eliminar miembro',
        title: 'Eliminar miembro',
        question: '¿Seguro que desea eliminar a "{{email}}" de este espacio de trabajo?',
        removed: 'Miembro "{{email}}" eliminado',
      },
      invitations: {
        mark: 'Invitación',
        expires: 'Caduca {{time}}',
        revoke: {
          title: 'Revocar invitación',
          question: '¿Revocar la invitación de «{{name}}»? Su enlace dejará de funcionar.',
          confirm: 'Revocar',
          tooltip: 'Revocar invitación',
          revoked: 'Invitación revocada',
        },
        dialog: {
          hint: 'Cree un enlace de un solo uso para una persona que aún no tiene cuenta.',
          name: 'Nombre temporal',
          namePlaceholder: 'Juan',
          nameRequired: 'Introduce un nombre',
          nameHint:
            'Se muestra en la lista de miembros hasta que la persona se registre con su propio nombre.',
          sendEmail: 'Enviar la invitación por correo',
          recipient: 'Destinatario',
          emailHint: 'La persona puede registrarse con cualquier dirección de correo.',
          submit: 'Crear enlace',
        },
        created: {
          title: 'Enlace de invitación',
          shownOnce:
            'Copia el enlace ahora: solo se muestra una vez. Sirve para un registro durante 3 días.',
          link: 'Enlace de invitación',
          emailSent: 'La invitación se envió a {{email}}.',
          emailFailed: 'No se pudo enviar el correo. Envía el enlace tú mismo.',
          copyFailed: 'No se pudo copiar el enlace. Selecciónalo y cópialo manualmente.',
        },
      },
    },
    transferOwnership: {
      button: 'Transferir la propiedad',
      title: 'Transferir la propiedad del espacio de trabajo',
      submit: 'Transferir la propiedad',
      warning:
        '<bold>Advertencia:</bold> esta acción no se puede deshacer. Dejará de ser el propietario de este espacio de trabajo y el nuevo propietario tendrá el control total.',
      noEligibleMembers:
        'No hay miembros a los que transferir la propiedad. Para hacerlo, el espacio de trabajo necesita al menos otro miembro.',
      newOwner: 'Nuevo propietario',
      newOwnerPlaceholder: 'Seleccione el miembro que recibirá la propiedad',
      newOwnerHint: 'El miembro seleccionado pasará a ser el propietario del espacio de trabajo',
      memberRequired: 'Seleccione el miembro al que transferir la propiedad',
      memberNotFound: 'No se encontró el miembro seleccionado',
      transferred: 'Propiedad transferida',
    },
    auditLogs: {
      empty: 'No hay registros de auditoría de este espacio de trabajo.',
    },
  },
  users: {
    roles: {
      admin: 'Administrador',
      member: 'Miembro',
    },
    fields: {
      name: 'Nombre',
      email: 'Correo electrónico',
      yourName: 'Su nombre',
      yourEmail: 'Su correo electrónico',
      confirmPassword: 'Confirmar contraseña',
      newPassword: 'Nueva contraseña',
    },
    validation: {
      emailInvalid: 'Introduce una dirección de correo electrónico válida',
      nameRequired: 'El nombre es obligatorio',
      emailRequired: 'El correo electrónico es obligatorio',
      passwordTooShort: 'La contraseña debe tener al menos {{minLength}} caracteres',
      passwordsDoNotMatch: 'Las contraseñas no coinciden',
    },
    oauth: {
      divider: 'o con correo electrónico',
      continueWithGithub: 'Continuar con GitHub',
      continueWithGoogle: 'Continuar con Google',
      invalidConfiguration: 'Configuración de OAuth no válida',
    },
    signIn: {
      title: 'Iniciar sesión',
      submit: 'Iniciar sesión',
      noAccount: '¿No tiene cuenta? <signUpLink>Regístrese</signUpLink>',
      emailNotFound:
        'No se encontró ninguna cuenta con este correo electrónico. Revíselo o <docsLink>vea cómo encontrar su cuenta</docsLink>.',
      forgotPassword: '¿Olvidó su contraseña?',
      setPassword: 'Establecer una contraseña',
      passwordRecoveryHint: 'Use la recuperación de contraseña para establecer una.',
      contactAdministratorHint: 'Contacte con su administrador para recuperar el acceso.',
    },
    signInCode: {
      title: 'Introduzca el código',
      description:
        'Hemos enviado un código de seis dígitos a {{email}}. Deja de funcionar 10 minutos después de enviarse.',
      code: 'Código de acceso',
      submit: 'Iniciar sesión',
      resend: 'Enviar otro código',
      backToSignIn: 'Volver al inicio de sesión',
      invalidCode: 'El código tiene 6 dígitos',
      codeResent: 'Hemos enviado un código nuevo. El anterior ya no funciona.',
    },
    signInAuthenticatorCode: {
      title: 'Introduzca el código de la aplicación',
      description:
        'Abra su aplicación de autenticación e introduzca el código de seis dígitos de Databasus.',
      recoveryDescription:
        'Introduzca uno de los códigos de recuperación que guardó al conectar la aplicación.',
      submit: 'Iniciar sesión',
      backToSignIn: 'Volver al inicio de sesión',
    },
    signInAuthenticatorSetup: {
      title: 'Conecte una aplicación de autenticación',
      description:
        'Esta instancia exige una aplicación de autenticación para iniciar sesión. Conecte una ahora para continuar.',
      submit: 'Confirmar',
      backToSignIn: 'Volver al inicio de sesión',
    },
    invitation: {
      title: 'Únete al espacio de trabajo {{workspaceName}}',
      notFound: 'Invitación no encontrada o caducada',
      askForNewLink: 'Pide un enlace nuevo a la persona que te invitó.',
      toSignIn: 'Ir al inicio de sesión',
    },
    signUp: {
      title: 'Registro',
      namePlaceholder: 'Juan Pérez',
      submit: 'Registrarse',
      administersInstance: 'Esta es la primera cuenta de esta instancia, así que la administrará.',
      hasAccount: '¿Ya tiene cuenta? <signInLink>Inicie sesión</signInLink>',
    },
    requestPasswordReset: {
      title: 'Restablecer contraseña',
      description:
        'Introduzca su correo electrónico y le enviaremos un código para restablecer la contraseña.',
      submit: 'Enviar código',
      codeSent: 'Si el correo electrónico existe, se ha enviado un código de restablecimiento',
      rememberPassword: '¿Recuerda su contraseña? <signInLink>Inicie sesión</signInLink>',
    },
    resetPassword: {
      title: 'Restablecer contraseña',
      description: 'Introduzca el código que recibió por correo electrónico y su nueva contraseña.',
      code: 'Código de restablecimiento',
      confirmPassword: 'Confirmar contraseña',
      submit: 'Restablecer contraseña',
      invalidCode: 'El código debe tener 6 dígitos',
      succeeded: 'Contraseña restablecida. Redirigiendo al inicio de sesión...',
      noCode: '¿No recibió el código? <requestCodeLink>Solicite uno nuevo</requestCodeLink>',
      backToSignIn: 'Volver al inicio de sesión',
    },
    profile: {
      title: 'Perfil',
      information: 'Información del perfil',
      userId: 'ID de usuario',
      namePlaceholder: 'Introduzca su nombre',
      emailPlaceholder: 'Introduzca su correo electrónico',
      role: 'Rol',
      saveChanges: 'Guardar cambios',
      noChanges: 'No hay cambios que guardar',
      updated: 'Perfil actualizado',
      signOut: 'Cerrar sesión',
      apiTokens: {
        askYourAgent: 'Pídaselo a su agente de IA',
        orCopy: 'o copie el token',
        createdAt: 'Creado el {{date}}',
        title: 'Tokens de API',
        description:
          'Con un token, un agente de IA puede gestionar Databasus directamente en su nombre.',
        create: 'Crear token',
        empty: 'Aún no tiene tokens.',
        createTitle: 'Crear token de API',
        namePlaceholder: 'Token para Claude',
        created: 'Token de API creado',
        save: 'Este token solo se muestra una vez.',
        copy: 'Copiar token',
        copied: 'Copiado',
        copyFailed: 'No se pudo copiar el token. Cópielo manualmente.',
        unknown:
          'No se pudo confirmar la creación del token. Revise la lista antes de volver a intentarlo.',
        delete: 'Eliminar token',
        deleteTitle: '¿Eliminar el token «{{name}}»?',
        consequence: 'Las solicitudes con este token fallarán.',
      },
      devices: {
        title: 'Dispositivos',
        thisDevice: 'Este dispositivo',
        signedInAt: 'Sesión iniciada el {{date}}',
        activeNow: 'Activo ahora',
        activeAgo: 'Activo {{relativeTime}}',
        signOutEverywhere: 'Cerrar sesión en todos los dispositivos',
        signOutEverywhereTitle: '¿Cerrar sesión en todos los dispositivos?',
        signOutEverywhereDescription:
          'Tendrás que volver a iniciar sesión en cada dispositivo, incluido este.',
        kind: {
          iphone: 'iPhone',
          ipad: 'iPad',
          android: 'Android',
          windows: 'Windows',
          macos: 'macOS',
          linux: 'Linux',
          other: 'Otro dispositivo',
        },
      },
      changePassword: {
        title: 'Cambiar contraseña',
        newPasswordPlaceholder: 'Introduzca la nueva contraseña',
        confirmPassword: 'Confirmar nueva contraseña',
        confirmPasswordPlaceholder: 'Repita la nueva contraseña',
        passwordsDoNotMatch: 'Las contraseñas nuevas no coinciden',
        changing: 'Cambiando la contraseña...',
        submit: 'Cambiar contraseña',
        signInRequired: 'Contraseña cambiada. Vuelve a iniciar sesión con tu nueva contraseña.',
      },
      authenticatorApp: {
        title: 'Autenticación en dos pasos (2FA)',
        description:
          'Con una aplicación conectada, el inicio de sesión con contraseña pide un código de la aplicación en lugar de uno enviado por correo.',
        notConnected: 'No hay ninguna aplicación de autenticación conectada.',
        connectedAt: 'Conectada: {{time}}.',
        recoveryCodesLeft: 'Códigos de recuperación sin usar: {{count}}.',
        connect: 'Conectar aplicación',
        replace: 'Sustituir aplicación',
        regenerate: 'Obtener nuevos códigos de recuperación',
        disconnect: 'Desconectar aplicación',
        requiredByInstance:
          'Esta instancia exige una aplicación de autenticación, así que puede sustituirla, pero no desconectarla.',
        currentCode:
          'Para continuar, introduzca un código actual de su aplicación o un código de recuperación sin usar.',
        connectTitle: 'Conectar una aplicación de autenticación',
        replaceTitle: 'Sustituir la aplicación de autenticación',
        replaceDescription:
          'Al confirmar, la aplicación anterior y los códigos de recuperación anteriores dejan de funcionar.',
        regenerateTitle: 'Nuevos códigos de recuperación',
        regenerateDescription: 'Los códigos de recuperación anteriores dejan de funcionar.',
        disconnectTitle: 'Desconectar la aplicación de autenticación',
        disconnectDescription:
          'El inicio de sesión con contraseña dejará de pedir un código de la aplicación, y los códigos de recuperación dejarán de funcionar.',
        confirm: 'Confirmar',
        done: 'Listo',
        connected: 'Aplicación de autenticación conectada',
        disconnected: 'Aplicación de autenticación desconectada',
      },
    },
    list: {
      title: 'Usuarios de Databasus',
      loaded: 'Usuarios cargados: {{count}}',
      searchPlaceholder: 'Buscar por correo electrónico o nombre...',
      empty: 'No se encontraron usuarios.',
      allLoaded: 'Todos los usuarios cargados ({{count}} en total)',
      columns: {
        user: 'Usuario',
        systemRole: 'Rol en el sistema',
        isActive: '¿Activo?',
        created: 'Fecha de creación',
        authenticatorApp: 'Aplicación de autenticación',
      },
      authenticatorAppConnected: 'Conectada',
      authenticatorAppNotConnected: 'No conectada',
      resetAuthenticatorApp: 'Restablecer aplicación',
      resetAuthenticatorAppConfirmation:
        '¿Restablecer la aplicación de autenticación de {{email}}? Sus códigos de recuperación dejarán de funcionar. Si la instancia exige una aplicación, el usuario conectará una nueva en su próximo inicio de sesión.',
      authenticatorAppReset: 'Aplicación de autenticación restablecida',
      roleLabel: 'Rol:',
      activeLabel: 'Activo:',
      viewAuditLogs: 'Ver registros de auditoría',
      activated: 'Usuario activado',
      deactivated: 'Usuario desactivado',
      roleChanged: 'Rol del usuario cambiado',
    },
    auditLogs: {
      title: 'Registros de auditoría del usuario',
      empty: 'No hay registros de auditoría de este usuario.',
    },
  },
  verification: {
    triggers: {
      afterBackup: 'Después de la copia de seguridad',
      manual: 'Manual',
      scheduled: 'Programada',
    },
    notificationTypes: {
      verificationSuccess: 'Verificación superada',
      verificationFailed: 'Verificación fallida',
    },
    config: {
      scheduledVerification: 'Verificación programada',
      scheduledVerificationTooltip:
        'Restaura periódicamente la última copia de seguridad en un contenedor de Postgres efímero para comprobar que se puede restaurar. <docsLink>Cómo funciona</docsLink>',
      interval: 'Intervalo de verificación',
      afterBackup: 'Tras cada copia de seguridad',
      afterBackupHint:
        'Se ejecuta automáticamente después de cada copia de seguridad correcta. Si ya hay verificaciones pendientes en la cola, se cancelan para que la cola no crezca sin fin cuando las copias se hacen más rápido que las verificaciones.',
      afterBackupKinds: 'Tipos de copia',
      afterBackupKindsRequired: 'Elige al menos un tipo de copia',
      notifications: 'Notificaciones',
      noNotifications: 'Ninguna',
    },
    runs: {
      title: 'Verificaciones de restauración',
      description:
        'Cada fila es un intento de restaurar una copia de seguridad de esta base de datos en una base de datos temporal',
      noAgentsWarning:
        'No hay agentes de verificación registrados. Añada uno en los ajustes de Databasus, en la sección "Agentes de verificación". <docsLink>Más información</docsLink>',
      empty: 'Todavía no hay verificaciones de restauración',
      allLoaded: 'Todas las verificaciones cargadas ({{total}} en total)',
      attempt: 'intento {{attempt}}',
      restoreDuration: 'restauración: {{duration}}',
      durationTooltip: 'Tiempo de restauración + verificación informado por el agente.',
      walRange: 'Rango de WAL',
      restoredTo: 'Restaurado a {{time}}',
      databaseCount: 'Bases de datos: {{count}}',
      checksums: {
        verified: 'Sumas de comprobación de datos verificadas',
        disabledOnSource:
          'Las sumas de comprobación de datos están desactivadas en el origen y no se verificaron',
      },
      fields: {
        createdAt: 'Fecha de creación',
        trigger: 'Ejecución',
        duration: 'Duración',
        restoredCluster: 'Clúster restaurado',
        actions: 'Acciones',
      },
      actions: {
        cancel: 'Cancelar verificación',
        viewDetails: 'Ver detalles',
      },
      details: {
        title: 'Detalles de la verificación de restauración',
        cancellationReason: 'Motivo de la cancelación',
        diagnostic: {
          title: 'Detalles del error',
          truncated:
            'Se ha omitido parte del contenido intermedio para respetar el límite de 64 KB.',
          unavailable: 'No se guardó ningún diagnóstico detallado para esta verificación.',
          copied: 'Diagnóstico copiado',
          copyFailed: 'No se pudo copiar el diagnóstico. Selecciona y copia el texto manualmente.',
        },
        failure: 'Error',
        sections: {
          status: 'Estado',
          timeline: 'Cronología',
          results: 'Resultados y diagnóstico',
        },
        fields: {
          attempt: 'Intento',
          startedAt: 'Inicio',
          finishedAt: 'Fin',
          restoreDuration: 'Duración de la restauración',
          verifyDuration: 'Duración de la verificación',
          restoredDbSize: 'Tamaño de la BD restaurada',
          schemas: 'Esquemas',
          tables: 'Tablas',
          pgRestoreExitCode: 'Código de salida de pg_restore',
          restoredToAt: 'Restaurado a',
          databases: 'Bases de datos',
          checksums: 'Sumas de comprobación de datos',
        },
        tableStats: {
          title: 'Filas por tabla',
          empty: 'No hay estadísticas por tabla.',
          schema: 'Esquema',
          table: 'Tabla',
          rows: 'Filas',
        },
      },
    },
    agents: {
      title: 'Agentes de verificación',
      description:
        'Agentes que ejecutan verificaciones de restauración para confirmar que una copia de seguridad se puede restaurar (<docsLink>más información</docsLink>)',
      empty: 'Todavía no hay agentes registrados.',
      columns: {
        capacity: 'Capacidad',
        created: 'Fecha de creación',
      },
      capacity: {
        cpu: '{{count}} CPU',
        ram: '{{size}} de RAM',
        disk: '{{count}} GB de disco',
        jobs: 'trabajos: {{count}}',
        notReported: 'sin datos todavía',
      },
      actions: {
        viewInstallCommands: 'Ver comandos de instalación',
        rotateToken: 'Rotar token',
      },
      deleteConfirmation: '¿Eliminar este agente?',
      deleted: 'Agente "{{name}}" eliminado',
      copyFailed: 'No se pudo copiar',
      agentId: 'ID del agente:',
      create: {
        title: 'Crear agente de verificación',
        tokenNotice: 'Se generará un token que se mostrará una sola vez en la siguiente pantalla.',
        namePlaceholder: 'Nombre del agente',
        nameRequired: 'El nombre es obligatorio',
      },
      rotate: {
        title: 'Rotar token',
        description:
          'Al rotar el token de <agentName/>, el token actual deja de ser válido de inmediato. Cualquier agente que siga usando el token antiguo será rechazado en su siguiente heartbeat.',
      },
      token: {
        title: 'Token del agente',
        tokenFor: 'Token de <agentName/>:',
        shownOnce:
          'Se muestra una sola vez. Guárdelo en un lugar seguro: no podrá recuperarlo después.',
        confirmSaved: 'He guardado el token',
      },
      install: {
        title: 'Comandos de instalación',
        description:
          'Comandos de instalación de <agentName/>. Sustituya <tokenPlaceholder/> por el token que guardó al crear este agente o al rotar su token por última vez.',
        architecture: 'Arquitectura',
        stepInstall: 'Paso 1: instalar',
        stepLaunch: 'Paso 2: iniciar',
        capacityDefaults:
          'Los valores de capacidad de abajo son solo un punto de partida: ajuste <code>--max-cpu</code>, <code>--max-ram-mb</code>, <code>--max-disk-gb</code> y <code>--max-concurrent-jobs</code> a la máquina que ejecuta el agente.',
        afterInstallation: 'Después de la instalación',
        runsInBackground: 'Tras <code>start</code>, el agente se ejecuta en segundo plano',
        checkStatus: 'Ver el estado: <code>./verification-agent status</code>',
        viewLogs:
          'Ver los logs: <code>databasus-verification.log</code> en el directorio de trabajo',
        stop: 'Detener el agente: <code>./verification-agent stop</code>',
      },
    },
  },
  notifiers: {
    advancedSettings: 'Ajustes avanzados',
    types: {
      email: 'Correo electrónico',
      telegram: 'Telegram',
      webhook: 'Webhook',
      slack: 'Slack',
      discord: 'Discord',
      teams: 'Teams',
      mattermost: 'Mattermost',
    },
    notificationTypes: {
      all: 'Todas',
      backupSuccess: 'Copia de seguridad correcta',
      backupFailed: 'Copia de seguridad fallida',
      healthcheckSuccess: 'Comprobación de disponibilidad superada',
      healthcheckFailed: 'Comprobación de disponibilidad fallida',
      verificationSuccess: 'Verificación de restauración superada',
      verificationFailed: 'Verificación de restauración fallida',
    },
    mattermostDeliveryModes: {
      webhook: 'Webhook entrante',
      bot: 'Cuenta de bot',
    },
    list: {
      addNotifier: 'Añadir canal de notificación',
      searchPlaceholder: 'Buscar canal de notificación',
      noSearchResults: 'No se encontraron canales de notificación que coincidan con "{{query}}"',
      description:
        'Un canal de notificación es el lugar adonde se envían las notificaciones (correo electrónico, Slack, Telegram, etc.)',
      backToList: '← Volver a los canales de notificación',
    },
    card: {
      notifyTo: {
        email: 'Notificar por correo electrónico',
        telegram: 'Notificar por Telegram',
        webhook: 'Notificar por webhook',
        slack: 'Notificar por Slack',
        discord: 'Notificar por Discord',
        teams: 'Notificar por Teams',
        mattermost: 'Notificar por Mattermost',
      },
      hasSendError: 'Error de envío',
    },
    create: {
      namePlaceholder: 'Mi chat',
    },
    config: {
      namePlaceholder: 'Introduzca un nombre...',
      settingsTitle: 'Ajustes del canal de notificación',
      sendError: {
        title: 'Error de envío',
        errorLabel: 'Error:',
        clearHint: 'Para quitar este error, haga una de estas dos cosas:',
        clearBySendingTest:
          '- envíe una notificación de prueba con el botón de abajo (aunque ya haya cambiado los ajustes);',
        clearByNextNotification: '- espere a que la siguiente notificación se envíe sin errores;',
      },
      removeConfirmation:
        '¿Seguro que desea eliminar este canal de notificación? Esta acción no se puede deshacer.',
    },
    secretKeptPlaceholder: 'Guardado: déjelo vacío para conservarlo',
    testNotification: {
      send: 'Enviar notificación de prueba',
      notDelivered: 'El mensaje de prueba no se entregó: {{error}}',
      sent: {
        title: 'Notificación de prueba enviada',
        description: 'La notificación de prueba se envió correctamente',
      },
    },
    transfer: {
      title: 'Transferir el canal de notificación a otro espacio de trabajo',
      blockedByDatabases:
        'Algunas bases de datos usan este canal de notificación. Transfiera o elimine primero esas bases de datos.',
      description: 'Seleccione el espacio de trabajo al que transferir este canal de notificación.',
      targetWorkspace: 'Espacio de trabajo de destino',
      selectWorkspace: 'Seleccione un espacio de trabajo',
      submit: 'Transferir',
    },
    fields: {
      botToken: 'Token del bot',
      targetChatId: 'ID del chat de destino',
      webhookUrl: 'URL del webhook',
      channelId: 'ID del canal',
      skipTlsVerify: 'Omitir verificación TLS',
      skipTls: 'No verificar TLS',
    },
    email: {
      validation: {
        targetEmail: 'Introduce una dirección de correo válida',
        smtpHost: 'Introduce un servidor SMTP',
        smtpPort: 'Introduce un puerto entre 1 y 65535',
      },
      targetEmail: 'Correo electrónico de destino',
      targetEmailTooltip:
        'La dirección de correo electrónico en la que quiere recibir los mensajes',
      smtpHost: 'Host SMTP',
      smtpPort: 'Puerto SMTP',
      smtpUser: 'Usuario SMTP',
      smtpPassword: 'Contraseña SMTP',
      smtpPasswordPlaceholder: 'contraseña',
      from: 'Remitente',
      fromTooltip:
        'Opcional. Dirección del remitente, con o sin nombre: Acme Backups <noreply@example.com>. Si se deja vacía, se usa el usuario SMTP cuando es una dirección de correo y, si no, noreply@ con el host SMTP',
      fromAuto: '(automático)',
      skipTlsTooltip:
        'No verifica el certificado TLS. Active esta opción si su servidor SMTP usa un certificado autofirmado. Advertencia: esto reduce la seguridad.',
      security: 'Seguridad de la conexión',
      securityTooltip:
        'TLS cifra la conexión desde el principio y suele usarse en el puerto 465. STARTTLS cifra la conexión después de abrirla y falla si el servidor no lo admite. «Sin cifrado» envía la contraseña y los mensajes sin cifrar: úselo solo con un relé de confianza que no admita STARTTLS.',
      securityModes: {
        tls: 'TLS',
        starttls: 'STARTTLS',
        none: 'Sin cifrado',
      },
      heloName: 'Nombre de saludo',
      heloNamePlaceholder: 'Automático',
      heloNameTooltip:
        'El nombre con el que Databasus se presenta al servidor de correo (EHLO). Si se deja vacío, se usa el host de DATABASUS_URL o el nombre del equipo.',
    },
    telegram: {
      botTokenHelpLink: '¿Cómo obtener el token de API del bot de Telegram?',
      targetChatIdTooltip:
        'El chat en el que quiere recibir los mensajes (puede ser su chat privado o un grupo)',
      chatIdHelp: {
        toggle: '¿Cómo obtener el ID del chat de Telegram?',
        privateChat:
          'Para obtener el ID de su chat, escriba a <botLink>@getmyid_bot</botLink> en Telegram. <underline>Asegúrese de haber iniciado el chat con el bot</underline>',
        group:
          'Para obtener el ID de un chat de grupo, añada al grupo su bot y <botLink>@getmyid_bot</botLink> y escriba /start (verá el ID del chat)',
      },
      botApiUrl: 'URL de Bot API',
      botApiUrlTooltip:
        'Opcional. Un servidor propio de Telegram Bot API o un proxy inverso delante de la API de Telegram. Si lo deja vacío, se usa la API oficial de Telegram. Este servidor recibe el token del bot. Antes de usar un servidor propio, cierre la sesión del bot en la API oficial con el método logOut',
      useProxy: 'Usar proxy',
      useProxyTooltip: 'Usa un proxy para las solicitudes a la API de Telegram',
      proxy: 'Proxy',
      proxyUrl: 'URL del proxy',
      proxyUrlTooltip: 'Admite http, https, socks5 y socks5h. Puede incluir usuario y contraseña',
      sendToGroupTopic: 'Enviar a un tema del grupo',
      sendToGroupTopicTooltip:
        'Active esta opción para enviar los mensajes a un tema concreto de un chat de grupo',
      threadId: 'ID del tema',
      threadIdTooltip: 'El ID del tema al que se enviarán los mensajes',
      topicId: 'ID del tema',
      threadIdHelp: {
        steps:
          'Para obtener el ID del tema, abra el tema en su grupo de Telegram, toque su nombre en la parte superior y abra la información del tema. Copie el enlace del tema y tome el último número de la URL.',
        example:
          '<bold>Ejemplo:</bold> si el enlace del tema es <code>https://t.me/c/2831948048/3</code>, el ID del tema es <code>3</code>',
        note: '<bold>Nota:</bold> los temas solo funcionan en chats de grupo, no en chats privados.',
      },
    },
    webhook: {
      method: 'Método',
      sendOn: 'Cuándo enviar',
      sendOnPlaceholder: 'Seleccione los tipos de notificación',
      customHeaders: 'Cabeceras personalizadas',
      customHeadersTooltip:
        'Añada cabeceras HTTP personalizadas a la solicitud del webhook (p. ej., Authorization, X-API-Key)',
      savedHeadersHidden:
        '*Los valores de las cabeceras guardadas se ocultan. Deje un valor vacío para conservarlo',
      headers: 'Cabeceras',
      headerNamePlaceholder: 'Nombre de la cabecera',
      headerNameInvalid:
        "Use solo letras latinas, dígitos y los caracteres !#$%&'*+-.^_`|~. No se permiten espacios.",
      headerValuePlaceholder: 'Valor de la cabecera',
      addHeader: 'Añadir cabecera',
      hiddenHeaderValue: '(oculto)',
      bodyTemplate: {
        title: 'Plantilla del cuerpo',
        headingVariable: '<variable/> — título de la notificación',
        messageVariable: '<variable/> — texto de la notificación',
        invalidJsonFormat: 'Formato JSON no válido',
        invalidJson: 'JSON no válido',
      },
      exampleRequest: {
        title: 'Ejemplo de solicitud',
        headers: 'Cabeceras:',
      },
    },
    slack: {
      howToConnect: '¿Cómo conectar Slack (cómo obtener el token del bot y el ID del chat)?',
      testFailedHint:
        'Asegúrese de que el canal sea público o de que el bot se haya añadido al canal privado (con @invite) o al grupo. Para mensajes directos, use el User ID del perfil de Slack.',
    },
    discord: {
      channelWebhookUrl: 'URL del webhook del canal',
      howTo: {
        title: 'Cómo obtener la URL del webhook de Discord:',
        createChannel: '1. Cree o elija un canal de Discord',
        openChannelSettings: '2. Abra los ajustes del canal (icono del engranaje)',
        openIntegrations: '3. Vaya a Integraciones',
        createWebhook: '4. Cree un webhook nuevo',
        copyWebhookUrl: '5. Copie la URL del webhook',
        privacyNote: 'Nota: si hace falta, haga privado el canal',
      },
    },
    teams: {
      howToConnect: '¿Cómo conectar Microsoft Teams?',
      powerAutomateUrl: 'URL de Power Automate',
      powerAutomateUrlLabel: 'URL de Power Automate:',
      powerAutomateUrlTooltip:
        'Endpoint HTTP de su flujo de Power Automate (When an HTTP request is received)',
    },
    mattermost: {
      howToConnect: '¿Cómo conectar Mattermost?',
      connectVia: 'Conectar mediante',
      incomingWebhookUrl: 'URL del webhook entrante',
      serverUrl: 'URL del servidor',
      channelIdTooltip:
        'ID del canal de 26 caracteres, no su nombre. Abra el canal, haga clic en su nombre y elija View Info.',
      channel: 'Canal',
      showOptionalSettings: 'Mostrar ajustes opcionales',
      hideOptionalSettings: 'Ocultar ajustes opcionales',
      channelOverride: 'Otro canal',
      channelOverrideTooltip:
        'Publica en este canal en lugar de en el canal para el que se creó el webhook. Mattermost lo ignora si el webhook está restringido a un canal.',
      postAsUsername: 'Publicar con el nombre de usuario',
      postAsUsernameTooltip:
        'Requiere activar Enable integrations to override usernames en la consola del sistema de Mattermost; si no, se ignora.',
      postAsIconUrl: 'Publicar con la URL del icono',
      postAsIconUrlTooltip:
        'Requiere activar Enable integrations to override profile picture icons en la consola del sistema de Mattermost; si no, se ignora.',
      skipTlsTooltip:
        'No verifica el certificado TLS. Active esta opción si su servidor de Mattermost usa un certificado autofirmado. Advertencia: esto reduce la seguridad.',
      webhookHowTo: {
        title: 'Cómo obtener la URL de un webhook entrante:',
        openIncomingWebhooks: '1. Menú principal → Integrations → Incoming Webhooks',
        addWebhook: '2. Pulse Add Incoming Webhook y elija el canal',
        copyUrl: '3. Copie la URL generada',
      },
      botHowTo: {
        title: 'Cómo obtener un token de bot:',
        addBotAccount: '1. Integrations → Bot Accounts → Add Bot Account',
        copyToken: '2. Copie el token, que solo se muestra una vez, justo después de crearlo',
        addBotToChannel: '3. Añada el bot al equipo y al canal',
      },
    },
  },
  backups: {
    cleanup: {
      pending: 'Eliminando archivos antiguos. Archivos pendientes: {{count}}.',
      retrying: 'Se reintentará la eliminación de archivos: {{count}}.',
      retryStatus: 'Actualizar estado',
    },
    storageSwitch: {
      warning:
        'Cambiar de almacenamiento elimina inmediatamente el historial de copias anterior y activa el nuevo almacenamiento. Los archivos antiguos se eliminan en segundo plano. Un almacenamiento inaccesible retrasa la limpieza. Eliminar explícitamente el almacenamiento anterior detiene la limpieza automática; los archivos restantes deben eliminarse manualmente. Las nuevas copias físicas comienzan con una FULL.',
    },
    storageRemoval: {
      backupsDeleted:
        'Se eliminarán los respaldos guardados en los almacenamientos quitados. La sincronización no ha terminado, así que las copias de seguridad que solo están en esos almacenamientos se eliminarán por completo. Copias de seguridad que se eliminarán: {{count}}.',
      copiesDeleted:
        'Se eliminarán los respaldos guardados en los almacenamientos quitados. Todas las copias de seguridad siguen en los demás almacenamientos.',
      physicalLosses:
        'Se eliminarán las copias de los respaldos y del WAL guardadas en los almacenamientos quitados. La sincronización no ha terminado, así que lo que solo está en esos almacenamientos se eliminará por completo.',
      fullBackupsDeleted: 'Copias de seguridad completas que se eliminarán: {{count}}.',
      incrementalBackupsDeleted: 'Copias de seguridad incrementales que se eliminarán: {{count}}.',
      walSegmentsDeleted: 'Segmentos de WAL que se eliminarán: {{count}}.',
      lostWalPeriods: 'Periodos en los que se perderá el WAL, del más reciente al más antiguo:',
      walPeriod: '{{from}} - {{to}}',
      confirm: 'Quitar almacenamientos y guardar',
    },
    encryption: {
      none: 'Ninguno',
      encrypted: 'Activado',
    },
    encryptionOptions: {
      none: 'Sin cifrado',
      encrypted: 'Cifrar los archivos de las copias de seguridad',
    },
    list: {
      copies: {
        stored: 'Guardada en {{storage}}',
        pending: 'En espera de copiarse a {{storage}}',
        failing: 'La copia a {{storage}} falla y se reintenta',
      },
      totalUsage: 'Uso total: {{size}}',
      title: 'Copias de seguridad',
      scheduledBackupsDisabled:
        'Las copias de seguridad programadas están desactivadas (puede volver a activarlas en la configuración de copias de seguridad)',
      empty: 'Todavía no hay copias de seguridad',
      allLoaded: 'Todas las copias de seguridad cargadas ({{count}} en total)',
      clickToSeeErrorDetails: 'Haga clic para ver los detalles del error',
      errorDetailsTitle: 'Detalles del error de la copia de seguridad',
      restoreTitle: 'Restaurar desde la copia de seguridad',
      columns: {
        createdAt: 'Fecha de creación',
        created: 'Fecha de creación',
        size: 'Tamaño',
        duration: 'Duración',
        actions: 'Acciones',
      },
      actions: {
        cancelBackup: 'Cancelar copia de seguridad',
        deleteBackup: 'Eliminar copia de seguridad',
      },
    },
    filters: {
      toggle: 'Filtros',
      allTypes: 'Todos los tipos',
      allStatuses: 'Todos los estados',
      before: 'Antes de',
    },
    config: {
      backupsEnabled: 'Copias de seguridad activadas',
      storage: 'Almacenamiento',
      createNewStorage: 'Crear almacenamiento',
      addStorageTitle: 'Añadir almacenamiento',
      storageList: 'Almacenamientos',
      addStorage: 'Añadir almacenamiento',
      primaryStorage: 'Principal',
      moveStorageUp: 'Subir {{storage}}',
      moveStorageDown: 'Bajar {{storage}}',
      removeStorage: 'Quitar {{storage}}',
      unknownStorage: 'Almacenamiento desconocido',
      noStorages: 'Sin almacenamiento',
      syncSummary: 'Copiadas {{stored}} de {{total}}',
      syncFailing: 'Copias con error: {{count}}',
      retrySyncStatus: 'Actualizar estado',
      storageDescription:
        'Un almacenamiento es el lugar donde se guardan las copias de seguridad (disco local, S3, etc.)',
      encryption: 'Cifrado',
      notifications: 'Notificaciones',
      noNotifications: 'Ninguna',
      gfs: {
        hourly: 'Horarias: {{count}}',
        daily: 'Diarias: {{count}}',
        weekly: 'Semanales: {{count}}',
        monthly: 'Mensuales: {{count}}',
        yearly: 'Anuales: {{count}}',
        notConfigured: 'Sin configurar',
      },
    },
    logical: {
      retentionPeriods: {
        day: '1 día',
        week: '1 semana',
        month: '1 mes',
        threeMonths: '3 meses',
        sixMonths: '6 meses',
        year: '1 año',
        twoYears: '2 años',
        threeYears: '3 años',
        fourYears: '4 años',
        fiveYears: '5 años',
        forever: 'Sin límite',
      },
      retentionPolicyTypes: {
        gfs: 'GFS (retención por períodos naturales)',
        timePeriod: 'Periodo de tiempo (últimos N días)',
        count: 'Cantidad (últimas N copias)',
      },
      notificationTypes: {
        backupSuccess: 'Copia de seguridad correcta',
        backupFailed: 'Copia de seguridad fallida',
      },
      list: {
        backupNow: 'Hacer copia',
        makeBackupNow: 'Hacer copia de seguridad ahora',
        encrypted: 'Cifrada',
        sizeTooltip:
          'Arriba: el tamaño del archivo comprimido de la copia de seguridad que realmente se guarda en el almacenamiento (local, S3, etc.). Abajo (en gris): el tamaño original sin comprimir de la base de datos en el momento de la copia. Las copias suelen comprimirse unas 5 veces.',
        databaseSize: '{{size}} (tamaño de la BD)',
        filesSize: '{{size}} sin comprimir',
        filesSizeTooltip:
          'Arriba: el archivo comprimido que guardamos en el almacenamiento (local, S3, etc.). Abajo (en gris): el tamaño de los archivos antes de comprimir. Los archivos multimedia y los ya comprimidos apenas se reducen.',
        deleteConfirmation: '¿Seguro que desea eliminar esta copia de seguridad?',
        actions: {
          restore: 'Restaurar desde la copia de seguridad',
          verifyRestore:
            'Verificar la restauración: un agente restaurará esta copia de seguridad en una base de datos temporal e informará del número de filas',
          download: {
            postgresql:
              'Descargar el archivo de la copia de seguridad. Se puede restaurar manualmente con pg_restore (formato custom)',
            mysql:
              'Descargar el archivo de la copia de seguridad. Se puede restaurar manualmente con el cliente mysql (volcado SQL)',
            mariadb:
              'Descargar el archivo de la copia de seguridad. Se puede restaurar manualmente con el cliente mariadb (volcado SQL)',
            mongodb:
              'Descargar el archivo de la copia de seguridad. Se puede restaurar manualmente con mongorestore (formato archive)',
            sqlite:
              'Descargar el archivo de la base de datos. Para restaurarla, detenga la aplicación y ponga el archivo descargado en lugar de su archivo de base de datos',
            files:
              'Descargar el archivo .tar.gz. Windows 11 y macOS lo abren con sus herramientas integradas; en Linux, extráigalo con tar -xzf como root para conservar propietarios y permisos',
            other: 'Descargar el archivo de la copia de seguridad',
          },
        },
        verifyRestore: {
          title: '¿Verificar la restauración?',
          description:
            'Un agente restaurará esta copia de seguridad en una base de datos temporal e informará del número de filas. Puede tardar un rato, según el tamaño de la copia. <docsLink>¿Cómo funciona?</docsLink>',
          queue: 'Poner en cola',
          queued: 'Verificación de restauración en cola',
        },
      },
      config: {
        interval: 'Intervalo de copia de seguridad',
        encryptionTooltip:
          'Si la copia de seguridad está cifrada, sus archivos en el almacenamiento (S3, local, etc.) no se pueden usar directamente. Puede restaurar las copias a través de Databasus o descargarlas sin cifrar con el botón "Descargar".',
        retentionPolicy: 'Política de retención',
        retention: {
          timePeriodTooltip:
            'Cuánto tiempo se conservan las copias de seguridad. Las copias más antiguas que este periodo se eliminan automáticamente.',
          count: 'Copias más recientes',
          countTooltip:
            'Conserva solo el número indicado de copias más recientes. Las copias más antiguas se eliminan automáticamente.',
          countValue: 'Copias más recientes: {{count}}',
          showGfsHint: '¿Qué es GFS (Grandfather-Father-Son)?',
          hideGfsHint: 'Ocultar',
          gfsHint: {
            summary:
              'GFS conserva las copias recientes y guarda algunas antiguas durante más tiempo.',
            selection:
              '<strong>Elija cuántas copias conservar</strong> por hora, día, semana, mes y año. Solo cuentan las copias correctas.',
            fileCount:
              '<strong>Una copia puede contar para varias opciones</strong>, por lo que el total de archivos puede variar.',
          },
          gfsTooltip:
            'GFS: horas y días naturales recientes, semanas, meses y años completos, y una candidata protegida del período actual.',
          gfsFields: {
            hourly: 'Copias horarias',
            daily: 'Copias diarias',
            weekly: 'Copias semanales',
            monthly: 'Copias mensuales',
            yearly: 'Copias anuales',
          },
        },
        advancedSettings: 'Ajustes avanzados',
        retryIfFailed: 'Reintentar la copia si falla',
        retryIfFailedShort: 'Reintentar si falla',
        retryIfFailedTooltip:
          'Reintenta automáticamente las copias de seguridad fallidas. Una copia puede fallar por problemas de red, del almacenamiento o porque la base de datos no esté disponible temporalmente.',
        maxFailedTries: 'Número máximo de intentos',
        maxFailedTriesTooltip:
          'Número máximo de reintentos de una copia fallida. Recibirá una notificación cuando fallen todos los intentos.',
      },
    },
    physical: {
      types: {
        full: 'Completa',
        incremental: 'Incremental',
        wal: 'WAL',
      },
      retentions: {
        chains: 'Cadenas',
        fullBackups: 'Copias completas',
        chainsAndFullBackups: 'Cadenas y copias completas',
      },
      fullBackupsPolicies: {
        lastN: 'Cantidad',
        gfs: 'GFS',
      },
      notificationTypes: {
        backupSuccess: 'Copia de seguridad correcta',
        backupFailed: 'Copia de seguridad fallida',
        chainBroken: 'Cadena rota',
        walGap: 'Hueco en el WAL',
      },
      list: {
        backUpNow: 'Hacer copia ahora',
        startRequirement:
          'Para iniciar una copia de seguridad, active las copias de seguridad y elija un almacenamiento en la configuración de copias de seguridad.',
        fullBackup: 'Copia completa',
        incrementalBackup: 'Copia incremental',
        restore: 'Restaurar',
        restoreFromThisBackup: 'Restaurar desde esta copia',
        pointInTimeRestoreTitle: 'Restauración a un punto en el tiempo',
        walRange: {
          from: 'Desde',
          to: 'Hasta',
          segments: 'Segmentos',
          gap: 'Hueco',
          gapBeforeTooltip:
            'Faltan segmentos WAL entre este rango y el anterior. La restauración a un punto en el tiempo no puede pasar por encima del hueco.',
        },
        deleteFullConfirmation:
          'Al eliminar esta copia completa se elimina toda su cadena (todas las incrementales que dependen de ella). Esta acción no se puede deshacer. ¿Continuar?',
        deleteIncrementalConfirmation:
          'Al eliminar esta copia incremental se eliminan todas las incrementales posteriores que dependen de ella. Esta acción no se puede deshacer. ¿Continuar?',
        actions: {
          verifyRestore:
            'Verificar la restauración: un agente restaurará esta copia de seguridad en un clúster temporal y lo comprobará',
        },
        verifyRestore: {
          title: '¿Verificar la restauración?',
          description:
            'Un agente restaurará esta copia de seguridad con su cadena en un clúster temporal y comprobará las sumas de comprobación de datos y que cada base de datos se abre. Puede tardar un rato, según el tamaño de la copia. <docsLink>¿Cómo funciona?</docsLink>',
          walDescription:
            'Un agente restaurará el clúster al último momento restaurable de este rango de WAL en un clúster temporal y comprobará las sumas de comprobación de datos y que cada base de datos se abre. La última transacción del rango no entra en ese momento. <docsLink>¿Cómo funciona?</docsLink>',
          queue: 'Poner en cola',
          queued: 'Verificación de restauración en cola',
        },
      },
      config: {
        fullBackupCadence: 'Frecuencia de las copias completas',
        incrementalBackupCadence: 'Frecuencia de las copias incrementales',
        incrementalMoreFrequent:
          'Las copias incrementales deben ejecutarse con más frecuencia que las completas.',
        encryptionTooltip:
          'Si las copias están cifradas, sus archivos en el almacenamiento no se pueden usar directamente. Puede restaurarlas a través de Databasus o descargarlas sin cifrar.',
        retention: 'Retención',
        fullBackupsOnlyRetention:
          'Esta base de datos solo guarda copias completas, así que la retención se aplica a ellas.',
        retentionOptions: {
          chains: 'Conservar las últimas N cadenas',
          chainsAndFullBackups: 'Conservar las últimas N cadenas y copias completas',
        },
        retentionHelp: {
          chain:
            'Una cadena es una copia completa más las incrementales (y el WAL transmitido) que dependen de ella. Para restaurar hacen falta la copia completa y todas las incrementales de su cadena.',
          chains:
            'Conserva solo las últimas N cadenas. Cuando una cadena queda fuera de ese límite, se eliminan su copia completa y todas sus incrementales: solo se puede restaurar dentro de las cadenas conservadas.',
          chainsAndFullBackups:
            'Conserva las últimas N cadenas para la recuperación a un punto en el tiempo reciente y, además, guarda copias completas independientes más antiguas según la política de abajo (GFS o últimas N) como puntos de restauración a largo plazo una vez eliminadas sus incrementales.',
        },
        chainsCount: 'Cadenas',
        chainsCountTooltip:
          'Número de cadenas de copias más recientes que se conservan. Una cadena es una copia completa más sus incrementales.',
        fullBackups: 'Copias completas',
        fullBackupsCount: 'Copias completas más recientes',
        gfsFields: {
          hourly: 'Horarias',
          daily: 'Diarias',
          weekly: 'Semanales',
          monthly: 'Mensuales',
          yearly: 'Anuales',
        },
        chainsKept: 'Cadenas conservadas',
        fullBackupsKept: 'Copias completas conservadas',
        fullBackupsCountValue: 'Más recientes: {{count}}',
        gfsHint: {
          summary:
            'GFS conserva las copias completas recientes y guarda algunas antiguas durante más tiempo.',
          selection:
            '<strong>Elija cuántas copias conservar</strong> por hora, día, semana, mes y año. Solo cuentan las copias correctas.',
          fileCount:
            '<strong>Una copia puede contar para varias opciones</strong>, por lo que el total de archivos puede variar.',
          scope:
            '<strong>GFS solo se aplica a las copias completas.</strong> Las incrementales y el WAL se gestionan por separado.',
        },
        gfsTooltip:
          'GFS: copias completas correctas de horas y días naturales recientes y períodos semanales, mensuales y anuales completos, más la candidata actual.',
      },
      restore: {
        errorHints: {
          downloadInProgress:
            'Ya tiene una descarga de copia de seguridad o restauración en curso. Espere a que termine y vuelva a intentarlo.',
          noRestorableBackup:
            'Ejecute una copia de seguridad completa, espere a que termine y vuelva a intentarlo.',
          targetTimeUnreachable:
            'No se puede llegar al momento solicitado: hay un hueco en el WAL o el momento está fuera del rango disponible. Elija otro momento o restaure el último punto disponible.',
        },
        backupIntro:
          'Comando de restauración de esta copia. Una copia completa solo necesita su propio archivo; una incremental necesita además su copia completa y todas las incrementales anteriores.',
        pointInTimeIntro:
          'Restauración a un punto en el tiempo. Elija el momento objetivo o déjelo vacío para restaurar el último punto disponible.',
        targetTime: 'Momento objetivo',
        latestAvailable: 'Último punto disponible',
        preparing: 'Preparando el comando de restauración...',
        linkExpiry:
          'El enlace de descarga es de un solo uso y caduca en 15 minutos. Si un comando falla con un error 401, vuelva a abrir este diálogo para generar uno nuevo.',
        copied: 'Copiado',
        methods: {
          label: 'Método de restauración',
          script: 'Con script',
          manual: 'Manual',
        },
        environments: {
          host: 'PostgreSQL en el host',
        },
        fields: {
          restoreDirectory: 'Directorio de restauración',
          pgBinPath: 'Ruta de bin de PostgreSQL',
          pgBinPathPlaceholder: '{{path}} (opcional)',
          pgImage: 'Imagen de PostgreSQL',
        },
        scriptTitles: {
          host: 'Ejecútelo en el host de restauración',
          docker: 'Ejecútelo donde haya Docker disponible',
        },
        manualSteps: {
          download: 'Descargue el paquete',
          extract: 'Extráigalo',
          verify: 'Verifique la transferencia',
          reconstruct: 'Reconstruya el directorio de datos',
          checkConfig: 'Revise los archivos de configuración del clúster',
          wireUpRecovery: 'Descomprima el WAL y configure la recuperación',
          recoveryParameters: 'Si la recuperación se detiene por la configuración de parámetros',
        },
        beforeYouRun: {
          title: 'Antes de ejecutar',
          host: {
            clientTools:
              'Instale las herramientas cliente de PostgreSQL {{version}}; si no están en el PATH, indique arriba la ruta de bin.',
            zstd: 'Se necesita zstd para descomprimir la copia.',
            zstdWithWal: 'Se necesita zstd para descomprimir la copia y su WAL.',
            emptyDirectory:
              'El directorio de restauración debe estar vacío y no puede ser el de un clúster en uso.',
          },
          docker: {
            image:
              'Use una imagen postgres:{{version}}: la versión mayor debe coincidir con la de origen.',
            hostTools:
              'El host necesita zstd, tar y curl: la descarga y toda la descompresión (la copia base) se hacen en el host, y en el contenedor solo se ejecuta pg_combinebackup, así que la imagen de postgres no necesita herramientas adicionales.',
            hostToolsWithWal:
              'El host necesita zstd, tar y curl: la descarga y toda la descompresión (la copia base y el WAL) se hacen en el host, y en el contenedor solo se ejecuta pg_combinebackup, así que la imagen de postgres no necesita herramientas adicionales.',
          },
        },
        afterItFinishes: {
          title: 'Cuando termine',
          host: {
            clusterLocation: 'El clúster está en <dataDir/>.',
            changeOwner: 'Como root, cambie el propietario: <command/>.',
            start: 'Inícielo como postgres: <command/>, o apunte data_directory a él.',
            walReplay:
              'PostgreSQL reproduce el WAL y se promociona: consulte el log para ver cuándo termina la recuperación.',
          },
          docker: {
            clusterLocation: '<dataDir/> en el host es el clúster restaurado.',
            volumeMount:
              'PostgreSQL {{version}} guarda su directorio de datos en <dataDir/>, dentro del volumen <volumeDir/>. Monte el directorio de salida como raíz de ese volumen; es lo que espera un docker-compose con <code>./pgdata:/var/lib/postgresql</code>:',
            dataDirectoryMount:
              'Monte el clúster con un bind mount en el directorio de datos de la imagen <dataDir/>:',
            ownership:
              'El propietario debe coincidir con el uid de postgres dentro de la imagen (999 en la oficial).',
          },
          missingConfigFiles:
            'Una copia base solo copia el directorio de datos. Si su PostgreSQL de origen guarda la configuración fuera de él (la estructura de Debian/Ubuntu, <configDir/>), <code>postgresql.conf</code>, <code>pg_hba.conf</code> y <code>pg_ident.conf</code> no están en la copia y el servidor no arrancará. Consulte sus rutas reales en el origen con <code>psql -Atc "SHOW config_file"</code>, copie los tres archivos, comente <code>data_directory</code>, <code>hba_file</code>, <code>ident_file</code>, <code>external_pid_file</code> y las líneas <code>ssl</code> / <code>ssl_*</code>, cree <code>conf.d</code> y, para un contenedor, establezca <code>listen_addresses = \'*\'</code>. Si esos archivos están y el error persiste, lo que está mal es el directorio montado, no la configuración.',
        },
      },
      monitoring: {
        periods: {
          hour: 'Última hora',
          day: 'Último día',
          week: 'Última semana',
        },
        levels: {
          notStreaming: 'El guardado continuo de cambios está desactivado',
          collectingData: 'Recopilando datos',
          broken: 'Algo está roto',
          needsAttention: 'Algo requiere atención',
          healthy: 'Todo está en orden',
        },
        reasonLevels: {
          broken: 'Roto',
          needsAttention: 'Requiere atención',
          info: 'Para su información',
        },
        banner: {
          collectingDataDescription:
            'El streaming ha comenzado; las primeras cifras aparecerán en menos de un minuto.',
          notStreamingDescription:
            'Las copias de seguridad están desactivadas o no hay ningún almacenamiento seleccionado. Puede activarlo en la <configLink>configuración</configLink>.',
          cannotConfirm: 'No se puede confirmar el estado actual',
          cannotConfirmDescription: 'Último estado conocido: {{level}}, hace {{duration}}.',
          measuredAgo: 'Medido hace {{duration}}',
          healthyHeadline: 'Todos los cambios se están guardando',
          restoreUpTo:
            'Puede restaurar la base de datos a cualquier momento hasta {{moment}} (hace {{age}}).',
          restoreOnlyUpTo:
            'Hasta que termine una nueva copia completa, solo puede restaurar la base de datos hasta {{moment}} (hace {{age}}).',
          restoreFromUpTo:
            'Puede restaurar la base de datos a cualquier momento desde {{from}} hasta {{moment}} (hace {{age}}).',
          restoreFromUpToWithoutAge:
            'Puede restaurar la base de datos a cualquier momento desde {{from}} hasta {{moment}}.',
          restoreUpToWithoutAge:
            'Puede restaurar la base de datos a cualquier momento hasta {{moment}}.',
          restoreOnlyUpToWithoutAge:
            'Hasta que termine una nueva copia completa, solo puede restaurar la base de datos hasta {{moment}}.',
          restoreNothingPending:
            'No se puede restaurar nada hasta que termine la primera copia completa. Ya está en camino.',
          restoreNothing:
            'Todavía no se puede restaurar nada, porque ninguna copia completa ha terminado.',
          startFullBackup: 'Iniciar copia completa',
          fullBackupRequested: 'Copia completa solicitada.',
          notMeasuredYet: 'Aún no hay mediciones',
          refreshFailed:
            'No se pudieron actualizar los datos. Se siguen mostrando las últimas cifras recibidas y el próximo intento será en 30 segundos.',
        },
        keepingUp: {
          keepingUp:
            'Databasus guarda los cambios tan rápido como la base de datos los escribe: {{writeRate}} escritos, {{archiveRate}} guardados.',
          fallingBehind:
            'La base de datos escribe cambios más rápido de lo que Databasus los guarda, unos {{differenceRate}} más: {{writeRate}} frente a {{archiveRate}}.',
          fallingBehindBacklog:
            'Quedan {{unsavedAmount}} sin guardar, y esa cantidad crece unos {{growthPerHour}} por hora.',
          catchingUp:
            'Databasus está guardando los cambios acumulados: quedan {{unsavedAmount}}, lo que llevará unos {{duration}}.',
          catchingUpWithoutEstimate:
            'Databasus está guardando los cambios acumulados: quedan {{unsavedAmount}}.',
          idle: 'La base de datos apenas escribe; los cambios nuevos llegan al almacenamiento en pocos minutos.',
          rebuildConsequence:
            'A este ritmo, Databasus empezará una nueva cadena de copias de seguridad con una copia completa en unos {{duration}}.',
          limitConsequence:
            'A este ritmo, la base de datos eliminará cambios que Databasus aún no ha recibido en unos {{duration}}.',
        },
        reasons: {
          systemIdentifierMismatch: {
            title: 'La dirección lleva a otro clúster',
            whatHappened:
              'Databasus dejó de recibir cambios porque la dirección lleva a otro clúster PostgreSQL. Las copias existentes se conservan.',
            whatToDo:
              'Restablezca la ruta al clúster original. Databasus reintenta automáticamente y quita este error cuando se reanuda el flujo verificado. Un clúster de otra versión mayor de PostgreSQL compatible, como uno actualizado con pg_upgrade, se adopta automáticamente.',
          },
          streamingStopped: {
            title: 'El guardado se ha detenido',
            whatHappened: 'Databasus dejó de recibir cambios hace {{duration}}.',
            whatToDo:
              'Databasus lo vuelve a intentar por sí mismo. Si esto se prolonga, revise los registros de Databasus.',
          },
          sourceUnreachable: {
            title: 'La base de datos no está accesible',
            whatHappened: 'Databasus lleva {{duration}} sin poder conectarse a la base de datos.',
            whatToDo:
              'Compruebe que el servidor de la base de datos está en marcha y es accesible desde Databasus.',
          },
          walChainBroken: {
            title: 'Se perdieron cambios entre copias de seguridad',
            whatHappened:
              'Parte del historial de cambios nunca llegó al almacenamiento, por lo que los cambios posteriores no se pueden restaurar.',
            whatToDo: 'Inicie una copia de seguridad completa en la pestaña Copias de seguridad.',
            whatToDoPending:
              'Ya se está haciendo una nueva copia de seguridad completa. Puede seguirla en la pestaña Copias de seguridad.',
          },
          slotMissing: {
            title: 'La base de datos dejó de conservar cambios',
            whatHappened:
              'La base de datos ya no conserva cambios para Databasus: la reserva que Databasus creó en ella ha desaparecido.',
            whatToDo:
              'Databasus restablece la reserva cuando el streaming se reinicia, pero los cambios hechos entretanto se pierden. Inicie una copia de seguridad completa en la pestaña Copias de seguridad y compruebe que nadie elimina la reserva en la base de datos.',
            whatToDoPending:
              'Databasus restablece la reserva cuando el streaming se reinicia, y ya se está haciendo una nueva copia de seguridad completa. Compruebe que nadie elimina la reserva en la base de datos.',
          },
          slotLost: {
            title: 'La base de datos eliminó cambios sin guardar',
            whatHappened: 'La base de datos eliminó cambios que Databasus aún no había recibido.',
            whatToDo:
              'Databasus vuelve a empezar por sí mismo con una nueva copia de seguridad completa. Para evitarlo la próxima vez, acelere el guardado o permita que la base de datos conserve más cambios.',
          },
          archiveNotAdvancing: {
            title: 'Los cambios no llegan al almacenamiento',
            whatHappened:
              'Hace {{duration}} que no llegan cambios nuevos al almacenamiento, aunque la base de datos sigue escribiendo.',
            whatToDo: 'Compruebe que el almacenamiento es accesible y tiene espacio libre.',
          },
          archiveSlowerThanSource: {
            title: 'El guardado es demasiado lento',
            whatHappened:
              'La base de datos escribe más rápido de lo que Databasus guarda; lo pendiente creció {{amount}} en 10 minutos.',
            whatToDo:
              'Compruebe la velocidad de la red hasta el almacenamiento o acerque el almacenamiento a Databasus.',
          },
          slotKeepsExtraWal: {
            title: 'La base de datos conserva cambios de más',
            whatHappened:
              'Desde hace {{duration}} la base de datos conserva para Databasus más registro de cambios de lo habitual, y la cantidad sigue creciendo.',
            whatToDo:
              'Asegúrese de que el servidor de la base de datos tiene espacio libre en disco.',
          },
          slotLimitApproaching: {
            title: 'Pronto se eliminarán cambios sin guardar',
            whatHappened:
              'A este ritmo, la base de datos eliminará cambios que Databasus aún no ha recibido en unos {{duration}}.',
            whatToDo:
              'Acelere el guardado o aumente <code>max_slot_wal_keep_size</code> en la base de datos.',
          },
          nearSlotRebuild: {
            title: 'A punto de empezar de nuevo',
            whatHappened:
              'Los cambios que Databasus aún no ha recibido alcanzan {{amount}} de los {{limit}} con los que Databasus vuelve a empezar desde una copia completa.',
            whatToDo:
              'Acelere el guardado o aumente el límite en la configuración de copias de seguridad.',
          },
          localQueueFilling: {
            title: 'El búfer de Databasus se está llenando',
            whatHappened: 'El búfer de Databasus contiene {{amount}} de {{limit}}.',
            whatToDo:
              'Databasus pausa la recepción por sí mismo cuando el búfer se llena. Compruebe la velocidad del almacenamiento.',
          },
          frequentRestarts: {
            title: 'La recepción se reinicia a menudo',
            whatHappened: 'Reinicios de la recepción en la última hora: {{count}}.',
            whatToDo: 'Busque la causa en los registros de Databasus.',
          },
          forcedRotationRefused: {
            title: 'Los periodos tranquilos llegan tarde al almacenamiento',
            whatHappened:
              'La base de datos se niega a cerrar a tiempo su archivo de cambios, así que los cambios de los periodos tranquilos llegan más tarde al almacenamiento.',
            whatToDo:
              'Conceda al usuario de las copias de seguridad permiso para ejecutar <code>pg_switch_wal()</code>.',
          },
        },
        notices: {
          noSlotWalLimit: {
            title: 'Sin límite para los cambios conservados',
            whatHappened: 'La base de datos conserva cambios para Databasus sin límite.',
            whatToDo:
              'Un límite protege el disco del servidor de la base de datos si Databasus se detiene durante mucho tiempo. A cambio, al alcanzarlo se necesita una nueva copia de seguridad completa. Se configura con <code>max_slot_wal_keep_size</code>.',
          },
          slotKeepsExtraWalSteadily: {
            title: 'La base de datos conserva cambios de más',
            whatHappened:
              'La base de datos conserva para Databasus más registro de cambios de lo habitual.',
            whatToDo:
              'Es normal con carga alta. No hace falta hacer nada mientras la cantidad no crezca.',
          },
          noFullBackupYet: {
            title: 'Aún no hay copia de seguridad completa',
            whatHappened:
              'La primera copia de seguridad completa aún no ha terminado, así que los cambios guardados todavía no se pueden restaurar.',
            whatToDo: 'Espere a que termine o iníciela en la pestaña Copias de seguridad.',
          },
        },
        figures: {
          lastSaved: 'Último cambio guardado',
          waitingToBeSaved: 'Pendiente de guardar',
          notMeasured: 'Aún sin medir',
          averageHint: 'prom. 10 min',
        },
        restoreTimeline: {
          title: 'Qué puede restaurar',
          restorable: 'Se puede restaurar',
          lost: 'No se puede restaurar',
          notSavedYet: 'Aún no guardado en el almacenamiento',
          lostSentence:
            'No puede restaurar la base de datos a momentos entre {{from}} y {{to}}: esos cambios nunca llegaron al almacenamiento.',
          moreLost: 'Otros tramos que no se pueden restaurar: {{count}}.',
          range: '{{from}} – {{to}}',
        },
        technicalDetails: {
          title: 'Detalles técnicos',
        },
        path: {
          database: 'Base de datos',
          databasus: 'Databasus',
          storage: 'Almacenamiento',
          notReceivedYet: 'Aún no recibido por Databasus',
          rebuildLimit: 'Con {{amount}}, Databasus empieza una nueva cadena con una copia completa',
          allowanceLeft: 'Margen antes de que la base de datos elimine cambios: {{amount}}',
          nothingWaiting: 'Nada en espera',
          ratesCaption:
            'Las velocidades son promedios de los últimos 10 minutos; las cantidades son las de este momento. Una base de datos que escribe a ráfagas muestra una velocidad aunque no haya nada en espera.',
          waitingInBuffer: 'En espera en el búfer',
          pauseLimit: 'La recepción se pausa con {{amount}}',
          receivingPaused: 'Recepción en pausa',
          nothingSavedYet: 'Aún no se ha guardado nada',
          overLimit: 'Por encima del límite',
          ofLimit: '{{amount}} de {{limit}}',
          notSavedYetAmount: 'Aún no guardado en el almacenamiento: {{amount}}',
          unknownAmount: 'Desconocido',
        },
        tooltips: {
          notSavedYet:
            'Cambios que la base de datos ha escrito y que aún no están en el almacenamiento: los que Databasus no ha recibido más los que esperan en su búfer. Nombre técnico: WAL sin archivar.',
          notReceivedYet:
            'Cambios que la base de datos conserva para Databasus porque Databasus aún no los ha recibido. Nombre técnico: retraso del slot de replicación.',
          rebuildLimit:
            'Al superar esta cantidad, Databasus elimina el slot de replicación y empieza una nueva cadena de copias de seguridad para que no se llene el disco del servidor de la base de datos. Nombre técnico: umbral de retraso de WAL.',
          allowanceLeft:
            'Cuánto más puede escribir la base de datos antes de eliminar cambios que Databasus no ha recibido. Nombre técnico: safe_wal_size, limitado por max_slot_wal_keep_size.',
          waitingInBuffer:
            'Cambios que Databasus ha recibido pero aún no ha guardado en el almacenamiento. Nombre técnico: cola local de WAL.',
          pauseLimit:
            'Cuando el búfer alcanza este tamaño, Databasus pausa la recepción hasta que se vacía. Nombre técnico: límite superior de contrapresión.',
          lastSaved:
            'Cuándo llegó al almacenamiento el archivo de cambios más reciente. Nombre técnico: último segmento de WAL archivado.',
          writeRate:
            'A qué velocidad escribe cambios la base de datos, de media en los últimos 10 minutos. Nombre técnico: velocidad de escritura de WAL.',
          saveRate:
            'A qué velocidad guarda Databasus los cambios en el almacenamiento, de media en los últimos 10 minutos. Nombre técnico: velocidad de archivado de WAL.',
        },
        charts: {
          keepingUpTitle: '¿Databasus va al día?',
          unsavedTitle: '¿Cuánto queda sin guardar?',
          unsavedSubtitle: 'Incluye lo que Databasus aún no ha recibido',
          bufferTitle: 'Búfer de Databasus',
          databaseWrites: 'Escritura de la base de datos',
          savedToStorage: 'Guardado en el almacenamiento',
          notSavedYet: 'Aún no en el almacenamiento',
          notReceivedYet: 'Aún no recibido por Databasus',
          waitingInBuffer: 'En espera en el búfer',
          pauseLimit: 'Aquí se pausa la recepción',
          restarts: 'Reinicios',
          pauses: 'Pausas',
          notEnoughData:
            'Todavía no hay datos suficientes para este período. Puede que un período más corto ya tenga gráfico.',
          dataSince: 'Datos desde {{time}}',
          noMeasurements: 'Sin mediciones desde {{from}} hasta {{to}}.',
          perSecond: '{{amount}}/s',
        },
        details: {
          slotStatus: 'Estado del slot (wal_status)',
          allowance: 'Margen restante (safe_wal_size)',
          noLimit: 'Sin límite',
          averageSegmentWrite: 'Escritura media de un segmento',
          longestSegmentWrite: 'Escritura más larga de un segmento',
          uploadConcurrency: 'Subidas simultáneas',
          walToStoredRatio: 'Relación entre WAL y tamaño guardado',
          walSegmentSize: 'Tamaño del segmento de WAL',
          sessionStart: 'Inicio de la sesión de streaming',
          streamerState: 'Estado del streamer',
          sourceState: 'Estado del origen',
          restartsLastHour: 'Reinicios en la última hora',
          milliseconds: '{{value}} ms',
          notAvailable: 'No disponible',
          streamerStates: {
            running: 'En marcha',
            notRunning: 'Detenido',
            notStarted: 'Aún no iniciado',
          },
          sourceStates: {
            reachable: 'Accesible',
            unreachable: 'No accesible',
            slotMissing: 'Accesible, sin slot de replicación',
          },
        },
        storageRestorability: {
          title: 'Hasta dónde restaura cada almacenamiento por sí solo',
          upToBehind: 'Hasta {{moment}}, {{duration}} por detrás',
          upTo: 'Hasta {{moment}}',
          notRestorable:
            'Todavía no se puede restaurar la base de datos solo desde este almacenamiento',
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
    title: 'Copias de seguridad de Databasus',
    description:
      'Guarda Databasus en sí: usuarios, configuración, conexiones a bases de datos y la lista de copias de seguridad. Si este servidor falla, podrá recuperar Databasus desde estas copias en otro servidor.',
    retainSeparately:
      'Para recuperar Databasus necesita un archivo de copia de seguridad de Databasus y la clave maestra con la que se cifró. Guarde la clave y el acceso a al menos un almacenamiento de destino fuera de este servidor.',
    health: {
      notConfigured: 'Sin configurar',
      initializing: 'Esperando la primera copia',
      healthy: 'Protegido',
      partial: 'Protegido parcialmente',
      failed: 'Con fallos',
      overdue: 'Atrasado',
      stopped: 'Detenido',
      resuming: 'Reanudando',
    },
    status: {
      titles: {
        notConfigured: 'Databasus no tiene copias de seguridad',
        initializing: 'Esperando la primera copia de seguridad de Databasus',
        healthy: 'Databasus tiene copias de seguridad',
        partial: 'Algunos almacenamientos no tienen una copia reciente de Databasus',
        failed: 'Las copias de seguridad de Databasus están fallando',
        overdue: 'Una copia de seguridad de Databasus está atrasada',
        stopped: 'Las copias de seguridad de Databasus están detenidas',
        resuming: 'Las copias de seguridad de Databasus se están reanudando',
      },
      lastBackup: 'Última copia de seguridad <time/>',
      noSuccessfulBackup: 'Todavía no hay ninguna copia de seguridad correcta.',
      storageError: '{{storage}}: {{error}}',
      refreshFailed: 'No se pudo actualizar el estado, así que puede no estar al día: {{reason}}',
    },
    incidents: {
      failed: 'Las copias de seguridad de Databasus están fallando',
      partial:
        'Algunos destinos de las copias de seguridad de Databasus no tienen una copia reciente',
      overdue: 'Una copia de seguridad de Databasus está atrasada',
      stopped:
        'Las copias de seguridad de Databasus están detenidas porque ningún almacenamiento las recibe',
      since: 'Desde {{time}}',
      mailFailed: 'No se pudo enviar el correo sobre este problema: {{error}}',
    },
    setup: {
      description: 'Elija un almacenamiento para empezar a hacer copias de seguridad de Databasus.',
      start: 'Configurar copias de seguridad',
    },
    smtp: {
      missingTitle: 'El servidor de correo no está configurado',
      missingDescription:
        'Para enviar correos sobre copias de seguridad de Databasus fallidas o atrasadas hace falta el servidor de correo del sistema.',
      configure: 'Configurar SMTP',
      addressMissing:
        'Su cuenta no tiene una dirección de correo que pueda recibir alertas. Añádala en su perfil.',
    },
    destinations: {
      everyStorage: 'Hacer copias en todos los almacenamientos',
      everyStorageDescription:
        'Incluidos los almacenamientos que los miembros de los espacios de trabajo añadan después. Es seguro: la copia de seguridad está cifrada con la clave maestra.',
      excludedPicker: 'Excepto estos almacenamientos',
      excludedPickerPlaceholder: 'Seleccione los almacenamientos que quedan fuera',
      picker: 'Almacenamientos de destino',
      pickerPlaceholder: 'Seleccione almacenamientos',
      choice: '{{storage}} ({{workspace}}, {{provider}})',
      none: 'Ningún almacenamiento recibe las copias de seguridad de Databasus, así que no se hacen copias de seguridad de Databasus.',
      unknownStorage: 'Almacenamiento desconocido',
      storageInWorkspace: '<storage/> <details>(espacio de trabajo: <workspace/>)</details>',
      lastSuccess: 'Última copia correcta: {{time}}',
      remove: 'Quitar {{storage}}',
      create: 'Crear un almacenamiento',
      localWarning:
        'Un almacenamiento local está en el mismo servidor, así que no le protege si pierde este servidor.',
    },
    createDestination: {
      title: 'Crear un almacenamiento de destino',
      workspace: 'Espacio de trabajo del nuevo almacenamiento',
      newWorkspace: 'Crear un espacio de trabajo nuevo',
      createWorkspace: 'Crear espacio de trabajo',
      continue: 'Continuar',
      storageStep:
        'El almacenamiento se crea en el espacio de trabajo {{workspace}} y se selecciona como destino.',
    },
    settings: {
      title: 'Configuración',
      storages: 'Almacenamientos',
      schedule: 'Programación de las copias de seguridad',
      retentionDays: 'Conservar copias, días',
      save: 'Guardar',
      saved: 'Configuración de las copias de seguridad de Databasus guardada',
      firstBackupRequested:
        'Configuración guardada. Ha comenzado la primera copia de seguridad de Databasus.',
      stopped:
        'Configuración guardada. Las copias de seguridad de Databasus están detenidas porque ningún almacenamiento las recibe.',
    },
    history: {
      copies: 'Copias en los almacenamientos',
      copyWithError: '{{storage}} ({{workspace}}): {{status}} - {{error}}',
      copyUnavailable:
        '{{storage}} ({{workspace}}): el almacenamiento se eliminó, así que la copia no está disponible',
      title: 'Copias de seguridad recientes',
      start: 'Hacer copia ahora',
      started: 'Copia de seguridad de Databasus iniciada',
      startNeedsDestination:
        'Seleccione y guarde un destino antes de iniciar una copia de seguridad.',
      empty: 'Todavía no hay copias de seguridad de Databasus.',
      copy: '{{storage}} ({{workspace}}): {{status}}',
      showAll: 'Mostrar todas',
      downloadBackup: 'Descargar la copia de seguridad del {{time}}',
      showMore: 'Mostrar más',
    },
    backupStatuses: {
      inProgress: 'En curso',
      completed: 'Correcta',
      partial: 'Parcialmente correcta',
      failed: 'Fallida',
      interrupted: 'Interrumpida',
    },
    copyStatuses: {
      pending: 'en espera',
      uploading: 'subiendo',
      retrying: 'reintentando',
      stored: 'guardada',
      failed: 'fallida',
      interrupted: 'interrumpida',
      deleted: 'eliminada',
    },
  },
  setupChoice: {
    title: '¿Cómo quiere empezar?',
    continueSetup: 'Continuar la configuración de Databasus',
    recover: 'Recuperar Databasus desde una copia de seguridad',
    later: 'También puede recuperar una copia más tarde en la configuración de Databasus.',
    fileHint: 'Elija el archivo .dbbackup de su almacenamiento de copias de seguridad.',
    combine: 'Cómo unir las partes de una copia',
    saveKey:
      'También se sustituirá la clave maestra actual. Guárdela antes si necesita abrir copias de esta instalación.',
  },
  instanceRecovery: {
    open: 'Recuperar desde una copia de seguridad',
    form: {
      title: 'Recuperar desde un archivo de copia de seguridad de Databasus',
      description:
        'Sustituye esta instalación por el estado guardado en una copia de seguridad de Databasus.',
      archive: 'Archivo de copia de seguridad de Databasus',
      archivePlaceholder: 'Elija o arrastre un archivo',
      archiveHint:
        'Descárguelo de las copias de seguridad recientes o tómelo de un almacenamiento.',
      archiveClear: 'Quitar el archivo',
      archiveMissing: 'Elija un archivo de copia de seguridad de Databasus.',
      masterKey: 'Clave maestra de la instalación de origen',
      masterKeyDescription:
        'Péguela exactamente como se guardó. La clave de esta instalación solo abre sus propias copias de seguridad.',
      masterKeyMissing: 'Introduzca la clave maestra.',
      upload: 'Subir y comprobar',
      uploading: 'Subiendo el archivo...',
      preparing: 'Comprobando y preparando la copia de seguridad de Databasus...',
      ready:
        'Detenga el servidor anterior de Databasus antes de continuar. De lo contrario, ambos servidores harán las mismas copias.',
      snapshot: 'Instantánea del {{time}}, creada con Databasus {{version}}.',
      releaseMismatch:
        'Este archivo se creó con Databasus {{sourceRelease}} y esta instalación ejecuta {{runningRelease}}. Recupérelo con Databasus {{sourceRelease}}.',
      correctAndRetry:
        'Esta instalación no se ha modificado. Elija otro archivo o corrija la clave e inténtelo de nuevo.',
      applying:
        'Databasus está restaurando la copia de seguridad y puede no estar disponible durante un momento. Esta página no significa que la recuperación haya terminado.',
      signInWithRestored:
        'Cuando aparezca la página de inicio de sesión, entre con una cuenta y una contraseña de la copia de seguridad de Databasus.',
    },
    apply: {
      title: 'Sustituir esta instalación',
      description:
        'Las cuentas, la configuración y el historial de copias de seguridad actuales se sustituyen por la instantánea. Los tokens personales de API de la instantánea volverán a funcionar, incluidos los eliminados desde entonces. Su sesión actual termina y deberá entrar con una cuenta de la copia de seguridad de Databasus.',
      confirmReplacement: 'Entiendo que el estado actual de esta instalación se sustituirá',
      submit: 'Sustituir esta instalación',
    },
    discardedCleanup:
      'Las escrituras y eliminaciones de archivos sin terminar de la instancia anterior se descartaron en lugar de repetirse: {{count}}. Puede que tenga que limpiar esos archivos manualmente.',
    restoredSignIn:
      'Databasus se ha recuperado desde una copia de seguridad. Inicie sesión con una cuenta y una contraseña de esa copia.',
    failures: {
      archiveInvalid:
        'El archivo no es una copia de seguridad de Databasus válida o la clave maestra no le corresponde.',
      archiveIncomplete: 'El archivo de copia de seguridad de Databasus está incompleto.',
      masterKeyInvalid:
        'La clave maestra no descifra este archivo de copia de seguridad de Databasus.',
      releaseMismatch: 'La copia de seguridad de Databasus se creó con otra versión de Databasus.',
      schemaIncompatible: 'Use la compilación de Databasus que creó esta copia o elija otra copia.',
      insufficientDiskSpace: 'Libere espacio en el servidor de Databasus y vuelva a intentarlo.',
      importFailed: 'Databasus no pudo importar esta copia. Vuelva a subirla o elija otra.',
      expired: 'La recuperación ha caducado. Vuelva a subir la copia.',
      quiescenceFailed:
        'Databasus no pudo detener todas las tareas. La instalación sigue intacta. Espere a que terminen y vuelva a subir la copia.',
      interrupted: 'Se interrumpió la recuperación. Vuelva a subir la copia.',
    },
  },
  authenticatorApp: {
    setup: {
      qrCodeAlt: 'Código QR para escanear con una aplicación de autenticación',
      scan: 'Escanee el código QR con una aplicación de autenticación, como Google Authenticator, Microsoft Authenticator o 1Password. Si la página se ha recargado, escanee el código más reciente.',
      secret: 'O introduzca esta clave a mano en la aplicación',
      copySecret: 'Copiar clave',
      secretCopied: 'Clave copiada',
      copyFailed: 'El navegador no ha permitido copiar. Escriba la clave a mano.',
    },
    code: {
      appCode: 'Código de la aplicación',
      recoveryCode: 'Código de recuperación',
      useRecoveryCode: 'Usar un código de recuperación',
      useAppCode: 'Usar un código de la aplicación',
      invalidAppCode: 'El código tiene 6 dígitos',
    },
    recoveryCodes: {
      title: 'Guarde sus códigos de recuperación',
      description:
        'Cada código sustituye una sola vez a un código de la aplicación, por ejemplo si pierde el teléfono. Solo se muestran ahora, así que guárdelos en un lugar seguro, como un gestor de contraseñas.',
      copy: 'Copiar códigos',
      copied: 'Códigos copiados',
      copyFailed: 'El navegador no ha permitido copiar. Descargue los códigos.',
      download: 'Descargar',
      saved: 'He guardado los códigos de recuperación',
    },
  },
  masterKey: {
    title: 'Clave maestra',
    open: 'Descargar la clave maestra',
    description:
      'Databasus cifra las copias de seguridad con esta clave. Si pierde este servidor, necesitará la clave para descifrar sus copias de seguridad (incluida la copia de seguridad del propio Databasus)',
    loading: 'Obteniendo la clave…',
    copy: 'Copiar',
    copied: 'Copiada',
    copyFailed: 'El navegador no permitió copiar. Descargue la clave en su lugar.',
    download: 'Descargar',
    downloaded: 'Descargada',
    codeRequired:
      'Esta instalación exige el inicio de sesión en dos pasos, así que confirme el acceso a la clave con un código enviado a su correo.',
    codeFailed: 'Si el código sigue sin llegar, copie la clave del servidor manualmente.',
    appCodeRequired:
      'Esta instalación exige el inicio de sesión en dos pasos, así que confirme el acceso con un código de su aplicación de autenticación o un código de recuperación sin usar.',
    proof: {
      sendCode: 'Enviarme un código de confirmación por correo',
      resendCode: 'Enviar un código nuevo',
      code: 'Código de confirmación',
      confirm: 'Continuar',
      wrongCode: 'El código no es correcto o ha caducado. Envíe uno nuevo.',
    },
    host: {
      toggle: 'Copiar la clave directamente desde el servidor',
      location:
        'También puede copiar el archivo de la clave desde el servidor: es <code>databasus-data/secret.key</code> en la carpeta donde instaló Databasus.',
    },
    onboarding: {
      title: 'Guarde la clave maestra',
      close: 'La guardé en un lugar seguro',
      closeIn: 'La guardé en un lugar seguro ({{seconds}})',
      stepOf: 'Paso {{step}} de {{total}}',
      next: 'Siguiente',
      nextIn: 'Siguiente ({{seconds}})',
      open: 'Abrir Databasus',
      openIn: 'Abrir Databasus ({{seconds}})',
      stagesLabel: 'Cómo transcurre la recuperación',
      language: {
        title: 'Elija el idioma de la interfaz',
        label: 'Idiomas de la interfaz',
      },
      legend: {
        databaseBackups: 'Copias de seguridad de la base de datos',
        databasusBackups: 'Copias de seguridad de Databasus',
      },
      scene: {
        storages: 'S3 / FTP / otros almacenamientos',
        server: 'Servidor',
        newServer: 'Servidor nuevo',
        masterKey: 'Su clave maestra',
        serverLost: 'Perdido',
        serverRestored: 'Restaurado',
        databaseRunning: 'En funcionamiento',
        databaseRestored: 'Restaurada',
        cloudLost: 'No disponible',
        cloud: 'Nube #{{number}}',
        regions: { america: 'América', europe: 'Europa' },
        providerExample: 'por ejemplo, {{provider}}',
      },
      serverLoss: {
        title:
          'Databasus hace copias de seguridad de sí mismo, así que puede restaurarlo en otro servidor',
        stages: {
          backups:
            'Databasus hace copias de seguridad de la base de datos y de sí mismo en los almacenamientos',
          serverLost: 'El servidor de Databasus cae y la base de datos sigue funcionando',
          newServer: 'Usted inicia un servidor nuevo',
          restore:
            'Databasus se restaura a sí mismo desde su copia de seguridad con su clave maestra',
          backupsContinue: 'Las copias de seguridad de la base de datos continúan',
        },
      },
      cloudLoss: {
        title:
          'Puede hacer copias de seguridad en 2 o más almacenamientos a la vez, para no depender de una sola nube o región',
        stages: {
          backups: 'Databasus hace copias de seguridad en ambas nubes',
          cloudLost: 'La nube #{{number}} cae junto con sus servidores',
          newServer: 'Usted inicia un servidor nuevo en la nube #{{number}}',
          databasusRestore:
            'Databasus se restaura a sí mismo desde su copia de seguridad con su clave maestra',
          databaseRestore: 'Databasus restaura la base de datos',
        },
      },
    },
  },
  instanceBackupNotices: {
    label: 'Aviso sobre las copias de seguridad de Databasus',
    resuming:
      'Databasus está reanudando sus copias de seguridad. No hay protección hasta que termine una copia nueva.',
    setup: 'Databasus no hace copias de seguridad de sí mismo',
    setupDescription:
      'Elija un almacenamiento para las copias de seguridad de Databasus, para poder restaurarlo si pierde este servidor',
    configure: 'Configurar',
    open: 'Abrir las copias de seguridad de Databasus',
    stale: 'No se pudo actualizar el estado.',
  },
  storages: {
    refreshingSettings: 'Actualizando la configuración del almacenamiento…',
    multipart: {
      details: 'Detalles técnicos',
      initiate:
        'No se pudo iniciar la segunda carga. Pida al administrador que compruebe si el bucket permite cargas por partes.',
      part: 'No se pudo enviar una parte del segundo archivo. Compruebe la conexión y los permisos de carga por partes.',
      complete:
        'No se pudo completar la segunda carga. Pida al administrador que compruebe si el bucket permite cargas por partes.',
      read: 'No se pudo verificar el segundo archivo de prueba. Pida al administrador que revise los permisos de lectura y compruebe si el archivo ha cambiado.',
    },
    lock: {
      label: 'Bloqueo de copias',
      days: 'días',
      hint: 'Indique los días solo si el bucket no tiene un periodo de protección predeterminado. Deje el campo vacío para usar las reglas del bucket sin verificar un mínimo.',
      invalid: 'Introduzca un número entero de días mayor que cero.',
      tooLong: 'El plazo es demasiado largo. Reduzca el número de días.',
      warning:
        'Ni los administradores pueden borrar los archivos antes de tiempo. Vaciar el campo o cancelar los cambios conserva los bloqueos existentes.',
      minimum: 'Protección mínima contra el borrado en días: {{days}}',
      rules: 'El bucket determina la protección contra el borrado',
      failed:
        'No se pudo verificar el plazo (días: {{days}}). Pida al administrador que revise el plazo predeterminado y los permisos.',
      clearing:
        'Vaciar el campo desactiva la verificación. Compruebe antes que las reglas sean suficientes.',
      requirements: 'Requisitos de S3',
    },
    usageUnavailable: 'No se pudo actualizar el espacio ocupado por las copias de seguridad.',
    cleanup: {
      title: 'La limpieza sigue en curso',
      warning:
        'Estamos eliminando archivos de copias de seguridad que ya no se necesitan, normalmente porque se eliminó una base de datos o se cambió su almacenamiento. La limpieza suele terminar pronto. Si elimina este almacenamiento ahora, la limpieza automática se detendrá y tendrá que eliminar manualmente los archivos de copias de seguridad restantes.',
      wait: 'Esperar',
      deleteAnyway: 'Eliminar de todos modos',
    },
    types: {
      local: 'Almacenamiento local',
      s3: 'S3',
      nas: 'NAS',
      azureBlob: 'Azure Blob Storage',
      ftp: 'FTP',
      sftp: 'SFTP',
    },
    s3StorageClasses: {
      default: 'Predeterminada (Standard)',
      standard: 'Standard',
      standardIa: 'Standard - Infrequent Access',
      onezoneIa: 'One Zone - Infrequent Access',
      intelligentTiering: 'Intelligent Tiering',
      reducedRedundancy: 'Reduced Redundancy',
      glacierIr: 'Glacier Instant Retrieval',
    },
    azureBlobAuthMethods: {
      accountKey: 'Clave de la cuenta',
      connectionString: 'Cadena de conexión',
    },
    sftpAuthMethods: {
      both: 'Contraseña y clave privada',
      password: 'Contraseña',
      privateKey: 'Clave privada',
    },
    list: {
      searchPlaceholder: 'Buscar almacenamiento',
      noSearchResults: 'No se encontraron almacenamientos que coincidan con "{{query}}"',
      addStorage: 'Añadir almacenamiento',
      description:
        'Un almacenamiento es el lugar donde se guardan las copias de seguridad (disco local, S3, etc.)',
      backToList: '← Volver a los almacenamientos',
    },
    card: {
      type: {
        local: 'Tipo: almacenamiento local',
        s3: 'Tipo: S3',
        nas: 'Tipo: NAS',
        azureBlob: 'Tipo: Azure Blob Storage',
        ftp: 'Tipo: FTP',
        sftp: 'Tipo: SFTP',
      },
    },
    config: {
      namePlaceholder: 'Introduzca un nombre...',
      settingsTitle: 'Ajustes del almacenamiento',
      removeConfirmation:
        '¿Seguro que desea eliminar este almacenamiento? Esta acción no se puede deshacer.',
      removeBlockedByBackups:
        'Una base de datos hace copias de seguridad en este almacenamiento o guarda copias en él. Primero quite el almacenamiento de la configuración de copias de seguridad de esa base de datos.',
      openDatabasusBackups: 'Abrir las copias de seguridad de Databasus',
    },
    actions: {
      testConnection: 'Probar conexión',
    },
    connectionTestSucceeded: {
      title: 'La conexión funciona',
      description: 'Conexión con el almacenamiento comprobada',
    },
    connectionTestFailed: 'La prueba del almacenamiento falló: {{error}}',
    transfer: {
      title: 'Transferir el almacenamiento a otro espacio de trabajo',
      blockedByDatabases:
        'Algunas bases de datos usan este almacenamiento. Transfiera o elimine primero esas bases de datos.',
      description: 'Seleccione el espacio de trabajo al que transferir este almacenamiento.',
      targetWorkspace: 'Espacio de trabajo de destino',
      selectWorkspace: 'Seleccione un espacio de trabajo',
      submit: 'Transferir',
    },
    fields: {
      path: 'Ruta',
      share: 'Recurso compartido',
      domain: 'Dominio',
      useSsl: 'Usar SSL',
      useSslTls: 'Usar SSL/TLS',
      skipTls: 'No verificar TLS',
      skipTlsVerify: 'Omitir verificación TLS',
      skipHostKey: 'No verificar clave de host',
      authMethod: 'Método de autenticación',
      privateKey: 'Clave privada',
      credentials: 'Credenciales',
      s3Bucket: 'Bucket de S3',
      region: 'Región',
      accessKey: 'Clave de acceso',
      secretKey: 'Clave secreta',
      endpoint: 'Endpoint',
      folderPrefix: 'Prefijo de carpeta',
      subPath: 'Subruta',
      prefix: 'Prefijo',
      blobPrefix: 'Prefijo de blobs',
      virtualHost: 'Host virtual',
      storageClass: 'Clase de almacenamiento',
      connection: 'Conexión',
      connectionString: 'Cadena de conexión',
      accountName: 'Nombre de la cuenta',
      accountKey: 'Clave de la cuenta',
      containerName: 'Nombre del contenedor',
      userToken: 'Token de usuario',
    },
    edit: {
      namePlaceholder: 'Mi almacenamiento',
      advancedSettings: 'Ajustes avanzados',
      optionalPlaceholder: '{{example}} (opcional)',
      usernamePlaceholder: 'usuario',
      passwordPlaceholder: 'contraseña',
      remotePathTooltip:
        'Ruta del directorio remoto en el que se guardan las copias de seguridad (opcional)',
      local: {
        sameMachineWarning:
          'Las copias se guardan en la máquina de Databasus y se pierden si esta falla. Recomendamos un almacenamiento en la nube, como S3',
        subPathTooltip:
          "Carpeta opcional dentro de la carpeta de datos para las copias de seguridad de este almacenamiento (p. ej., 'nfs/team-a'). No se puede cambiar después de crearlo (si no, se perderán las copias de seguridad).",
        folderHint: 'Las copias de seguridad se guardan en <folder/>',
        mountHint:
          'Para tenerlas en otro disco, monte ese disco en esta carpeta. Si no, se quedan en el disco de Databasus.',
      },
      s3: {
        cloudflareR2Guide: '¿Cómo usarlo con Cloudflare R2?',
        neonPaste: {
          title: 'Pegue las credenciales de {{service}}',
          hint: 'En Neon Console, pulse Connect, elija Storage y copie el bloque .env. Genere antes una credencial para que el bloque incluya las claves.',
          pasteFromClipboard: 'Pegar desde el portapapeles',
          orEnterManually: 'o introduzca los datos manualmente',
          clipboardEmpty: 'El portapapeles está vacío',
          clipboardReadFailed:
            'No se pudo leer el portapapeles. Revise los permisos del navegador.',
          parsed: 'Campos rellenados con las credenciales de Neon',
          parsedWithoutKeys:
            'Campos rellenados, pero el bloque no incluye las claves. Genere una credencial en Neon Console y vuelva a pegar el bloque.',
          notNeonCredentials: 'El texto no es un bloque de credenciales de Neon Object Storage',
          guide: '¿Cómo usarlo con Neon Object Storage?',
        },
        invalidHost: 'Introduzca la dirección del servidor S3.',
        invalidScheme: 'Empiece la dirección con http:// o https://.',
        removeCredentials: 'Elimine la @ y el nombre de usuario o la contraseña que la precedan.',
        removeSuffix: 'Elimine el signo ? o # y todo lo que le siga.',
        invalidPath:
          'Separe los segmentos con una sola barra y deje como máximo una al final. Use solo letras de A a Z y de a a z, dígitos y los caracteres -._~. Un segmento no puede constar solo de uno o dos puntos.',
        disableVirtualHosting: 'En «Ajustes avanzados», desmarque «Usar URL virtual-hosted».',
        invalidRegion:
          'Introduzca una región de AWS, como us-east-1, o deje el campo vacío para detectarla automáticamente.',
        endpointTooltip:
          'URL de un endpoint compatible con S3 (opcional; déjelo vacío para AWS S3)',
        prefixTooltip:
          "Prefijo opcional para las claves de todos los objetos (p. ej., 'backups/' o 'my_team/'). Puede no funcionar con algunos almacenamientos compatibles con S3. No se puede cambiar después de crearlo (si no, se perderán las copias de seguridad).",
        useVirtualHostedStyle: 'Usar URL virtual-hosted',
        virtualHostTooltip:
          'Usa URL de estilo virtual-hosted (bucket.s3.region.amazonaws.com) en lugar de path-style (s3.region.amazonaws.com/bucket). Puede ser necesario si aparecen errores de COS.',
        skipTls: 'No verificar TLS',
        skipTlsVerifyTooltip:
          'No verifica el certificado TLS. Active esta opción si su almacenamiento compatible con S3 usa un certificado autofirmado. Advertencia: esto reduce la seguridad.',
        storageClassTooltip:
          'Clase de almacenamiento de S3 para los objetos subidos. Déjela en el valor predeterminado para Standard. Algunos proveedores ofrecen clases más baratas, como One Zone IA. No use Glacier/Deep Archive: los archivos deben estar accesibles de inmediato para las restauraciones.',
      },
      nas: {
        shareWithSlashWarning:
          'El recurso compartido debe ser un único nombre. Use el campo Ruta para los subdirectorios (p. ej., Recurso compartido: Databasus, Ruta: DB1)',
        useSslTooltip: 'Activa el cifrado SSL/TLS para una conexión segura',
        domainTooltip:
          'Nombre de dominio de Windows (opcional; déjelo vacío si no usa autenticación de dominio)',
        pathPlaceholder: '{{example}} (opcional, sin barra inicial)',
        pathTooltip: 'Ruta del subdirectorio dentro del recurso compartido (opcional)',
      },
      azureBlob: {
        connectionStringTooltip: 'Cadena de conexión de Azure Storage desde Azure Portal',
        endpointTooltip:
          'URL de un endpoint personalizado (opcional; déjelo vacío para Azure estándar)',
        prefixTooltip:
          "Prefijo opcional para los nombres de todos los blobs (p. ej., 'backups/' o 'my_team/')",
      },
      ftp: {
        enableFtps: 'Activar FTPS',
        useSslTooltip:
          'Usa cifrado TLS explícito (FTPS) para transferir los archivos de forma segura',
        skipCertificateVerification: 'No verificar el certificado',
        skipTlsVerifyTooltip:
          'No verifica el certificado TLS. Active esta opción si su servidor FTP usa un certificado autofirmado. Advertencia: esto reduce la seguridad.',
      },
      sftp: {
        savedPassword: 'Hay una contraseña guardada. Deja el campo vacío para conservarla.',
        savedPrivateKey: 'Hay una clave privada guardada. Deja el campo vacío para conservarla.',
        requiredPassword: 'Introduce una contraseña para este método.',
        requiredPrivateKey: 'Introduce una clave privada para este método.',
        privateKeyTooltip:
          'Pegue su clave privada SSH (formato PEM). Se admiten claves RSA, DSA, ECDSA y Ed25519.',
        skipHostKeyVerification: 'No verificar la clave de host',
        skipHostKeyTooltip:
          'No verifica la clave de host SSH. Active esta opción si confía en el servidor. Advertencia: esto reduce la seguridad.',
      },
    },
  },
};
