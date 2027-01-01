import type { en } from '@/shared/i18n/locales/en';

export const pt: typeof en = {
  language: {
    nativeName: 'Português',
  },
  common: {
    dateTimeWithRelativeTime: '{{time}} ({{relativeTime}})',
    calendar: {
      monthLevelControl: 'Escolher mês',
      yearLevelControl: 'Escolher ano',
      nextMonth: 'Próximo mês',
      previousMonth: 'Mês anterior',
      nextYear: 'Próximo ano',
      previousYear: 'Ano anterior',
      nextDecade: 'Próxima década',
      previousDecade: 'Década anterior',
      seconds: 'Segundos',
    },
    actions: {
      clear: 'Limpar',
      togglePasswordVisibility: 'Mostrar ou ocultar senha',
      back: 'Voltar',
      cancel: 'Cancelar',
      close: 'Fechar',
      continue: 'Continuar',
      copy: 'Copiar',
      create: 'Criar',
      delete: 'Excluir',
      edit: 'Editar',
      ok: 'OK',
      remove: 'Remover',
      retry: 'Tentar novamente',
      save: 'Salvar',
      transfer: 'Transferir',
    },
    answers: {
      no: 'Não',
      yes: 'Sim',
    },
    fields: {
      host: 'Host',
      name: 'Nome',
      password: 'Senha',
      port: 'Porta',
      status: 'Status',
      type: 'Tipo',
      username: 'Nome de usuário',
    },
    states: {
      enabled: 'Ativado',
      loading: 'Carregando...',
    },
    messages: {
      copiedToClipboard: 'Copiado para a área de transferência',
      addressChangedEnterSecretAgain: 'O endereço mudou. Informe este valor novamente.',
    },
    // Joins translated words into one list (Chinese uses 、)
    listSeparator: ', ',
    websiteLink: 'Site do Databasus',
    confirmation: {
      title: 'Confirmação',
      actionCountdown: '{{action}} ({{seconds}})',
    },
    command: {
      or: 'ou',
      copy: 'Copiar {{name}}',
      prompt: 'Copiar solicitação',
      copied: 'Copiado',
      failed: 'Não foi possível copiar. Selecione o texto e copie manualmente.',
    },
  },
  app: {
    update: {
      downloading: 'Baixando',
      install: 'Atualizar agora',
      unavailable: 'O download automático está indisponível.',
      manual: 'Baixe o instalador manualmente.',
      openFailed: 'Não foi possível abrir o instalador.',
      reveal: 'Mostrar na pasta',
    },
    documentTitle: 'Databasus - backup de bancos de dados (PostgreSQL, MySQL, MongoDB)',
    languageControl: {
      title: 'Idioma: {{language}}',
    },
    theme: {
      title: 'Tema: {{theme}}',
      light: 'Claro',
      dark: 'Escuro',
      system: 'Sistema',
    },
    navigation: {
      menu: 'Menu de navegação',
      databases: 'Bancos de dados',
      storages: 'Armazenamentos',
      notifiers: 'Canais de notificação',
      workspaceSettings: 'Configurações',
      profile: 'Perfil',
      databasusSettings: 'Configurações do Databasus',
      users: 'Usuários',
      connectAi: 'Conectar IA',
      docs: 'Documentação',
      documentation: 'Documentação',
      community: 'Comunidade',
      discord: 'Discord',
      telegram: 'Telegram',
      newVersionAvailable: 'Nova versão disponível',
    },
    diskUsage: {
      title: 'Uso do disco',
      hint: 'Para fazer backups localmente e restaurá-los, o disco precisa ter espaço suficiente. Para restaurar, é preciso ter livre o mesmo espaço que o backup ocupa.',
      summary: '{{used}} de {{total}} GB em uso ({{percent}}%)',
    },
    workspaceSelection: {
      create: 'Criar espaço de trabalho',
      selected: 'Espaço de trabalho',
      createNew: '+ Novo espaço de trabalho',
    },
    starButton: {
      label: 'Dar estrela no GitHub',
      ariaLabel: 'Dar estrela a databasus/databasus no GitHub',
    },
    clipboardPaste: {
      title: 'Colar da área de transferência',
      submit: 'Confirmar',
      description:
        'Não foi possível acessar a área de transferência automaticamente. Cole o conteúdo no campo abaixo.',
    },
    oauthCallback: {
      failedTitle: 'Falha na autenticação',
      notCompleted: 'O login não foi concluído. Comece novamente.',
      returnToSignIn: 'Voltar para o login',
      completing: 'Concluindo a autenticação...',
    },
  },
  errors: {
    storageChanged: 'As configurações mudaram. Confira antes de testar novamente.',
    cleanupPending:
      'A limpeza de arquivos ainda está em andamento. Aguarde a conclusão ou exclua os armazenamentos afetados individualmente, confirmando que os arquivos restantes terão que ser removidos manualmente.',
    alreadyMember: 'Este usuário já é membro do espaço de trabalho.',
    userNotFound: 'Nenhuma conta usa este e-mail.',
    cannotChangeOwnRole: 'Você não pode alterar seu próprio papel no espaço de trabalho.',
    ownerRequiresTransfer:
      'O proprietário não pode ser alterado nem removido. Primeiro transfira a propriedade para outro membro.',
    workspaceNotEmpty:
      'O espaço de trabalho ainda tem bancos de dados. Exclua-os primeiro e depois exclua o espaço de trabalho.',
    databaseConnectionFailed: 'Não foi possível conectar ao banco de dados: {{detail}}',
    slotWalLimitMissing:
      'Este servidor não tem um limite para as alterações que guarda para o Databasus. Defina o limite e salve novamente.',
    slotWalLimitNotSettable:
      'O Databasus não conseguiu definir o limite. Execute estes comandos como superusuário e depois use Verificar novamente.',
    inUse:
      'Ainda está em uso por um banco de dados ou por um backup ou restauração em andamento. Tente novamente quando nada o estiver usando.',
    backupDeletionBlocked:
      'Não foi possível excluir o backup. Tente novamente. Se o problema persistir, verifique a proteção contra exclusão e as permissões de acesso ao armazenamento.',
    backupNotCompleted: 'Só é possível verificar um backup concluído.',
    alreadyRunning: 'Isso já está em andamento. Aguarde a conclusão e tente novamente.',
    noExtendableChain: 'Execute um backup completo antes de iniciar um incremental.',
    noRestorableBackup: 'Não há backup concluído que possa ser restaurado.',
    targetTimeUnreachable:
      'Os backups e o WAL disponíveis não permitem restaurar para o momento solicitado.',
    notRunning: 'Isso não está mais em andamento, então não há nada para cancelar.',
    databasusBackupInUse:
      'Este é o último armazenamento onde o Databasus guarda os próprios backups, então ele não pode ser excluído. Peça ao administrador do servidor que adicione outro armazenamento ou desative os backups do Databasus neste.',
    storageUnavailable: 'O armazenamento não pode fornecer este arquivo.',
    recoveryIncompatible:
      'Esta versão do Databasus não consegue recuperar este arquivo de backup do Databasus.',
    recoveryNotReady: 'Esta recuperação não permite essa ação no estado atual.',
    identityProofInvalid: 'O código de confirmação está incorreto, expirou ou já foi usado.',
    identityProofUnavailable:
      'Não é possível enviar um código de confirmação: não há servidor de e-mail nem endereço que possa recebê-lo.',
    archiveTooLarge: 'O arquivo excede o limite de upload configurado.',
    onboardingStepOutOfOrder:
      'Conclua primeiro a etapa anterior da configuração inicial. Recarregue a página para continuar.',
    instanceUnhealthy: 'A instância apresenta problemas.',
    insufficientDiskSpace:
      'O servidor do Databasus não tem espaço livre em disco suficiente: {{detail}}',
    unknown: 'Algo deu errado. Tente novamente.',
    networkUnreachable:
      'Não foi possível acessar o servidor do Databasus. Verifique sua conexão e tente novamente.',
    requestFailed:
      'O servidor não conseguiu concluir a solicitação (HTTP {{status}}). Tente novamente mais tarde.',
    signInCodeIncorrect: 'Código incorreto.',
    pendingSignInNotUsable: 'Este login não pode mais ser concluído. Entre novamente.',
    pendingSignInNotResendable: 'Esta etapa do login não envia códigos.',
    secondFactorInvalid: 'O código está errado ou já foi usado.',
    tooManyWrongCodes:
      'Foram digitados códigos errados demais para esta conta. Você poderá tentar de novo em até uma hora.',
    authenticatorAppRequired:
      'Esta instância exige um aplicativo autenticador, então ele não pode ser desconectado. Você pode substituí-lo.',
    authenticatorSetupNotUsable:
      'Esta configuração expirou ou recebeu códigos errados demais. Conecte o aplicativo de novo desde o início.',
    signInCodeNotSent:
      'A instância não conseguiu enviar o código de acesso. Tente mais tarde ou fale com um administrador.',
    tooManySignInCodes:
      'Foram solicitados códigos de acesso demais para esta conta na última hora. Tente mais tarde.',
    signInCodeResentTooSoon:
      'Um código foi enviado há menos de um minuto. Espere um minuto antes de pedir outro.',
    rateLimited: 'Tentativas demais. Espere um pouco e tente novamente.',
    emailNotConfigured: 'A instância não tem um servidor de e-mail configurado.',
    invitationNotFound: 'Convite não encontrado ou expirado.',
    publicUrlNotConfigured:
      'A instância não tem um endereço público configurado. Defina DATABASUS_URL para enviar links de convite por e-mail.',
    adminEmailMissing:
      'Sua conta não tem um endereço de e-mail válido para receber o e-mail de teste.',
    invalidRequest:
      'O servidor recusou a solicitação por ser inválida. Recarregue a página e tente novamente.',
    notFound: 'O item solicitado não foi encontrado. Ele pode ter sido excluído.',
    internal: 'Ocorreu um erro interno no servidor. Tente novamente mais tarde.',
    unauthenticated: 'Sua sessão terminou. Entre novamente.',
    permissionDenied: 'Você não tem permissão para fazer isso.',
    humanVerificationFailed:
      'A verificação humana falhou. Conclua a verificação e tente novamente.',
    emailNotFound: 'Nenhuma conta foi encontrada com este e-mail. Confira o endereço.',
    passwordIncorrect: 'A senha está incorreta.',
    passwordNotSet: 'Esta conta não tem senha.',
    passwordNotSetGoogle: 'Esta conta não tem senha. Entre com o Google.',
    passwordNotSetGithub: 'Esta conta não tem senha. Entre com o GitHub.',
    passwordNotSetGoogleGithub: 'Esta conta não tem senha. Entre com o Google ou o GitHub.',
    userDeactivated: 'Esta conta está desativada. Peça a um administrador para ativá-la.',
    registrationClosed:
      'O cadastro está fechado nesta instância. Peça um convite a um administrador.',
    emailTaken: 'Este endereço de e-mail já está em uso.',
    invalidResetCode: 'O código de redefinição está incorreto ou expirou. Solicite um novo.',
    oauthNotConfigured: 'O login com este provedor não está configurado nesta instância.',
    oauthFailed:
      'O provedor de login não confirmou sua conta. Verifique se o seu e-mail está confirmado lá e tente novamente.',
  },
  status: {
    logicalBackup: {
      inProgress: 'Em andamento',
      completed: 'Bem-sucedido',
      failed: 'Falhou',
      canceled: 'Cancelado',
    },
    physicalBackup: {
      inProgress: 'Em andamento',
      completed: 'Bem-sucedido',
      error: 'Erro',
      chainBroken: 'Cadeia quebrada',
      canceled: 'Cancelado',
    },
    restoreVerification: {
      verifiedSuccessful: 'Verificado',
      verificationFailed: 'Falha na verificação',
    },
    restore: {
      inProgress: 'Em andamento',
      completed: 'Bem-sucedida',
      failed: 'Falhou',
      canceled: 'Cancelada',
    },
    verification: {
      pending: 'Pendente',
      running: 'Em execução',
      completed: 'Bem-sucedida',
      failed: 'Falhou',
      canceled: 'Cancelada',
    },
    health: {
      available: 'Disponível',
      unavailable: 'Indisponível',
    },
    agent: {
      neverSeen: 'Nunca conectado',
      online: 'Online',
      stale: 'Sem sinal recente',
      offline: 'Offline',
    },
  },
  schedules: {
    hours: 'Horas',
    minutes: 'Minutos',
    timePeriod: 'AM ou PM',
    types: {
      hourly: 'A cada hora',
      daily: 'Diário',
      weekly: 'Semanal',
      monthly: 'Mensal',
      cron: 'Cron',
    },
    weekdays: {
      mon: 'Seg',
      tue: 'Ter',
      wed: 'Qua',
      thu: 'Qui',
      fri: 'Sex',
      sat: 'Sáb',
      sun: 'Dom',
    },
    weekday: 'Dia da semana',
    dayOfMonth: 'Dia do mês',
    cronExpression: 'Expressão cron (UTC)',
    timeOfDay: 'Horário',
    nextRun: 'Próxima execução: {{time}}',
    invalidCron: 'Expressão cron inválida',
    cronHelp: {
      format: 'Formato cron: minuto hora dia mês dia-da-semana (UTC)',
      examples: 'Exemplos:',
      dailyAt2am: 'Todos os dias às 02:00 UTC',
      every6Hours: 'A cada 6 horas',
      mondaysAt3am: 'Toda segunda-feira às 03:00 UTC',
      twiceAMonth: 'Nos dias 1 e 15 às 04:30 UTC',
    },
  },
  auditLogs: {
    title: 'Logs de auditoria',
    open: 'Abrir',
    columns: {
      user: 'Usuário',
      message: 'Mensagem',
      workspace: 'Espaço de trabalho',
      created: 'Data',
    },
    systemUser: 'Sistema',
    empty: 'Nenhum log de auditoria encontrado.',
    loadingMore: 'Carregando mais logs...',
    allLoaded: 'Todos os logs foram carregados',
  },
  settings: {
    title: 'Configurações do Databasus',
    externalRegistrations: {
      title: 'Permitir registros externos',
      description:
        'Desativado por padrão. Quando ativado, qualquer pessoa pode criar uma conta na tela de login.',
    },
    memberInvitations: {
      title: 'Permitir convites de membros',
      description:
        'Quando ativado, administradores de espaços de trabalho que não administram a instância podem criar links de convite. Quando desativado, só os administradores da instância podem convidar pessoas novas.',
    },
    memberWorkspaceCreation: {
      title: 'Membros podem criar espaços de trabalho',
      description:
        'Quando ativado, os membros (usuários que não são administradores) podem criar novos espaços de trabalho. Quando desativado, só os administradores podem criá-los.',
    },
    twoFactorAuth: {
      title: 'Exigir 2FA',
      description:
        'Quando ativado, todo login com senha, inclusive o de administradores, também precisa passar pela 2FA.',
      method: 'Segundo fator',
      methods: {
        email: 'Código por e-mail',
        authenticatorApp: 'Aplicativo autenticador',
      },
      authenticatorAppExamples: 'Por exemplo, Google Authenticator, Microsoft Authenticator etc.',
      mailServerRequired:
        'O código por e-mail precisa de um servidor de e-mail. <mailServerLink>Configure o SMTP</mailServerLink> primeiro.',
    },
    saving: 'Salvando...',
    saveChanges: 'Salvar alterações',
    reset: 'Redefinir',
    updated: 'Configurações salvas',
    readMore: 'Saiba mais sobre as configurações <docsLink>na documentação</docsLink>',
    mailServer: {
      title: 'Servidor de e-mail',
      configured: 'O servidor de e-mail <status>está configurado</status>.',
      notConfigured: 'O servidor de e-mail <status>não está configurado</status>.',
      description:
        'Ele envia os convites, os códigos de redefinição de senha e os códigos de acesso. Os canais de notificação por e-mail têm configurações SMTP próprias.',
      docs: 'Veja como conectar um servidor de e-mail na <docsLink>documentação de SMTP</docsLink>.',
      sendTestEmail: 'Enviar e-mail de teste',
      testEmailSent: 'E-mail de teste enviado para {{email}}',
      testEmailNotDelivered:
        'O servidor de e-mail não aceitou o e-mail de teste para <email/>: <failureDetail/>',
    },
    healthcheck: {
      title: 'Verificação de disponibilidade',
      openInNewTab: 'Abrir em uma nova aba',
      copied: 'Endpoint de verificação de disponibilidade copiado',
      description: 'Use este endpoint para monitorar a disponibilidade do seu Databasus',
    },
  },
  databases: {
    types: {
      postgresql: 'PostgreSQL',
      mysql: 'MySQL',
      mariadb: 'MariaDB',
      mongodb: 'MongoDB',
      sqlite: 'SQLite',
      files: 'Arquivos',
    },
    sslModes: {
      disable: 'Desativado',
      require: 'Obrigatório',
      verifyCa: 'Verificação da CA',
      verifyFull: 'Verificação completa',
    },
    physicalBackupTypes: {
      full: 'Somente backups completos',
      fullIncremental: 'Completo + incremental',
      fullIncrementalWalStream: 'Completo + incremental + streaming de WAL',
    },
    list: {
      addDatabase: 'Adicionar banco de dados',
      searchPlaceholder: 'Buscar banco de dados',
      noSearchResults: 'Nenhum banco de dados encontrado para "{{query}}"',
      description: 'Banco de dados é a origem dos backups',
      backToList: '← Voltar para os bancos de dados',
    },
    card: {
      storage: 'Armazenamento: <storageName/>',
      storageWithOthers: 'Armazenamento: <storageName/> e mais {{count}}',
      lastBackup: 'Último backup {{relativeTime}}',
      hasBackupError: 'Com erro de backup',
    },
    tabs: {
      config: 'Configuração',
      backups: 'Backups',
      verifications: 'Verificações',
      monitoring: 'Monitoramento',
    },
    create: {
      title: 'Adicionar banco de dados para backup',
      namePlaceholder: 'Meu banco favorito',
      orSetUpWithAi: 'ou configure com IA',
      creating: 'Criando o banco de dados...',
      finishing: 'Concluindo a configuração do banco de dados...',
      createdButNotFinished:
        'O banco de dados foi criado, mas a configuração não foi concluída. Motivo: {{reason}}',
      complete: 'Concluir',
      backupType: {
        title: 'Escolha o tipo de backup',
        logical: {
          title: 'Lógico',
          description:
            'Recomendado para bancos de dados com menos de 50 GB. Mais simples de configurar.',
        },
        physical: {
          title: 'Físico',
          description:
            'Para bancos de dados com mais de 50 GB. Permite a recuperação point-in-time e melhora o RPO/RTO, mas exige configuração adicional.',
        },
      },
    },
    config: {
      namePlaceholder: 'Digite o nome...',
      removing: 'Removendo o banco de dados...',
      lastBackupError: {
        title: 'Erro no último backup',
        errorLabel: 'Erro:',
        clearedByNextBackup: 'O erro desaparece após o próximo backup bem-sucedido.',
      },
      sections: {
        database: 'Configurações do banco de dados',
        backupConfig: 'Configuração de backup',
        healthcheck: 'Verificação de disponibilidade',
        restoreVerification: 'Verificação de restauração',
        notifiers: 'Canais de notificação',
      },
      copyConfirmation:
        'Copiar este banco de dados? Será criado um novo banco de dados com as mesmas configurações.',
      removeConfirmation: 'Remover este banco de dados? Esta ação não pode ser desfeita.',
      copied: {
        title: 'Banco de dados copiado!',
        description: 'O banco de dados "{{name}}" foi criado',
      },
      connectionTestSucceeded: {
        title: 'Conexão bem-sucedida!',
        description: 'A conexão com o banco de dados foi testada com sucesso',
      },
    },
    actions: {
      testConnection: 'Testar conexão',
      replace: 'Substituir',
    },
    fields: {
      version: 'Versão do {{engine}}',
      databaseName: 'Nome do BD',
      sslMode: 'Modo SSL',
      useHttps: 'Usar HTTPS',
      cpuCount: 'Número de CPUs',
      backupType: 'Tipo de backup',
      clientCertificate: 'Certificado do cliente',
      clientKey: 'Chave do cliente',
      serverCaCertificate: 'Certificado CA do servidor',
      includeSchemas: 'Incluir schemas',
      includeTables: 'Incluir tabelas',
      excludeTables: 'Ignorar tabelas',
      excludeWholeTables: 'Ignorar tabelas inteiras',
      excludeTableData: 'Ignorar dados de tabelas',
      skipUserMappings: 'Pular mapeamentos de usuário',
      excludeExtensions: 'Ignorar extensões',
      restoreOwnership: 'Restaurar proprietários',
      restorePrivileges: 'Restaurar privilégios',
      excludeEvents: 'Ignorar eventos',
      galeraReplication: 'Replicação Galera',
      useSrvConnection: 'Usar conexão SRV',
      directConnection: 'Conexão direta',
      authDatabase: 'Banco de autenticação',
      excludeCollections: 'Ignorar coleções',
    },
    edit: {
      parseFromClipboard: 'Preencher da área de transferência',
      clipboardEmpty: 'A área de transferência está vazia',
      clipboardReadFailed:
        'Não foi possível ler a área de transferência. Verifique as permissões do navegador.',
      connectionStringParsed: 'Campos preenchidos a partir da string de conexão',
      connectionStringParsedWithoutPassword:
        'Campos preenchidos a partir da string de conexão. Digite a senha manualmente.',
      connectionStringPaste: {
        title: 'Cole a string de conexão do {{provider}}',
        pasteFromClipboard: 'Colar da área de transferência',
        orEnterManually: 'ou informe os dados manualmente',
        neonHint: 'No console do Neon, clique em Connect e copie a string.',
      },
      connectionTestFailed: 'Não foi possível acessar o banco de dados: {{error}}',
      connectionTestPassed: {
        title: 'Conexão testada',
        description: 'Você já pode seguir para a próxima etapa',
      },
      ipWhitelistHint:
        'Se o seu banco de dados aceita conexões só de IPs liberados, adicione à lista o IP do servidor do Databasus.',
      localhostHint:
        '<docsLink>Leia este guia</docsLink> para saber como fazer backup de um banco de dados local',
      advancedSettings: 'Configurações avançadas',
      placeholders: {
        host: 'Digite o host do {{engine}}',
        port: 'Digite a porta do {{engine}}',
        username: 'Digite o usuário do {{engine}}',
        password: 'Digite a senha do {{engine}}',
        databaseName: 'Digite o nome do banco de dados {{engine}}',
      },
      cpuCountTooltip:
        'Quantos núcleos de CPU usar no backup e na restauração. Valores maiores podem acelerar essas operações, mas consomem mais recursos.',
      includeTablesPlaceholder: 'Todas as tabelas (padrão)',
      includeTablesTooltip:
        "Somente estas tabelas e views entram no backup. Deixe vazio para fazer backup do banco inteiro. Os nomes precisam coincidir exatamente, incluindo maiúsculas e minúsculas; padrões não são aceitos. As tabelas listadas em 'Ignorar tabelas' ficam de fora. Procedures, funções e eventos continuam no backup para o banco inteiro. Uma view só é restaurada se as tabelas de base dela também estiverem na lista. Você pode colar uma lista separada por vírgulas ou quebras de linha.",
      excludeTablesPlaceholder: 'Nenhuma tabela ignorada',
      excludeTablesTooltip:
        'Nomes das tabelas que ficam fora do backup. Você pode colar uma lista separada por vírgulas ou quebras de linha.',
      serverCaCertificateTooltip:
        'Opcional. Se informado, o certificado do servidor é verificado com esta CA (verify-ca / verify-full).',
      copyFailed: 'Não foi possível copiar',
      postgresql: {
        supabaseHint:
          '<docsLink>Leia este guia</docsLink> para saber como fazer backup de um banco de dados Supabase',
        includeSchemasPlaceholder: 'Todos os schemas (padrão)',
        excludeTablesTooltip:
          "Tabelas que ficam totalmente fora do backup: depois da restauração, elas não vão existir. Use 'tablename' ou 'schema.tablename'. Um nome sem schema só encontra tabelas do search_path padrão, normalmente 'public'; use '*.tablename' para buscar em todos os schemas. Padrões glob são aceitos (por exemplo, 'logs_*'). Você pode colar uma lista separada por vírgulas ou quebras de linha.",
        excludeTableDataTooltip:
          "Tabelas que entram no backup sem as linhas: depois da restauração, elas existem com estrutura, índices e restrições, mas vazias. Use 'tablename' ou 'schema.tablename'. Um nome sem schema só encontra tabelas do search_path padrão, normalmente 'public'; use '*.tablename' para buscar em todos os schemas. Padrões glob são aceitos (por exemplo, 'logs_*'). Uma tabela informada nos dois campos fica totalmente fora do backup. As partições de uma tabela particionada precisam do próprio nome ou de um padrão como 'events_*'. Se outra tabela do backup tiver uma chave estrangeira para linhas de uma tabela esvaziada, a restauração não vai conseguir recriar essa chave estrangeira. Você pode colar uma lista separada por vírgulas ou quebras de linha.",
        excludeTableDataPlaceholder: 'Nenhum dado de tabela ignorado',
        skipUserMappingsTooltip:
          'Não restaura os mapeamentos de usuário (user mappings, instruções CREATE USER MAPPING). Ative se o papel usado no backup não consegue ler as credenciais dos mapeamentos: sem isso, eles vão para o dump sem opções e quebram a restauração de FDWs como o oracle_fdw.',
        excludeExtensionsTooltip:
          'Não restaura as definições de extensões (instruções CREATE EXTENSION). Ative se você está restaurando em um serviço PostgreSQL gerenciado, onde as extensões são administradas pelo provedor.',
        restoreOwnershipTooltip:
          'Aplica as instruções ALTER OWNER do dump para que os objetos restaurados mantenham o proprietário original. O usuário da conexão precisa poder atribuir esses papéis, o que normalmente exige um superusuário.',
        restorePrivilegesTooltip:
          'Aplica as instruções GRANT e REVOKE do dump para que os objetos restaurados mantenham as ACLs originais. O usuário da conexão precisa poder conceder permissões aos papéis citados, o que normalmente exige um superusuário.',
        backupTypeTooltips: {
          full: 'Backups completos periódicos. Cada backup é independente dos outros.',
          fullIncremental:
            'Backups completos e incrementais, que guardam só as alterações desde o backup anterior. Ocupam menos espaço e são mais rápidos.',
          fullIncrementalWalStream:
            'Acrescenta streaming contínuo de WAL aos backups completos e incrementais. Só esta opção permite a recuperação point-in-time (PITR), mas ocupa mais espaço e a restauração é mais lenta.',
        },
      },
      mariadb: {
        skipEvents: 'Pular eventos',
        skipEventsTooltip:
          'Não inclui os eventos do banco de dados no backup. Ative se o agendador de eventos estiver desativado no seu servidor MariaDB.',
        skipGaleraDisable: 'Não desativar na restauração',
        skipGaleraDisableTooltip:
          'Por padrão, o Databasus executa SET SESSION wsrep_on=OFF durante a restauração para evitar erros de tamanho de writeset do Galera. Isso exige o privilégio SUPER. Ative esta opção para pular esse passo se o seu provedor gerenciado não concede SUPER. Nesse caso, restaurações grandes podem esbarrar nos limites de writeset do Galera.',
      },
      mongodb: {
        srvTooltip:
          'Ative para conexões SRV do MongoDB Atlas (mongodb+srv://). Conexões SRV não precisam de porta.',
        srvOverTunnelTooltip:
          'Indisponível com túnel SSH: o SRV resolve a própria lista de hosts e ignora a porta encaminhada.',
        directConnectionTooltip:
          'Conecta diretamente a um único servidor, sem descobrir o replica set. Útil quando o servidor está atrás de um balanceador de carga, proxy ou túnel.',
        directConnectionOverTunnelTooltip:
          'Sempre ativada enquanto o túnel SSH estiver ligado: o túnel expõe um único endereço, então não é possível descobrir o replica set.',
        excludeCollectionsPlaceholder: 'Nenhuma coleção ignorada',
        excludeCollectionsTooltip:
          'Nomes das coleções que ficam fora do backup. Você pode colar uma lista separada por vírgulas ou quebras de linha.',
      },
    },
    show: {
      galeraDisableSkipped: 'Não desativar na restauração',
    },
    sqlite: {
      filePath: 'Arquivo do banco de dados',
      filePathTooltip:
        'O caminho absoluto do arquivo do banco de dados SQLite no servidor. O usuário SSH precisa conseguir lê-lo e, no modo WAL, também os arquivos -wal e -shm.',
      hostTooltip:
        'O servidor que guarda o arquivo do banco de dados. O Databasus entra por SSH e copia o arquivo com um programa próprio, então o servidor não precisa do sqlite3. Servidores Linux com amd64 e arm64 são suportados.',
    },
    files: {
      hostTooltip:
        'O servidor que guarda os arquivos. O Databasus entra por SSH e os lê via SFTP, então o servidor não precisa de nenhum programa extra.',
      paths: {
        label: 'Caminhos',
        tooltip:
          'Caminhos absolutos dos arquivos e pastas para backup. Uma pasta entra no backup com todo o conteúdo. Você pode colar vários caminhos, um por linha.',
        add: 'Adicionar caminho',
        remove: 'Remover o caminho {{number}}',
        rowLabel: 'Caminho {{number}}',
        mustBeAbsolute: 'O caminho deve ser absoluto e começar com /',
      },
      patterns: {
        label: 'Excluir',
        placeholder: 'node_modules, *.log, /srv/app/cache',
        common: {
          nodeModules: 'Dependências JavaScript, reinstaladas pelo npm',
          git: 'Histórico do repositório Git',
          log: 'Arquivos de log',
          cache: 'Caches de aplicativos',
          tmp: 'Arquivos temporários',
          pycache: 'Arquivos Python compilados',
        },
        help: {
          open: 'Como funcionam os padrões de exclusão',
          title: 'Padrões de exclusão',
          name: 'Um nome sem barra corresponde a um arquivo ou pasta com esse nome em qualquer lugar: node_modules, *.log. Um * substitui quaisquer caracteres, e um ? substitui um.',
          wholePath:
            'Um padrão que começa com / corresponde a um caminho completo: /srv/app/cache.',
          anySegments:
            'Em um caminho completo, ** corresponde a qualquer número de pastas: /srv/**/cache.',
          caseSensitive:
            'Os padrões diferenciam maiúsculas de minúsculas. Uma pasta excluída fica de fora com todo o conteúdo.',
        },
        problems: {
          tooLong: 'O padrão tem mais de 1024 bytes',
          controlCharacter: 'O padrão contém um caractere de controle',
          reservedCharacter: 'Os caracteres [ e \\ não são aceitos em padrões',
          relativeWithSlash:
            'Um padrão com barra deve começar com /. Escreva {{name}} para excluir esse nome em qualquer lugar, ou um caminho completo como {{wholePath}}',
          anySegmentsInName: '** só funciona em um caminho completo que começa com /',
          anySegmentsNotWhole: '** deve ocupar um trecho inteiro do caminho, como /srv/**/cache',
        },
      },
      scan: {
        title: 'Contagem de arquivos',
        running: 'Contando arquivos...',
        stop: 'Parar',
        scanAgain: 'Contar de novo',
        stopped: 'A contagem foi interrompida, então estes números estão incompletos.',
        failed: 'A contagem falhou',
        labels: {
          files: 'Arquivos',
          size: 'Tamanho',
          reading: 'Lendo',
        },
        result: {
          toBackUp: 'No backup',
          files: 'Arquivos',
          excluded: 'Excluído',
          excludedFiles: 'Arquivos excluídos',
          excludedFolders: 'Pastas excluídas',
          unmatchedPatterns:
            'Estes padrões não correspondem a nada. Verifique se há erros de digitação:',
          unreadableTitle: 'Sem acesso de leitura: {{count}}',
          unreadableHint:
            'O backup vai falhar nestes itens. Dê permissão de leitura ao usuário SSH ou exclua-os.',
          excludeUnreadable: 'Excluí-los',
        },
      },
    },
    sshTunnel: {
      authTypes: {
        password: 'Senha',
        privateKey: 'Chave privada',
      },
      title: 'Túnel SSH',
      tooltip:
        'Para um banco de dados em uma rede fechada. O Databasus se conecta ao host SSH abaixo, e esse host acessa o banco de dados pelo host e pela porta informados acima.',
      host: 'Host SSH',
      hostTooltip:
        'Quem resolve o host do banco de dados informado acima é o host SSH, não o Databasus. Use 127.0.0.1 quando o banco de dados roda no próprio host SSH.',
      port: 'Porta SSH',
      username: 'Usuário SSH',
      usernamePlaceholder: 'Digite o usuário SSH',
      authType: 'Autenticação SSH',
      credentials: 'Credenciais SSH',
      password: 'Senha SSH',
      passwordPlaceholder: 'Digite a senha SSH',
      privateKey: 'Chave privada SSH',
      keyPassphrase: 'Senha da chave',
      keyPassphrasePlaceholder: 'Só para chave criptografada',
    },
    notifiers: {
      title: 'Canais de notificação',
      description:
        'Canal de notificação é o lugar para onde as notificações são enviadas (e-mail, Slack, Telegram, etc.)',
      multipleHint: 'Você pode selecionar vários canais: as notificações vão para todos eles.',
      selectPlaceholder: 'Selecione os canais de notificação',
      createNew: 'Criar canal de notificação',
      addTitle: 'Adicionar canal de notificação',
      notifyTo: 'Notificar em',
      empty: 'Nenhum canal de notificação configurado',
    },
    slotWalLimit: {
      title: 'Limite as alterações que o servidor guarda para o Databasus',
      explanation:
        'O Databasus lê as alterações do seu banco de dados por meio de um slot de replicação. Ele funciona como uma fila: o PostgreSQL guarda cada alteração em disco como arquivos WAL até que o Databasus a leia. Se o Databasus ficar parado por muito tempo, a fila cresce até encher o disco, e o banco de dados para.',
      checking: 'Verificando o servidor...',
      checkFailed:
        'O Databasus não conseguiu verificar o servidor. Corrija a causa e use Verificar novamente: {{reason}}',
      limitAlreadySet: 'Este servidor agora tem um limite. Use Verificar novamente.',
      recommendation:
        'Recomendamos um limite de {{size}}: um quarto do tamanho dos seus bancos de dados, no mínimo 10 GB. Se acumular mais, o PostgreSQL apaga os arquivos mais antigos em vez de encher o disco. O backup que precisava deles falha, e o próximo começa com um backup completo.',
      replicaWarning:
        'Este limite vale para todos os slots de replicação deste servidor. Uma réplica que ficar mais de {{size}} para trás perde a conexão e precisa ser recriada.',
      replicaAboveLimit:
        'Uma réplica deste servidor já está mais de {{size}} para trás, e este limite a desconectaria. Verifique a réplica primeiro.',
      or: 'ou',
      platformLabel: 'Onde o PostgreSQL é executado?',
      platforms: {
        singleServer: 'PostgreSQL comum',
        cloudProvider: 'Provedor de nuvem',
      },
      instructions: {
        runManually:
          'Execute estes comandos manualmente como superusuário e depois use Verificar novamente.',
        setByDatabasus:
          'O Databasus executará estes comandos no servidor. Não é preciso reiniciar.',
        runAsSuperuser:
          'Execute estes comandos como superusuário e depois use Verificar novamente.',
        patroni:
          'Execute isto em qualquer nó do Patroni e depois use Verificar novamente. O Patroni aplica a configuração a todos os nós, então ela permanece após uma troca de primário.',
        cloudNativePg:
          'Adicione o parâmetro ao seu recurso Cluster e aplique-o, depois use Verificar novamente. O CloudNativePG o aplica a todas as instâncias.',
        cloudProvider:
          'Defina <code>max_slot_wal_keep_size</code> como <code>{{value}}</code> nos parâmetros do servidor do seu provedor, por exemplo no grupo de parâmetros do Amazon RDS, e depois use Verificar novamente.',
      },
      stillMissing: 'O servidor ainda não tem limite.',
      setLimit: 'Definir limite de {{size}}',
      checkAgain: 'Verificar novamente',
      formNotice: 'O servidor não tem um limite para as alterações que guarda para o Databasus.',
      howToSet: 'Como definir o limite',
      settingsNotice:
        'Os backups continuam funcionando, mas este servidor precisa limitar as alterações que guarda para o Databasus antes que o banco de dados possa ser alterado.',
      viewerHint:
        'Os backups continuam funcionando. Um editor precisa limitar as alterações que este servidor guarda para o Databasus antes que o banco de dados possa ser alterado.',
    },
    readOnlyUser: {
      dialogTitle: 'Criar usuário somente leitura',
      readOnly: {
        checking: 'Verificando o usuário somente leitura...',
        title: 'Criar um usuário somente leitura para o Databasus?',
        description:
          'Um usuário somente leitura é um usuário do {{databaseType}} com permissões limitadas: ele só consegue ler os dados do banco, não alterá-los. Isso é recomendado para backups porque:',
        noWriteCredentials:
          '<bold>Com um usuário somente leitura, nenhuma credencial com permissão de escrita fica guardada</bold>. Mesmo no pior cenário, uma invasão, ninguém conseguirá corromper seus dados.',
        create: 'Sim, criar usuário somente leitura',
        skipTitle: 'Pular a criação do usuário somente leitura?',
        skipQuestion: 'Tem certeza de que deseja pular a criação de um usuário somente leitura?',
      },
      replicationOnly: {
        checking: 'Verificando o usuário somente para replicação...',
        title: 'Criar um usuário somente para replicação para o Databasus?',
        description:
          'Um usuário somente para replicação é um usuário do {{databaseType}} com permissões limitadas: ele só consegue ler os dados do banco, não alterá-los. Isso é recomendado para backups porque:',
        noWriteCredentials:
          '<bold>Com um usuário somente para replicação, nenhuma credencial com permissão de escrita fica guardada</bold>. Mesmo no pior cenário, uma invasão, ninguém conseguirá corromper seus dados.',
        create: 'Sim, criar usuário somente para replicação',
        skipTitle: 'Pular a criação do usuário somente para replicação?',
        skipQuestion:
          'Tem certeza de que deseja pular a criação de um usuário somente para replicação?',
      },
      reasons: {
        preventsModifications: 'evita alterações acidentais nos dados durante o backup',
        leastPrivilege: 'segue o princípio do menor privilégio',
        bestPractice: 'é uma boa prática de segurança',
      },
      securityNote:
        'O Databasus segue padrões de segurança de nível corporativo (<docsLink>veja os detalhes aqui</docsLink>). Mesmo assim, não é possível se proteger de todos os riscos.',
      noWritePrivileges: 'O usuário atual <bold>não tem privilégios de escrita</bold>.',
      noWriteRoles: 'O usuário atual <bold>não tem papéis com permissão de escrita</bold>.',
      writePrivileges: 'O usuário atual tem os seguintes privilégios de escrita:',
      writeRoles: 'O usuário atual tem os seguintes papéis com permissão de escrita:',
      expand: '(expandir)',
      collapse: '(recolher)',
      skip: 'Pular',
      skipRisk:
        'Usar um usuário com permissões totais para backups não é recomendado e pode trazer riscos de segurança. O Databasus recomenda fortemente não pular esta etapa.',
      skipAdvice:
        'Proteção de 100% não existe. É melhor se precaver mesmo contra um risco de 0,01% de invasão total. Por isso, o caminho mais seguro é usar um usuário somente leitura.',
      acceptRisks: 'Sim, aceito os riscos',
      continueSecurely: 'Continuar pelo caminho seguro',
      forcedWalRotationUnavailable:
        'Esta origem não permite conceder ao novo usuário EXECUTE em pg_switch_wal(), e o streaming contínuo de WAL precisa disso para manter o ponto de recuperação próximo do momento atual. Backups completos e incrementais funcionam normalmente com estas credenciais.',
    },
    transfer: {
      title: 'Transferir banco de dados para outro espaço de trabalho',
      targetWorkspace: 'Espaço de trabalho de destino',
      selectWorkspace: 'Selecione o espaço de trabalho',
      storage: {
        title: 'Armazenamento',
        transferExisting: 'Transferir com os armazenamentos atuais',
        selectFromTarget: 'Selecionar um armazenamento do espaço de trabalho de destino',
        blocked:
          'Outros bancos de dados fazem backup em um destes armazenamentos, então eles não podem ser transferidos com este banco de dados.',
        canTransfer: 'O armazenamento pode ser transferido',
        selectPlaceholder: 'Selecione o armazenamento',
        createNew: 'Criar armazenamento',
        addTitle: 'Adicionar armazenamento',
        description:
          'Armazenamento é o lugar onde os backups ficam guardados (disco local, S3, etc.)',
      },
      notifiers: {
        title: 'Canais de notificação (opcional)',
        transferWithDatabase: 'Transferir os canais de notificação com o banco de dados',
        selectFromTarget: 'Selecionar canais de notificação do espaço de trabalho de destino',
        willTransfer: 'Serão transferidos:',
        willNotTransfer: 'NÃO serão transferidos (usados por outros bancos de dados):',
        usedByDatabases: '{{name}} (usado por bancos de dados: {{count}})',
        noneTransferred:
          'Nenhum canal de notificação será transferido. Depois da transferência, você pode selecionar canais do espaço de trabalho de destino.',
        selectPlaceholder: 'Selecione os canais de notificação (opcional)',
      },
      submit: 'Transferir',
      transferred: {
        title: 'Banco de dados transferido!',
        description: 'O banco de dados "{{name}}" foi transferido para o novo espaço de trabalho',
      },
    },
    connectionString: {
      errors: {
        empty: 'A string de conexão está vazia',
        unrecognizedFormat: 'Formato de string de conexão não reconhecido',
        hostMissing: 'Falta o host na string de conexão',
        usernameMissing: 'Falta o nome de usuário na string de conexão',
        passwordMissing: 'Falta a senha na string de conexão',
        databaseMissing: 'Falta o nome do banco de dados na string de conexão',
        parseFailed: 'Não foi possível interpretar a string de conexão',
        jdbc: {
          invalidFormat: 'Formato de string de conexão JDBC inválido. Esperado: {{expectedFormat}}',
          queryParametersMissing:
            'Faltam os parâmetros de consulta (user e password) na string de conexão JDBC',
          usernameMissing: 'Falta o nome de usuário (parâmetro user) na string de conexão JDBC',
          passwordMissing: 'Falta o parâmetro password na string de conexão JDBC',
          parseFailed: 'Não foi possível interpretar a string de conexão JDBC',
        },
        keyValue: {
          hostMissing: 'Falta o host na string de conexão. Use host=hostname',
          usernameMissing: 'Falta o nome de usuário na string de conexão. Use user=username',
          passwordMissing: 'Falta a senha na string de conexão. Use password=yourpassword',
          databaseMissing:
            'Falta o nome do banco de dados na string de conexão. Use database=database',
          parseFailed: 'Não foi possível interpretar a string de conexão no formato chave=valor',
        },
        libpq: {
          databaseMissing:
            'Falta o nome do banco de dados na string de conexão. Use dbname=database',
          parseFailed: 'Não foi possível interpretar a string de conexão libpq',
        },
      },
    },
    sqliteConnectionErrors: {
      connectionFailed: {
        step: 'Não foi possível conectar ao servidor SSH',
        hint: 'Confira o host e a porta SSH e se o servidor aceita conexões do Databasus.',
      },
      badCredentials: {
        step: 'O servidor SSH recusou o login',
        hint: 'Confira o usuário SSH e a senha ou a chave privada dele.',
      },
      hostPlatformUnsupported: {
        step: 'A plataforma do servidor não é suportada',
        hint: 'O Databasus só faz backup de SQLite em servidores Linux com processadores amd64 ou arm64.',
      },
      readerNotStarted: {
        step: 'O Databasus não conseguiu executar o leitor no servidor',
        hint: 'O Databasus coloca um pequeno programa no diretório home do usuário SSH e o executa de lá. Confira se o diretório aceita gravação e não está montado com noexec.',
      },
      fileNotFound: {
        step: 'O arquivo do banco de dados não foi encontrado',
        hint: 'Confira o caminho. Ele precisa ser absoluto e apontar para o próprio arquivo do banco de dados.',
      },
      fileNotReadable: {
        step: 'O usuário SSH não consegue ler o arquivo do banco de dados',
        hint: 'Dê ao usuário SSH permissão de leitura no arquivo ou entre com o usuário da aplicação dona dele.',
      },
      walShmNotAccessible: {
        step: 'O usuário SSH não consegue ler o arquivo -wal ou -shm',
        hint: 'O banco de dados está no modo WAL, então para lê-lo também é preciso permissão de leitura nos arquivos -wal e -shm. Entre com o usuário da aplicação ou ative o bit setgid no diretório do banco para que esses arquivos recebam o grupo dele.',
      },
      notSqliteDatabase: {
        step: 'O arquivo não é um banco de dados SQLite',
        hint: 'Confira se o caminho aponta para um arquivo de banco de dados SQLite 3, e não para um backup, um journal ou outro arquivo.',
      },
    },
    filesConnectionErrors: {
      connectionFailed: {
        step: 'Não foi possível conectar ao servidor SSH',
        hint: 'Verifique o host e a porta SSH, e se o servidor aceita conexões do Databasus.',
      },
      badCredentials: {
        step: 'O servidor SSH recusou o login',
        hint: 'Verifique o usuário SSH e a senha ou chave privada dele.',
      },
      sftpUnavailable: {
        step: 'O servidor não oferece SFTP',
        hint: 'Ative o subsistema SFTP do servidor SSH, por exemplo a linha Subsystem sftp do sshd_config.',
      },
      fileNotFound: {
        step: 'Um caminho não foi encontrado',
        hint: 'Verifique se cada caminho é absoluto e existe no servidor.',
      },
      fileNotReadable: {
        step: 'O usuário SSH não consegue ler um caminho',
        hint: 'Dê ao usuário SSH permissão de leitura no caminho, ou entre com um usuário que a tenha.',
      },
    },
    logicalConnectionErrors: {
      documentdbCollections: {
        title: 'Use MongoDB para este banco de dados',
        summary:
          'Este banco de dados usa o DocumentDB, que guarda coleções do MongoDB dentro do PostgreSQL. Um backup do PostgreSQL não consegue restaurar essas coleções, então adicione o banco de dados ao Databasus como MongoDB, usando o endereço do gateway compatível com MongoDB que fica na frente dele.',
      },
    },
    physicalConnectionErrors: {
      grantAsSuperuserNote:
        'Conceda o privilégio com o comando abaixo (execute como superusuário).',
      applyAndRestartNote: 'Aplique a alteração abaixo e reinicie o PostgreSQL.',
      pgHbaNoEntry: {
        title: 'A replicação não é permitida a partir deste host',
        summary:
          'O pg_hba.conf do PostgreSQL não tem uma entrada que permita ao Databasus uma conexão de replicação. Os backups físicos são transmitidos por replicação, que exige uma regra "host replication": uma regra comum "host all" não cobre esse caso.',
        addLineNote:
          'Adicione a linha abaixo ao pg_hba.conf. O primeiro "all" aceita qualquer usuário, e o segundo, qualquer host. Para restringir o acesso, troque o usuário pelo papel de replicação específico e/ou o host por uma faixa CIDR.',
        reloadNote:
          'Depois de alterar o pg_hba.conf, <bold>recarregue a configuração do PG</bold>.',
        managedNote:
          'No PostgreSQL gerenciado (RDS / Azure / GCP) não é possível editar o pg_hba.conf: ative o acesso externo ou de replicação no console do provedor.',
      },
      badCredentials: {
        title: 'Usuário ou senha incorretos',
        summary:
          'O PostgreSQL recusou as credenciais. Confira o usuário e a senha deste banco de dados.',
      },
      noReplicationPrivilege: {
        title: 'O usuário não pode fazer replicação',
        summary:
          'O usuário se conectou, mas não tem o privilégio REPLICATION, que os backups físicos exigem.',
        managedNote:
          'No AWS RDS, use GRANT rds_replication TO {{username}}; no Azure / GCP, ative a replicação para o papel no console do provedor.',
      },
      noWalSwitchPrivilege: {
        title: 'O usuário não pode forçar a troca de segmento WAL',
        summary:
          'O streaming contínuo de WAL só envia um segmento depois que a origem o fecha. Por isso, em um banco de dados com poucas gravações, o WAL mais recente fica na origem até o segmento de 16 MB encher. Forçar a troca periodicamente é o que mantém o ponto de recuperação entre backups próximo do momento atual, e isso exige EXECUTE em pg_switch_wal(). Backups completos e incrementais não precisam disso: eles restauram até o ponto em que cada backup terminou e não reproduzem WAL arquivado.',
        switchBackupTypeNote:
          'Ou mude o tipo de backup para <bold>Completo + incremental</bold>, que não reproduz WAL arquivado.',
        managedNote:
          'No PostgreSQL gerenciado (RDS / Azure / GCP), a função pertence ao superusuário da plataforma e não é possível conceder EXECUTE nela a um papel do cliente. Por isso, o streaming contínuo de WAL não está disponível nesses serviços: use backups completos + incrementais.',
      },
      walLevelInvalid: {
        title: 'O wal_level está baixo demais',
        summary:
          'Para backups físicos, o wal_level precisa ser "replica" ou "logical". No momento, o valor é inferior.',
        applyNote:
          'Aplique a alteração abaixo e reinicie o PostgreSQL (o wal_level só entra em vigor depois de reiniciar).',
        managedNote:
          'No PostgreSQL gerenciado, defina wal_level no grupo de parâmetros do provedor.',
      },
      noWalSenders: {
        title: 'Nenhum WAL sender disponível',
        summary:
          'O max_wal_senders é 0, então o PostgreSQL não consegue transmitir WAL para os backups.',
        managedNote:
          'No PostgreSQL gerenciado, defina max_wal_senders no grupo de parâmetros do provedor.',
      },
      noReplicationSlots: {
        title: 'Nenhum slot de replicação disponível',
        summary:
          'O max_replication_slots é 0, então o PostgreSQL não consegue alocar um slot para os backups.',
        managedNote:
          'No PostgreSQL gerenciado, defina max_replication_slots no grupo de parâmetros do provedor.',
      },
      walSummaryDisabled: {
        title: 'O summarize_wal está desativado',
        summary:
          'O summarize_wal precisa estar ativado para backups incrementais. No momento, está desativado neste servidor.',
        applyNote: 'Aplique a alteração abaixo (não é preciso reiniciar).',
        thenNote: 'e depois',
        managedNote:
          'No PostgreSQL gerenciado, defina summarize_wal no grupo de parâmetros do provedor.',
      },
      customTablespaces: {
        title: 'Tablespaces personalizados não são suportados',
        summary:
          'Este cluster tem tablespaces fora de pg_default / pg_global, e os backups físicos não conseguem transmiti-los. Remova os tablespaces personalizados ou mude este banco de dados para backups lógicos.',
      },
      physicalReplicationUnsupported: {
        title: 'O Neon só suporta backups lógicos',
        summary:
          'O Neon não aceita conexões de replicação física, então este banco de dados não pode ter backup físico. Adicione-o novamente com o tipo de backup Lógico.',
      },
      systemIdentifierMismatch: {
        title: 'Este é outro cluster',
        summary:
          'O cluster neste endereço tem um identificador de sistema diferente daquele para o qual este backup foi configurado. Aponte o Databasus para o cluster original ou adicione um novo banco de dados.',
      },
      connectionFailed: {
        title: 'Não foi possível conectar',
        summary:
          'O Databasus não conseguiu abrir uma conexão de replicação. Verifique o host, a porta e o modo SSL, e confirme que nenhum firewall está bloqueando a conexão.',
      },
    },
  },
  restores: {
    list: {
      empty: 'Nenhuma restauração ainda',
    },
    targetDatabase: {
      select: 'Selecione o banco de dados de destino da restauração',
      description:
        'Informe os dados do banco de dados em que o backup será restaurado. <underline>O banco de dados vazio para a restauração precisa ser criado antes</underline>. Durante a restauração, todos os dados atuais dele serão apagados',
      notInUseHint:
        'Confira se ninguém está usando o banco de dados agora (provavelmente você não quer restaurar os dados no mesmo BD de onde o backup foi feito)',
      submit: 'Restaurar neste BD',
    },
    card: {
      startedAt: 'Início',
      duration: 'Duração',
      errorDetailsTooltip: 'Clique para ver os detalhes do erro',
      cancelTooltip: 'Cancelar restauração',
      expectedDurationHint:
        'A restauração costuma levar de 3 a 5 vezes mais tempo que o backup (às vezes menos, às vezes mais, dependendo do tipo de dados)',
      expectedDurationLimit: 'Ou seja, pode levar até {{duration}} (geralmente bem menos)',
    },
    errorDetails: {
      title: 'Detalhes do erro de restauração',
      copied: 'Mensagem de erro copiada para a área de transferência',
      excludeExtensionsTip:
        '<bold>💡 Dica:</bold> este erro costuma aparecer ao restaurar em serviços PostgreSQL gerenciados (como Yandex Cloud, AWS RDS e similares). Antes de restaurar, tente ativar <bold>"Ignorar extensões"</bold> nas Configurações avançadas.',
    },
    cancelConfirmation: {
      warning:
        '<bold>⚠️ Atenção:</bold> se você cancelar esta restauração, o banco de dados provavelmente ficará corrompido ou incompleto. Será preciso recriá-lo antes de tentar outra restauração.',
      question: 'Tem certeza de que deseja cancelar?',
      confirm: 'Sim, cancelar restauração',
    },
  },
  healthcheck: {
    attempts: {
      title: 'Verificações de disponibilidade',
      period: 'Período',
      periods: {
        today: 'Hoje',
        sevenDays: '7 dias',
        thirtyDays: '30 dias',
        allTime: 'Todo o período',
      },
      empty: 'Ainda não há dados',
    },
    config: {
      enable: 'Verificar disponibilidade',
      isEnabled: 'Verificação ativada',
      notifyWhenUnavailable: 'Notificar quando indisponível',
      checkIntervalMinutes: 'Intervalo de verificação (minutos)',
      attemptsBeforeDown: 'Falhas até marcar indisponível',
      attemptRetentionDays: 'Guardar histórico (dias)',
      tooltips: {
        enable: 'Ativa ou desativa a verificação de disponibilidade deste banco de dados',
        notifyWhenUnavailable: 'Envia notificações quando o banco de dados fica indisponível',
        checkIntervalMinutes:
          'Com que frequência verificar a disponibilidade do banco de dados (em minutos)',
        attemptsBeforeDown:
          'Quantas tentativas com falha são necessárias para o banco de dados ser considerado indisponível',
        attemptRetentionDays:
          'Por quantos dias guardar o histórico de verificações de disponibilidade',
      },
      neonConfirmationDescription:
        'Este banco de dados roda no Neon. O Neon suspende a computação quando ninguém está conectado e não a cobra enquanto ela está suspensa. Uma verificação por minuto mantém o banco de dados ativo, então a computação é cobrada o dia inteiro e sua fatura do Neon pode aumentar.',
    },
  },
  workspaces: {
    roles: {
      owner: 'Proprietário',
      admin: 'Administrador',
      member: 'Membro',
      viewer: 'Visualizador',
    },
    fields: {
      name: 'Nome do espaço de trabalho',
      namePlaceholder: 'Digite o nome do espaço de trabalho',
    },
    create: {
      title: 'Criar espaço de trabalho',
      submit: 'Criar espaço de trabalho',
      defaultName: 'Meu espaço de trabalho',
      description:
        'O espaço de trabalho é onde você agrupa:<lineBreak/>- seus bancos de dados;<lineBreak/>- armazenamentos (disco local, S3, etc.);<lineBreak/>- canais de notificação (e-mail, Slack, Telegram, etc.);<lineBreak/>- controle de acesso (se você trabalha em equipe).',
      nameRequired: 'Digite o nome do espaço de trabalho',
      created: 'Espaço de trabalho criado',
      permissionDenied: {
        title: 'Permissão negada',
        description:
          'Você não tem permissão para criar espaços de trabalho. Peça ao administrador para criar um para você.',
      },
    },
    settings: {
      databasusBackupInUse:
        'Os armazenamentos deste workspace recebem todos os backups do Databasus. Peça antes ao administrador do servidor que desative os backups do Databasus neles ou que adicione um armazenamento fora deste workspace.',
      title: 'Configurações do espaço de trabalho',
      readOnly: 'Você não tem permissão para alterar estas configurações',
      nameRequired: 'O nome do espaço de trabalho é obrigatório',
      saving: 'Salvando...',
      saveChanges: 'Salvar alterações',
      reset: 'Redefinir',
      updated: 'Informações básicas salvas',
    },
    delete: {
      dangerZone: 'Zona de perigo',
      title: 'Excluir este espaço de trabalho',
      description:
        'Não há como desfazer a exclusão de um espaço de trabalho. Todos os dados e recursos ligados a ele serão removidos permanentemente.',
      submit: 'Excluir espaço de trabalho',
      deleting: 'Excluindo...',
      notFound: 'Espaço de trabalho não encontrado',
      noPermission: 'Você não tem permissão para excluir este espaço de trabalho',
      hasDatabases:
        'Não é possível excluir o espaço de trabalho enquanto houver bancos de dados nele. Remova-os primeiro. Bancos de dados encontrados: {{count}}.',
      deleted: 'Espaço de trabalho excluído',
      confirmation: {
        title: 'Excluir espaço de trabalho',
        question: 'Tem certeza de que deseja excluir o espaço de trabalho <workspaceName/>?',
        warning:
          '<bold>Esta ação não pode ser desfeita.</bold> Todos os dados e recursos associados serão removidos permanentemente.',
        submit: 'Excluir espaço de trabalho',
      },
    },
    members: {
      title: 'Usuários',
      count: 'Membros: {{count}}',
      empty: 'Nenhum membro encontrado',
      emptyHint: 'Clique em "Adicionar membro" para começar',
      fields: {
        member: 'Membro',
        role: 'Papel',
        joined: 'Entrou em',
        actions: 'Ações',
        user: 'Usuário',
        userPlaceholder: 'user@company.com',
      },
      add: {
        button: 'Adicionar',
        mode: 'Forma de adicionar',
        existingUser: 'Usuário existente',
        invite: 'Convidar',
        title: 'Adicionar membro',
        submit: 'Adicionar membro',
        emailRequired: 'O e-mail é obrigatório',
        hint: 'Adicione um usuário que já tenha uma conta nesta instância.',
        inviteInstead: 'Nenhum usuário encontrado. <inviteLink>Convidar por link</inviteLink>',
        added: 'Membro adicionado',
      },
      roleChanged: 'Papel do membro atualizado',
      remove: {
        tooltip: 'Remover membro',
        title: 'Remover membro',
        question: 'Tem certeza de que deseja remover "{{email}}" deste espaço de trabalho?',
        removed: 'Membro "{{email}}" removido',
      },
      invitations: {
        mark: 'Convite',
        expires: 'Expira {{time}}',
        revoke: {
          title: 'Revogar convite',
          question: 'Revogar o convite de "{{name}}"? O link deixará de funcionar.',
          confirm: 'Revogar',
          tooltip: 'Revogar convite',
          revoked: 'Convite revogado',
        },
        dialog: {
          hint: 'Crie um link de uso único para uma pessoa que ainda não tem conta.',
          name: 'Nome temporário',
          namePlaceholder: 'João',
          nameRequired: 'Informe um nome',
          nameHint: 'Aparece na lista de membros até a pessoa se cadastrar com o próprio nome.',
          sendEmail: 'Enviar o convite por e-mail',
          recipient: 'Destinatário',
          emailHint: 'A pessoa pode se cadastrar com qualquer e-mail.',
          submit: 'Criar link',
        },
        created: {
          title: 'Link de convite',
          shownOnce:
            'Copie o link agora: ele aparece só uma vez. Ele serve para um cadastro em até 3 dias.',
          link: 'Link de convite',
          emailSent: 'O convite foi enviado para {{email}}.',
          emailFailed: 'Não foi possível enviar o e-mail. Envie o link você mesmo.',
          copyFailed: 'Não foi possível copiar o link. Selecione e copie manualmente.',
        },
      },
    },
    transferOwnership: {
      button: 'Transferir propriedade',
      title: 'Transferir a propriedade do espaço de trabalho',
      submit: 'Transferir propriedade',
      warning:
        '<bold>Atenção:</bold> esta ação não pode ser desfeita. Você deixará de ser o proprietário deste espaço de trabalho, e o novo proprietário terá controle total sobre ele.',
      noEligibleMembers:
        'Não há membros para quem transferir a propriedade. O espaço de trabalho precisa ter pelo menos mais um membro.',
      newOwner: 'Selecione o novo proprietário',
      newOwnerPlaceholder: 'Selecione um membro',
      newOwnerHint: 'O membro selecionado se tornará o proprietário do espaço de trabalho',
      memberRequired: 'Selecione o membro que receberá a propriedade',
      memberNotFound: 'Membro selecionado não encontrado',
      transferred: 'Propriedade transferida',
    },
    auditLogs: {
      empty: 'Nenhum log de auditoria encontrado para este espaço de trabalho.',
    },
  },
  users: {
    roles: {
      admin: 'Administrador',
      member: 'Membro',
    },
    fields: {
      name: 'Nome',
      email: 'E-mail',
      yourName: 'Seu nome',
      yourEmail: 'Seu e-mail',
      confirmPassword: 'Confirme a senha',
      newPassword: 'Nova senha',
    },
    validation: {
      emailInvalid: 'Insira um endereço de e-mail válido',
      nameRequired: 'O nome é obrigatório',
      emailRequired: 'O e-mail é obrigatório',
      passwordTooShort: 'A senha precisa ter pelo menos {{minLength}} caracteres',
      passwordsDoNotMatch: 'As senhas não coincidem',
    },
    oauth: {
      divider: 'ou use o e-mail',
      continueWithGithub: 'Continuar com GitHub',
      continueWithGoogle: 'Continuar com Google',
      invalidConfiguration: 'Configuração OAuth inválida',
    },
    signIn: {
      title: 'Entrar',
      submit: 'Entrar',
      noAccount: 'Não tem uma conta? <signUpLink>Crie uma</signUpLink>',
      emailNotFound:
        'Nenhuma conta foi encontrada com este e-mail. Verifique-o ou <docsLink>veja como encontrar sua conta</docsLink>.',
      forgotPassword: 'Esqueceu a senha?',
      setPassword: 'Definir uma senha',
      passwordRecoveryHint: 'Use a recuperação de senha para definir uma.',
      contactAdministratorHint: 'Entre em contato com o administrador para recuperar o acesso.',
    },
    signInCode: {
      title: 'Digite o código',
      description:
        'Enviamos um código de seis dígitos para {{email}}. Ele para de funcionar 10 minutos depois do envio.',
      code: 'Código de acesso',
      submit: 'Entrar',
      resend: 'Enviar outro código',
      backToSignIn: 'Voltar para o login',
      invalidCode: 'O código tem 6 dígitos',
      codeResent: 'Enviamos um novo código. O anterior não funciona mais.',
    },
    signInAuthenticatorCode: {
      title: 'Digite o código do aplicativo',
      description:
        'Abra seu aplicativo autenticador e digite o código de seis dígitos do Databasus.',
      recoveryDescription:
        'Digite um dos códigos de recuperação que você salvou ao conectar o aplicativo.',
      submit: 'Entrar',
      backToSignIn: 'Voltar para o login',
    },
    signInAuthenticatorSetup: {
      title: 'Conecte um aplicativo autenticador',
      description:
        'Esta instância exige um aplicativo autenticador para entrar. Conecte um agora para continuar.',
      submit: 'Confirmar',
      backToSignIn: 'Voltar para o login',
    },
    invitation: {
      title: 'Entrar no espaço de trabalho {{workspaceName}}',
      notFound: 'Convite não encontrado ou expirado',
      askForNewLink: 'Peça um novo link à pessoa que convidou você.',
      toSignIn: 'Ir para o login',
    },
    signUp: {
      title: 'Criar conta',
      namePlaceholder: 'João Silva',
      submit: 'Criar conta',
      administersInstance: 'Esta é a primeira conta desta instância, portanto ela a administrará.',
      hasAccount: 'Já tem uma conta? <signInLink>Entre</signInLink>',
    },
    requestPasswordReset: {
      title: 'Redefinir senha',
      description: 'Digite seu endereço de e-mail e enviaremos um código de redefinição.',
      submit: 'Enviar código',
      codeSent: 'Se esse e-mail estiver cadastrado, enviamos um código de redefinição',
      rememberPassword: 'Lembrou a senha? <signInLink>Entre</signInLink>',
    },
    resetPassword: {
      title: 'Redefinir senha',
      description: 'Digite o código enviado para o seu e-mail e a nova senha.',
      code: 'Código de redefinição',
      confirmPassword: 'Confirme a senha',
      submit: 'Redefinir senha',
      invalidCode: 'O código deve ter 6 dígitos',
      succeeded: 'Senha redefinida! Redirecionando para o login...',
      noCode: 'Não recebeu o código? <requestCodeLink>Solicite um novo</requestCodeLink>',
      backToSignIn: 'Voltar para o login',
    },
    profile: {
      title: 'Perfil',
      information: 'Informações do perfil',
      userId: 'ID do usuário',
      namePlaceholder: 'Digite seu nome',
      emailPlaceholder: 'Digite seu e-mail',
      role: 'Papel',
      saveChanges: 'Salvar alterações',
      noChanges: 'Não há alterações para salvar',
      updated: 'Perfil atualizado',
      signOut: 'Sair',
      apiTokens: {
        askYourAgent: 'Peça ao seu agente de IA',
        orCopy: 'ou copie o token',
        createdAt: 'Criado em {{date}}',
        title: 'Tokens de API',
        description:
          'Com um token, um agente de IA pode gerenciar o Databasus diretamente em seu nome.',
        create: 'Criar token',
        empty: 'Você ainda não tem tokens.',
        createTitle: 'Criar token de API',
        namePlaceholder: 'Token para o Claude',
        created: 'Token de API criado',
        save: 'Este token só é exibido uma vez.',
        copy: 'Copiar token',
        copied: 'Copiado',
        copyFailed: 'Não foi possível copiar o token. Copie-o manualmente.',
        unknown:
          'Não foi possível confirmar a criação do token. Verifique a lista antes de tentar novamente.',
        delete: 'Excluir token',
        deleteTitle: 'Excluir o token “{{name}}”?',
        consequence: 'As solicitações com este token falharão.',
      },
      devices: {
        title: 'Dispositivos',
        thisDevice: 'Este dispositivo',
        signedInAt: 'Entrou em {{date}}',
        activeNow: 'Ativo agora',
        activeAgo: 'Ativo {{relativeTime}}',
        signOutEverywhere: 'Sair de todos os dispositivos',
        signOutEverywhereTitle: 'Sair de todos os dispositivos?',
        signOutEverywhereDescription:
          'Você precisará entrar novamente em cada dispositivo, incluindo este.',
        kind: {
          iphone: 'iPhone',
          ipad: 'iPad',
          android: 'Android',
          windows: 'Windows',
          macos: 'macOS',
          linux: 'Linux',
          other: 'Outro dispositivo',
        },
      },
      changePassword: {
        title: 'Alterar senha',
        newPasswordPlaceholder: 'Digite a nova senha',
        confirmPassword: 'Confirme a nova senha',
        confirmPasswordPlaceholder: 'Digite a nova senha novamente',
        passwordsDoNotMatch: 'As novas senhas não coincidem',
        changing: 'Alterando a senha...',
        submit: 'Alterar senha',
        signInRequired: 'Senha alterada. Entre novamente com sua nova senha.',
      },
      authenticatorApp: {
        title: 'Autenticação em dois fatores (2FA)',
        description:
          'Com um aplicativo conectado, o login com senha pede um código do aplicativo em vez de um código por e-mail.',
        notConnected: 'Nenhum aplicativo autenticador conectado.',
        connectedAt: 'Conectado: {{time}}.',
        recoveryCodesLeft: 'Códigos de recuperação não usados: {{count}}.',
        connect: 'Conectar aplicativo',
        replace: 'Substituir aplicativo',
        regenerate: 'Gerar novos códigos de recuperação',
        disconnect: 'Desconectar aplicativo',
        requiredByInstance:
          'Esta instância exige um aplicativo autenticador, então você pode substituir o aplicativo, mas não desconectá-lo.',
        currentCode:
          'Para continuar, digite um código atual do seu aplicativo ou um código de recuperação não usado.',
        connectTitle: 'Conectar um aplicativo autenticador',
        replaceTitle: 'Substituir o aplicativo autenticador',
        replaceDescription:
          'Depois que você confirmar, o aplicativo antigo e os códigos de recuperação antigos param de funcionar.',
        regenerateTitle: 'Novos códigos de recuperação',
        regenerateDescription: 'Os códigos de recuperação anteriores param de funcionar.',
        disconnectTitle: 'Desconectar o aplicativo autenticador',
        disconnectDescription:
          'O login com senha não vai mais pedir um código do aplicativo, e os códigos de recuperação param de funcionar.',
        confirm: 'Confirmar',
        done: 'Concluir',
        connected: 'Aplicativo autenticador conectado',
        disconnected: 'Aplicativo autenticador desconectado',
      },
    },
    list: {
      title: 'Usuários do Databasus',
      loaded: 'Usuários carregados: {{count}}',
      searchPlaceholder: 'Buscar por e-mail ou nome...',
      empty: 'Nenhum usuário encontrado.',
      allLoaded: 'Todos os usuários foram carregados (total: {{count}})',
      columns: {
        user: 'Usuário',
        systemRole: 'Papel no sistema',
        isActive: 'Ativo?',
        created: 'Criado em',
        authenticatorApp: 'Aplicativo autenticador',
      },
      authenticatorAppConnected: 'Conectado',
      authenticatorAppNotConnected: 'Não conectado',
      resetAuthenticatorApp: 'Redefinir aplicativo',
      resetAuthenticatorAppConfirmation:
        'Redefinir o aplicativo autenticador de {{email}}? Os códigos de recuperação dessa pessoa param de funcionar. Se a instância exigir um aplicativo, ela conecta um novo no próximo login.',
      authenticatorAppReset: 'Aplicativo autenticador redefinido',
      roleLabel: 'Papel:',
      activeLabel: 'Ativo:',
      viewAuditLogs: 'Ver logs de auditoria',
      activated: 'Usuário ativado',
      deactivated: 'Usuário desativado',
      roleChanged: 'Papel do usuário alterado',
    },
    auditLogs: {
      title: 'Logs de auditoria do usuário',
      empty: 'Nenhum log de auditoria encontrado para este usuário.',
    },
  },
  verification: {
    triggers: {
      afterBackup: 'Após o backup',
      manual: 'Manual',
      scheduled: 'Agendada',
    },
    notificationTypes: {
      verificationSuccess: 'Verificação bem-sucedida',
      verificationFailed: 'Falha na verificação',
    },
    config: {
      scheduledVerification: 'Verificação agendada',
      scheduledVerificationTooltip:
        'Restaura periodicamente o backup mais recente em um container Postgres temporário para confirmar que ele pode ser restaurado. <docsLink>Veja como funciona</docsLink>',
      interval: 'Intervalo de verificação',
      afterBackup: 'Após o backup',
      afterBackupHint:
        'Roda automaticamente após cada backup bem-sucedido. Se houver verificações pendentes na fila, elas são canceladas para que a fila não cresça sem parar quando os backups forem mais rápidos que as verificações.',
      afterBackupKinds: 'Tipos de backup',
      afterBackupKindsRequired: 'Escolha pelo menos um tipo de backup',
      notifications: 'Notificações',
      noNotifications: 'Nenhuma',
    },
    runs: {
      title: 'Verificações de restauração',
      description:
        'Cada linha é uma tentativa de restaurar um backup deste banco de dados em uma cópia temporária',
      noAgentsWarning:
        'Nenhum agente de verificação registrado. Adicione um nas configurações do Databasus, na seção "Agentes de verificação". <docsLink>Saiba mais</docsLink>',
      empty: 'Nenhuma verificação de restauração ainda',
      allLoaded: 'Todas as verificações de restauração foram carregadas (total: {{total}})',
      attempt: 'tentativa {{attempt}}',
      restoreDuration: 'restauração: {{duration}}',
      durationTooltip: 'Tempo de restauração + verificação informado pelo agente.',
      walRange: 'Intervalo de WAL',
      restoredTo: 'Restaurado para {{time}}',
      databaseCount: 'Bancos de dados: {{count}}',
      checksums: {
        verified: 'Checksums de dados verificados',
        disabledOnSource:
          'Os checksums de dados estão desativados na origem e não foram verificados',
      },
      fields: {
        createdAt: 'Criada em',
        trigger: 'Execução',
        duration: 'Duração',
        restoredCluster: 'Cluster restaurado',
        actions: 'Ações',
      },
      actions: {
        cancel: 'Cancelar verificação',
        viewDetails: 'Ver detalhes',
      },
      details: {
        title: 'Detalhes da verificação de restauração',
        cancellationReason: 'Motivo do cancelamento',
        diagnostic: {
          title: 'Detalhes do erro',
          truncated: 'Parte do conteúdo foi omitida no meio para respeitar o limite de 64 KB.',
          unavailable: 'Nenhum diagnóstico detalhado foi salvo para esta verificação.',
          copied: 'Diagnóstico copiado',
          copyFailed:
            'Não foi possível copiar o diagnóstico. Selecione e copie o texto manualmente.',
        },
        failure: 'Falha',
        sections: {
          status: 'Status',
          timeline: 'Linha do tempo',
          results: 'Resultados e diagnóstico',
        },
        fields: {
          attempt: 'Tentativa',
          startedAt: 'Início',
          finishedAt: 'Fim',
          restoreDuration: 'Duração da restauração',
          verifyDuration: 'Duração da verificação',
          restoredDbSize: 'Tamanho do BD restaurado',
          schemas: 'Schemas',
          tables: 'Tabelas',
          pgRestoreExitCode: 'Código de saída do pg_restore',
          restoredToAt: 'Restaurado para',
          databases: 'Bancos de dados',
          checksums: 'Checksums de dados',
        },
        tableStats: {
          title: 'Linhas por tabela',
          empty: 'Nenhuma estatística por tabela foi informada.',
          schema: 'Schema',
          table: 'Tabela',
          rows: 'Linhas',
        },
      },
    },
    agents: {
      title: 'Agentes de verificação',
      description:
        'Agentes que executam as verificações de restauração para confirmar que um backup pode ser restaurado (<docsLink>saiba mais</docsLink>)',
      empty: 'Nenhum agente registrado ainda.',
      columns: {
        capacity: 'Capacidade',
        created: 'Criado em',
      },
      capacity: {
        cpu: '{{count}} CPU',
        ram: '{{size}} de RAM',
        disk: '{{count}} GB de disco',
        jobs: 'trabalhos: {{count}}',
        notReported: 'ainda não informada',
      },
      actions: {
        viewInstallCommands: 'Ver comandos de instalação',
        rotateToken: 'Trocar token',
      },
      deleteConfirmation: 'Excluir este agente?',
      deleted: 'Agente "{{name}}" excluído',
      copyFailed: 'Não foi possível copiar',
      agentId: 'ID do agente:',
      create: {
        title: 'Criar agente de verificação',
        tokenNotice: 'Um token será gerado e mostrado uma única vez na próxima tela.',
        namePlaceholder: 'Nome do agente',
        nameRequired: 'O nome é obrigatório',
      },
      rotate: {
        title: 'Trocar token',
        description:
          'Trocar o token de <agentName/> invalida o token atual na hora. Um agente que ainda use o token antigo será recusado no próximo heartbeat.',
      },
      token: {
        title: 'Token do agente',
        tokenFor: 'Token de <agentName/>:',
        shownOnce:
          'Ele aparece só uma vez. Guarde-o em um lugar seguro: não será possível vê-lo de novo.',
        confirmSaved: 'Já salvei o token',
      },
      install: {
        title: 'Comandos de instalação',
        description:
          'Comandos de instalação para <agentName/>. Substitua <tokenPlaceholder/> pelo token que você salvou ao criar este agente ou na última troca de token.',
        architecture: 'Arquitetura',
        stepInstall: 'Etapa 1 — Instalação',
        stepLaunch: 'Etapa 2 — Inicialização',
        capacityDefaults:
          'Os valores de capacidade abaixo são apenas um ponto de partida: ajuste <code>--max-cpu</code>, <code>--max-ram-mb</code>, <code>--max-disk-gb</code> e <code>--max-concurrent-jobs</code> à máquina que executa o agente.',
        afterInstallation: 'Depois da instalação',
        runsInBackground: 'Após o <code>start</code>, o agente roda em segundo plano',
        checkStatus: 'Ver o status: <code>./verification-agent status</code>',
        viewLogs: 'Ver os logs: <code>databasus-verification.log</code> no diretório de trabalho',
        stop: 'Parar o agente: <code>./verification-agent stop</code>',
      },
    },
  },
  notifiers: {
    advancedSettings: 'Configurações avançadas',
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
      all: 'Todos',
      backupSuccess: 'Backup bem-sucedido',
      backupFailed: 'Falha no backup',
      healthcheckSuccess: 'Verificação de disponibilidade bem-sucedida',
      healthcheckFailed: 'Falha na verificação de disponibilidade',
      verificationSuccess: 'Verificação de restauração bem-sucedida',
      verificationFailed: 'Falha na verificação de restauração',
    },
    mattermostDeliveryModes: {
      webhook: 'Webhook de entrada',
      bot: 'Conta de bot',
    },
    list: {
      addNotifier: 'Adicionar canal de notificação',
      searchPlaceholder: 'Buscar canal de notificação',
      noSearchResults: 'Nenhum canal de notificação encontrado para "{{query}}"',
      description:
        'Canal de notificação é o lugar para onde as notificações são enviadas (e-mail, Slack, Telegram, etc.)',
      backToList: '← Voltar para os canais de notificação',
    },
    card: {
      notifyTo: {
        email: 'Notificações por e-mail',
        telegram: 'Notificações no Telegram',
        webhook: 'Notificações via webhook',
        slack: 'Notificações no Slack',
        discord: 'Notificações no Discord',
        teams: 'Notificações no Teams',
        mattermost: 'Notificações no Mattermost',
      },
      hasSendError: 'Com erro de envio',
    },
    create: {
      namePlaceholder: 'Meu chat',
    },
    config: {
      namePlaceholder: 'Digite o nome...',
      settingsTitle: 'Configurações do canal de notificação',
      sendError: {
        title: 'Erro de envio',
        errorLabel: 'Erro:',
        clearHint: 'Para limpar este erro, faça uma das opções:',
        clearBySendingTest:
          '- envie uma notificação de teste pelo botão abaixo (mesmo que você já tenha alterado as configurações);',
        clearByNextNotification: '- aguarde a próxima notificação ser enviada sem erros;',
      },
      removeConfirmation: 'Remover este canal de notificação? Esta ação não pode ser desfeita.',
    },
    secretKeptPlaceholder: 'Salvo - deixe em branco para manter',
    testNotification: {
      send: 'Enviar notificação de teste',
      notDelivered: 'A mensagem de teste não foi entregue: {{error}}',
      sent: {
        title: 'Notificação de teste enviada!',
        description: 'A notificação de teste foi enviada com sucesso',
      },
    },
    transfer: {
      title: 'Transferir canal de notificação para outro espaço de trabalho',
      blockedByDatabases:
        'Este canal de notificação está em uso em alguns bancos de dados. Transfira ou remova esses bancos de dados primeiro.',
      description: 'Selecione o espaço de trabalho para onde transferir este canal de notificação.',
      targetWorkspace: 'Espaço de trabalho de destino',
      selectWorkspace: 'Selecione o espaço de trabalho',
      submit: 'Transferir',
    },
    fields: {
      botToken: 'Token do bot',
      targetChatId: 'ID do chat de destino',
      webhookUrl: 'URL do webhook',
      channelId: 'ID do canal',
      skipTlsVerify: 'Não verificar TLS',
      skipTls: 'Não verificar TLS',
    },
    email: {
      validation: {
        targetEmail: 'Informe um endereço de e-mail válido',
        smtpHost: 'Informe um servidor SMTP',
        smtpPort: 'Informe uma porta de 1 a 65535',
      },
      targetEmail: 'E-mail de destino',
      targetEmailTooltip: 'O e-mail em que você quer receber as mensagens',
      smtpHost: 'Host SMTP',
      smtpPort: 'Porta SMTP',
      smtpUser: 'Usuário SMTP',
      smtpPassword: 'Senha SMTP',
      smtpPasswordPlaceholder: 'senha',
      from: 'Remetente',
      fromTooltip:
        'Opcional. Endereço do remetente, com ou sem nome: Acme Backups <noreply@example.com>. Se ficar vazio, será usado o usuário SMTP quando ele for um endereço de e-mail; caso contrário, noreply@ com o host SMTP',
      fromAuto: '(automático)',
      skipTlsTooltip:
        'Não verifica o certificado TLS. Ative se o seu servidor SMTP usa um certificado autoassinado. Atenção: isso reduz a segurança.',
      security: 'Segurança da conexão',
      securityTooltip:
        'TLS criptografa a conexão desde o início e costuma ser usado na porta 465. STARTTLS criptografa a conexão depois de aberta e falha se o servidor não oferecer esse recurso. “Sem criptografia” envia a senha e as mensagens sem proteção: use apenas com um relay confiável que não tenha STARTTLS.',
      securityModes: {
        tls: 'TLS',
        starttls: 'STARTTLS',
        none: 'Sem criptografia',
      },
      heloName: 'Nome de saudação',
      heloNamePlaceholder: 'Automático',
      heloNameTooltip:
        'O nome com que o Databasus se apresenta ao servidor de e-mail (EHLO). Se ficar vazio, será usado o host de DATABASUS_URL ou o nome da máquina.',
    },
    telegram: {
      botTokenHelpLink: 'Como obter o token da API do bot do Telegram?',
      targetChatIdTooltip:
        'O chat em que você quer receber as mensagens (pode ser o seu chat privado ou um grupo)',
      chatIdHelp: {
        toggle: 'Como obter o ID do chat no Telegram?',
        privateChat:
          'Para obter o ID do seu chat, envie uma mensagem para <botLink>@getmyid_bot</botLink> no Telegram. <underline>Confirme que você iniciou o chat com o bot</underline>',
        group:
          'Para obter o ID do chat de um grupo, adicione ao grupo o seu bot e o <botLink>@getmyid_bot</botLink> e envie /start (o ID do chat vai aparecer)',
      },
      botApiUrl: 'URL da Bot API',
      botApiUrlTooltip:
        'Opcional. Um servidor próprio do Telegram Bot API ou um proxy reverso na frente da API do Telegram. Se ficar vazio, é usada a API oficial do Telegram. Esse servidor recebe o token do bot. Antes de usar um servidor próprio, encerre a sessão do bot na API oficial com o método logOut',
      useProxy: 'Usar proxy',
      useProxyTooltip: 'Usa um proxy para as requisições à API do Telegram',
      proxy: 'Proxy',
      proxyUrl: 'URL do proxy',
      proxyUrlTooltip: 'Aceita http, https, socks5 e socks5h. Pode incluir usuário e senha',
      sendToGroupTopic: 'Enviar para um tópico do grupo',
      sendToGroupTopicTooltip:
        'Ative para enviar as mensagens a um tópico específico de um chat em grupo',
      threadId: 'ID do tópico',
      threadIdTooltip: 'O ID do tópico para onde as mensagens devem ser enviadas',
      topicId: 'ID do tópico',
      threadIdHelp: {
        steps:
          'Para obter o ID do tópico, abra o tópico no seu grupo do Telegram, toque no nome dele no topo e abra as informações do tópico. Copie o link do tópico e pegue o último número da URL.',
        example:
          '<bold>Exemplo:</bold> se o link do tópico for <code>https://t.me/c/2831948048/3</code>, o ID do tópico é <code>3</code>',
        note: '<bold>Observação:</bold> tópicos só funcionam em chats de grupo, não em chats privados.',
      },
    },
    webhook: {
      method: 'Método',
      sendOn: 'Quando enviar',
      sendOnPlaceholder: 'Selecione os tipos de notificação',
      customHeaders: 'Cabeçalhos personalizados',
      customHeadersTooltip:
        'Adicione cabeçalhos HTTP personalizados à requisição do webhook (por exemplo, Authorization, X-API-Key)',
      savedHeadersHidden:
        '*Os valores dos cabeçalhos salvos ficam ocultos. Deixe um valor em branco para mantê-lo',
      headers: 'Cabeçalhos',
      headerNamePlaceholder: 'Nome do cabeçalho',
      headerNameInvalid:
        "Use apenas letras latinas, dígitos e os caracteres !#$%&'*+-.^_`|~. Espaços não são permitidos.",
      headerValuePlaceholder: 'Valor do cabeçalho',
      addHeader: 'Adicionar cabeçalho',
      hiddenHeaderValue: '(oculto)',
      bodyTemplate: {
        title: 'Modelo do corpo',
        headingVariable: '<variable/> — título da notificação',
        messageVariable: '<variable/> — mensagem da notificação',
        invalidJsonFormat: 'Formato JSON inválido',
        invalidJson: 'JSON inválido',
      },
      exampleRequest: {
        title: 'Exemplo de requisição',
        headers: 'Cabeçalhos:',
      },
    },
    slack: {
      howToConnect: 'Como conectar o Slack (como obter o token do bot e o ID do chat)?',
      testFailedHint:
        'Confira se o canal é público ou se o bot foi adicionado ao canal privado (via @invite) ou ao grupo. Para mensagens diretas, use o ID de usuário do perfil no Slack.',
    },
    discord: {
      channelWebhookUrl: 'URL do webhook do canal',
      howTo: {
        title: 'Como obter a URL do webhook do Discord:',
        createChannel: '1. Crie ou selecione um canal do Discord',
        openChannelSettings: '2. Abra as configurações do canal (ícone de engrenagem)',
        openIntegrations: '3. Vá em Integrações',
        createWebhook: '4. Crie um novo webhook',
        copyWebhookUrl: '5. Copie a URL do webhook',
        privacyNote: 'Observação: se necessário, torne o canal privado',
      },
    },
    teams: {
      howToConnect: 'Como conectar o Microsoft Teams?',
      powerAutomateUrl: 'URL do Power Automate',
      powerAutomateUrlLabel: 'URL do Power Automate:',
      powerAutomateUrlTooltip:
        'Endpoint HTTP do seu fluxo do Power Automate (gatilho When an HTTP request is received)',
    },
    mattermost: {
      howToConnect: 'Como conectar o Mattermost?',
      connectVia: 'Conectar via',
      incomingWebhookUrl: 'URL do webhook de entrada',
      serverUrl: 'URL do servidor',
      channelIdTooltip:
        'ID do canal com 26 caracteres, não o nome dele. Abra o canal, clique no nome e escolha View Info.',
      channel: 'Canal',
      showOptionalSettings: 'Mostrar configurações opcionais',
      hideOptionalSettings: 'Ocultar configurações opcionais',
      channelOverride: 'Substituir canal',
      channelOverrideTooltip:
        'Publica neste canal em vez daquele para o qual o webhook foi criado. O Mattermost ignora esta opção quando o webhook está preso a um canal.',
      postAsUsername: 'Publicar com o nome de usuário',
      postAsUsernameTooltip:
        'Exige a opção Enable integrations to override usernames ativada no console do sistema do Mattermost. Caso contrário, é ignorado.',
      postAsIconUrl: 'Publicar com o ícone (URL)',
      postAsIconUrlTooltip:
        'Exige a opção Enable integrations to override profile picture icons ativada no console do sistema do Mattermost. Caso contrário, é ignorado.',
      skipTlsTooltip:
        'Não verifica o certificado TLS. Ative se o seu servidor Mattermost usa um certificado autoassinado. Atenção: isso reduz a segurança.',
      webhookHowTo: {
        title: 'Como obter a URL de um webhook de entrada:',
        openIncomingWebhooks: '1. Menu principal → Integrations → Incoming Webhooks',
        addWebhook: '2. Clique em Add Incoming Webhook e escolha o canal',
        copyUrl: '3. Copie a URL gerada',
      },
      botHowTo: {
        title: 'Como obter um token de bot:',
        addBotAccount: '1. Integrations → Bot Accounts → Add Bot Account',
        copyToken: '2. Copie o token, que aparece uma única vez, logo após a criação',
        addBotToChannel: '3. Adicione o bot à equipe e ao canal',
      },
    },
  },
  backups: {
    cleanup: {
      pending: 'Excluindo arquivos antigos. Arquivos restantes: {{count}}.',
      retrying: 'A exclusão será tentada novamente para arquivos: {{count}}.',
      retryStatus: 'Atualizar status',
    },
    storageSwitch: {
      warning:
        'A troca de armazenamento remove imediatamente o histórico de backups anterior e ativa o novo armazenamento. Os arquivos antigos são excluídos em segundo plano. Um armazenamento inacessível atrasa a limpeza. Excluir explicitamente o armazenamento anterior interrompe a limpeza automática; os arquivos restantes precisam ser removidos manualmente. Novos backups físicos começam com um FULL.',
    },
    storageRemoval: {
      backupsDeleted:
        'As cópias dos backups nos armazenamentos removidos serão excluídas. A sincronização não terminou, então os backups que existem apenas nesses armazenamentos serão excluídos por completo. Backups a excluir: {{count}}.',
      copiesDeleted:
        'As cópias dos backups nos armazenamentos removidos serão excluídas. Todos os backups continuam nos demais armazenamentos.',
      physicalLosses:
        'As cópias dos backups e do WAL nos armazenamentos removidos serão excluídas. A sincronização não terminou, então o que existe apenas nesses armazenamentos será excluído por completo.',
      fullBackupsDeleted: 'Backups completos a excluir: {{count}}.',
      incrementalBackupsDeleted: 'Backups incrementais a excluir: {{count}}.',
      walSegmentsDeleted: 'Segmentos de WAL a excluir: {{count}}.',
      lostWalPeriods: 'Períodos de WAL perdido, do mais recente ao mais antigo:',
      walPeriod: '{{from}} - {{to}}',
      confirm: 'Remover armazenamentos e salvar',
    },
    encryption: {
      none: 'Nenhuma',
      encrypted: 'Ativada',
    },
    encryptionOptions: {
      none: 'Sem criptografia',
      encrypted: 'Criptografar os arquivos de backup',
    },
    list: {
      copies: {
        stored: 'Salvo em {{storage}}',
        pending: 'Aguardando cópia para {{storage}}',
        failing: 'A cópia para {{storage}} falha e é repetida',
      },
      totalUsage: 'Uso total: {{size}}',
      title: 'Backups',
      scheduledBackupsDisabled:
        'Os backups agendados estão desativados (você pode reativá-los na configuração de backup)',
      empty: 'Nenhum backup ainda',
      allLoaded: 'Todos os backups foram carregados (total: {{count}})',
      clickToSeeErrorDetails: 'Clique para ver os detalhes do erro',
      errorDetailsTitle: 'Detalhes do erro de backup',
      restoreTitle: 'Restaurar a partir do backup',
      columns: {
        createdAt: 'Criado em',
        created: 'Criado em',
        size: 'Tamanho',
        duration: 'Duração',
        actions: 'Ações',
      },
      actions: {
        cancelBackup: 'Cancelar backup',
        deleteBackup: 'Excluir backup',
      },
    },
    filters: {
      toggle: 'Filtros',
      allTypes: 'Todos os tipos',
      allStatuses: 'Todos os status',
      before: 'Antes de',
    },
    config: {
      backupsEnabled: 'Backups ativados',
      storage: 'Armazenamento',
      createNewStorage: 'Criar armazenamento',
      addStorageTitle: 'Adicionar armazenamento',
      storageList: 'Armazenamentos',
      addStorage: 'Adicionar armazenamento',
      primaryStorage: 'Principal',
      moveStorageUp: 'Mover {{storage}} para cima',
      moveStorageDown: 'Mover {{storage}} para baixo',
      removeStorage: 'Remover {{storage}}',
      unknownStorage: 'Armazenamento desconhecido',
      noStorages: 'Nenhum armazenamento',
      syncSummary: 'Copiados {{stored}} de {{total}}',
      syncFailing: 'Cópias com falha: {{count}}',
      retrySyncStatus: 'Atualizar status',
      storageDescription:
        'Armazenamento é o lugar onde os backups ficam guardados (disco local, S3, etc.)',
      encryption: 'Criptografia',
      notifications: 'Notificações',
      noNotifications: 'Nenhuma',
      gfs: {
        hourly: 'Por hora: {{count}}',
        daily: 'Diários: {{count}}',
        weekly: 'Semanais: {{count}}',
        monthly: 'Mensais: {{count}}',
        yearly: 'Anuais: {{count}}',
        notConfigured: 'Não configurado',
      },
    },
    logical: {
      retentionPeriods: {
        day: '1 dia',
        week: '1 semana',
        month: '1 mês',
        threeMonths: '3 meses',
        sixMonths: '6 meses',
        year: '1 ano',
        twoYears: '2 anos',
        threeYears: '3 anos',
        fourYears: '4 anos',
        fiveYears: '5 anos',
        forever: 'Para sempre',
      },
      retentionPolicyTypes: {
        gfs: 'GFS (retenção por períodos do calendário)',
        timePeriod: 'Período (últimos N dias)',
        count: 'Quantidade (últimos N backups)',
      },
      notificationTypes: {
        backupSuccess: 'Backup bem-sucedido',
        backupFailed: 'Falha no backup',
      },
      list: {
        backupNow: 'Fazer backup',
        makeBackupNow: 'Fazer backup agora',
        encrypted: 'Criptografado',
        sizeTooltip:
          'Em cima: o tamanho do arquivo de backup compactado que de fato fica no armazenamento (local, S3, etc.). Embaixo, em cinza: o tamanho original do banco de dados, sem compactação, no momento do backup. Os backups costumam ficar cerca de 5 vezes menores.',
        databaseSize: '{{size}} (tamanho do BD)',
        filesSize: '{{size}} sem compressão',
        filesSizeTooltip:
          'Em cima: o arquivo compactado que guardamos no armazenamento (local, S3 etc.). Embaixo (em cinza): o tamanho dos arquivos antes da compressão. Mídia e arquivos já compactados quase não diminuem.',
        deleteConfirmation: 'Tem certeza de que deseja excluir este backup?',
        actions: {
          restore: 'Restaurar a partir do backup',
          verifyRestore:
            'Verificar a restauração: coloca na fila um agente que restaura este backup em um banco de dados temporário e informa a contagem de linhas',
          download: {
            postgresql:
              'Baixar o arquivo de backup. Ele pode ser restaurado manualmente com o pg_restore (formato custom)',
            mysql:
              'Baixar o arquivo de backup. Ele pode ser restaurado manualmente com o cliente mysql (dump SQL)',
            mariadb:
              'Baixar o arquivo de backup. Ele pode ser restaurado manualmente com o cliente mariadb (dump SQL)',
            mongodb:
              'Baixar o arquivo de backup. Ele pode ser restaurado manualmente com o mongorestore (formato archive)',
            sqlite:
              'Baixar o arquivo do banco de dados. Para restaurá-lo, pare a aplicação e coloque o arquivo baixado no lugar do arquivo do banco dela',
            files:
              'Baixar o arquivo .tar.gz. O Windows 11 e o macOS o abrem com as ferramentas nativas; no Linux, extraia com tar -xzf como root para manter donos e permissões',
            other: 'Baixar o arquivo de backup',
          },
        },
        verifyRestore: {
          title: 'Verificar a restauração?',
          description:
            'Um agente vai restaurar este backup em um banco de dados temporário e informar a contagem de linhas. Isso pode levar algum tempo, dependendo do tamanho do backup. <docsLink>Como funciona?</docsLink>',
          queue: 'Colocar na fila',
          queued: 'Verificação de restauração na fila',
        },
      },
      config: {
        interval: 'Intervalo de backup',
        encryptionTooltip:
          'Se o backup for criptografado, os arquivos de backup no seu armazenamento (S3, local, etc.) não podem ser usados diretamente. Você pode restaurar os backups pelo Databasus ou baixá-los descriptografados pelo botão "Baixar".',
        retentionPolicy: 'Política de retenção',
        retention: {
          timePeriodTooltip:
            'Por quanto tempo manter os backups. Backups mais antigos que esse período são excluídos automaticamente.',
          count: 'Backups mais recentes',
          countTooltip:
            'Mantém só a quantidade informada de backups mais recentes. Os backups mais antigos além dessa quantidade são excluídos automaticamente.',
          countValue: 'Backups mais recentes: {{count}}',
          showGfsHint: 'O que é GFS (Grandfather-Father-Son)?',
          hideGfsHint: 'Ocultar',
          gfsHint: {
            summary: 'O GFS mantém backups recentes e guarda alguns mais antigos por mais tempo.',
            selection:
              '<strong>Escolha quantos backups manter</strong> por hora, dia, semana, mês e ano. Só contam os backups bem-sucedidos.',
            fileCount:
              '<strong>Um backup pode contar para várias configurações</strong>, por isso o total de arquivos pode variar.',
          },
          gfsTooltip:
            'GFS: horas e dias recentes do calendário, semanas, meses e anos concluídos e um candidato protegido do período atual.',
          gfsFields: {
            hourly: 'Backups por hora',
            daily: 'Backups diários',
            weekly: 'Backups semanais',
            monthly: 'Backups mensais',
            yearly: 'Backups anuais',
          },
        },
        advancedSettings: 'Configurações avançadas',
        retryIfFailed: 'Repetir o backup em caso de falha',
        retryIfFailedShort: 'Repetir se falhar',
        retryIfFailedTooltip:
          'Repete automaticamente os backups que falharem. Um backup pode falhar por problemas de rede, problemas no armazenamento ou indisponibilidade temporária do banco de dados.',
        maxFailedTries: 'Máximo de tentativas',
        maxFailedTriesTooltip:
          'Número máximo de novas tentativas para backups com falha. Você receberá uma notificação quando todas as tentativas falharem.',
      },
    },
    physical: {
      types: {
        full: 'Completo',
        incremental: 'Incremental',
        wal: 'WAL',
      },
      retentions: {
        chains: 'Cadeias',
        fullBackups: 'Backups completos',
        chainsAndFullBackups: 'Cadeias e backups completos',
      },
      fullBackupsPolicies: {
        lastN: 'Quantidade',
        gfs: 'GFS',
      },
      notificationTypes: {
        backupSuccess: 'Backup bem-sucedido',
        backupFailed: 'Falha no backup',
        chainBroken: 'Cadeia quebrada',
        walGap: 'Lacuna no WAL',
      },
      list: {
        backUpNow: 'Fazer backup agora',
        startRequirement:
          'Para iniciar um backup, ative os backups e escolha um armazenamento na configuração de backup.',
        fullBackup: 'Backup completo',
        incrementalBackup: 'Backup incremental',
        restore: 'Restaurar',
        restoreFromThisBackup: 'Restaurar a partir deste backup',
        pointInTimeRestoreTitle: 'Restauração point-in-time',
        walRange: {
          from: 'De',
          to: 'Até',
          segments: 'Segmentos',
          gap: 'Lacuna',
          gapBeforeTooltip:
            'Faltam segmentos WAL entre este intervalo e o anterior. A restauração point-in-time não consegue atravessar a lacuna.',
        },
        deleteFullConfirmation:
          'Excluir este backup completo remove toda a cadeia dele (todos os incrementais que dependem dele). Esta ação não pode ser desfeita. Continuar?',
        deleteIncrementalConfirmation:
          'Excluir este backup incremental remove todos os incrementais posteriores que dependem dele. Esta ação não pode ser desfeita. Continuar?',
        actions: {
          verifyRestore:
            'Verificar a restauração: coloca na fila um agente que restaura este backup em um cluster temporário e o verifica',
        },
        verifyRestore: {
          title: 'Verificar a restauração?',
          description:
            'Um agente vai restaurar este backup com a sua cadeia em um cluster temporário, verificar os checksums de dados e se cada banco de dados abre. Isso pode levar algum tempo, dependendo do tamanho do backup. <docsLink>Como funciona?</docsLink>',
          walDescription:
            'Um agente vai restaurar o cluster para o último momento restaurável deste intervalo de WAL em um cluster temporário, verificar os checksums de dados e se cada banco de dados abre. A última transação do intervalo não faz parte desse momento. <docsLink>Como funciona?</docsLink>',
          queue: 'Colocar na fila',
          queued: 'Verificação de restauração na fila',
        },
      },
      config: {
        fullBackupCadence: 'Frequência dos backups completos',
        incrementalBackupCadence: 'Frequência dos backups incrementais',
        incrementalMoreFrequent:
          'Os backups incrementais precisam rodar com mais frequência que os completos.',
        encryptionTooltip:
          'Se os backups forem criptografados, os arquivos no seu armazenamento não podem ser usados diretamente. Você pode restaurá-los pelo Databasus ou baixá-los descriptografados.',
        retention: 'Retenção',
        fullBackupsOnlyRetention:
          'Este banco de dados guarda só backups completos, então a retenção se aplica a eles.',
        retentionOptions: {
          chains: 'Manter as últimas N cadeias',
          chainsAndFullBackups: 'Manter as últimas N cadeias e backups completos',
        },
        retentionHelp: {
          chain:
            'Uma cadeia é um backup completo mais os incrementais (e o WAL transmitido) que dependem dele. Para restaurar, é preciso o backup completo e todos os incrementais da cadeia.',
          chains:
            'Mantém só as últimas N cadeias. Quando uma cadeia sai desse limite, o backup completo e todos os incrementais dela são excluídos: só é possível restaurar dentro das cadeias mantidas.',
          chainsAndFullBackups:
            'Mantém as últimas N cadeias para a recuperação point-in-time recente e, além disso, guarda backups completos mais antigos conforme a política abaixo (GFS ou últimos N). Eles servem como pontos de restauração de longo prazo depois que os incrementais deles forem excluídos.',
        },
        chainsCount: 'Cadeias',
        chainsCountTooltip:
          'Quantas cadeias de backup mais recentes manter. Uma cadeia é um backup completo mais os incrementais dele.',
        fullBackups: 'Backups completos',
        fullBackupsCount: 'Backups completos mais recentes',
        gfsFields: {
          hourly: 'Por hora',
          daily: 'Diários',
          weekly: 'Semanais',
          monthly: 'Mensais',
          yearly: 'Anuais',
        },
        chainsKept: 'Cadeias mantidas',
        fullBackupsKept: 'Backups completos mantidos',
        fullBackupsCountValue: 'Mais recentes: {{count}}',
        gfsHint: {
          summary:
            'O GFS mantém backups completos recentes e guarda alguns mais antigos por mais tempo.',
          selection:
            '<strong>Escolha quantos backups manter</strong> por hora, dia, semana, mês e ano. Só contam os backups bem-sucedidos.',
          fileCount:
            '<strong>Um backup pode contar para várias configurações</strong>, por isso o total de arquivos pode variar.',
          scope:
            '<strong>O GFS se aplica apenas a backups completos.</strong> Os incrementais e o WAL são gerenciados separadamente.',
        },
        gfsTooltip:
          'GFS: backups completos bem-sucedidos de horas e dias recentes do calendário e períodos semanais, mensais e anuais concluídos, mais o candidato atual.',
      },
      restore: {
        errorHints: {
          downloadInProgress:
            'Você já tem um download de backup ou de restauração em andamento. Aguarde a conclusão e tente novamente.',
          noRestorableBackup: 'Execute um backup completo, aguarde a conclusão e tente novamente.',
          targetTimeUnreachable:
            'Não é possível chegar ao momento solicitado: há uma lacuna no WAL ou o horário está fora do intervalo disponível. Escolha outro horário ou restaure o ponto mais recente disponível.',
        },
        backupIntro:
          'Comando de restauração deste backup. Um backup completo precisa apenas do próprio arquivo; um incremental precisa também do backup completo dele e de todos os incrementais anteriores.',
        pointInTimeIntro:
          'Restauração point-in-time. Escolha o momento de destino ou deixe em branco para restaurar o ponto mais recente disponível.',
        targetTime: 'Momento de destino',
        latestAvailable: 'Mais recente disponível',
        preparing: 'Preparando o comando de restauração...',
        linkExpiry:
          'O link de download só pode ser usado uma vez e expira em 15 minutos. Se um comando falhar com erro 401, abra esta janela de novo para gerar um novo link.',
        copied: 'Copiado',
        methods: {
          label: 'Método de restauração',
          script: 'Por script',
          manual: 'Manual',
        },
        environments: {
          host: 'PostgreSQL no host',
        },
        fields: {
          restoreDirectory: 'Diretório de restauração',
          pgBinPath: 'Caminho do bin do PostgreSQL',
          pgBinPathPlaceholder: '{{path}} (opcional)',
          pgImage: 'Imagem do PostgreSQL',
        },
        scriptTitles: {
          host: 'Execute no host de restauração',
          docker: 'Execute onde o Docker estiver disponível',
        },
        manualSteps: {
          download: 'Baixe o pacote',
          extract: 'Extraia o pacote',
          verify: 'Verifique a transferência',
          reconstruct: 'Reconstrua o diretório de dados',
          checkConfig: 'Verifique os arquivos de configuração do cluster',
          wireUpRecovery: 'Descompacte o WAL e configure a recuperação',
          recoveryParameters: 'Se a recuperação parar por causa de parâmetros',
        },
        beforeYouRun: {
          title: 'Antes de executar',
          host: {
            clientTools:
              'Instale as ferramentas de cliente do PostgreSQL {{version}} e informe o caminho do bin acima se elas não estiverem no PATH.',
            zstd: 'O zstd é necessário para descompactar o backup.',
            zstdWithWal: 'O zstd é necessário para descompactar o backup e o WAL dele.',
            emptyDirectory:
              'O diretório de restauração precisa estar vazio e não pode pertencer a um cluster em uso.',
          },
          docker: {
            image:
              'Use uma imagem postgres:{{version}}: a versão principal precisa ser a mesma da origem.',
            hostTools:
              'O host precisa de zstd, tar e curl: o download e toda a descompactação (do backup base) rodam no host, e só o pg_combinebackup roda no container, então a imagem do postgres não precisa de ferramentas extras.',
            hostToolsWithWal:
              'O host precisa de zstd, tar e curl: o download e toda a descompactação (do backup base e do WAL) rodam no host, e só o pg_combinebackup roda no container, então a imagem do postgres não precisa de ferramentas extras.',
          },
        },
        afterItFinishes: {
          title: 'Depois que terminar',
          host: {
            clusterLocation: 'O cluster fica em <dataDir/>.',
            changeOwner: 'Como root, altere o dono: <command/>.',
            start:
              'Inicie como postgres: <command/>, ou aponte o data_directory para esse diretório.',
            walReplay:
              'O PostgreSQL reproduz o WAL e é promovido: acompanhe no log a conclusão da recuperação.',
          },
          docker: {
            clusterLocation: '<dataDir/> no host é o cluster restaurado.',
            volumeMount:
              'O PostgreSQL {{version}} mantém o diretório de dados em <dataDir/>, dentro do volume <volumeDir/>. Monte o diretório de saída como a raiz desse volume, que é o que um docker-compose com <code>./pgdata:/var/lib/postgresql</code> espera:',
            dataDirectoryMount:
              'Monte o cluster (bind mount) no diretório de dados da imagem, <dataDir/>:',
            ownership:
              'O dono precisa ser o mesmo uid do postgres dentro da imagem (999 na imagem oficial).',
          },
          missingConfigFiles:
            'Um backup base copia só o diretório de dados. Se o PostgreSQL de origem guarda a configuração fora dele (é o layout do Debian/Ubuntu, <configDir/>), então <code>postgresql.conf</code>, <code>pg_hba.conf</code> e <code>pg_ident.conf</code> não estão no backup e o servidor não vai iniciar. Consulte os caminhos reais na origem com <code>psql -Atc "SHOW config_file"</code>, copie os três arquivos e depois comente <code>data_directory</code>, <code>hba_file</code>, <code>ident_file</code>, <code>external_pid_file</code> e as linhas <code>ssl</code> / <code>ssl_*</code>, crie <code>conf.d</code> e defina <code>listen_addresses = \'*\'</code> para um container. Se esses arquivos estão presentes e o mesmo erro continua, o problema é o diretório montado, não a configuração.',
        },
      },
      monitoring: {
        periods: {
          hour: 'Última hora',
          day: 'Último dia',
          week: 'Última semana',
        },
        levels: {
          notStreaming: 'O salvamento contínuo de alterações está desligado',
          collectingData: 'Coletando dados',
          broken: 'Algo está quebrado',
          needsAttention: 'Algo precisa de atenção',
          healthy: 'Tudo em ordem',
        },
        reasonLevels: {
          broken: 'Quebrado',
          needsAttention: 'Precisa de atenção',
          info: 'Para sua informação',
        },
        banner: {
          collectingDataDescription:
            'O streaming começou; os primeiros números aparecem em menos de um minuto.',
          notStreamingDescription:
            'Os backups estão desativados ou nenhum armazenamento foi selecionado. Você pode ativá-lo na <configLink>configuração</configLink>.',
          cannotConfirm: 'Não é possível confirmar o estado atual',
          cannotConfirmDescription: 'Último estado conhecido: {{level}}, há {{duration}}.',
          measuredAgo: 'Medido há {{duration}}',
          healthyHeadline: 'Todas as alterações estão sendo salvas',
          restoreUpTo:
            'Você pode restaurar o banco de dados para qualquer momento até {{moment}} (há {{age}}).',
          restoreOnlyUpTo:
            'Até que um novo backup completo termine, você só pode restaurar o banco de dados até {{moment}} (há {{age}}).',
          restoreFromUpTo:
            'Você pode restaurar o banco de dados para qualquer momento de {{from}} até {{moment}} (há {{age}}).',
          restoreFromUpToWithoutAge:
            'Você pode restaurar o banco de dados para qualquer momento de {{from}} até {{moment}}.',
          restoreUpToWithoutAge:
            'Você pode restaurar o banco de dados para qualquer momento até {{moment}}.',
          restoreOnlyUpToWithoutAge:
            'Até que um novo backup completo termine, você só pode restaurar o banco de dados até {{moment}}.',
          restoreNothingPending:
            'Nada pode ser restaurado até que o primeiro backup completo termine. Ele já está a caminho.',
          restoreNothing:
            'Ainda não há nada para restaurar, porque nenhum backup completo terminou.',
          startFullBackup: 'Iniciar backup completo',
          fullBackupRequested: 'Backup completo solicitado.',
          notMeasuredYet: 'Ainda sem medições',
          refreshFailed:
            'Não foi possível atualizar os dados. Os últimos números recebidos continuam na tela, e a próxima tentativa acontece em 30 segundos.',
        },
        keepingUp: {
          keepingUp:
            'O Databasus salva as alterações tão rápido quanto o banco de dados as grava: {{writeRate}} gravados, {{archiveRate}} salvos.',
          fallingBehind:
            'O banco de dados grava alterações mais rápido do que o Databasus consegue salvá-las, cerca de {{differenceRate}} a mais: {{writeRate}} contra {{archiveRate}}.',
          fallingBehindBacklog:
            'Ainda faltam salvar {{unsavedAmount}}, e esse volume cresce cerca de {{growthPerHour}} por hora.',
          catchingUp:
            'O Databasus está salvando as alterações acumuladas: faltam {{unsavedAmount}}, o que leva cerca de {{duration}}.',
          catchingUpWithoutEstimate:
            'O Databasus está salvando as alterações acumuladas: faltam {{unsavedAmount}}.',
          idle: 'O banco de dados quase não grava nada; as novas alterações chegam ao armazenamento em poucos minutos.',
          rebuildConsequence:
            'Nesse ritmo, o Databasus vai começar uma nova cadeia de backups a partir de um backup completo em cerca de {{duration}}.',
          limitConsequence:
            'Nesse ritmo, o banco de dados vai apagar alterações que o Databasus ainda não recebeu em cerca de {{duration}}.',
        },
        reasons: {
          systemIdentifierMismatch: {
            title: 'O endereço leva a outro cluster',
            whatHappened:
              'O Databasus parou de receber alterações porque o endereço leva a outro cluster PostgreSQL. Os backups existentes são preservados.',
            whatToDo:
              'Restaure o roteamento para o cluster original. O Databasus tenta novamente automaticamente e remove este erro após a retomada do fluxo verificado. Um cluster de outra versão principal do PostgreSQL com suporte, como um atualizado com pg_upgrade, é adotado automaticamente.',
          },
          streamingStopped: {
            title: 'O salvamento parou',
            whatHappened: 'O Databasus parou de receber alterações há {{duration}}.',
            whatToDo:
              'O Databasus tenta de novo sozinho. Se isso continuar, verifique os logs do Databasus.',
          },
          sourceUnreachable: {
            title: 'O banco de dados está inacessível',
            whatHappened: 'O Databasus não consegue se conectar ao banco de dados há {{duration}}.',
            whatToDo:
              'Verifique se o servidor do banco de dados está em execução e acessível a partir do Databasus.',
          },
          walChainBroken: {
            title: 'Alterações se perderam entre os backups',
            whatHappened:
              'Parte do histórico de alterações nunca chegou ao armazenamento, por isso as alterações posteriores não podem ser restauradas.',
            whatToDo: 'Inicie um backup completo na aba Backups.',
            whatToDoPending:
              'Um novo backup completo já está a caminho. Você pode acompanhá-lo na aba Backups.',
          },
          slotMissing: {
            title: 'O banco de dados parou de guardar alterações',
            whatHappened:
              'O banco de dados não guarda mais alterações para o Databasus: a reserva que o Databasus criou nele sumiu.',
            whatToDo:
              'O Databasus recria a reserva quando o streaming reinicia, mas as alterações feitas nesse meio-tempo se perdem. Inicie um backup completo na aba Backups e verifique se ninguém remove a reserva no banco de dados.',
            whatToDoPending:
              'O Databasus recria a reserva quando o streaming reinicia, e um novo backup completo já está a caminho. Verifique se ninguém remove a reserva no banco de dados.',
          },
          slotLost: {
            title: 'O banco de dados apagou alterações não salvas',
            whatHappened:
              'O banco de dados apagou alterações que o Databasus ainda não tinha recebido.',
            whatToDo:
              'O Databasus recomeça sozinho com um novo backup completo. Para evitar isso da próxima vez, acelere o salvamento ou deixe o banco de dados guardar mais alterações.',
          },
          archiveNotAdvancing: {
            title: 'As alterações não chegam ao armazenamento',
            whatHappened:
              'Há {{duration}} nenhuma alteração nova chega ao armazenamento, embora o banco de dados continue gravando.',
            whatToDo: 'Verifique se o armazenamento está acessível e tem espaço livre.',
          },
          archiveSlowerThanSource: {
            title: 'O salvamento está lento demais',
            whatHappened:
              'O banco de dados grava mais rápido do que o Databasus salva; o volume pendente cresceu {{amount}} em 10 minutos.',
            whatToDo:
              'Verifique a velocidade da rede até o armazenamento ou aproxime o armazenamento do Databasus.',
          },
          slotKeepsExtraWal: {
            title: 'O banco de dados guarda alterações a mais',
            whatHappened:
              'Há {{duration}} o banco de dados guarda para o Databasus mais registro de alterações do que o normal, e o volume continua crescendo.',
            whatToDo: 'Verifique se o servidor do banco de dados tem espaço livre em disco.',
          },
          slotLimitApproaching: {
            title: 'Alterações não salvas serão apagadas em breve',
            whatHappened:
              'Nesse ritmo, o banco de dados vai apagar alterações que o Databasus ainda não recebeu em cerca de {{duration}}.',
            whatToDo:
              'Acelere o salvamento ou aumente <code>max_slot_wal_keep_size</code> no banco de dados.',
          },
          nearSlotRebuild: {
            title: 'Perto de recomeçar',
            whatHappened:
              'As alterações ainda não recebidas pelo Databasus chegaram a {{amount}} dos {{limit}} em que o Databasus recomeça a partir de um backup completo.',
            whatToDo: 'Acelere o salvamento ou aumente o limite nas configurações de backup.',
          },
          localQueueFilling: {
            title: 'O buffer do Databasus está enchendo',
            whatHappened: 'O buffer do Databasus tem {{amount}} de {{limit}}.',
            whatToDo:
              'O Databasus pausa o recebimento sozinho quando o buffer enche. Verifique a velocidade do armazenamento.',
          },
          frequentRestarts: {
            title: 'O recebimento reinicia com frequência',
            whatHappened: 'Reinícios do recebimento na última hora: {{count}}.',
            whatToDo: 'Procure a causa nos logs do Databasus.',
          },
          forcedRotationRefused: {
            title: 'Períodos tranquilos chegam atrasados ao armazenamento',
            whatHappened:
              'O banco de dados se recusa a fechar o arquivo de alterações na hora certa, por isso as alterações de períodos tranquilos chegam mais tarde ao armazenamento.',
            whatToDo:
              'Dê ao usuário de backup permissão para executar <code>pg_switch_wal()</code>.',
          },
        },
        notices: {
          noSlotWalLimit: {
            title: 'Sem limite para alterações guardadas',
            whatHappened: 'O banco de dados guarda alterações para o Databasus sem limite.',
            whatToDo:
              'Um limite protege o disco do servidor do banco de dados se o Databasus ficar parado por muito tempo. O custo é um novo backup completo quando o limite é atingido. Ele é definido por <code>max_slot_wal_keep_size</code>.',
          },
          slotKeepsExtraWalSteadily: {
            title: 'O banco de dados guarda alterações a mais',
            whatHappened:
              'O banco de dados guarda para o Databasus mais registro de alterações do que o normal.',
            whatToDo:
              'Com carga alta isso é normal. Não é preciso fazer nada enquanto o volume não cresce.',
          },
          noFullBackupYet: {
            title: 'Ainda não há backup completo',
            whatHappened:
              'O primeiro backup completo ainda não terminou, por isso as alterações salvas ainda não podem ser restauradas.',
            whatToDo: 'Aguarde ou inicie-o na aba Backups.',
          },
        },
        figures: {
          lastSaved: 'Última alteração salva',
          waitingToBeSaved: 'Aguardando para ser salvo',
          notMeasured: 'Ainda não medido',
          averageHint: 'méd. 10 min',
        },
        restoreTimeline: {
          title: 'O que você pode restaurar',
          restorable: 'Pode ser restaurado',
          lost: 'Não pode ser restaurado',
          notSavedYet: 'Ainda não salvo no armazenamento',
          lostSentence:
            'Você não pode restaurar o banco de dados para momentos entre {{from}} e {{to}}: essas alterações nunca chegaram ao armazenamento.',
          moreLost: 'Outros períodos que não podem ser restaurados: {{count}}.',
          range: '{{from}} – {{to}}',
        },
        technicalDetails: {
          title: 'Detalhes técnicos',
        },
        path: {
          database: 'Banco de dados',
          databasus: 'Databasus',
          storage: 'Armazenamento',
          notReceivedYet: 'Ainda não recebido pelo Databasus',
          rebuildLimit:
            'Com {{amount}}, o Databasus começa uma nova cadeia a partir de um backup completo',
          allowanceLeft: 'Margem até o banco de dados apagar alterações: {{amount}}',
          nothingWaiting: 'Nada aguardando',
          ratesCaption:
            'As velocidades são médias dos últimos 10 minutos; as quantidades são as deste momento. Um banco de dados que grava em rajadas mostra uma velocidade mesmo sem nada aguardando.',
          waitingInBuffer: 'Aguardando no buffer',
          pauseLimit: 'O recebimento pausa com {{amount}}',
          receivingPaused: 'Recebimento pausado',
          nothingSavedYet: 'Nada salvo ainda',
          overLimit: 'Acima do limite',
          ofLimit: '{{amount}} de {{limit}}',
          notSavedYetAmount: 'Ainda não salvo no armazenamento: {{amount}}',
          unknownAmount: 'Desconhecido',
        },
        tooltips: {
          notSavedYet:
            'Alterações que o banco de dados gravou e que ainda não estão no armazenamento: as que o Databasus não recebeu mais as que aguardam no buffer dele. Nome técnico: WAL não arquivado.',
          notReceivedYet:
            'Alterações que o banco de dados guarda para o Databasus porque o Databasus ainda não as recebeu. Nome técnico: atraso do slot de replicação.',
          rebuildLimit:
            'Acima desse volume, o Databasus remove o slot de replicação e começa uma nova cadeia de backups, para que o disco do servidor do banco de dados não encha. Nome técnico: limite de atraso do WAL.',
          allowanceLeft:
            'Quanto o banco de dados ainda pode gravar antes de apagar alterações que o Databasus não recebeu. Nome técnico: safe_wal_size, limitado por max_slot_wal_keep_size.',
          waitingInBuffer:
            'Alterações que o Databasus recebeu, mas ainda não salvou no armazenamento. Nome técnico: fila local de WAL.',
          pauseLimit:
            'Quando o buffer chega a esse tamanho, o Databasus pausa o recebimento até ele esvaziar. Nome técnico: limite superior de contrapressão.',
          lastSaved:
            'Quando o arquivo de alterações mais recente chegou ao armazenamento. Nome técnico: último segmento de WAL arquivado.',
          writeRate:
            'A velocidade com que o banco de dados grava alterações, em média nos últimos 10 minutos. Nome técnico: taxa de gravação do WAL.',
          saveRate:
            'A velocidade com que o Databasus salva alterações no armazenamento, em média nos últimos 10 minutos. Nome técnico: taxa de arquivamento do WAL.',
        },
        charts: {
          keepingUpTitle: 'O Databasus está dando conta?',
          unsavedTitle: 'Quanto ainda não foi salvo?',
          unsavedSubtitle: 'Inclui o que o Databasus ainda não recebeu',
          bufferTitle: 'Buffer do Databasus',
          databaseWrites: 'Gravação do banco de dados',
          savedToStorage: 'Salvo no armazenamento',
          notSavedYet: 'Ainda não no armazenamento',
          notReceivedYet: 'Ainda não recebido pelo Databasus',
          waitingInBuffer: 'Aguardando no buffer',
          pauseLimit: 'Aqui o recebimento pausa',
          restarts: 'Reinícios',
          pauses: 'Pausas',
          notEnoughData:
            'Ainda não há dados suficientes para este período. Um período mais curto talvez já tenha um gráfico.',
          dataSince: 'Dados desde {{time}}',
          noMeasurements: 'Sem medições de {{from}} até {{to}}.',
          perSecond: '{{amount}}/s',
        },
        details: {
          slotStatus: 'Status do slot (wal_status)',
          allowance: 'Margem restante (safe_wal_size)',
          noLimit: 'Sem limite',
          averageSegmentWrite: 'Gravação média de um segmento',
          longestSegmentWrite: 'Gravação mais longa de um segmento',
          uploadConcurrency: 'Envios simultâneos',
          walToStoredRatio: 'Proporção entre WAL e tamanho salvo',
          walSegmentSize: 'Tamanho do segmento de WAL',
          sessionStart: 'Início da sessão de streaming',
          streamerState: 'Estado do streamer',
          sourceState: 'Estado da origem',
          restartsLastHour: 'Reinícios na última hora',
          milliseconds: '{{value}} ms',
          notAvailable: 'Indisponível',
          streamerStates: {
            running: 'Em execução',
            notRunning: 'Parado',
            notStarted: 'Ainda não iniciado',
          },
          sourceStates: {
            reachable: 'Acessível',
            unreachable: 'Inacessível',
            slotMissing: 'Acessível, sem slot de replicação',
          },
        },
        storageRestorability: {
          title: 'Até onde cada armazenamento restaura sozinho',
          upToBehind: 'Até {{moment}}, {{duration}} atrás',
          upTo: 'Até {{moment}}',
          notRestorable:
            'Ainda não é possível restaurar o banco de dados apenas a partir deste armazenamento',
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
    title: 'Backups do Databasus',
    description:
      'Salva o próprio Databasus: usuários, configurações, conexões com bancos de dados e a lista de backups. Se este servidor quebrar, você poderá recuperar o Databasus a partir desses backups em outro servidor.',
    retainSeparately:
      'Para recuperar, você precisa de um arquivo de backup do Databasus e da chave mestra que o criptografou. Guarde a chave e o acesso a pelo menos um armazenamento de destino fora deste servidor.',
    health: {
      notConfigured: 'Não configurado',
      initializing: 'Aguardando a primeira cópia',
      healthy: 'Protegido',
      partial: 'Parcialmente protegido',
      failed: 'Falhou',
      overdue: 'Atrasado',
      stopped: 'Parado',
      resuming: 'Retomando',
    },
    status: {
      titles: {
        notConfigured: 'O Databasus não tem backup',
        initializing: 'Aguardando o primeiro backup do Databasus',
        healthy: 'O Databasus tem backup',
        partial: 'Alguns armazenamentos não têm um backup recente do Databasus',
        failed: 'Os backups do Databasus estão falhando',
        overdue: 'Um backup do Databasus está atrasado',
        stopped: 'Os backups do Databasus estão parados',
        resuming: 'Os backups do Databasus estão sendo retomados',
      },
      lastBackup: 'Último backup <time/>',
      noSuccessfulBackup: 'Ainda não há nenhum backup bem-sucedido.',
      storageError: '{{storage}}: {{error}}',
      refreshFailed:
        'Não foi possível atualizar o status, então ele pode estar desatualizado: {{reason}}',
    },
    incidents: {
      failed: 'Os backups do Databasus estão falhando',
      partial: 'Alguns destinos dos backups do Databasus não têm uma cópia recente',
      overdue: 'Um backup do Databasus está atrasado',
      stopped: 'Os backups do Databasus estão parados porque nenhum armazenamento os recebe',
      since: 'Desde {{time}}',
      mailFailed: 'Não foi possível enviar o e-mail sobre este problema: {{error}}',
    },
    setup: {
      description: 'Escolha um armazenamento para começar a fazer backup do Databasus.',
      start: 'Configurar backups',
    },
    smtp: {
      missingTitle: 'O servidor de e-mail não está configurado',
      missingDescription:
        'Os e-mails sobre backups do Databasus com falha ou atrasados precisam do servidor de e-mail do sistema.',
      configure: 'Configurar SMTP',
      addressMissing:
        'Sua conta não tem um endereço de e-mail que possa receber alertas. Adicione um no seu perfil.',
    },
    destinations: {
      everyStorage: 'Fazer backup em todos os armazenamentos',
      everyStorageDescription:
        'Incluindo os armazenamentos que os membros dos workspaces adicionarem depois. É seguro: o backup é criptografado com a chave mestra.',
      excludedPicker: 'Exceto estes armazenamentos',
      excludedPickerPlaceholder: 'Selecione os armazenamentos que ficam de fora',
      picker: 'Armazenamentos de destino',
      pickerPlaceholder: 'Selecione armazenamentos',
      choice: '{{storage}} ({{workspace}}, {{provider}})',
      none: 'Nenhum armazenamento recebe os backups do Databasus, então o Databasus está sem backup.',
      unknownStorage: 'Armazenamento desconhecido',
      storageInWorkspace: '<storage/> <details>(espaço de trabalho: <workspace/>)</details>',
      lastSuccess: 'Última cópia bem-sucedida: {{time}}',
      remove: 'Remover {{storage}}',
      create: 'Criar um armazenamento',
      localWarning:
        'Um armazenamento local fica no mesmo servidor, então não protege contra a perda deste servidor.',
    },
    createDestination: {
      title: 'Criar um armazenamento de destino',
      workspace: 'Espaço de trabalho do novo armazenamento',
      newWorkspace: 'Criar um novo espaço de trabalho',
      createWorkspace: 'Criar espaço de trabalho',
      continue: 'Continuar',
      storageStep:
        'O armazenamento é criado no espaço de trabalho {{workspace}} e selecionado como destino.',
    },
    settings: {
      title: 'Configurações',
      storages: 'Armazenamentos',
      schedule: 'Agendamento dos backups',
      retentionDays: 'Manter cópias, dias',
      save: 'Salvar',
      saved: 'Configurações dos backups do Databasus salvas',
      firstBackupRequested: 'Configurações salvas. O primeiro backup do Databasus foi iniciado.',
      stopped:
        'Configurações salvas. Os backups do Databasus estão parados porque nenhum armazenamento os recebe.',
    },
    history: {
      copies: 'Cópias nos armazenamentos',
      copyWithError: '{{storage}} ({{workspace}}): {{status}} - {{error}}',
      copyUnavailable:
        '{{storage}} ({{workspace}}): o armazenamento foi excluído, então a cópia não está disponível',
      title: 'Backups recentes',
      start: 'Fazer backup agora',
      started: 'Backup do Databasus iniciado',
      startNeedsDestination: 'Selecione e salve um destino antes de iniciar um backup.',
      empty: 'Ainda não há backups do Databasus.',
      copy: '{{storage}} ({{workspace}}): {{status}}',
      showAll: 'Mostrar todos',
      downloadBackup: 'Baixar o backup de {{time}}',
      showMore: 'Mostrar mais',
    },
    backupStatuses: {
      inProgress: 'Em andamento',
      completed: 'Bem-sucedido',
      partial: 'Parcialmente bem-sucedido',
      failed: 'Falhou',
      interrupted: 'Interrompido',
    },
    copyStatuses: {
      pending: 'aguardando',
      uploading: 'enviando',
      retrying: 'tentando novamente',
      stored: 'armazenada',
      failed: 'falhou',
      interrupted: 'interrompida',
      deleted: 'excluída',
    },
  },
  setupChoice: {
    title: 'Como você quer começar?',
    continueSetup: 'Continuar a configuração do Databasus',
    recover: 'Restaurar o Databasus de um backup',
    later: 'Você também pode restaurar um backup mais tarde nas configurações do Databasus.',
    fileHint: 'Escolha o arquivo .dbbackup no armazenamento de backups.',
    combine: 'Como juntar as partes de um backup',
    saveKey:
      'A chave mestra atual também será substituída. Salve-a antes se precisar abrir backups desta instalação.',
  },
  instanceRecovery: {
    open: 'Recuperar a partir de um backup',
    form: {
      title: 'Recuperar a partir de um arquivo de backup do Databasus',
      description: 'Substitui esta instalação pelo estado salvo em um backup do Databasus.',
      archive: 'Arquivo de backup do Databasus',
      archivePlaceholder: 'Escolha ou arraste um arquivo',
      archiveHint: 'Baixe-o dos backups recentes ou pegue-o de um armazenamento.',
      archiveClear: 'Remover o arquivo',
      archiveMissing: 'Escolha um arquivo de backup do Databasus.',
      masterKey: 'Chave mestra da instalação de origem',
      masterKeyDescription:
        'Cole a chave exatamente como foi salva. A chave desta instalação abre apenas os próprios backups dela.',
      masterKeyMissing: 'Informe a chave mestra.',
      upload: 'Enviar e verificar',
      uploading: 'Enviando o arquivo...',
      preparing: 'Verificando e preparando o backup do Databasus...',
      ready:
        'Pare o servidor antigo do Databasus antes de continuar. Caso contrário, os dois servidores farão os mesmos backups.',
      snapshot: 'Snapshot de {{time}}, criado pelo Databasus {{version}}.',
      releaseMismatch:
        'Este arquivo foi criado pelo Databasus {{sourceRelease}}, e esta instalação executa a versão {{runningRelease}}. Recupere-o com o Databasus {{sourceRelease}}.',
      correctAndRetry:
        'Esta instalação não foi alterada. Escolha outro arquivo ou corrija a chave e tente novamente.',
      applying:
        'O Databasus está restaurando o backup e pode ficar indisponível por um momento. Esta página não significa que a recuperação terminou.',
      signInWithRestored:
        'Quando a página de login aparecer, entre com uma conta e uma senha do backup do Databasus.',
    },
    apply: {
      title: 'Substituir esta instalação',
      description:
        'As contas, as configurações e o histórico de backups atuais são substituídos pelo snapshot. Os tokens pessoais de API do snapshot voltarão a funcionar, inclusive os excluídos depois dele. Sua sessão atual termina, e você entra com uma conta do backup do Databasus.',
      confirmReplacement: 'Entendo que o estado atual desta instalação será substituído',
      submit: 'Substituir esta instalação',
    },
    discardedCleanup:
      'Gravações e exclusões de arquivos inacabadas da instância antiga foram descartadas em vez de repetidas: {{count}}. Esses arquivos podem precisar de limpeza manual.',
    restoredSignIn:
      'O Databasus foi recuperado a partir de um backup. Entre com uma conta e uma senha desse backup.',
    failures: {
      archiveInvalid:
        'O arquivo não é um backup válido do Databasus ou a chave mestra não corresponde a ele.',
      archiveIncomplete: 'O arquivo de backup do Databasus está incompleto.',
      masterKeyInvalid: 'A chave mestra não descriptografa este arquivo de backup do Databasus.',
      releaseMismatch: 'O backup do Databasus foi criado por outra versão do Databasus.',
      schemaIncompatible:
        'Use a compilação do Databasus que criou este backup ou escolha outro backup.',
      insufficientDiskSpace: 'Libere espaço no servidor do Databasus e tente novamente.',
      importFailed:
        'O Databasus não conseguiu importar este backup. Envie-o novamente ou escolha outro.',
      expired: 'A recuperação expirou. Envie o backup novamente.',
      quiescenceFailed:
        'O Databasus não conseguiu parar todas as tarefas. A instalação continua intacta. Aguarde o fim das tarefas e envie o backup novamente.',
      interrupted: 'A recuperação foi interrompida. Envie o backup novamente.',
    },
  },
  authenticatorApp: {
    setup: {
      qrCodeAlt: 'QR code para escanear com um aplicativo autenticador',
      scan: 'Escaneie o QR code com um aplicativo autenticador, como Google Authenticator, Microsoft Authenticator ou 1Password. Se esta página foi recarregada, escaneie o código mais recente.',
      secret: 'Ou digite esta chave manualmente no aplicativo',
      copySecret: 'Copiar chave',
      secretCopied: 'Chave copiada',
      copyFailed: 'O navegador não permitiu copiar. Digite a chave manualmente.',
    },
    code: {
      appCode: 'Código do aplicativo',
      recoveryCode: 'Código de recuperação',
      useRecoveryCode: 'Usar um código de recuperação',
      useAppCode: 'Usar um código do aplicativo',
      invalidAppCode: 'O código tem 6 dígitos',
    },
    recoveryCodes: {
      title: 'Salve seus códigos de recuperação',
      description:
        'Cada código substitui um código do aplicativo uma única vez, por exemplo, se você perder o celular. Eles só aparecem agora, então guarde-os em um lugar seguro, como um gerenciador de senhas.',
      copy: 'Copiar códigos',
      copied: 'Códigos copiados',
      copyFailed: 'O navegador não permitiu copiar. Baixe os códigos.',
      download: 'Baixar',
      saved: 'Salvei os códigos de recuperação',
    },
  },
  masterKey: {
    title: 'Chave mestra',
    open: 'Baixar a chave mestra',
    description:
      'O Databasus criptografa os backups com esta chave. Se você perder este servidor, vai precisar da chave para descriptografar seus backups (inclusive o backup do próprio Databasus)',
    loading: 'Obtendo a chave…',
    copy: 'Copiar',
    copied: 'Copiada',
    copyFailed: 'O navegador não permitiu copiar. Baixe a chave em vez disso.',
    download: 'Baixar',
    downloaded: 'Baixada',
    codeRequired:
      'Esta instalação exige o login em duas etapas, então confirme o acesso à chave com um código enviado ao seu e-mail.',
    codeFailed: 'Se o código continuar sem chegar, copie a chave do servidor manualmente.',
    appCodeRequired:
      'Esta instalação exige o login em duas etapas, então confirme o acesso com um código do seu aplicativo autenticador ou um código de recuperação não usado.',
    proof: {
      sendCode: 'Enviar um código de confirmação por e-mail',
      resendCode: 'Enviar um novo código',
      code: 'Código de confirmação',
      confirm: 'Continuar',
      wrongCode: 'O código está incorreto ou expirou. Envie um novo.',
    },
    host: {
      toggle: 'Copiar a chave diretamente do servidor',
      location:
        'Você também pode copiar o arquivo da chave do servidor: é <code>databasus-data/secret.key</code> na pasta onde você instalou o Databasus.',
    },
    onboarding: {
      title: 'Salve a chave mestra',
      close: 'Salvei em um lugar seguro',
      closeIn: 'Salvei em um lugar seguro ({{seconds}})',
      stepOf: 'Etapa {{step}} de {{total}}',
      next: 'Próximo',
      nextIn: 'Próximo ({{seconds}})',
      open: 'Abrir o Databasus',
      openIn: 'Abrir o Databasus ({{seconds}})',
      stagesLabel: 'Como a recuperação acontece',
      language: {
        title: 'Escolha o idioma da interface',
        label: 'Idiomas da interface',
      },
      legend: {
        databaseBackups: 'Backups do banco de dados',
        databasusBackups: 'Backups do Databasus',
      },
      scene: {
        storages: 'S3 / FTP / outros armazenamentos',
        server: 'Servidor',
        newServer: 'Novo servidor',
        masterKey: 'Sua chave mestra',
        serverLost: 'Perdido',
        serverRestored: 'Restaurado',
        databaseRunning: 'Funcionando',
        databaseRestored: 'Restaurado',
        cloudLost: 'Indisponível',
        cloud: 'Nuvem #{{number}}',
        regions: { america: 'América', europe: 'Europa' },
        providerExample: 'por exemplo, {{provider}}',
      },
      serverLoss: {
        title: 'O Databasus faz backup de si mesmo, então você pode restaurá-lo em outro servidor',
        stages: {
          backups: 'O Databasus faz backup do banco de dados e de si mesmo nos armazenamentos',
          serverLost: 'O servidor do Databasus cai e o banco de dados continua funcionando',
          newServer: 'Você inicia um novo servidor',
          restore: 'O Databasus se restaura do próprio backup com a sua chave mestra',
          backupsContinue: 'Os backups do banco de dados continuam',
        },
      },
      cloudLoss: {
        title:
          'Você pode fazer backup em 2 ou mais armazenamentos ao mesmo tempo, para não depender de uma única nuvem ou região',
        stages: {
          backups: 'O Databasus faz backup nas duas nuvens',
          cloudLost: 'A nuvem #{{number}} cai junto com os servidores dela',
          newServer: 'Você inicia um novo servidor na nuvem #{{number}}',
          databasusRestore: 'O Databasus se restaura do próprio backup com a sua chave mestra',
          databaseRestore: 'O Databasus restaura o banco de dados',
        },
      },
    },
  },
  instanceBackupNotices: {
    label: 'Aviso sobre os backups do Databasus',
    resuming:
      'O Databasus está retomando os próprios backups. Não há proteção até uma nova cópia dar certo.',
    setup: 'O Databasus não faz backup de si mesmo',
    setupDescription:
      'Escolha um armazenamento para os backups do Databasus, para poder restaurá-lo se você perder este servidor',
    configure: 'Configurar',
    open: 'Abrir os backups do Databasus',
    stale: 'Não foi possível atualizar o status.',
  },
  storages: {
    refreshingSettings: 'Atualizando as configurações de armazenamento…',
    multipart: {
      details: 'Detalhes técnicos',
      initiate:
        'Não foi possível iniciar o segundo envio. Peça ao administrador para verificar se o bucket permite envios em partes.',
      part: 'Falha ao enviar uma parte do segundo arquivo. Verifique a conexão e as permissões de envio em partes.',
      complete:
        'Não foi possível concluir o segundo envio. Peça ao administrador para verificar se o bucket permite envios em partes.',
      read: 'Não foi possível verificar o segundo arquivo de teste. Peça ao administrador para verificar o acesso de leitura e se o arquivo mudou.',
    },
    lock: {
      label: 'Bloqueio de backups',
      days: 'dias',
      hint: 'Informe o número de dias somente se o bucket não tiver um período de proteção padrão. Deixe em branco para usar as regras do bucket sem verificar o mínimo.',
      invalid: 'Digite um número inteiro de dias maior que zero.',
      tooLong: 'Prazo muito longo. Reduza o número de dias.',
      warning:
        'Nem administradores podem excluir os arquivos antes do prazo. Limpar o campo ou cancelar alterações mantém as proteções existentes.',
      minimum: 'Proteção mínima contra exclusão em dias: {{days}}',
      rules: 'A proteção segue as regras do bucket',
      failed:
        'Não foi possível verificar a proteção (dias: {{days}}). Peça ao administrador para conferir o prazo padrão e as permissões.',
      clearing:
        'Limpar o campo desativa a verificação. Antes, confira se as regras oferecem proteção suficiente.',
      requirements: 'Requisitos do S3',
    },
    usageUnavailable: 'Não foi possível atualizar o espaço ocupado pelos backups.',
    cleanup: {
      title: 'A limpeza ainda está em andamento',
      warning:
        'Estamos excluindo arquivos de backup que não são mais necessários, geralmente porque um banco de dados foi excluído ou passou a usar outro armazenamento. A limpeza costuma terminar rapidamente. Se você excluir este armazenamento agora, a limpeza automática será interrompida e será necessário excluir manualmente os arquivos de backup restantes.',
      wait: 'Aguardar',
      deleteAnyway: 'Excluir mesmo assim',
    },
    types: {
      local: 'Armazenamento local',
      s3: 'S3',
      nas: 'NAS',
      azureBlob: 'Azure Blob Storage',
      ftp: 'FTP',
      sftp: 'SFTP',
    },
    s3StorageClasses: {
      default: 'Padrão (Standard)',
      standard: 'Standard',
      standardIa: 'Standard - Infrequent Access',
      onezoneIa: 'One Zone - Infrequent Access',
      intelligentTiering: 'Intelligent Tiering',
      reducedRedundancy: 'Reduced Redundancy',
      glacierIr: 'Glacier Instant Retrieval',
    },
    azureBlobAuthMethods: {
      accountKey: 'Chave da conta',
      connectionString: 'String de conexão',
    },
    sftpAuthMethods: {
      both: 'Senha e chave privada',
      password: 'Senha',
      privateKey: 'Chave privada',
    },
    list: {
      searchPlaceholder: 'Buscar armazenamento',
      noSearchResults: 'Nenhum armazenamento encontrado para "{{query}}"',
      addStorage: 'Adicionar armazenamento',
      description:
        'Armazenamento é o lugar onde os backups ficam guardados (disco local, S3, etc.)',
      backToList: '← Voltar para os armazenamentos',
    },
    card: {
      type: {
        local: 'Tipo: armazenamento local',
        s3: 'Tipo: S3',
        nas: 'Tipo: NAS',
        azureBlob: 'Tipo: Azure Blob Storage',
        ftp: 'Tipo: FTP',
        sftp: 'Tipo: SFTP',
      },
    },
    config: {
      namePlaceholder: 'Digite o nome...',
      settingsTitle: 'Configurações do armazenamento',
      removeConfirmation: 'Remover este armazenamento? Esta ação não pode ser desfeita.',
      removeBlockedByBackups:
        'Um banco de dados faz backup neste armazenamento ou guarda backups nele. Primeiro remova o armazenamento das configurações de backup desse banco de dados.',
      openDatabasusBackups: 'Abrir os backups do Databasus',
    },
    actions: {
      testConnection: 'Testar conexão',
    },
    connectionTestSucceeded: {
      title: 'Conexão bem-sucedida!',
      description: 'A conexão com o armazenamento foi testada com sucesso',
    },
    connectionTestFailed: 'O teste do armazenamento falhou: {{error}}',
    transfer: {
      title: 'Transferir armazenamento para outro espaço de trabalho',
      blockedByDatabases:
        'Este armazenamento está em uso em alguns bancos de dados. Transfira ou remova esses bancos de dados primeiro.',
      description: 'Selecione o espaço de trabalho para onde transferir este armazenamento.',
      targetWorkspace: 'Espaço de trabalho de destino',
      selectWorkspace: 'Selecione o espaço de trabalho',
      submit: 'Transferir',
    },
    fields: {
      path: 'Caminho',
      share: 'Compartilhamento',
      domain: 'Domínio',
      useSsl: 'Usar SSL',
      useSslTls: 'Usar SSL/TLS',
      skipTls: 'Não verificar TLS',
      skipTlsVerify: 'Não verificar TLS',
      skipHostKey: 'Não verificar a chave do host',
      authMethod: 'Método de autenticação',
      privateKey: 'Chave privada',
      credentials: 'Credenciais',
      s3Bucket: 'Bucket S3',
      region: 'Região',
      accessKey: 'Chave de acesso',
      secretKey: 'Chave secreta',
      endpoint: 'Endpoint',
      folderPrefix: 'Prefixo da pasta',
      subPath: 'Subcaminho',
      prefix: 'Prefixo',
      blobPrefix: 'Prefixo dos blobs',
      virtualHost: 'Host virtual',
      storageClass: 'Classe de armazenamento',
      connection: 'String de conexão',
      connectionString: 'String de conexão',
      accountName: 'Nome da conta',
      accountKey: 'Chave da conta',
      containerName: 'Nome do container',
      userToken: 'Token do usuário',
    },
    edit: {
      namePlaceholder: 'Meu armazenamento',
      advancedSettings: 'Configurações avançadas',
      optionalPlaceholder: '{{example}} (opcional)',
      usernamePlaceholder: 'usuário',
      passwordPlaceholder: 'senha',
      remotePathTooltip: 'Caminho do diretório remoto onde os backups serão guardados (opcional)',
      local: {
        sameMachineWarning:
          'Os backups ficam na máquina do Databasus e se perdem se ela falhar. Recomendamos um armazenamento em nuvem, como o S3',
        subPathTooltip:
          "Pasta opcional dentro da pasta de dados para os backups deste armazenamento (por exemplo, 'nfs/team-a'). Não pode ser alterada depois da criação (caso contrário, os backups serão perdidos).",
        folderHint: 'Os backups ficam em <folder/>',
        mountHint:
          'Para mantê-los em outro disco, monte esse disco nesta pasta. Caso contrário, eles ficam no disco do Databasus.',
      },
      s3: {
        cloudflareR2Guide: 'Como usar com o Cloudflare R2?',
        neonPaste: {
          title: 'Cole as credenciais do {{service}}',
          hint: 'No Neon Console, clique em Connect, escolha Storage e copie o bloco .env. Gere uma credencial antes, para que o bloco traga as chaves.',
          pasteFromClipboard: 'Colar da área de transferência',
          orEnterManually: 'ou informe os dados manualmente',
          clipboardEmpty: 'A área de transferência está vazia',
          clipboardReadFailed:
            'Não foi possível ler a área de transferência. Verifique as permissões do navegador.',
          parsed: 'Campos preenchidos com as credenciais do Neon',
          parsedWithoutKeys:
            'Campos preenchidos, mas o bloco não traz as chaves. Gere uma credencial no Neon Console e cole o bloco novamente.',
          notNeonCredentials: 'O texto não é um bloco de credenciais do Neon Object Storage',
          guide: 'Como usar com o Neon Object Storage?',
        },
        invalidHost: 'Informe o endereço do servidor S3.',
        invalidScheme: 'Comece o endereço com http:// ou https://.',
        removeCredentials: 'Remova o @ e o nome de usuário ou a senha antes dele.',
        removeSuffix: 'Remova o sinal ? ou # e tudo o que vem depois.',
        invalidPath:
          'Separe os segmentos com uma única barra e deixe no máximo uma no final. Use apenas letras de A a Z e de a a z, dígitos e os caracteres -._~. Um segmento não pode conter apenas um ou dois pontos.',
        disableVirtualHosting:
          'Em “Configurações avançadas”, desmarque “Usar estilo virtual-hosted”.',
        invalidRegion:
          'Informe uma região da AWS, como us-east-1, ou deixe o campo em branco para detecção automática.',
        endpointTooltip:
          'URL de um endpoint compatível com S3 (opcional; deixe em branco para o AWS S3)',
        prefixTooltip:
          "Prefixo opcional para todas as chaves de objeto (por exemplo, 'backups/' ou 'my_team/'). Pode não funcionar com alguns armazenamentos compatíveis com S3. Não pode ser alterado depois da criação (caso contrário, os backups serão perdidos).",
        useVirtualHostedStyle: 'Usar estilo virtual-hosted',
        virtualHostTooltip:
          'Usa URLs no estilo virtual-hosted (bucket.s3.region.amazonaws.com) em vez do estilo path (s3.region.amazonaws.com/bucket). Pode ser necessário se aparecerem erros de COS.',
        skipTls: 'Não verificar TLS',
        skipTlsVerifyTooltip:
          'Não verifica o certificado TLS. Ative se o seu armazenamento compatível com S3 usa um certificado autoassinado. Atenção: isso reduz a segurança.',
        storageClassTooltip:
          'Classe de armazenamento S3 para os objetos enviados. Deixe o padrão para usar Standard. Alguns provedores oferecem classes mais baratas, como One Zone IA. Não use Glacier/Deep Archive: os arquivos precisam estar disponíveis na hora para as restaurações.',
      },
      nas: {
        shareWithSlashWarning:
          'Informe só o nome de um compartilhamento. Use o campo Caminho para subdiretórios (por exemplo, Compartilhamento: Databasus, Caminho: DB1)',
        useSslTooltip: 'Ativa a criptografia SSL/TLS para proteger a conexão',
        domainTooltip:
          'Nome do domínio Windows (opcional; deixe em branco se não usar autenticação de domínio)',
        pathPlaceholder: '{{example}} (opcional, sem barra no início)',
        pathTooltip: 'Caminho do subdiretório dentro do compartilhamento (opcional)',
      },
      azureBlob: {
        connectionStringTooltip: 'String de conexão do Azure Storage, disponível no Azure Portal',
        endpointTooltip:
          'URL de um endpoint personalizado (opcional; deixe em branco para o Azure padrão)',
        prefixTooltip:
          "Prefixo opcional para todos os nomes de blob (por exemplo, 'backups/' ou 'my_team/')",
      },
      ftp: {
        enableFtps: 'Ativar FTPS',
        useSslTooltip:
          'Usa criptografia TLS explícita (FTPS) para transferir os arquivos com segurança',
        skipCertificateVerification: 'Não verificar o certificado',
        skipTlsVerifyTooltip:
          'Não verifica o certificado TLS. Ative se o seu servidor FTP usa um certificado autoassinado. Atenção: isso reduz a segurança.',
      },
      sftp: {
        savedPassword: 'Há uma senha salva. Deixe o campo vazio para mantê-la.',
        savedPrivateKey: 'Há uma chave privada salva. Deixe o campo vazio para mantê-la.',
        requiredPassword: 'Digite uma senha para este método.',
        requiredPrivateKey: 'Digite uma chave privada para este método.',
        privateKeyTooltip:
          'Cole sua chave privada SSH (formato PEM). Aceita chaves RSA, DSA, ECDSA e Ed25519.',
        skipHostKeyVerification: 'Não verificar a chave do host',
        skipHostKeyTooltip:
          'Não verifica a chave SSH do host. Ative se você confia no servidor. Atenção: isso reduz a segurança.',
      },
    },
  },
};
