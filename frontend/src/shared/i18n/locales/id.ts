import type { en } from '@/shared/i18n/locales/en';

export const id: typeof en = {
  language: { nativeName: 'Bahasa Indonesia' },
  common: {
    dateTimeWithRelativeTime: '{{time}} ({{relativeTime}})',
    calendar: {
      monthLevelControl: 'Pilih bulan',
      yearLevelControl: 'Pilih tahun',
      nextMonth: 'Bulan berikutnya',
      previousMonth: 'Bulan sebelumnya',
      nextYear: 'Tahun berikutnya',
      previousYear: 'Tahun sebelumnya',
      nextDecade: 'Dekade berikutnya',
      previousDecade: 'Dekade sebelumnya',
      seconds: 'Detik',
    },
    actions: {
      clear: 'Hapus',
      togglePasswordVisibility: 'Tampilkan atau sembunyikan kata sandi',
      back: 'Kembali',
      cancel: 'Batal',
      close: 'Tutup',
      continue: 'Lanjut',
      copy: 'Salin',
      create: 'Buat',
      delete: 'Hapus',
      edit: 'Edit',
      ok: 'OK',
      remove: 'Hapus',
      retry: 'Coba lagi',
      save: 'Simpan',
      transfer: 'Pindahkan',
    },
    answers: { no: 'Tidak', yes: 'Ya' },
    fields: {
      host: 'Host',
      name: 'Nama',
      password: 'Kata sandi',
      port: 'Port',
      status: 'Status',
      type: 'Jenis',
      username: 'Nama pengguna',
    },
    states: { enabled: 'Aktif', loading: 'Memuat...' },
    messages: {
      copiedToClipboard: 'Disalin ke clipboard',
      addressChangedEnterSecretAgain: 'Alamat berubah. Masukkan nilai ini lagi.',
    },
    listSeparator: ', ',
    websiteLink: 'Situs web Databasus',
    confirmation: { title: 'Konfirmasi', actionCountdown: '{{action}} ({{seconds}})' },
    command: {
      or: 'atau',
      copy: 'Salin {{name}}',
      prompt: 'Salin perintah AI',
      copied: 'Disalin',
      failed: 'Tidak dapat menyalin. Pilih teks dan salin secara manual.',
    },
  },
  app: {
    update: {
      downloading: 'Mengunduh',
      install: 'Perbarui sekarang',
      unavailable: 'Unduhan otomatis tidak tersedia.',
      manual: 'Unduh penginstal secara manual.',
      openFailed: 'Penginstal tidak dapat dibuka.',
      reveal: 'Tampilkan di folder',
    },
    documentTitle: 'Databasus - backup database (PostgreSQL, MySQL, MongoDB)',
    languageControl: { title: 'Bahasa: {{language}}' },
    theme: { title: 'Tema: {{theme}}', light: 'Terang', dark: 'Gelap', system: 'Sistem' },
    navigation: {
      menu: 'Menu navigasi',
      databases: 'Database',
      storages: 'Penyimpanan',
      notifiers: 'Kanal notifikasi',
      workspaceSettings: 'Pengaturan',
      profile: 'Profil',
      databasusSettings: 'Pengaturan Databasus',
      users: 'Pengguna',
      connectAi: 'Hubungkan AI',
      docs: 'Dokumentasi',
      documentation: 'Dokumentasi',
      community: 'Komunitas',
      discord: 'Discord',
      telegram: 'Telegram',
      newVersionAvailable: 'Versi baru tersedia',
    },
    diskUsage: {
      title: 'Penggunaan disk',
      hint: 'Backup lokal dan restore membutuhkan ruang disk yang cukup. Untuk restore, sediakan ruang kosong sebesar ukuran backup.',
      summary: '{{used}} dari {{total}} GB terpakai ({{percent}}%)',
    },
    workspaceSelection: {
      create: 'Buat ruang kerja',
      selected: 'Ruang kerja terpilih',
      createNew: '+ Buat ruang kerja baru',
    },
    starButton: {
      label: 'Beri bintang di GitHub',
      ariaLabel: 'Beri bintang untuk databasus/databasus di GitHub',
    },
    clipboardPaste: {
      title: 'Tempel dari clipboard',
      submit: 'Kirim',
      description: 'Akses clipboard otomatis tidak tersedia. Tempel konten di bawah ini.',
    },
    oauthCallback: {
      failedTitle: 'Autentikasi gagal',
      notCompleted: 'Proses masuk belum selesai. Silakan mulai lagi.',
      returnToSignIn: 'Kembali ke halaman masuk',
      completing: 'Menyelesaikan autentikasi...',
    },
  },
  errors: {
    storageChanged: 'Pengaturan penyimpanan berubah. Periksa sebelum menguji lagi.',
    cleanupPending:
      'Pembersihan file masih berlangsung. Tunggu sampai selesai, atau hapus penyimpanan terkait satu per satu dan konfirmasikan bahwa file yang tersisa harus dihapus secara manual.',
    alreadyMember: 'Pengguna ini sudah menjadi anggota ruang kerja.',
    userNotFound: 'Tidak ada akun dengan alamat email ini.',
    cannotChangeOwnRole: 'Kamu tidak bisa mengubah role sendiri di ruang kerja.',
    ownerRequiresTransfer:
      'Pemilik tidak bisa diubah atau dihapus. Alihkan kepemilikan ke anggota lain terlebih dahulu.',
    workspaceNotEmpty:
      'Ruang kerja masih memiliki database. Hapus database terlebih dahulu, lalu hapus ruang kerja.',
    databaseConnectionFailed: 'Tidak dapat terhubung ke database: {{detail}}',
    slotWalLimitMissing:
      'Server ini tidak membatasi perubahan yang disimpannya untuk Databasus. Atur batasnya, lalu simpan lagi.',
    slotWalLimitNotSettable:
      'Databasus tidak dapat mengatur batas. Jalankan perintah ini sebagai superuser, lalu gunakan Periksa lagi.',
    inUse:
      'Masih digunakan oleh database, backup, atau restore yang sedang berjalan. Coba lagi setelah tidak ada yang menggunakannya.',
    backupDeletionBlocked:
      'Backup tidak dapat dihapus. Coba lagi. Jika masalah berlanjut, periksa perlindungan terhadap penghapusan dan izin akses penyimpanan.',
    backupNotCompleted: 'Hanya backup yang sudah selesai yang bisa diverifikasi.',
    alreadyRunning: 'Proses ini sedang berjalan. Tunggu sampai selesai dan coba lagi.',
    noExtendableChain: 'Jalankan backup penuh sebelum memulai backup inkremental.',
    noRestorableBackup: 'Belum ada backup selesai yang bisa di-restore.',
    targetTimeUnreachable:
      'Waktu yang diminta tidak dapat dicapai dengan backup dan WAL yang tersedia.',
    notRunning: 'Proses sudah berhenti sehingga tidak ada yang bisa dibatalkan.',
    databasusBackupInUse:
      'Ini adalah penyimpanan terakhir tempat Databasus menyimpan backup-nya sendiri, jadi penyimpanan ini tidak bisa dihapus. Minta administrator server menambahkan penyimpanan lain atau mematikan backup Databasus ke penyimpanan ini.',
    storageUnavailable: 'Penyimpanan tidak dapat menyediakan file ini.',
    recoveryIncompatible: 'Rilis Databasus ini tidak dapat memulihkan file cadangan Databasus ini.',
    recoveryNotReady:
      'Pemulihan ini tidak mengizinkan tindakan tersebut dalam keadaannya sekarang.',
    identityProofInvalid: 'Kode konfirmasi salah, kedaluwarsa, atau sudah dipakai.',
    identityProofUnavailable:
      'Kode konfirmasi tidak dapat dikirim: tidak ada server email atau alamat email yang dapat menerimanya.',
    archiveTooLarge: 'File melebihi batas unggahan yang dikonfigurasi.',
    onboardingStepOutOfOrder:
      'Selesaikan dulu langkah orientasi sebelumnya. Muat ulang halaman untuk melanjutkan.',
    instanceUnhealthy: 'Instance sedang bermasalah.',
    insufficientDiskSpace: 'Ruang disk kosong di server Databasus tidak cukup: {{detail}}',
    unknown: 'Terjadi kesalahan. Coba lagi.',
    networkUnreachable: 'Server Databasus tidak dapat dijangkau. Periksa koneksi dan coba lagi.',
    requestFailed:
      'Server tidak dapat menyelesaikan permintaan (HTTP {{status}}). Coba lagi nanti.',
    signInCodeIncorrect: 'Kode salah.',
    pendingSignInNotUsable: 'Proses masuk ini tidak bisa dilanjutkan. Silakan masuk lagi.',
    pendingSignInNotResendable: 'Langkah masuk ini tidak mengirim kode.',
    secondFactorInvalid: 'Kode salah atau sudah pernah dipakai.',
    tooManyWrongCodes:
      'Terlalu banyak kode salah yang dimasukkan untuk akun ini. Anda bisa mencoba lagi nanti, paling lama dalam satu jam.',
    authenticatorAppRequired:
      'Instance ini mewajibkan aplikasi autentikator, jadi sambungannya tidak bisa diputus. Anda bisa menggantinya.',
    authenticatorSetupNotUsable:
      'Penyiapan ini sudah kedaluwarsa atau menerima terlalu banyak kode salah. Hubungkan aplikasi lagi dari awal.',
    signInCodeNotSent:
      'Instance tidak dapat mengirim kode masuk. Coba lagi nanti atau hubungi admin.',
    tooManySignInCodes:
      'Terlalu banyak permintaan kode masuk untuk akun ini dalam satu jam terakhir. Coba lagi nanti.',
    signInCodeResentTooSoon:
      'Kode baru dikirim kurang dari semenit lalu. Tunggu satu menit sebelum meminta kode lagi.',
    rateLimited: 'Terlalu banyak percobaan. Tunggu sebentar dan coba lagi.',
    emailNotConfigured: 'Server email belum dikonfigurasi pada instance ini.',
    invitationNotFound: 'Undangan tidak ditemukan atau sudah kedaluwarsa.',
    publicUrlNotConfigured:
      'Alamat publik instance belum dikonfigurasi. Atur DATABASUS_URL untuk mengirim tautan undangan lewat email.',
    adminEmailMissing: 'Akun kamu tidak memiliki alamat email yang valid untuk menerima email uji.',
    invalidRequest:
      'Server menolak permintaan karena tidak valid. Muat ulang halaman dan coba lagi.',
    notFound: 'Item yang diminta tidak ditemukan. Item tersebut mungkin sudah dihapus.',
    internal: 'Terjadi kesalahan internal server. Coba lagi nanti.',
    unauthenticated: 'Sesi kamu sudah berakhir. Silakan masuk lagi.',
    permissionDenied: 'Kamu tidak memiliki izin untuk melakukan tindakan ini.',
    humanVerificationFailed: 'Verifikasi manusia gagal. Selesaikan pemeriksaan dan coba lagi.',
    emailNotFound: 'Tidak ada akun dengan alamat email ini. Periksa alamatnya.',
    passwordIncorrect: 'Kata sandi salah.',
    passwordNotSet: 'Akun ini belum memiliki kata sandi.',
    passwordNotSetGoogle: 'Akun ini belum memiliki kata sandi. Masuk dengan Google.',
    passwordNotSetGithub: 'Akun ini belum memiliki kata sandi. Masuk dengan GitHub.',
    passwordNotSetGoogleGithub:
      'Akun ini belum memiliki kata sandi. Masuk dengan Google atau GitHub.',
    userDeactivated: 'Akun ini dinonaktifkan. Minta admin untuk mengaktifkannya.',
    registrationClosed: 'Pendaftaran di instance ini ditutup. Minta undangan kepada admin.',
    emailTaken: 'Alamat email ini sudah digunakan.',
    invalidResetCode: 'Kode reset salah atau sudah kedaluwarsa. Minta kode baru.',
    oauthNotConfigured: 'Masuk melalui penyedia ini belum dikonfigurasi pada instance ini.',
    oauthFailed:
      'Penyedia layanan masuk tidak mengonfirmasi akun kamu. Pastikan alamat email di layanan tersebut sudah diverifikasi dan coba lagi.',
  },
  status: {
    logicalBackup: {
      inProgress: 'Sedang berjalan',
      completed: 'Berhasil',
      failed: 'Gagal',
      canceled: 'Dibatalkan',
    },
    physicalBackup: {
      inProgress: 'Sedang berjalan',
      completed: 'Berhasil',
      error: 'Error',
      chainBroken: 'Rantai terputus',
      canceled: 'Dibatalkan',
    },
    restoreVerification: {
      verifiedSuccessful: 'Terverifikasi',
      verificationFailed: 'Verifikasi gagal',
    },
    restore: {
      inProgress: 'Sedang berjalan',
      completed: 'Berhasil',
      failed: 'Gagal',
      canceled: 'Dibatalkan',
    },
    verification: {
      pending: 'Menunggu',
      running: 'Sedang berjalan',
      completed: 'Berhasil',
      failed: 'Gagal',
      canceled: 'Dibatalkan',
    },
    health: { available: 'Tersedia', unavailable: 'Tidak tersedia' },
    agent: {
      neverSeen: 'Belum pernah terhubung',
      online: 'Online',
      stale: 'Respons terlambat',
      offline: 'Offline',
    },
  },
  schedules: {
    hours: 'Jam',
    minutes: 'Menit',
    timePeriod: 'AM atau PM',
    types: {
      hourly: 'Setiap jam',
      daily: 'Setiap hari',
      weekly: 'Setiap minggu',
      monthly: 'Setiap bulan',
      cron: 'Cron',
    },
    weekdays: {
      mon: 'Sen',
      tue: 'Sel',
      wed: 'Rab',
      thu: 'Kam',
      fri: 'Jum',
      sat: 'Sab',
      sun: 'Min',
    },
    weekday: 'Hari',
    dayOfMonth: 'Tanggal',
    cronExpression: 'Ekspresi cron (UTC)',
    timeOfDay: 'Waktu',
    nextRun: 'Jadwal berikutnya {{time}}',
    invalidCron: 'Ekspresi cron tidak valid',
    cronHelp: {
      format: 'Format cron: menit jam tanggal bulan hari (UTC)',
      examples: 'Contoh:',
      dailyAt2am: 'Setiap hari pukul 02.00 UTC',
      every6Hours: 'Setiap 6 jam',
      mondaysAt3am: 'Setiap Senin pukul 03.00 UTC',
      twiceAMonth: 'Tanggal 1 dan 15 pukul 04.30 UTC',
    },
  },
  auditLogs: {
    title: 'Log audit',
    open: 'Buka',
    columns: { user: 'Pengguna', message: 'Pesan', workspace: 'Ruang kerja', created: 'Dibuat' },
    systemUser: 'Sistem',
    empty: 'Log audit tidak ditemukan.',
    loadingMore: 'Memuat log lainnya...',
    allLoaded: 'Semua log dimuat',
  },
  settings: {
    title: 'Pengaturan Databasus',
    externalRegistrations: {
      title: 'Izinkan pendaftaran eksternal',
      description:
        'Nonaktif secara bawaan. Jika aktif, siapa pun bisa membuat akun dari layar masuk.',
    },
    memberInvitations: {
      title: 'Izinkan undangan dari anggota',
      description:
        'Jika aktif, admin ruang kerja yang bukan admin instance bisa membuat tautan undangan. Jika nonaktif, hanya admin instance yang bisa mengundang orang baru.',
    },
    memberWorkspaceCreation: {
      title: 'Anggota bisa membuat ruang kerja',
      description:
        'Jika aktif, anggota (pengguna non-admin) bisa membuat ruang kerja baru. Jika nonaktif, hanya admin yang bisa membuat ruang kerja.',
    },
    twoFactorAuth: {
      title: 'Wajibkan 2FA',
      description:
        'Jika aktif, setiap masuk dengan kata sandi, termasuk oleh admin, juga harus melewati 2FA.',
      method: 'Faktor kedua',
      methods: {
        email: 'Kode lewat email',
        authenticatorApp: 'Aplikasi autentikator',
      },
      authenticatorAppExamples: 'Misalnya Google Authenticator, Microsoft Authenticator, dll.',
      mailServerRequired:
        'Kode lewat email membutuhkan server email. <mailServerLink>Konfigurasikan SMTP</mailServerLink> terlebih dahulu.',
    },
    saving: 'Menyimpan...',
    saveChanges: 'Simpan perubahan',
    reset: 'Reset',
    updated: 'Pengaturan berhasil diperbarui',
    readMore: 'Baca selengkapnya tentang pengaturan <docsLink>di sini</docsLink>',
    mailServer: {
      title: 'Server email',
      configured: 'Server email <status>sudah dikonfigurasi</status>.',
      notConfigured: 'Server email <status>belum dikonfigurasi</status>.',
      description:
        'Server ini mengirim undangan, kode reset kata sandi, dan kode masuk. Kanal notifikasi email memiliki pengaturan SMTP sendiri.',
      docs: 'Lihat <docsLink>dokumentasi SMTP</docsLink> untuk menghubungkan server email.',
      sendTestEmail: 'Kirim email uji',
      testEmailSent: 'Email uji dikirim ke {{email}}',
      testEmailNotDelivered: 'Server email tidak menerima email uji ke <email/>: <failureDetail/>',
    },
    healthcheck: {
      title: 'Pemeriksaan ketersediaan',
      openInNewTab: 'Klik untuk membuka di tab baru',
      copied: 'Endpoint pemeriksaan ketersediaan disalin ke clipboard',
      description: 'Gunakan endpoint ini untuk memantau ketersediaan sistem Databasus',
    },
  },
  databases: {
    types: {
      postgresql: 'PostgreSQL',
      mysql: 'MySQL',
      mariadb: 'MariaDB',
      mongodb: 'MongoDB',
      sqlite: 'SQLite',
      files: 'File',
    },
    sslModes: {
      disable: 'Nonaktif',
      require: 'Wajib',
      verifyCa: 'Verifikasi CA',
      verifyFull: 'Verifikasi penuh',
    },
    physicalBackupTypes: {
      full: 'Hanya backup penuh',
      fullIncremental: 'Penuh + inkremental',
      fullIncrementalWalStream: 'Penuh + inkremental + WAL streaming',
    },
    list: {
      addDatabase: 'Tambah database',
      searchPlaceholder: 'Cari database',
      noSearchResults: 'Tidak ada database yang cocok dengan "{{query}}"',
      description: 'Database adalah data yang akan di-backup',
      backToList: '← Kembali ke database',
    },
    card: {
      storage: 'Penyimpanan: <storageName/>',
      storageWithOthers: 'Penyimpanan: <storageName/> dan {{count}} lainnya',
      lastBackup: 'Backup terakhir {{relativeTime}}',
      hasBackupError: 'Ada error backup',
    },
    tabs: {
      config: 'Konfigurasi',
      backups: 'Backup',
      verifications: 'Verifikasi',
      monitoring: 'Pemantauan',
    },
    create: {
      title: 'Tambah database untuk backup',
      namePlaceholder: 'Database favorit saya',
      orSetUpWithAi: 'atau siapkan dengan AI',
      creating: 'Membuat database...',
      finishing: 'Menyelesaikan pengaturan database...',
      createdButNotFinished:
        'Database sudah dibuat, tetapi pengaturannya belum selesai. Alasan: {{reason}}',
      complete: 'Selesai',
      backupType: {
        title: 'Pilih jenis backup',
        logical: {
          title: 'Logis',
          description: 'Disarankan untuk database di bawah 50 GB. Lebih mudah disiapkan.',
        },
        physical: {
          title: 'Fisik',
          description:
            'Untuk database di atas 50 GB. Mendukung pemulihan ke titik waktu tertentu dan RPO/RTO yang lebih baik, tetapi membutuhkan pengaturan tambahan.',
        },
      },
    },
    config: {
      namePlaceholder: 'Masukkan nama...',
      removing: 'Menghapus database...',
      lastBackupError: {
        title: 'Error backup terakhir',
        errorLabel: 'Error:',
        clearedByNextBackup: 'Error akan dihapus setelah backup berikutnya berhasil.',
      },
      sections: {
        database: 'Pengaturan database',
        backupConfig: 'Konfigurasi backup',
        healthcheck: 'Pengaturan pemeriksaan ketersediaan',
        restoreVerification: 'Verifikasi restore',
        notifiers: 'Pengaturan kanal notifikasi',
      },
      copyConfirmation:
        'Yakin ingin menyalin database ini? Database baru dengan pengaturan yang sama akan dibuat.',
      removeConfirmation: 'Yakin ingin menghapus database ini? Tindakan ini tidak bisa dibatalkan.',
      copied: { title: 'Database berhasil disalin!', description: '"{{name}}" berhasil dibuat' },
      connectionTestSucceeded: {
        title: 'Uji koneksi berhasil!',
        description: 'Koneksi database berhasil diuji',
      },
    },
    actions: { testConnection: 'Uji koneksi', replace: 'Ganti' },
    fields: {
      version: 'Versi {{engine}}',
      databaseName: 'Nama database',
      sslMode: 'Mode SSL',
      useHttps: 'Gunakan HTTPS',
      cpuCount: 'Jumlah CPU',
      backupType: 'Jenis backup',
      clientCertificate: 'Sertifikat klien',
      clientKey: 'Kunci klien',
      serverCaCertificate: 'Sertifikat CA server',
      includeSchemas: 'Sertakan schema',
      includeTables: 'Sertakan tabel',
      excludeTables: 'Kecualikan tabel',
      excludeWholeTables: 'Kecualikan seluruh tabel',
      excludeTableData: 'Kecualikan data tabel',
      skipUserMappings: 'Lewati user mapping',
      excludeExtensions: 'Kecualikan extension',
      restoreOwnership: 'Restore kepemilikan',
      restorePrivileges: 'Restore hak akses',
      excludeEvents: 'Kecualikan event',
      galeraReplication: 'Replikasi Galera',
      useSrvConnection: 'Gunakan koneksi SRV',
      directConnection: 'Koneksi langsung',
      authDatabase: 'Database autentikasi',
      excludeCollections: 'Kecualikan collection',
    },
    edit: {
      parseFromClipboard: 'Baca dari clipboard',
      clipboardEmpty: 'Clipboard kosong',
      clipboardReadFailed: 'Gagal membaca clipboard. Periksa izin browser.',
      connectionStringParsed: 'Connection string berhasil dibaca',
      connectionStringParsedWithoutPassword:
        'Connection string berhasil dibaca. Masukkan kata sandi secara manual.',
      connectionStringPaste: {
        title: 'Tempel connection string dari {{provider}}',
        pasteFromClipboard: 'Tempel dari clipboard',
        orEnterManually: 'atau isi detailnya secara manual',
        neonHint: 'Di konsol Neon, klik Connect lalu salin string-nya.',
      },
      connectionTestFailed: 'Database tidak dapat dijangkau: {{error}}',
      connectionTestPassed: {
        title: 'Uji koneksi berhasil',
        description: 'Kamu bisa melanjutkan ke langkah berikutnya',
      },
      ipWhitelistHint:
        'Jika database menggunakan daftar IP yang diizinkan, pastikan IP server Databasus sudah ditambahkan ke daftar tersebut.',
      localhostHint:
        '<docsLink>Baca panduan ini</docsLink> untuk mempelajari cara melakukan backup database lokal',
      advancedSettings: 'Pengaturan lanjutan',
      placeholders: {
        host: 'Masukkan host {{engine}}',
        port: 'Masukkan port {{engine}}',
        username: 'Masukkan nama pengguna {{engine}}',
        password: 'Masukkan kata sandi {{engine}}',
        databaseName: 'Masukkan nama database {{engine}}',
      },
      cpuCountTooltip:
        'Jumlah core CPU untuk backup dan restore. Nilai lebih tinggi bisa mempercepat proses, tetapi memakai lebih banyak sumber daya.',
      includeTablesPlaceholder: 'Semua tabel (default)',
      includeTablesTooltip:
        "Hanya tabel dan view ini yang di-backup. Kosongkan untuk mem-backup seluruh database. Nama harus sama persis, termasuk huruf besar dan kecil; pola tidak didukung. Tabel yang tercantum di 'Kecualikan tabel' tidak ikut. Procedure, function, dan event tetap di-backup untuk seluruh database. View hanya bisa dipulihkan jika tabel dasarnya juga ada di daftar. Tempel daftar yang dipisahkan dengan koma atau baris baru.",
      excludeTablesPlaceholder: 'Tanpa pengecualian tabel',
      excludeTablesTooltip:
        'Nama tabel yang dikecualikan dari backup. Tempel daftar yang dipisahkan dengan koma atau baris baru.',
      serverCaCertificateTooltip:
        'Opsional. Jika diisi, sertifikat server diverifikasi menggunakan CA ini (verify-ca / verify-full).',
      copyFailed: 'Gagal menyalin',
      postgresql: {
        supabaseHint:
          '<docsLink>Baca panduan ini</docsLink> untuk mempelajari cara melakukan backup database Supabase',
        includeSchemasPlaceholder: 'Semua schema (default)',
        excludeTablesTooltip:
          "Tabel yang sama sekali tidak disertakan dalam backup: tabel ini tidak akan ada setelah restore. Gunakan 'tablename' atau 'schema.tablename'. Nama tanpa schema hanya cocok dengan tabel pada search path default, biasanya 'public'; gunakan '*.tablename' untuk mencocokkan tabel dengan nama tersebut di setiap schema. Mendukung pola glob (misalnya 'logs_*'). Tempel daftar yang dipisahkan dengan koma atau baris baru.",
        excludeTableDataTooltip:
          "Tabel yang di-backup tanpa baris datanya: setelah restore, struktur, index, dan constraint tetap ada, tetapi tabel kosong. Gunakan 'tablename' atau 'schema.tablename'. Nama tanpa schema hanya cocok dengan tabel pada search path default, biasanya 'public'; gunakan '*.tablename' untuk mencocokkan tabel dengan nama tersebut di setiap schema. Mendukung pola glob (misalnya 'logs_*'). Tabel yang tercantum di kedua kolom akan dikecualikan sepenuhnya. Partisi dari tabel berpartisi harus dicantumkan dengan namanya sendiri atau pola seperti 'events_*'. Jika tabel lain dalam backup memiliki foreign key yang merujuk ke baris tabel yang dikosongkan, restore gagal membuat ulang foreign key tersebut. Tempel daftar yang dipisahkan dengan koma atau baris baru.",
        excludeTableDataPlaceholder: 'Tanpa pengecualian data',
        skipUserMappingsTooltip:
          'Lewati restore user mapping (perintah CREATE USER MAPPING). Aktifkan jika role backup tidak bisa membaca kredensial mapping. Jika tidak, mapping diekspor tanpa opsi dan membuat restore gagal untuk FDW seperti oracle_fdw.',
        excludeExtensionsTooltip:
          'Lewati restore definisi extension (perintah CREATE EXTENSION). Aktifkan jika tujuan restore adalah layanan PostgreSQL terkelola yang extension-nya dikelola penyedia.',
        restoreOwnershipTooltip:
          'Jalankan perintah ALTER OWNER dari dump agar objek hasil restore tetap memiliki pemilik aslinya. Pengguna koneksi harus bisa menetapkan role tersebut, biasanya membutuhkan superuser.',
        restorePrivilegesTooltip:
          'Jalankan perintah GRANT dan REVOKE dari dump agar objek hasil restore tetap memiliki ACL aslinya. Pengguna koneksi harus bisa memberikan hak akses kepada role yang dirujuk, biasanya membutuhkan superuser.',
        backupTypeTooltips: {
          full: 'Backup penuh berkala yang berdiri sendiri. Setiap backup lengkap tanpa bergantung pada backup lain.',
          fullIncremental:
            'Backup penuh ditambah backup inkremental yang hanya menyimpan perubahan sejak backup sebelumnya. Lebih kecil dan cepat.',
          fullIncrementalWalStream:
            'Menambahkan WAL streaming berkelanjutan pada backup penuh dan inkremental. Hanya opsi ini yang mendukung pemulihan ke titik waktu tertentu (PITR), tetapi membutuhkan lebih banyak ruang dan waktu restore lebih lama.',
        },
      },
      mariadb: {
        skipEvents: 'Lewati event',
        skipEventsTooltip:
          'Lewati backup event database. Aktifkan jika event scheduler dinonaktifkan di server MariaDB.',
        skipGaleraDisable: 'Lewati penonaktifan saat restore',
        skipGaleraDisableTooltip:
          'Secara default, Databasus menjalankan SET SESSION wsrep_on=OFF saat restore untuk menghindari error ukuran writeset Galera. Ini membutuhkan hak akses SUPER. Aktifkan untuk melewatinya jika penyedia terkelola tidak mengizinkan SUPER. Restore berukuran besar mungkin kemudian mencapai batas writeset Galera.',
      },
      mongodb: {
        srvTooltip:
          'Aktifkan untuk koneksi SRV MongoDB Atlas (mongodb+srv://). Koneksi SRV tidak membutuhkan port.',
        srvOverTunnelTooltip:
          'Tidak tersedia melalui SSH tunnel. SRV menentukan daftar host sendiri dan melewati port yang diteruskan.',
        directConnectionTooltip:
          'Hubungkan langsung ke satu server tanpa penemuan replica set. Berguna jika server berada di balik load balancer, proxy, atau tunnel.',
        directConnectionOverTunnelTooltip:
          'Selalu aktif selama SSH tunnel aktif. Tunnel hanya menyediakan satu alamat sehingga penemuan replica set tidak bisa digunakan.',
        excludeCollectionsPlaceholder: 'Tidak ada collection yang dikecualikan',
        excludeCollectionsTooltip:
          'Nama collection yang dikecualikan dari backup. Tempel daftar yang dipisahkan dengan koma atau baris baru.',
      },
    },
    show: { galeraDisableSkipped: 'Lewati penonaktifan saat restore' },
    sqlite: {
      filePath: 'File database',
      filePathTooltip:
        'Path absolut file database SQLite di server. User SSH harus bisa membaca file ini, dan dalam mode WAL juga file -wal dan -shm-nya.',
      hostTooltip:
        'Server tempat file database berada. Databasus masuk lewat SSH dan menyalin file dengan programnya sendiri, jadi server tidak perlu sqlite3. Server Linux dengan amd64 dan arm64 didukung.',
    },
    files: {
      hostTooltip:
        'Server yang menyimpan file. Databasus masuk lewat SSH dan membacanya melalui SFTP, jadi server tidak memerlukan program tambahan.',
      paths: {
        label: 'Path',
        tooltip:
          'Path absolut file dan folder yang akan dicadangkan. Folder dicadangkan beserta seluruh isinya. Anda bisa menempelkan beberapa path, satu per baris.',
        add: 'Tambah path',
        remove: 'Hapus path {{number}}',
        rowLabel: 'Path {{number}}',
        mustBeAbsolute: 'Path harus absolut dan diawali /',
      },
      patterns: {
        label: 'Kecualikan',
        placeholder: 'node_modules, *.log, /srv/app/cache',
        common: {
          nodeModules: 'Dependensi JavaScript, dipasang ulang oleh npm',
          git: 'Riwayat repositori Git',
          log: 'File log',
          cache: 'Cache aplikasi',
          tmp: 'File sementara',
          pycache: 'File Python terkompilasi',
        },
        help: {
          open: 'Cara kerja pola pengecualian',
          title: 'Pola pengecualian',
          name: 'Nama tanpa garis miring cocok dengan file atau folder bernama sama di mana saja: node_modules, *.log. Tanda * menggantikan karakter apa pun, tanda ? menggantikan satu karakter.',
          wholePath: 'Pola yang diawali / cocok dengan satu path lengkap: /srv/app/cache.',
          anySegments:
            'Dalam path lengkap, ** cocok dengan sejumlah folder berapa pun: /srv/**/cache.',
          caseSensitive:
            'Pola membedakan huruf besar dan kecil. Folder yang dikecualikan dilewati beserta seluruh isinya.',
        },
        problems: {
          tooLong: 'Pola lebih panjang dari 1024 byte',
          controlCharacter: 'Pola berisi karakter kontrol',
          reservedCharacter: 'Karakter [ dan \\ tidak didukung dalam pola',
          relativeWithSlash:
            'Pola dengan garis miring harus diawali /. Tulis {{name}} untuk mengecualikan nama itu di mana saja, atau path lengkap seperti {{wholePath}}',
          anySegmentsInName: '** hanya berlaku dalam path lengkap yang diawali /',
          anySegmentsNotWhole:
            '** harus mengisi satu bagian path secara utuh, seperti /srv/**/cache',
        },
      },
      scan: {
        title: 'Penghitungan file',
        running: 'Menghitung file...',
        stop: 'Hentikan',
        scanAgain: 'Hitung ulang',
        stopped: 'Penghitungan dihentikan, jadi angka ini belum lengkap.',
        failed: 'Penghitungan gagal',
        labels: {
          files: 'File',
          size: 'Ukuran',
          reading: 'Membaca',
        },
        result: {
          toBackUp: 'Akan dicadangkan',
          files: 'File',
          excluded: 'Dikecualikan',
          excludedFiles: 'File dikecualikan',
          excludedFolders: 'Folder dikecualikan',
          unmatchedPatterns: 'Pola ini tidak cocok dengan apa pun. Periksa apakah ada salah ketik:',
          unreadableTitle: 'Tidak bisa dibaca: {{count}}',
          unreadableHint:
            'Pencadangan akan gagal pada entri ini. Beri pengguna SSH akses baca, atau kecualikan.',
          excludeUnreadable: 'Kecualikan',
        },
      },
    },
    sshTunnel: {
      authTypes: { password: 'Kata sandi', privateKey: 'Private key' },
      title: 'SSH tunnel',
      tooltip:
        'Untuk database di jaringan tertutup. Databasus terhubung ke host SSH di bawah, lalu host tersebut menjangkau database melalui host dan port di atas.',
      host: 'Host SSH',
      hostTooltip:
        'Host database di atas di-resolve oleh host SSH, bukan Databasus. Gunakan 127.0.0.1 jika database berjalan di host SSH itu sendiri.',
      port: 'Port SSH',
      username: 'Nama pengguna SSH',
      usernamePlaceholder: 'Masukkan nama pengguna SSH',
      authType: 'Autentikasi SSH',
      credentials: 'Kredensial SSH',
      password: 'Kata sandi SSH',
      passwordPlaceholder: 'Masukkan kata sandi SSH',
      privateKey: 'Private key SSH',
      keyPassphrase: 'Passphrase kunci',
      keyPassphrasePlaceholder: 'Hanya untuk kunci terenkripsi',
    },
    notifiers: {
      title: 'Kanal notifikasi',
      description:
        'Kanal notifikasi adalah tujuan pengiriman notifikasi (email, Slack, Telegram, dll.)',
      multipleHint:
        'Kamu bisa memilih beberapa kanal notifikasi. Notifikasi akan dikirim ke semuanya.',
      selectPlaceholder: 'Pilih kanal notifikasi',
      createNew: 'Buat kanal notifikasi baru',
      addTitle: 'Tambah kanal notifikasi',
      notifyTo: 'Kirim notifikasi ke',
      empty: 'Belum ada kanal notifikasi yang dikonfigurasi',
    },
    slotWalLimit: {
      title: 'Batasi perubahan yang disimpan server untuk Databasus',
      explanation:
        'Databasus membaca perubahan database Anda melalui replication slot. Cara kerjanya seperti antrean: PostgreSQL menyimpan setiap perubahan di disk sebagai file WAL sampai Databasus membacanya. Jika Databasus berhenti lama, antrean terus bertambah sampai disk penuh, dan database berhenti.',
      checking: 'Memeriksa server...',
      checkFailed:
        'Databasus tidak dapat memeriksa server. Perbaiki penyebabnya, lalu gunakan Periksa lagi: {{reason}}',
      limitAlreadySet: 'Server ini sekarang memiliki batas. Gunakan Periksa lagi.',
      recommendation:
        'Kami menyarankan batas {{size}}: seperempat ukuran database Anda, minimal 10 GB. Jika lebih banyak menumpuk, PostgreSQL menghapus file tertua alih-alih memenuhi disk. Backup yang membutuhkannya gagal, dan backup berikutnya dimulai dari backup penuh.',
      replicaWarning:
        'Batas ini berlaku untuk setiap replication slot di server ini. Replika yang tertinggal lebih dari {{size}} kehilangan koneksinya dan harus dibangun ulang.',
      replicaAboveLimit:
        'Sebuah replika di server ini sudah tertinggal lebih dari {{size}}, dan batas ini akan memutusnya. Periksa replika itu dulu.',
      or: 'atau',
      platformLabel: 'Di mana PostgreSQL berjalan?',
      platforms: {
        singleServer: 'PostgreSQL biasa',
        cloudProvider: 'Penyedia cloud',
      },
      instructions: {
        runManually:
          'Jalankan perintah ini secara manual sebagai superuser, lalu gunakan Periksa lagi.',
        setByDatabasus: 'Databasus akan menjalankan perintah ini di server. Tidak perlu restart.',
        runAsSuperuser: 'Jalankan perintah ini sebagai superuser, lalu gunakan Periksa lagi.',
        patroni:
          'Jalankan ini di node Patroni mana pun, lalu gunakan Periksa lagi. Patroni menerapkan pengaturan ke setiap node, sehingga tetap berlaku setelah switchover.',
        cloudNativePg:
          'Tambahkan parameter ke resource Cluster Anda dan terapkan, lalu gunakan Periksa lagi. CloudNativePG menerapkannya ke setiap instance.',
        cloudProvider:
          'Atur <code>max_slot_wal_keep_size</code> ke <code>{{value}}</code> di parameter server penyedia Anda, misalnya di parameter group Amazon RDS, lalu gunakan Periksa lagi.',
      },
      stillMissing: 'Server masih belum memiliki batas.',
      setLimit: 'Atur batas {{size}}',
      checkAgain: 'Periksa lagi',
      formNotice: 'Server tidak membatasi perubahan yang disimpannya untuk Databasus.',
      howToSet: 'Cara mengatur batas',
      settingsNotice:
        'Backup tetap berjalan, tetapi server ini harus membatasi perubahan yang disimpannya untuk Databasus sebelum database dapat diubah.',
      viewerHint:
        'Backup tetap berjalan. Seorang editor harus membatasi perubahan yang disimpan server ini untuk Databasus sebelum database dapat diubah.',
    },
    readOnlyUser: {
      dialogTitle: 'Buat pengguna read-only',
      readOnly: {
        checking: 'Memeriksa pengguna read-only...',
        title: 'Buat pengguna read-only untuk Databasus?',
        description:
          'Pengguna read-only adalah pengguna {{databaseType}} dengan izin terbatas yang hanya bisa membaca data database, bukan mengubahnya. Ini disarankan untuk backup karena:',
        noWriteCredentials:
          '<bold>Pengguna read-only membuat kita tidak perlu menyimpan kredensial dengan akses tulis sama sekali</bold>. Bahkan dalam skenario peretasan terburuk, tidak ada yang bisa merusak data kamu.',
        create: 'Ya, buat pengguna read-only',
        skipTitle: 'Lewati pembuatan pengguna read-only?',
        skipQuestion: 'Yakin ingin melewati pembuatan pengguna read-only?',
      },
      replicationOnly: {
        checking: 'Memeriksa pengguna khusus replikasi...',
        title: 'Buat pengguna khusus replikasi untuk Databasus?',
        description:
          'Pengguna khusus replikasi adalah pengguna {{databaseType}} dengan izin terbatas yang hanya bisa membaca data database, bukan mengubahnya. Ini disarankan untuk backup karena:',
        noWriteCredentials:
          '<bold>Pengguna khusus replikasi membuat kita tidak perlu menyimpan kredensial dengan akses tulis sama sekali</bold>. Bahkan dalam skenario peretasan terburuk, tidak ada yang bisa merusak data kamu.',
        create: 'Ya, buat pengguna khusus replikasi',
        skipTitle: 'Lewati pembuatan pengguna khusus replikasi?',
        skipQuestion: 'Yakin ingin melewati pembuatan pengguna khusus replikasi?',
      },
      reasons: {
        preventsModifications: 'mencegah perubahan data yang tidak disengaja saat backup',
        leastPrivilege: 'mengikuti prinsip hak akses minimum',
        bestPractice: 'merupakan praktik keamanan yang disarankan',
      },
      securityNote:
        'Databasus menerapkan keamanan tingkat enterprise (<docsLink>baca selengkapnya di sini</docsLink>). Namun, tidak ada perlindungan yang mencakup semua risiko.',
      noWritePrivileges: 'Pengguna saat ini <bold>tidak memiliki hak akses tulis</bold>.',
      noWriteRoles: 'Pengguna saat ini <bold>tidak memiliki role dengan akses tulis</bold>.',
      writePrivileges: 'Pengguna saat ini memiliki hak akses tulis berikut:',
      writeRoles: 'Pengguna saat ini memiliki role dengan akses tulis berikut:',
      expand: '(perluas)',
      collapse: '(ciutkan)',
      skip: 'Lewati',
      skipRisk:
        'Menggunakan pengguna dengan izin penuh untuk backup tidak disarankan dan bisa menimbulkan risiko keamanan. Databasus sangat menyarankan agar langkah ini tidak dilewati.',
      skipAdvice:
        'Perlindungan 100% tidak pernah mungkin. Lebih baik tetap aman meskipun risiko peretasan penuh hanya 0,01%. Karena itu, pilih cara aman dengan pengguna read-only.',
      acceptRisks: 'Ya, saya menerima risikonya',
      continueSecurely: 'Lanjutkan dengan cara aman',
      forcedWalRotationUnavailable:
        'Sumber ini tidak akan memberikan EXECUTE pada pg_switch_wal() kepada pengguna baru. WAL streaming berkelanjutan membutuhkannya agar titik pemulihan tetap dekat dengan waktu sekarang. Backup penuh dan inkremental tetap berfungsi normal dengan kredensial ini.',
    },
    transfer: {
      title: 'Pindahkan database ke ruang kerja lain',
      targetWorkspace: 'Ruang kerja tujuan',
      selectWorkspace: 'Pilih ruang kerja',
      storage: {
        title: 'Penyimpanan',
        transferExisting: 'Pindahkan bersama penyimpanan saat ini',
        selectFromTarget: 'Pilih penyimpanan dari ruang kerja tujuan',
        blocked:
          'Database lain mem-backup ke salah satu penyimpanan ini, jadi penyimpanan tersebut tidak bisa dipindahkan bersama database ini.',
        canTransfer: 'Penyimpanan bisa dipindahkan',
        selectPlaceholder: 'Pilih penyimpanan',
        createNew: 'Buat penyimpanan baru',
        addTitle: 'Tambah penyimpanan',
        description: 'Penyimpanan adalah tempat menyimpan backup (disk lokal, S3, dll.)',
      },
      notifiers: {
        title: 'Kanal notifikasi (opsional)',
        transferWithDatabase: 'Pindahkan kanal notifikasi bersama database',
        selectFromTarget: 'Pilih kanal notifikasi dari ruang kerja tujuan',
        willTransfer: 'Akan dipindahkan:',
        willNotTransfer: 'TIDAK akan dipindahkan (dipakai database lain):',
        usedByDatabases: '{{name}} (dipakai oleh database: {{count}})',
        noneTransferred:
          'Tidak ada kanal notifikasi yang akan dipindahkan. Kamu bisa memilih kanal notifikasi dari ruang kerja tujuan setelah pemindahan.',
        selectPlaceholder: 'Pilih kanal notifikasi (opsional)',
      },
      submit: 'Pindahkan',
      transferred: {
        title: 'Database berhasil dipindahkan!',
        description: '"{{name}}" sudah dipindahkan ke ruang kerja baru',
      },
    },
    connectionString: {
      errors: {
        empty: 'Connection string kosong',
        unrecognizedFormat: 'Format connection string tidak dikenali',
        hostMissing: 'Host tidak ada dalam connection string',
        usernameMissing: 'Nama pengguna tidak ada dalam connection string',
        passwordMissing: 'Kata sandi tidak ada dalam connection string',
        databaseMissing: 'Nama database tidak ada dalam connection string',
        parseFailed: 'Gagal membaca connection string',
        jdbc: {
          invalidFormat:
            'Format connection string JDBC tidak valid. Format yang diharapkan: {{expectedFormat}}',
          queryParametersMissing:
            'Connection string JDBC tidak memiliki parameter query (user dan password)',
          usernameMissing: 'Nama pengguna (parameter user) tidak ada dalam connection string JDBC',
          passwordMissing: 'Parameter password tidak ada dalam connection string JDBC',
          parseFailed: 'Gagal membaca connection string JDBC',
        },
        keyValue: {
          hostMissing: 'Host tidak ada dalam connection string. Gunakan host=hostname',
          usernameMissing: 'Nama pengguna tidak ada dalam connection string. Gunakan user=username',
          passwordMissing:
            'Kata sandi tidak ada dalam connection string. Gunakan password=yourpassword',
          databaseMissing:
            'Nama database tidak ada dalam connection string. Gunakan database=database',
          parseFailed: 'Gagal membaca connection string key-value',
        },
        libpq: {
          databaseMissing:
            'Nama database tidak ada dalam connection string. Gunakan dbname=database',
          parseFailed: 'Gagal membaca connection string libpq',
        },
      },
    },
    sqliteConnectionErrors: {
      connectionFailed: {
        step: 'Tidak bisa terhubung ke server SSH',
        hint: 'Periksa host dan port SSH, serta pastikan server menerima koneksi dari Databasus.',
      },
      badCredentials: {
        step: 'Server SSH menolak login',
        hint: 'Periksa username SSH beserta password atau private key-nya.',
      },
      hostPlatformUnsupported: {
        step: 'Platform server tidak didukung',
        hint: 'Databasus hanya bisa mem-backup SQLite di server Linux dengan prosesor amd64 atau arm64.',
      },
      readerNotStarted: {
        step: 'Databasus tidak bisa menjalankan pembacanya di server',
        hint: 'Databasus menaruh program kecil di direktori home user SSH dan menjalankannya dari sana. Pastikan direktori itu bisa ditulisi dan tidak di-mount dengan noexec.',
      },
      fileNotFound: {
        step: 'File database tidak ditemukan',
        hint: 'Periksa path-nya. Path harus absolut dan menunjuk ke file database itu sendiri.',
      },
      fileNotReadable: {
        step: 'User SSH tidak bisa membaca file database',
        hint: 'Beri user SSH izin baca untuk file tersebut, atau masuk sebagai user aplikasi pemilik file.',
      },
      walShmNotAccessible: {
        step: 'User SSH tidak bisa membaca file -wal atau -shm',
        hint: 'Database dalam mode WAL, jadi untuk membacanya juga perlu izin baca file -wal dan -shm-nya. Masuk sebagai user aplikasi, atau pasang bit setgid pada direktori database agar file-file itu mendapat grup direktori tersebut.',
      },
      notSqliteDatabase: {
        step: 'File ini bukan database SQLite',
        hint: 'Pastikan path menunjuk ke file database SQLite 3, bukan backup, journal, atau file lain.',
      },
    },
    filesConnectionErrors: {
      connectionFailed: {
        step: 'Tidak dapat terhubung ke server SSH',
        hint: 'Periksa host dan port SSH, serta pastikan server menerima koneksi dari Databasus.',
      },
      badCredentials: {
        step: 'Server SSH menolak login',
        hint: 'Periksa nama pengguna SSH serta kata sandi atau kunci privatnya.',
      },
      sftpUnavailable: {
        step: 'Server tidak menyediakan SFTP',
        hint: 'Aktifkan subsistem SFTP pada server SSH, misalnya baris Subsystem sftp di sshd_config.',
      },
      fileNotFound: {
        step: 'Sebuah path tidak ditemukan',
        hint: 'Pastikan setiap path absolut dan ada di server.',
      },
      fileNotReadable: {
        step: 'Pengguna SSH tidak dapat membaca sebuah path',
        hint: 'Beri pengguna SSH izin baca pada path tersebut, atau masuk sebagai pengguna yang memilikinya.',
      },
    },
    logicalConnectionErrors: {
      documentdbCollections: {
        title: 'Gunakan MongoDB untuk database ini',
        summary:
          'Database ini memakai DocumentDB, yang menyimpan koleksi MongoDB di dalam PostgreSQL. Backup PostgreSQL tidak bisa memulihkan koleksi tersebut, jadi tambahkan database ini ke Databasus sebagai MongoDB, dengan alamat gateway yang kompatibel dengan MongoDB di depannya.',
      },
    },
    physicalConnectionErrors: {
      grantAsSuperuserNote:
        'Berikan hak akses dengan perintah di bawah (jalankan sebagai superuser).',
      applyAndRestartNote: 'Terapkan perubahan di bawah, lalu restart PostgreSQL.',
      pgHbaNoEntry: {
        title: 'Replikasi dari host ini tidak diizinkan',
        summary:
          'PostgreSQL tidak memiliki entri pg_hba.conf yang mengizinkan koneksi replikasi dari Databasus. Backup fisik memakai streaming melalui replikasi yang membutuhkan aturan "host replication". Aturan "host all" biasa tidak mencakupnya.',
        addLineNote:
          'Tambahkan baris di bawah ke pg_hba.conf. "all" pertama mencocokkan semua pengguna dan yang kedua semua host. Untuk membatasi akses, gunakan role replikasi tertentu dan/atau rentang CIDR host.',
        reloadNote: 'Setelah memperbarui pg_hba.conf, <bold>reload PG</bold>.',
        managedNote:
          'Pada PostgreSQL terkelola (RDS / Azure / GCP), pg_hba.conf tidak bisa diedit. Aktifkan akses eksternal atau replikasi di konsol penyedia.',
      },
      badCredentials: {
        title: 'Nama pengguna atau kata sandi salah',
        summary:
          'PostgreSQL menolak kredensial. Periksa kembali nama pengguna dan kata sandi database ini.',
      },
      noReplicationPrivilege: {
        title: 'Pengguna tidak bisa menjalankan replikasi',
        summary:
          'Pengguna berhasil terhubung, tetapi tidak memiliki hak akses REPLICATION yang dibutuhkan backup fisik.',
        managedNote:
          'Pada AWS RDS, gunakan GRANT rds_replication TO {{username}}; pada Azure / GCP, aktifkan replikasi untuk role di konsol penyedia.',
      },
      noWalSwitchPrivilege: {
        title: 'Pengguna tidak bisa memaksa pergantian segmen WAL',
        summary:
          'WAL streaming berkelanjutan hanya mengunggah segmen setelah sumber menutupnya. Pada database yang jarang menerima penulisan, WAL terbaru tetap di sumber sampai segmen 16 MB penuh. Pergantian paksa secara berkala menjaga titik pemulihan di antara backup tetap dekat dengan waktu sekarang dan membutuhkan EXECUTE pada pg_switch_wal(). Backup penuh dan inkremental tidak membutuhkannya: keduanya memulihkan keadaan saat setiap backup selesai dan tidak memutar ulang WAL arsip.',
        switchBackupTypeNote:
          'Atau ubah jenis backup menjadi <bold>Penuh + inkremental</bold>, yang tidak memutar ulang WAL arsip.',
        managedNote:
          'Pada PostgreSQL terkelola (RDS / Azure / GCP), fungsi ini dimiliki superuser platform dan role pelanggan tidak bisa diberi EXECUTE untuk fungsi tersebut. Jadi, WAL streaming berkelanjutan tidak tersedia di sana. Gunakan backup penuh + inkremental.',
      },
      walLevelInvalid: {
        title: 'wal_level terlalu rendah',
        summary:
          'wal_level harus "replica" atau "logical" untuk backup fisik. Nilainya saat ini lebih rendah.',
        applyNote:
          'Terapkan perubahan di bawah, lalu restart PostgreSQL (wal_level baru berlaku setelah restart).',
        managedNote: 'Pada PostgreSQL terkelola, atur wal_level di parameter group penyedia.',
      },
      noWalSenders: {
        title: 'Tidak ada proses pengirim WAL yang tersedia',
        summary:
          'max_wal_senders bernilai 0 sehingga PostgreSQL tidak bisa melakukan streaming WAL untuk backup.',
        managedNote: 'Pada PostgreSQL terkelola, atur max_wal_senders di parameter group penyedia.',
      },
      noReplicationSlots: {
        title: 'Tidak ada slot replikasi yang tersedia',
        summary:
          'max_replication_slots bernilai 0 sehingga PostgreSQL tidak bisa mengalokasikan slot untuk backup.',
        managedNote:
          'Pada PostgreSQL terkelola, atur max_replication_slots di parameter group penyedia.',
      },
      walSummaryDisabled: {
        title: 'Peringkasan WAL nonaktif',
        summary:
          'summarize_wal harus aktif untuk backup inkremental. Saat ini nonaktif di server ini.',
        applyNote: 'Terapkan perubahan di bawah (tidak perlu restart).',
        thenNote: 'lalu',
        managedNote: 'Pada PostgreSQL terkelola, atur summarize_wal di parameter group penyedia.',
      },
      customTablespaces: {
        title: 'Tablespace khusus tidak didukung',
        summary:
          'Cluster ini memiliki tablespace di luar pg_default / pg_global yang tidak bisa di-stream oleh backup fisik. Hapus tablespace khusus atau ubah database ini ke backup logis.',
      },
      physicalReplicationUnsupported: {
        title: 'Neon hanya mendukung backup logis',
        summary:
          'Neon tidak menerima koneksi replikasi fisik, jadi database ini tidak bisa di-backup secara fisik. Tambahkan lagi dengan jenis backup Logis.',
      },
      systemIdentifierMismatch: {
        title: 'Ini adalah cluster yang berbeda',
        summary:
          'Cluster di alamat ini memiliki system identifier yang berbeda dari cluster yang digunakan saat backup ini disiapkan. Arahkan Databasus ke cluster asli atau buat entri database baru.',
      },
      connectionFailed: {
        title: 'Tidak dapat terhubung',
        summary:
          'Databasus tidak dapat membuka koneksi replikasi. Periksa host, port, mode SSL, dan pastikan firewall tidak memblokir koneksi.',
      },
    },
  },
  restores: {
    list: { empty: 'Belum ada restore' },
    targetDatabase: {
      select: 'Pilih database tujuan restore',
      description:
        'Masukkan informasi database tujuan restore backup. <underline>Database kosong untuk restore harus dibuat terlebih dahulu</underline>. Saat restore, semua data yang ada akan dihapus',
      notInUseHint:
        'Pastikan database sedang tidak digunakan (biasanya kamu tidak ingin melakukan restore ke database yang sama dengan sumber backup)',
      submit: 'Restore ke database ini',
    },
    card: {
      startedAt: 'Dimulai pada',
      duration: 'Durasi',
      errorDetailsTooltip: 'Klik untuk melihat detail error',
      cancelTooltip: 'Batalkan restore',
      expectedDurationHint:
        'Restore biasanya membutuhkan waktu 3x-5x lebih lama daripada backup (bisa lebih singkat atau lebih lama tergantung jenis data)',
      expectedDurationLimit:
        'Jadi, proses ini diperkirakan membutuhkan waktu hingga {{duration}} (biasanya jauh lebih cepat)',
    },
    errorDetails: {
      title: 'Detail error restore',
      copied: 'Pesan error disalin ke clipboard',
      excludeExtensionsTip:
        '<bold>💡 Tip:</bold> Error ini biasanya terjadi saat restore ke layanan PostgreSQL terkelola (seperti Yandex Cloud, AWS RDS, atau sejenisnya). Coba aktifkan <bold>"Kecualikan extension"</bold> di Pengaturan lanjutan sebelum restore.',
    },
    cancelConfirmation: {
      warning:
        '<bold>⚠️ Peringatan:</bold> Membatalkan restore ini kemungkinan akan membuat database rusak atau tidak lengkap. Kamu perlu membuat ulang database sebelum mencoba restore lagi.',
      question: 'Yakin ingin membatalkan?',
      confirm: 'Ya, batalkan restore',
    },
  },
  healthcheck: {
    attempts: {
      title: 'Riwayat pemeriksaan ketersediaan',
      period: 'Periode',
      periods: {
        today: 'Hari ini',
        sevenDays: '7 hari',
        thirtyDays: '30 hari',
        allTime: 'Sepanjang waktu',
      },
      empty: 'Belum ada data',
    },
    config: {
      enable: 'Aktifkan pemeriksaan ketersediaan',
      isEnabled: 'Pemeriksaan ketersediaan aktif',
      notifyWhenUnavailable: 'Kirim notifikasi saat tidak tersedia',
      checkIntervalMinutes: 'Interval pemeriksaan (menit)',
      attemptsBeforeDown: 'Percobaan sebelum dianggap tidak tersedia',
      attemptRetentionDays: 'Simpan riwayat (hari)',
      tooltips: {
        enable: 'Aktifkan atau nonaktifkan pemantauan ketersediaan database ini',
        notifyWhenUnavailable: 'Kirim notifikasi saat database menjadi tidak tersedia',
        checkIntervalMinutes: 'Seberapa sering ketersediaan database diperiksa (dalam menit)',
        attemptsBeforeDown: 'Jumlah pemeriksaan gagal sebelum database ditandai tidak tersedia',
        attemptRetentionDays: 'Jumlah hari penyimpanan riwayat pemeriksaan ketersediaan',
      },
      neonConfirmationDescription:
        'Database ini berjalan di Neon. Neon menidurkan komputasinya saat tidak ada yang terhubung dan tidak menagih komputasi selama tidur. Pemeriksaan setiap menit membuat database tetap aktif, sehingga komputasi ditagih sepanjang hari dan tagihan Neon Anda bisa bertambah.',
    },
  },
  workspaces: {
    roles: { owner: 'Pemilik', admin: 'Admin', member: 'Anggota', viewer: 'Pengamat' },
    fields: { name: 'Nama ruang kerja', namePlaceholder: 'Masukkan nama ruang kerja' },
    create: {
      title: 'Buat ruang kerja',
      submit: 'Buat ruang kerja',
      defaultName: 'Ruang kerja saya',
      description:
        'Ruang kerja adalah tempat mengelompokkan:<lineBreak/>- database;<lineBreak/>- penyimpanan (disk lokal, S3, dll.);<lineBreak/>- kanal notifikasi (email, Slack, Telegram, dll.);<lineBreak/>- kontrol akses (jika bekerja dalam tim);',
      nameRequired: 'Masukkan nama ruang kerja',
      created: 'Ruang kerja berhasil dibuat',
      permissionDenied: {
        title: 'Akses ditolak',
        description:
          'Kamu tidak memiliki izin untuk membuat ruang kerja. Minta admin untuk membuatkannya.',
      },
    },
    settings: {
      databasusBackupInUse:
        'Penyimpanan di workspace ini menerima semua backup Databasus. Minta dulu administrator server mematikan backup Databasus ke penyimpanan tersebut atau menambahkan penyimpanan di luar workspace ini.',
      title: 'Pengaturan ruang kerja',
      readOnly: 'Kamu tidak memiliki izin untuk mengubah pengaturan ini',
      nameRequired: 'Nama ruang kerja wajib diisi',
      saving: 'Menyimpan...',
      saveChanges: 'Simpan perubahan',
      reset: 'Reset',
      updated: 'Informasi dasar berhasil diperbarui',
    },
    delete: {
      dangerZone: 'Zona berbahaya',
      title: 'Hapus ruang kerja ini',
      description:
        'Ruang kerja yang dihapus tidak bisa dikembalikan. Semua data dan sumber daya yang terkait dengan ruang kerja ini akan dihapus permanen.',
      submit: 'Hapus ruang kerja',
      deleting: 'Menghapus...',
      notFound: 'Ruang kerja tidak ditemukan',
      noPermission: 'Kamu tidak memiliki izin untuk menghapus ruang kerja ini',
      hasDatabases:
        'Ruang kerja tidak bisa dihapus. Hapus semua database terlebih dahulu. Database ditemukan: {{count}}.',
      deleted: 'Ruang kerja berhasil dihapus',
      confirmation: {
        title: 'Hapus ruang kerja',
        question: 'Yakin ingin menghapus ruang kerja <workspaceName/>?',
        warning:
          '<bold>Tindakan ini tidak bisa dibatalkan.</bold> Semua data dan sumber daya terkait akan dihapus permanen.',
        submit: 'Hapus ruang kerja',
      },
    },
    members: {
      title: 'Pengguna',
      count: 'Anggota: {{count}}',
      empty: 'Tidak ada anggota',
      emptyHint: 'Klik "Tambah anggota" untuk memulai',
      fields: {
        member: 'Anggota',
        role: 'Role',
        joined: 'Bergabung',
        actions: 'Tindakan',
        user: 'Pengguna',
        userPlaceholder: 'user@company.com',
      },
      add: {
        button: 'Tambah',
        mode: 'Cara menambahkan',
        existingUser: 'Pengguna terdaftar',
        invite: 'Undang',
        title: 'Tambah anggota',
        submit: 'Tambah anggota',
        emailRequired: 'Email wajib diisi',
        hint: 'Tambahkan pengguna yang sudah punya akun di instance ini.',
        inviteInstead: 'Pengguna tidak ditemukan. <inviteLink>Undang lewat tautan</inviteLink>',
        added: 'Anggota berhasil ditambahkan',
      },
      roleChanged: 'Role anggota berhasil diperbarui',
      remove: {
        tooltip: 'Hapus anggota',
        title: 'Hapus anggota',
        question: 'Yakin ingin menghapus "{{email}}" dari ruang kerja ini?',
        removed: 'Anggota "{{email}}" berhasil dihapus',
      },
      invitations: {
        mark: 'Undangan',
        expires: 'Berakhir {{time}}',
        revoke: {
          title: 'Cabut undangan',
          question: 'Cabut undangan untuk "{{name}}"? Tautannya tidak akan berfungsi lagi.',
          confirm: 'Cabut',
          tooltip: 'Cabut undangan',
          revoked: 'Undangan dicabut',
        },
        dialog: {
          hint: 'Buat tautan sekali pakai untuk orang yang belum punya akun.',
          name: 'Nama sementara',
          namePlaceholder: 'Budi',
          nameRequired: 'Masukkan nama',
          nameHint:
            'Ditampilkan di daftar anggota sampai orang tersebut mendaftar dengan namanya sendiri.',
          sendEmail: 'Kirim undangan lewat email',
          recipient: 'Penerima',
          emailHint: 'Orang tersebut dapat mendaftar dengan alamat email apa pun.',
          submit: 'Buat tautan',
        },
        created: {
          title: 'Tautan undangan',
          shownOnce:
            'Salin tautan sekarang: tautan hanya ditampilkan sekali. Tautan berlaku untuk satu pendaftaran selama 3 hari.',
          link: 'Tautan undangan',
          emailSent: 'Undangan telah dikirim ke {{email}}.',
          emailFailed: 'Email tidak dapat dikirim. Kirim tautannya sendiri.',
          copyFailed: 'Tautan tidak dapat disalin. Pilih dan salin secara manual.',
        },
      },
    },
    transferOwnership: {
      button: 'Alihkan kepemilikan',
      title: 'Alihkan kepemilikan ruang kerja',
      submit: 'Alihkan kepemilikan',
      warning:
        '<bold>Peringatan:</bold> Tindakan ini tidak bisa dibatalkan. Kamu akan kehilangan kepemilikan ruang kerja ini dan pemilik baru akan memiliki kendali penuh.',
      noEligibleMembers:
        'Tidak ada anggota yang bisa menerima kepemilikan. Ruang kerja harus memiliki setidaknya satu anggota lain untuk mengalihkan kepemilikan.',
      newOwner: 'Pilih pemilik baru',
      newOwnerPlaceholder: 'Pilih anggota penerima kepemilikan',
      newOwnerHint: 'Anggota terpilih akan menjadi pemilik ruang kerja',
      memberRequired: 'Pilih anggota penerima kepemilikan',
      memberNotFound: 'Anggota terpilih tidak ditemukan',
      transferred: 'Kepemilikan berhasil dialihkan',
    },
    auditLogs: { empty: 'Tidak ada log audit untuk ruang kerja ini.' },
  },
  users: {
    roles: { admin: 'Admin', member: 'Anggota' },
    fields: {
      name: 'Nama',
      email: 'Email',
      yourName: 'Nama kamu',
      yourEmail: 'Email kamu',
      confirmPassword: 'Konfirmasi kata sandi',
      newPassword: 'Kata sandi baru',
    },
    validation: {
      emailInvalid: 'Masukkan alamat email yang valid',
      nameRequired: 'Nama wajib diisi',
      emailRequired: 'Email wajib diisi',
      passwordTooShort: 'Kata sandi harus terdiri dari setidaknya {{minLength}} karakter',
      passwordsDoNotMatch: 'Kata sandi tidak cocok',
    },
    oauth: {
      divider: 'atau lanjutkan',
      continueWithGithub: 'Lanjutkan dengan GitHub',
      continueWithGoogle: 'Lanjutkan dengan Google',
      invalidConfiguration: 'Konfigurasi OAuth tidak valid',
    },
    signIn: {
      title: 'Masuk',
      submit: 'Masuk',
      noAccount: 'Belum punya akun? <signUpLink>Daftar</signUpLink>',
      emailNotFound:
        'Tidak ada akun dengan alamat email ini. Periksa alamatnya atau <docsLink>cari tahu cara menemukan akun Anda</docsLink>.',
      forgotPassword: 'Lupa kata sandi?',
      setPassword: 'Tetapkan kata sandi',
      passwordRecoveryHint: 'Gunakan pemulihan kata sandi untuk menetapkan kata sandi.',
      contactAdministratorHint: 'Hubungi administrator untuk memulihkan akses.',
    },
    signInCode: {
      title: 'Masukkan kode',
      description:
        'Kami mengirim kode enam digit ke {{email}}. Kode berlaku selama 10 menit sejak dikirim.',
      code: 'Kode masuk',
      submit: 'Masuk',
      resend: 'Kirim kode lagi',
      backToSignIn: 'Kembali ke halaman masuk',
      invalidCode: 'Kode harus terdiri dari 6 digit',
      codeResent: 'Kode baru sedang dikirim. Kode sebelumnya sudah tidak berlaku.',
    },
    signInAuthenticatorCode: {
      title: 'Masukkan kode aplikasi',
      description: 'Buka aplikasi autentikator Anda dan masukkan kode enam digit untuk Databasus.',
      recoveryDescription:
        'Masukkan salah satu kode pemulihan yang Anda simpan saat menghubungkan aplikasi.',
      submit: 'Masuk',
      backToSignIn: 'Kembali ke halaman masuk',
    },
    signInAuthenticatorSetup: {
      title: 'Hubungkan aplikasi autentikator',
      description:
        'Instance ini mewajibkan aplikasi autentikator untuk masuk. Hubungkan aplikasi sekarang untuk melanjutkan.',
      submit: 'Konfirmasi',
      backToSignIn: 'Kembali ke halaman masuk',
    },
    invitation: {
      title: 'Bergabung dengan ruang kerja {{workspaceName}}',
      notFound: 'Undangan tidak ditemukan atau sudah kedaluwarsa',
      askForNewLink: 'Minta tautan baru kepada orang yang mengundang Anda.',
      toSignIn: 'Ke halaman masuk',
    },
    signUp: {
      title: 'Daftar',
      namePlaceholder: 'John Doe',
      submit: 'Daftar',
      administersInstance:
        'Ini adalah akun pertama di instance ini dan akan menjadi admin instance.',
      hasAccount: 'Sudah punya akun? <signInLink>Masuk</signInLink>',
    },
    requestPasswordReset: {
      title: 'Reset kata sandi',
      description: 'Masukkan alamat email untuk menerima kode reset.',
      submit: 'Kirim kode reset',
      codeSent: 'Jika email terdaftar, kode reset sudah dikirim',
      rememberPassword: 'Ingat kata sandi? <signInLink>Masuk</signInLink>',
    },
    resetPassword: {
      title: 'Reset kata sandi',
      description: 'Masukkan kode yang dikirim ke email dan kata sandi baru.',
      code: 'Kode reset',
      confirmPassword: 'Konfirmasi kata sandi',
      submit: 'Reset kata sandi',
      invalidCode: 'Kode harus terdiri dari 6 digit',
      succeeded: 'Kata sandi berhasil direset! Mengarahkan ke halaman masuk...',
      noCode: 'Belum menerima kode? <requestCodeLink>Minta kode baru</requestCodeLink>',
      backToSignIn: 'Kembali ke halaman masuk',
    },
    profile: {
      title: 'Profil',
      information: 'Informasi profil',
      userId: 'ID pengguna',
      namePlaceholder: 'Masukkan nama',
      emailPlaceholder: 'Masukkan email',
      role: 'Role',
      saveChanges: 'Simpan perubahan',
      noChanges: 'Tidak ada perubahan untuk disimpan',
      updated: 'Profil berhasil diperbarui',
      signOut: 'Keluar',
      apiTokens: {
        askYourAgent: 'Minta bantuan agen AI Anda',
        orCopy: 'atau salin token',
        createdAt: 'Dibuat pada {{date}}',
        title: 'Token API',
        description:
          'Dengan token, agen AI dapat mengelola Databasus secara langsung atas nama Anda.',
        create: 'Buat token',
        empty: 'Anda belum memiliki token.',
        createTitle: 'Buat token API',
        namePlaceholder: 'Token untuk Claude',
        created: 'Token API dibuat',
        save: 'Token ini hanya ditampilkan sekali.',
        copy: 'Salin token',
        copied: 'Disalin',
        copyFailed: 'Token gagal disalin. Salin secara manual.',
        unknown: 'Pembuatan token belum dapat dikonfirmasi. Periksa daftar sebelum mencoba lagi.',
        delete: 'Hapus token',
        deleteTitle: 'Hapus token “{{name}}”?',
        consequence: 'Permintaan dengan token ini akan gagal.',
      },
      devices: {
        title: 'Perangkat',
        thisDevice: 'Perangkat ini',
        signedInAt: 'Masuk pada {{date}}',
        activeNow: 'Aktif sekarang',
        activeAgo: 'Aktif {{relativeTime}}',
        signOutEverywhere: 'Keluar dari semua perangkat',
        signOutEverywhereTitle: 'Keluar dari semua perangkat?',
        signOutEverywhereDescription:
          'Anda perlu masuk lagi di setiap perangkat, termasuk perangkat ini.',
        kind: {
          iphone: 'iPhone',
          ipad: 'iPad',
          android: 'Android',
          windows: 'Windows',
          macos: 'macOS',
          linux: 'Linux',
          other: 'Perangkat lain',
        },
      },
      changePassword: {
        title: 'Ubah kata sandi',
        newPasswordPlaceholder: 'Masukkan kata sandi baru',
        confirmPassword: 'Konfirmasi kata sandi baru',
        confirmPasswordPlaceholder: 'Konfirmasi kata sandi baru',
        passwordsDoNotMatch: 'Kata sandi baru tidak cocok',
        changing: 'Mengubah kata sandi...',
        submit: 'Ubah kata sandi',
        signInRequired: 'Kata sandi sudah diubah. Masuk lagi dengan kata sandi baru.',
      },
      authenticatorApp: {
        title: 'Autentikasi dua faktor (2FA)',
        description:
          'Jika aplikasi terhubung, masuk dengan kata sandi meminta kode dari aplikasi, bukan kode lewat email.',
        notConnected: 'Belum ada aplikasi autentikator yang terhubung.',
        connectedAt: 'Terhubung: {{time}}.',
        recoveryCodesLeft: 'Kode pemulihan yang belum dipakai: {{count}}.',
        connect: 'Hubungkan aplikasi',
        replace: 'Ganti aplikasi',
        regenerate: 'Buat kode pemulihan baru',
        disconnect: 'Putuskan aplikasi',
        requiredByInstance:
          'Instance ini mewajibkan aplikasi autentikator, jadi Anda bisa mengganti aplikasi, tetapi tidak bisa memutuskannya.',
        currentCode:
          'Untuk melanjutkan, masukkan kode terbaru dari aplikasi atau kode pemulihan yang belum dipakai.',
        connectTitle: 'Hubungkan aplikasi autentikator',
        replaceTitle: 'Ganti aplikasi autentikator',
        replaceDescription:
          'Setelah Anda mengonfirmasi, aplikasi lama dan kode pemulihan lama tidak berlaku lagi.',
        regenerateTitle: 'Kode pemulihan baru',
        regenerateDescription: 'Kode pemulihan sebelumnya tidak berlaku lagi.',
        disconnectTitle: 'Putuskan aplikasi autentikator',
        disconnectDescription:
          'Masuk dengan kata sandi tidak akan meminta kode aplikasi lagi, dan kode pemulihan tidak berlaku lagi.',
        confirm: 'Konfirmasi',
        done: 'Selesai',
        connected: 'Aplikasi autentikator terhubung',
        disconnected: 'Aplikasi autentikator diputuskan',
      },
    },
    list: {
      title: 'Pengguna Databasus',
      loaded: 'Pengguna dimuat: {{count}}',
      searchPlaceholder: 'Cari berdasarkan email atau nama...',
      empty: 'Pengguna tidak ditemukan.',
      allLoaded: 'Semua pengguna dimuat (total {{count}})',
      columns: {
        user: 'Pengguna',
        systemRole: 'Role sistem',
        isActive: 'Aktif?',
        created: 'Dibuat',
        authenticatorApp: 'Aplikasi autentikator',
      },
      authenticatorAppConnected: 'Terhubung',
      authenticatorAppNotConnected: 'Tidak terhubung',
      resetAuthenticatorApp: 'Reset aplikasi',
      resetAuthenticatorAppConfirmation:
        'Reset aplikasi autentikator milik {{email}}? Kode pemulihannya tidak berlaku lagi. Jika instance mewajibkan aplikasi, pengguna ini menghubungkan aplikasi baru saat masuk berikutnya.',
      authenticatorAppReset: 'Aplikasi autentikator direset',
      roleLabel: 'Role:',
      activeLabel: 'Aktif:',
      viewAuditLogs: 'Lihat log audit',
      activated: 'Pengguna berhasil diaktifkan',
      deactivated: 'Pengguna berhasil dinonaktifkan',
      roleChanged: 'Role pengguna berhasil diubah',
    },
    auditLogs: { title: 'Log audit pengguna', empty: 'Tidak ada log audit untuk pengguna ini.' },
  },
  verification: {
    triggers: { afterBackup: 'Setelah backup', manual: 'Manual', scheduled: 'Terjadwal' },
    notificationTypes: {
      verificationSuccess: 'Verifikasi berhasil',
      verificationFailed: 'Verifikasi gagal',
    },
    config: {
      scheduledVerification: 'Verifikasi terjadwal',
      scheduledVerificationTooltip:
        'Lakukan restore backup terbaru secara berkala ke container Postgres sementara untuk memastikan backup bisa di-restore. <docsLink>Baca cara kerjanya di sini</docsLink>',
      interval: 'Interval verifikasi',
      afterBackup: 'Setelah backup',
      afterBackupHint:
        'Berjalan otomatis setelah setiap backup berhasil. Verifikasi yang masih menunggu di antrean dibatalkan agar antrean tidak terus bertambah saat backup lebih cepat daripada verifikasi.',
      afterBackupKinds: 'Jenis backup',
      afterBackupKindsRequired: 'Pilih setidaknya satu jenis backup',
      notifications: 'Notifikasi',
      noNotifications: 'Tidak ada',
    },
    runs: {
      title: 'Verifikasi restore',
      description:
        'Setiap baris adalah satu percobaan restore backup database ini ke salinan sementara',
      noAgentsWarning:
        'Belum ada agen verifikasi yang terdaftar. Tambahkan di tab Pengaturan Databasus, bagian "Agen verifikasi". <docsLink>Baca selengkapnya</docsLink>',
      empty: 'Belum ada verifikasi restore',
      allLoaded: 'Semua verifikasi restore dimuat (total {{total}})',
      attempt: 'percobaan {{attempt}}',
      restoreDuration: 'restore {{duration}}',
      durationTooltip: 'Waktu restore + verifikasi yang dilaporkan agen.',
      walRange: 'Rentang WAL',
      restoredTo: 'Di-restore ke {{time}}',
      databaseCount: 'Database: {{count}}',
      checksums: {
        verified: 'Checksum data terverifikasi',
        disabledOnSource: 'Checksum data nonaktif di sumber dan tidak diperiksa',
      },
      fields: {
        createdAt: 'Dibuat pada',
        trigger: 'Pemicu',
        duration: 'Durasi',
        restoredCluster: 'Cluster hasil restore',
        actions: 'Tindakan',
      },
      actions: { cancel: 'Batalkan verifikasi', viewDetails: 'Lihat detail' },
      details: {
        title: 'Detail verifikasi restore',
        cancellationReason: 'Alasan pembatalan',
        diagnostic: {
          title: 'Detail kesalahan',
          truncated: 'Sebagian keluaran di tengah dihilangkan agar tidak melebihi batas 64 KB.',
          unavailable: 'Tidak ada diagnostik terperinci yang disimpan untuk verifikasi ini.',
          copied: 'Diagnostik disalin',
          copyFailed: 'Diagnostik tidak dapat disalin. Pilih dan salin teks secara manual.',
        },
        failure: 'Kegagalan',
        sections: { status: 'Status', timeline: 'Linimasa', results: 'Hasil dan diagnostik' },
        fields: {
          attempt: 'Percobaan',
          startedAt: 'Dimulai pada',
          finishedAt: 'Selesai pada',
          restoreDuration: 'Durasi restore',
          verifyDuration: 'Durasi verifikasi',
          restoredDbSize: 'Ukuran database hasil restore',
          schemas: 'Schema',
          tables: 'Tabel',
          pgRestoreExitCode: 'Exit code pg_restore',
          restoredToAt: 'Di-restore ke',
          databases: 'Database',
          checksums: 'Checksum data',
        },
        tableStats: {
          title: 'Jumlah baris per tabel',
          empty: 'Tidak ada statistik per tabel yang dilaporkan.',
          schema: 'Schema',
          table: 'Tabel',
          rows: 'Baris',
        },
      },
    },
    agents: {
      title: 'Agen verifikasi',
      description:
        'Agen yang menjalankan verifikasi restore untuk memastikan backup bisa di-restore (<docsLink>baca selengkapnya</docsLink>)',
      empty: 'Belum ada agen yang terdaftar.',
      columns: { capacity: 'Kapasitas', created: 'Dibuat' },
      capacity: {
        cpu: '{{count}} CPU',
        ram: '{{size}} RAM',
        disk: '{{count}} GB disk',
        jobs: 'tugas: {{count}}',
        notReported: 'belum dilaporkan',
      },
      actions: { viewInstallCommands: 'Lihat perintah instalasi', rotateToken: 'Rotasi token' },
      deleteConfirmation: 'Hapus agen ini?',
      deleted: 'Agen "{{name}}" dihapus',
      copyFailed: 'Gagal menyalin',
      agentId: 'ID agen:',
      create: {
        title: 'Buat agen verifikasi',
        tokenNotice: 'Token akan dibuat dan hanya ditampilkan satu kali di layar berikutnya.',
        namePlaceholder: 'Nama agen',
        nameRequired: 'Nama wajib diisi',
      },
      rotate: {
        title: 'Rotasi token',
        description:
          'Rotasi token untuk <agentName/> langsung menonaktifkan token saat ini. Worker yang masih memakai token lama akan ditolak pada heartbeat berikutnya.',
      },
      token: {
        title: 'Token agen',
        tokenFor: 'Token untuk <agentName/>:',
        shownOnce:
          'Hanya ditampilkan satu kali. Simpan dengan aman karena token tidak bisa dilihat lagi.',
        confirmSaved: 'Saya sudah menyimpan token',
      },
      install: {
        title: 'Perintah instalasi',
        description:
          'Perintah instalasi untuk <agentName/>. Ganti <tokenPlaceholder/> dengan token yang disimpan saat membuat agen atau melakukan rotasi token terakhir.',
        architecture: 'Arsitektur',
        stepInstall: 'Langkah 1 - Instal',
        stepLaunch: 'Langkah 2 - Jalankan',
        capacityDefaults:
          'Nilai kapasitas di bawah adalah nilai awal. Sesuaikan <code>--max-cpu</code>, <code>--max-ram-mb</code>, <code>--max-disk-gb</code>, dan <code>--max-concurrent-jobs</code> dengan mesin tempat agen berjalan.',
        afterInstallation: 'Setelah instalasi',
        runsInBackground: 'Agen berjalan di latar belakang setelah <code>start</code>',
        checkStatus: 'Periksa status: <code>./verification-agent status</code>',
        viewLogs: 'Lihat log: <code>databasus-verification.log</code> di direktori kerja',
        stop: 'Hentikan agen: <code>./verification-agent stop</code>',
      },
    },
  },
  notifiers: {
    secretKeptPlaceholder: 'Tersimpan - biarkan kosong untuk mempertahankan',
    advancedSettings: 'Pengaturan lanjutan',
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
      all: 'Semua',
      backupSuccess: 'Backup berhasil',
      backupFailed: 'Backup gagal',
      healthcheckSuccess: 'Pemeriksaan ketersediaan berhasil',
      healthcheckFailed: 'Pemeriksaan ketersediaan gagal',
      verificationSuccess: 'Verifikasi berhasil',
      verificationFailed: 'Verifikasi gagal',
    },
    mattermostDeliveryModes: { webhook: 'Incoming webhook', bot: 'Akun bot' },
    list: {
      addNotifier: 'Tambah kanal notifikasi',
      searchPlaceholder: 'Cari kanal notifikasi',
      noSearchResults: 'Tidak ada kanal notifikasi yang cocok dengan "{{query}}"',
      description:
        'Kanal notifikasi adalah tujuan pengiriman notifikasi (email, Slack, Telegram, dll.)',
      backToList: '← Kembali ke kanal notifikasi',
    },
    card: {
      notifyTo: {
        email: 'Kirim notifikasi ke Email',
        telegram: 'Kirim notifikasi ke Telegram',
        webhook: 'Kirim notifikasi ke Webhook',
        slack: 'Kirim notifikasi ke Slack',
        discord: 'Kirim notifikasi ke Discord',
        teams: 'Kirim notifikasi ke Teams',
        mattermost: 'Kirim notifikasi ke Mattermost',
      },
      hasSendError: 'Ada error pengiriman',
    },
    create: { namePlaceholder: 'Chat dengan saya' },
    config: {
      namePlaceholder: 'Masukkan nama...',
      settingsTitle: 'Pengaturan kanal notifikasi',
      sendError: {
        title: 'Error pengiriman',
        errorLabel: 'Error:',
        clearHint: 'Untuk menghapus error ini, pilih salah satu:',
        clearBySendingTest:
          '- kirim notifikasi uji melalui tombol di bawah (meskipun pengaturan sudah diperbarui);',
        clearByNextNotification: '- tunggu sampai notifikasi berikutnya terkirim tanpa error;',
      },
      removeConfirmation:
        'Yakin ingin menghapus kanal notifikasi ini? Tindakan ini tidak bisa dibatalkan.',
    },
    testNotification: {
      send: 'Kirim notifikasi uji',
      notDelivered: 'Pesan uji tidak terkirim: {{error}}',
      sent: { title: 'Notifikasi uji terkirim!', description: 'Notifikasi uji berhasil dikirim' },
    },
    transfer: {
      title: 'Pindahkan kanal notifikasi ke ruang kerja lain',
      blockedByDatabases:
        'Kanal notifikasi ini dipakai beberapa database. Pindahkan atau hapus database terkait terlebih dahulu.',
      description: 'Pilih ruang kerja tujuan untuk kanal notifikasi ini.',
      targetWorkspace: 'Ruang kerja tujuan',
      selectWorkspace: 'Pilih ruang kerja',
      submit: 'Pindahkan',
    },
    fields: {
      botToken: 'Token bot',
      targetChatId: 'ID chat tujuan',
      webhookUrl: 'URL webhook',
      channelId: 'ID kanal',
      skipTlsVerify: 'Lewati verifikasi TLS',
      skipTls: 'Lewati TLS',
    },
    email: {
      validation: {
        targetEmail: 'Masukkan alamat email yang valid',
        smtpHost: 'Masukkan host SMTP',
        smtpPort: 'Masukkan port antara 1 dan 65535',
      },
      targetEmail: 'Email tujuan',
      targetEmailTooltip: 'Alamat email untuk menerima pesan',
      smtpHost: 'Host SMTP',
      smtpPort: 'Port SMTP',
      smtpUser: 'Pengguna SMTP',
      smtpPassword: 'Kata sandi SMTP',
      smtpPasswordPlaceholder: 'kata sandi',
      from: 'Pengirim',
      fromTooltip:
        'Opsional. Alamat pengirim, dengan atau tanpa nama: Acme Backups <noreply@example.com>. Jika kosong, pengguna SMTP dipakai jika berupa alamat email. Jika bukan, noreply@ diikuti host SMTP akan dipakai',
      fromAuto: '(otomatis)',
      skipTlsTooltip:
        'Lewati verifikasi sertifikat TLS. Aktifkan jika server SMTP menggunakan sertifikat self-signed. Peringatan: ini mengurangi keamanan.',
      security: 'Keamanan koneksi',
      securityTooltip:
        'TLS mengenkripsi koneksi sejak awal dan biasanya memakai port 465. STARTTLS mengenkripsi koneksi setelah dibuka dan gagal jika server tidak menyediakannya. Tanpa enkripsi, kata sandi dan pesan dikirim tanpa perlindungan. Gunakan hanya untuk relay tepercaya tanpa STARTTLS.',
      securityModes: { tls: 'TLS', starttls: 'STARTTLS', none: 'Tidak ada (tanpa enkripsi)' },
      heloName: 'Nama sapaan',
      heloNamePlaceholder: 'Otomatis',
      heloNameTooltip:
        'Nama yang dipakai Databasus untuk memperkenalkan diri ke server email (EHLO). Jika kosong, host dari DATABASUS_URL atau nama host mesin akan dipakai.',
    },
    telegram: {
      botTokenHelpLink: 'Bagaimana cara mendapatkan token API bot Telegram?',
      targetChatIdTooltip: 'Chat tujuan untuk menerima pesan (bisa chat pribadi atau grup)',
      chatIdHelp: {
        toggle: 'Bagaimana cara mendapatkan ID chat Telegram?',
        privateChat:
          'Untuk mendapatkan ID chat, kirim pesan ke <botLink>@getmyid_bot</botLink> di Telegram. <underline>Pastikan kamu sudah memulai chat dengan bot</underline>',
        group:
          'Untuk mendapatkan ID chat grup, tambahkan bot kamu bersama <botLink>@getmyid_bot</botLink> ke grup dan kirim /start (ID chat akan ditampilkan)',
      },
      botApiUrl: 'URL Bot API',
      botApiUrlTooltip:
        'Opsional. Server Telegram Bot API self-hosted atau reverse proxy di depan API Telegram. Jika kosong, API resmi Telegram dipakai. Server ini menerima token bot. Bot harus keluar dari API resmi sebelum bisa dipakai dengan server self-hosted',
      useProxy: 'Gunakan proxy',
      useProxyTooltip: 'Gunakan proxy untuk permintaan API Telegram',
      proxy: 'Proxy',
      proxyUrl: 'URL proxy',
      proxyUrlTooltip:
        'Mendukung http, https, socks5, socks5h. Bisa menyertakan nama pengguna dan kata sandi',
      sendToGroupTopic: 'Kirim ke topik grup',
      sendToGroupTopicTooltip: 'Aktifkan untuk mengirim pesan ke thread tertentu dalam chat grup',
      threadId: 'ID thread',
      threadIdTooltip: 'ID thread tujuan pengiriman pesan',
      topicId: 'ID topik',
      threadIdHelp: {
        steps:
          'Untuk mendapatkan ID thread, buka thread di grup Telegram, ketuk nama thread di bagian atas, lalu ketuk “Thread Info”. Salin tautan thread dan ambil angka terakhir dari URL.',
        example:
          '<bold>Contoh:</bold> Jika tautan thread adalah <code>https://t.me/c/2831948048/3</code>, ID thread adalah <code>3</code>',
        note: '<bold>Catatan:</bold> Thread hanya berfungsi di chat grup, bukan chat pribadi.',
      },
    },
    webhook: {
      method: 'Metode',
      sendOn: 'Kirim saat',
      sendOnPlaceholder: 'Pilih jenis notifikasi',
      customHeaders: 'Header khusus',
      customHeadersTooltip:
        'Tambahkan header HTTP khusus ke permintaan webhook (misalnya Authorization, X-API-Key)',
      savedHeadersHidden:
        '*Nilai header tersimpan disembunyikan. Biarkan nilai kosong untuk mempertahankan nilai yang tersimpan',
      headers: 'Header',
      headerNamePlaceholder: 'Nama header',
      headerNameInvalid:
        "Gunakan hanya huruf Latin, angka, dan karakter !#$%&'*+-.^_`|~. Spasi tidak diperbolehkan.",
      headerValuePlaceholder: 'Nilai header',
      addHeader: 'Tambah header',
      hiddenHeaderValue: '(tersembunyi)',
      bodyTemplate: {
        title: 'Template body',
        headingVariable: '<variable/> - judul notifikasi',
        messageVariable: '<variable/> - pesan notifikasi',
        invalidJsonFormat: 'Format JSON tidak valid',
        invalidJson: 'JSON tidak valid',
      },
      exampleRequest: { title: 'Contoh permintaan', headers: 'Header:' },
    },
    slack: {
      howToConnect: 'Bagaimana cara menghubungkan Slack (mendapatkan token bot dan ID chat)?',
      testFailedHint:
        'Pastikan kanal bersifat publik atau bot sudah ditambahkan ke kanal privat (melalui @invite) atau grup. Untuk pesan langsung, gunakan User ID dari profil Slack.',
    },
    discord: {
      channelWebhookUrl: 'URL webhook kanal',
      howTo: {
        title: 'Cara mendapatkan URL webhook Discord:',
        createChannel: '1. Buat atau pilih kanal Discord',
        openChannelSettings: '2. Buka pengaturan kanal (ikon roda gigi)',
        openIntegrations: '3. Buka Integrations',
        createWebhook: '4. Buat webhook baru',
        copyWebhookUrl: '5. Salin URL webhook',
        privacyNote: 'Catatan: jadikan kanal privat jika diperlukan',
      },
    },
    teams: {
      howToConnect: 'Bagaimana cara menghubungkan Microsoft Teams?',
      powerAutomateUrl: 'URL Power Automate',
      powerAutomateUrlLabel: 'URL Power Automate:',
      powerAutomateUrlTooltip:
        'Endpoint HTTP dari flow Power Automate (When an HTTP request is received)',
    },
    mattermost: {
      howToConnect: 'Bagaimana cara menghubungkan Mattermost?',
      connectVia: 'Hubungkan melalui',
      incomingWebhookUrl: 'URL incoming webhook',
      serverUrl: 'URL server',
      channelIdTooltip:
        'ID kanal 26 karakter, bukan nama kanal. Buka kanal, klik namanya, lalu pilih View Info.',
      channel: 'Kanal',
      showOptionalSettings: 'Tampilkan pengaturan opsional',
      hideOptionalSettings: 'Sembunyikan pengaturan opsional',
      channelOverride: 'Kanal pengganti',
      channelOverrideTooltip:
        'Kirim ke kanal ini sebagai pengganti kanal tujuan awal webhook. Mattermost mengabaikannya jika webhook dikunci ke satu kanal.',
      postAsUsername: 'Kirim dengan nama pengguna',
      postAsUsernameTooltip:
        'Membutuhkan Enable integrations to override usernames di konsol sistem Mattermost. Jika tidak aktif, pengaturan ini diabaikan.',
      postAsIconUrl: 'Kirim dengan URL ikon',
      postAsIconUrlTooltip:
        'Membutuhkan Enable integrations to override profile picture icons di konsol sistem Mattermost. Jika tidak aktif, pengaturan ini diabaikan.',
      skipTlsTooltip:
        'Lewati verifikasi sertifikat TLS. Aktifkan jika server Mattermost menggunakan sertifikat self-signed. Peringatan: ini mengurangi keamanan.',
      webhookHowTo: {
        title: 'Cara mendapatkan URL incoming webhook:',
        openIncomingWebhooks: '1. Menu utama - Integrations - Incoming Webhooks',
        addWebhook: '2. Add Incoming Webhook, pilih kanal',
        copyUrl: '3. Salin URL yang dihasilkan',
      },
      botHowTo: {
        title: 'Cara mendapatkan token bot:',
        addBotAccount: '1. Integrations - Bot Accounts - Add Bot Account',
        copyToken: '2. Salin token yang hanya ditampilkan sekali setelah dibuat',
        addBotToChannel: '3. Tambahkan bot ke tim dan kanal',
      },
    },
  },
  backups: {
    cleanup: {
      pending: 'Menghapus file lama. File tersisa: {{count}}.',
      retrying: 'Penghapusan akan dicoba lagi untuk file: {{count}}.',
      retryStatus: 'Status percobaan ulang',
    },
    storageSwitch: {
      warning:
        'Mengganti penyimpanan langsung menghapus riwayat backup lama dan mengaktifkan penyimpanan baru. File lama dihapus di latar belakang. Penyimpanan yang tidak dapat dijangkau menunda pembersihan. Menghapus penyimpanan lama secara eksplisit menghentikan pembersihan otomatis; file yang tersisa harus dihapus secara manual. Backup fisik baru dimulai dengan backup penuh.',
    },
    storageRemoval: {
      backupsDeleted:
        'Salinan backup di penyimpanan yang dihapus dari daftar akan dihapus. Sinkronisasi belum selesai, sehingga backup yang hanya ada di penyimpanan tersebut akan dihapus seluruhnya. Backup yang akan dihapus: {{count}}.',
      copiesDeleted:
        'Salinan backup di penyimpanan yang dihapus dari daftar akan dihapus. Semua backup tetap ada di penyimpanan lainnya.',
      physicalLosses:
        'Salinan backup dan WAL di penyimpanan yang dihapus dari daftar akan dihapus. Sinkronisasi belum selesai, sehingga apa pun yang hanya ada di penyimpanan tersebut akan dihapus seluruhnya.',
      fullBackupsDeleted: 'Backup penuh yang akan dihapus: {{count}}.',
      incrementalBackupsDeleted: 'Backup inkremental yang akan dihapus: {{count}}.',
      walSegmentsDeleted: 'Segmen WAL yang akan dihapus: {{count}}.',
      lostWalPeriods: 'Periode WAL yang hilang, dari yang terbaru:',
      walPeriod: '{{from}} - {{to}}',
      confirm: 'Hapus penyimpanan dan simpan',
    },
    encryption: { none: 'Tidak ada', encrypted: 'Aktif' },
    encryptionOptions: { none: 'Tidak ada', encrypted: 'Enkripsi file backup' },
    list: {
      copies: {
        stored: 'Tersimpan di {{storage}}',
        pending: 'Menunggu disalin ke {{storage}}',
        failing: 'Penyalinan ke {{storage}} gagal dan akan dicoba lagi',
      },
      totalUsage: 'Total penggunaan: {{size}}',
      title: 'Backup',
      scheduledBackupsDisabled:
        'Backup terjadwal nonaktif (bisa diaktifkan kembali di konfigurasi backup)',
      empty: 'Belum ada backup',
      allLoaded: 'Semua backup dimuat (total {{count}})',
      clickToSeeErrorDetails: 'Klik untuk melihat detail error',
      errorDetailsTitle: 'Detail error backup',
      restoreTitle: 'Restore dari backup',
      columns: {
        createdAt: 'Dibuat pada',
        created: 'Dibuat',
        size: 'Ukuran',
        duration: 'Durasi',
        actions: 'Tindakan',
      },
      actions: { cancelBackup: 'Batalkan backup', deleteBackup: 'Hapus backup' },
    },
    filters: {
      toggle: 'Filter',
      allTypes: 'Semua jenis',
      allStatuses: 'Semua status',
      before: 'Sebelum',
    },
    config: {
      backupsEnabled: 'Backup aktif',
      storage: 'Penyimpanan',
      createNewStorage: 'Buat penyimpanan baru',
      addStorageTitle: 'Tambah penyimpanan',
      storageList: 'Daftar penyimpanan',
      addStorage: 'Tambah penyimpanan',
      primaryStorage: 'Utama',
      moveStorageUp: 'Naikkan {{storage}}',
      moveStorageDown: 'Turunkan {{storage}}',
      removeStorage: 'Hapus {{storage}} dari daftar',
      unknownStorage: 'Penyimpanan tidak dikenal',
      noStorages: 'Tidak ada penyimpanan',
      syncSummary: 'Disalin {{stored}} dari {{total}}',
      syncFailing: 'Salinan gagal: {{count}}',
      retrySyncStatus: 'Perbarui status',
      storageDescription: 'Penyimpanan adalah tempat menyimpan backup (disk lokal, S3, dll.)',
      encryption: 'Enkripsi',
      notifications: 'Notifikasi',
      noNotifications: 'Tidak ada',
      gfs: {
        hourly: 'Per jam: {{count}}',
        daily: 'Harian: {{count}}',
        weekly: 'Mingguan: {{count}}',
        monthly: 'Bulanan: {{count}}',
        yearly: 'Tahunan: {{count}}',
        notConfigured: 'Belum dikonfigurasi',
      },
    },
    logical: {
      retentionPeriods: {
        day: '1 hari',
        week: '1 minggu',
        month: '1 bulan',
        threeMonths: '3 bulan',
        sixMonths: '6 bulan',
        year: '1 tahun',
        twoYears: '2 tahun',
        threeYears: '3 tahun',
        fourYears: '4 tahun',
        fiveYears: '5 tahun',
        forever: 'Selamanya',
      },
      retentionPolicyTypes: {
        gfs: 'GFS (retensi berdasarkan periode kalender)',
        timePeriod: 'Periode waktu (N hari terakhir)',
        count: 'Jumlah (N backup terakhir)',
      },
      notificationTypes: { backupSuccess: 'Backup berhasil', backupFailed: 'Backup gagal' },
      list: {
        backupNow: 'Backup sekarang',
        makeBackupNow: 'Jalankan backup sekarang',
        encrypted: 'Terenkripsi',
        sizeTooltip:
          'Atas: ukuran file backup terkompresi yang benar-benar disimpan di penyimpanan (lokal, S3, dll.). Bawah (abu-abu): ukuran asli database tanpa kompresi saat backup dibuat. Backup biasanya dikompresi sekitar 5x.',
        databaseSize: '{{size}} (ukuran database)',
        filesSize: '{{size}} asli',
        filesSizeTooltip:
          'Atas: arsip terkompresi yang kami simpan di penyimpanan (lokal, S3, dll.). Bawah (abu-abu): ukuran file sebelum dikompresi. Media dan file yang sudah terkompresi hampir tidak mengecil.',
        deleteConfirmation: 'Yakin ingin menghapus backup ini?',
        actions: {
          restore: 'Restore dari backup',
          verifyRestore:
            'Verifikasi restore - antrekan agen untuk melakukan restore backup ini ke database sementara dan melaporkan jumlah baris',
          download: {
            postgresql:
              'Unduh file backup. File bisa di-restore secara manual melalui pg_restore (dari format custom)',
            mysql:
              'Unduh file backup. File bisa di-restore secara manual melalui klien mysql (dari dump SQL)',
            mariadb:
              'Unduh file backup. File bisa di-restore secara manual melalui klien mariadb (dari dump SQL)',
            mongodb:
              'Unduh file backup. File bisa di-restore secara manual melalui mongorestore (dari arsip)',
            sqlite:
              'Unduh file database. Untuk me-restore, hentikan aplikasi, lalu ganti file database-nya dengan file yang diunduh',
            files:
              'Unduh arsip .tar.gz. Windows 11 dan macOS membukanya dengan alat bawaan; di Linux, ekstrak dengan tar -xzf sebagai root agar pemilik dan izin tetap terjaga',
            other: 'Unduh file backup',
          },
        },
        verifyRestore: {
          title: 'Verifikasi restore?',
          description:
            'Agen akan melakukan restore backup ini ke database sementara dan melaporkan jumlah baris. Proses ini bisa memakan waktu tergantung ukuran backup. <docsLink>Bagaimana cara kerjanya?</docsLink>',
          queue: 'Antrekan verifikasi',
          queued: 'Verifikasi restore masuk antrean',
        },
      },
      config: {
        interval: 'Interval backup',
        encryptionTooltip:
          'Jika backup dienkripsi, file backup di penyimpanan (S3, lokal, dll.) tidak bisa langsung digunakan. Kamu bisa melakukan restore melalui Databasus atau mengunduhnya tanpa enkripsi melalui tombol Unduh.',
        retentionPolicy: 'Kebijakan retensi',
        retention: {
          timePeriodTooltip:
            'Berapa lama backup disimpan. Backup yang lebih lama dari periode ini otomatis dihapus.',
          count: 'Backup terbaru',
          countTooltip:
            'Simpan hanya sejumlah backup terbaru yang ditentukan. Backup lebih lama yang melebihi jumlah ini otomatis dihapus.',
          countValue: 'Backup terbaru: {{count}}',
          showGfsHint: 'Apa itu GFS (Grandfather-Father-Son)?',
          hideGfsHint: 'Sembunyikan',
          gfsHint: {
            summary:
              'GFS menyimpan backup terbaru dan mempertahankan sebagian backup lama lebih lama.',
            selection:
              '<strong>Tentukan jumlah backup yang disimpan</strong> per jam, hari, minggu, bulan, dan tahun. Hanya backup yang berhasil yang dihitung.',
            fileCount:
              '<strong>Satu backup bisa dihitung untuk beberapa pengaturan</strong>, sehingga jumlah file dapat berbeda dari total nilai pengaturan.',
          },
          gfsTooltip:
            'GFS: jam dan hari kalender terbaru, minggu, bulan, dan tahun yang sudah selesai, serta kandidat terlindungi untuk periode saat ini.',
          gfsFields: {
            hourly: 'Backup per jam',
            daily: 'Backup harian',
            weekly: 'Backup mingguan',
            monthly: 'Backup bulanan',
            yearly: 'Backup tahunan',
          },
        },
        advancedSettings: 'Pengaturan lanjutan',
        retryIfFailed: 'Ulangi backup jika gagal',
        retryIfFailedShort: 'Ulangi jika gagal',
        retryIfFailedTooltip:
          'Ulangi backup yang gagal secara otomatis. Backup bisa gagal karena gangguan jaringan, masalah penyimpanan, atau database yang sementara tidak tersedia.',
        maxFailedTries: 'Jumlah maksimum percobaan ulang',
        maxFailedTriesTooltip:
          'Jumlah maksimum percobaan ulang untuk backup yang gagal. Kamu akan menerima notifikasi jika semua percobaan gagal.',
      },
    },
    physical: {
      types: { full: 'Penuh', incremental: 'Inkremental', wal: 'WAL' },
      retentions: {
        chains: 'Rantai',
        fullBackups: 'Backup penuh',
        chainsAndFullBackups: 'Rantai dan backup penuh',
      },
      fullBackupsPolicies: { lastN: 'Jumlah', gfs: 'GFS' },
      notificationTypes: {
        backupSuccess: 'Backup berhasil',
        backupFailed: 'Backup gagal',
        chainBroken: 'Rantai terputus',
        walGap: 'Celah WAL',
      },
      list: {
        backUpNow: 'Backup sekarang',
        startRequirement:
          'Untuk memulai backup, aktifkan backup dan pilih penyimpanan di konfigurasi backup.',
        fullBackup: 'Backup penuh',
        incrementalBackup: 'Backup inkremental',
        restore: 'Restore',
        restoreFromThisBackup: 'Restore dari backup ini',
        pointInTimeRestoreTitle: 'Restore ke titik waktu tertentu',
        walRange: {
          from: 'Dari',
          to: 'Sampai',
          segments: 'Segmen',
          gap: 'Celah',
          gapBeforeTooltip:
            'Ada segmen WAL yang hilang antara rentang ini dan sebelumnya. Restore ke titik waktu tertentu tidak bisa memutar ulang perubahan melewati celah ini.',
        },
        deleteFullConfirmation:
          'Menghapus backup penuh ini akan menghapus seluruh rantainya (semua backup inkremental yang bergantung padanya). Tindakan ini tidak bisa dibatalkan. Lanjutkan?',
        deleteIncrementalConfirmation:
          'Menghapus backup inkremental ini akan menghapus semua backup inkremental sesudahnya yang bergantung padanya. Tindakan ini tidak bisa dibatalkan. Lanjutkan?',
        actions: {
          verifyRestore:
            'Verifikasi restore - antrekan agen untuk melakukan restore backup ini ke cluster sementara dan memeriksanya',
        },
        verifyRestore: {
          title: 'Verifikasi restore?',
          description:
            'Agen akan melakukan restore backup ini beserta rantainya ke cluster sementara, memeriksa checksum data dan memastikan setiap database bisa dibuka. Proses ini bisa memakan waktu tergantung ukuran backup. <docsLink>Bagaimana cara kerjanya?</docsLink>',
          walDescription:
            'Agen akan melakukan restore cluster ke momen terakhir yang bisa di-restore dari rentang WAL ini di cluster sementara, memeriksa checksum data dan memastikan setiap database bisa dibuka. Transaksi terakhir rentang ini tidak termasuk dalam momen tersebut. <docsLink>Bagaimana cara kerjanya?</docsLink>',
          queue: 'Antrekan verifikasi',
          queued: 'Verifikasi restore masuk antrean',
        },
      },
      config: {
        fullBackupCadence: 'Frekuensi backup penuh',
        incrementalBackupCadence: 'Frekuensi backup inkremental',
        incrementalMoreFrequent:
          'Backup inkremental harus berjalan lebih sering daripada backup penuh.',
        encryptionTooltip:
          'Jika backup dienkripsi, file di penyimpanan tidak bisa langsung digunakan. Kamu bisa melakukan restore melalui Databasus atau mengunduhnya tanpa enkripsi.',
        retention: 'Retensi',
        fullBackupsOnlyRetention:
          'Database ini hanya menyimpan backup penuh, jadi retensi berlaku untuk backup penuh.',
        retentionOptions: {
          chains: 'Simpan N rantai terakhir',
          chainsAndFullBackups: 'Simpan N rantai terakhir dan backup penuh',
        },
        retentionHelp: {
          chain:
            'Rantai terdiri dari satu backup penuh beserta backup inkremental (dan WAL hasil streaming) yang bergantung padanya. Restore membutuhkan backup penuh dan setiap backup inkremental dalam rantainya.',
          chains:
            'Hanya menyimpan N rantai terakhir. Saat rantai tidak lagi disimpan, backup penuh dan semua backup inkrementalnya dihapus. Restore hanya bisa dilakukan dalam rantai yang masih disimpan.',
          chainsAndFullBackups:
            'Menyimpan N rantai terakhir untuk restore ke titik waktu tertentu dalam periode terbaru, serta backup penuh lama yang berdiri sendiri sesuai kebijakan di bawah (GFS atau N terakhir). Backup penuh tersebut menjadi titik restore jangka panjang setelah backup inkrementalnya dihapus.',
        },
        chainsCount: 'Rantai',
        chainsCountTooltip:
          'Jumlah rantai backup terbaru yang disimpan. Rantai terdiri dari backup penuh beserta backup inkrementalnya.',
        fullBackups: 'Backup penuh',
        fullBackupsCount: 'Backup penuh terbaru',
        gfsFields: {
          hourly: 'Per jam',
          daily: 'Harian',
          weekly: 'Mingguan',
          monthly: 'Bulanan',
          yearly: 'Tahunan',
        },
        chainsKept: 'Rantai yang disimpan',
        fullBackupsKept: 'Backup penuh yang disimpan',
        fullBackupsCountValue: 'Terbaru: {{count}}',
        gfsHint: {
          summary:
            'GFS menyimpan backup penuh terbaru dan mempertahankan sebagian backup lama lebih lama.',
          selection:
            '<strong>Tentukan jumlah backup yang disimpan</strong> per jam, hari, minggu, bulan, dan tahun. Hanya backup yang berhasil yang dihitung.',
          fileCount:
            '<strong>Satu backup bisa dihitung untuk beberapa pengaturan</strong>, sehingga jumlah file dapat berbeda dari total nilai pengaturan.',
          scope:
            '<strong>GFS hanya berlaku untuk backup penuh.</strong> Backup inkremental dan WAL dikelola secara terpisah.',
        },
        gfsTooltip:
          'GFS: backup penuh berhasil untuk jam dan hari kalender terbaru serta minggu, bulan, dan tahun yang sudah selesai, ditambah kandidat saat ini.',
      },
      restore: {
        errorHints: {
          noRestorableBackup: 'Jalankan backup penuh, tunggu sampai selesai, lalu coba lagi.',
          downloadInProgress:
            'Unduhan backup atau streaming restore sedang berlangsung. Tunggu sampai selesai, lalu coba lagi.',
          targetTimeUnreachable:
            'Waktu tujuan tidak dapat dicapai karena ada celah WAL atau waktunya di luar rentang yang tersedia. Pilih waktu lain atau restore titik terbaru yang tersedia.',
        },
        backupIntro:
          'Perintah restore untuk backup ini. Backup penuh hanya membutuhkan filenya sendiri. Backup inkremental juga membutuhkan backup penuh dan semua backup inkremental sebelumnya.',
        pointInTimeIntro:
          'Restore ke titik waktu tertentu. Pilih waktu tujuan atau biarkan kosong untuk melakukan restore titik terbaru yang tersedia.',
        targetTime: 'Waktu tujuan',
        latestAvailable: 'Terbaru yang tersedia',
        preparing: 'Menyiapkan perintah restore...',
        linkExpiry:
          'Tautan unduhan hanya bisa digunakan sekali dan kedaluwarsa dalam 15 menit. Jika perintah gagal dengan 401, buka kembali dialog ini untuk membuat tautan baru.',
        copied: 'Disalin',
        methods: { label: 'Metode restore', script: 'Melalui script', manual: 'Manual' },
        environments: { host: 'PostgreSQL di host' },
        fields: {
          restoreDirectory: 'Direktori restore',
          pgBinPath: 'Path bin PostgreSQL',
          pgBinPathPlaceholder: '{{path}} (opsional)',
          pgImage: 'Image PostgreSQL',
        },
        scriptTitles: {
          host: 'Jalankan di host tujuan restore',
          docker: 'Jalankan di mesin yang menyediakan Docker',
        },
        manualSteps: {
          download: 'Unduh bundle',
          extract: 'Ekstrak',
          verify: 'Verifikasi transfer',
          reconstruct: 'Rekonstruksi direktori data',
          checkConfig: 'Periksa file konfigurasi cluster',
          wireUpRecovery: 'Dekompresi WAL dan siapkan pemulihan',
          recoveryParameters: 'Jika pemulihan berhenti karena pengaturan parameter',
        },
        beforeYouRun: {
          title: 'Sebelum menjalankan',
          host: {
            clientTools:
              'Instal tool klien PostgreSQL {{version}}. Atur path bin di atas jika tool tidak ada di PATH.',
            zstd: 'zstd dibutuhkan untuk mendekompresi backup.',
            zstdWithWal: 'zstd dibutuhkan untuk mendekompresi backup dan WAL-nya.',
            emptyDirectory:
              'Direktori restore harus kosong dan bukan cluster yang sedang digunakan.',
          },
          docker: {
            image: 'Gunakan image postgres:{{version}}. Versi mayor harus sama dengan sumber.',
            hostTools:
              'Host membutuhkan zstd, tar, dan curl. Unduhan dan seluruh dekompresi backup dasar berjalan di host, sedangkan hanya pg_combinebackup yang berjalan dalam container. Jadi, image postgres tidak membutuhkan tool tambahan.',
            hostToolsWithWal:
              'Host membutuhkan zstd, tar, dan curl. Unduhan dan seluruh dekompresi backup dasar serta WAL berjalan di host, sedangkan hanya pg_combinebackup yang berjalan dalam container. Jadi, image postgres tidak membutuhkan tool tambahan.',
          },
        },
        afterItFinishes: {
          title: 'Setelah selesai',
          host: {
            clusterLocation: 'Cluster berada di <dataDir/>.',
            changeOwner: 'Ubah kepemilikannya sebagai root: <command/>.',
            start:
              'Jalankan sebagai postgres: <command/>, atau arahkan data_directory ke direktori tersebut.',
            walReplay:
              'PostgreSQL memutar ulang WAL lalu beralih menjadi primary. Pantau log untuk mengetahui kapan pemulihan selesai.',
          },
          docker: {
            clusterLocation: '<dataDir/> di host berisi cluster hasil restore.',
            volumeMount:
              'PostgreSQL {{version}} menyimpan direktori data di <dataDir/>, di bawah volume <volumeDir/>. Mount direktori keluaran sebagai root volume tersebut, sesuai yang diharapkan docker-compose <code>./pgdata:/var/lib/postgresql</code>:',
            dataDirectoryMount: 'Bind-mount cluster ke direktori data image <dataDir/>:',
            ownership:
              'Kepemilikan harus sesuai dengan uid postgres di dalam image (999 pada image resmi).',
          },
          missingConfigFiles:
            'Backup dasar hanya menyalin direktori data. Jika PostgreSQL sumber menyimpan konfigurasi di luar direktori tersebut, seperti tata letak Debian/Ubuntu di <configDir/>, maka <code>postgresql.conf</code>, <code>pg_hba.conf</code>, dan <code>pg_ident.conf</code> tidak ada dalam backup dan server tidak akan berjalan. Cari path aslinya di sumber dengan <code>psql -Atc "SHOW config_file"</code>, salin ketiga file tersebut, lalu jadikan <code>data_directory</code>, <code>hba_file</code>, <code>ident_file</code>, <code>external_pid_file</code>, serta baris <code>ssl</code> / <code>ssl_*</code> sebagai komentar. Buat <code>conf.d</code> dan atur <code>listen_addresses = \'*\'</code> untuk container. Jika file tersebut sudah ada tetapi error yang sama tetap muncul, direktori yang di-mount keliru, bukan konfigurasinya.',
        },
      },
      monitoring: {
        periods: {
          hour: 'Satu jam terakhir',
          day: 'Satu hari terakhir',
          week: 'Satu minggu terakhir',
        },
        levels: {
          notStreaming: 'Penyimpanan perubahan berkelanjutan nonaktif',
          collectingData: 'Mengumpulkan data',
          broken: 'Ada masalah',
          needsAttention: 'Perlu perhatian',
          healthy: 'Semua berjalan baik',
        },
        reasonLevels: {
          broken: 'Bermasalah',
          needsAttention: 'Perlu perhatian',
          info: 'Informasi',
        },
        banner: {
          collectingDataDescription: 'Streaming dimulai. Angka pertama muncul dalam satu menit.',
          notStreamingDescription:
            'Backup nonaktif atau belum ada penyimpanan yang dipilih. <configLink>Buka konfigurasi</configLink> untuk mengaktifkannya.',
          cannotConfirm: 'Status saat ini belum bisa dipastikan',
          cannotConfirmDescription: 'Status terakhir yang diketahui: {{level}}, {{duration}} lalu.',
          measuredAgo: 'Diukur {{duration}} lalu',
          healthyHeadline: 'Semua perubahan sedang disimpan',
          restoreUpTo:
            'Database bisa di-restore ke waktu mana pun hingga {{moment}} ({{age}} lalu).',
          restoreOnlyUpTo:
            'Sampai backup penuh baru selesai, database hanya bisa di-restore hingga {{moment}} ({{age}} lalu).',
          restoreFromUpTo:
            'Database bisa di-restore ke waktu mana pun dari {{from}} hingga {{moment}} ({{age}} lalu).',
          restoreFromUpToWithoutAge:
            'Database bisa di-restore ke waktu mana pun dari {{from}} hingga {{moment}}.',
          restoreUpToWithoutAge: 'Database bisa di-restore ke waktu mana pun hingga {{moment}}.',
          restoreOnlyUpToWithoutAge:
            'Sampai backup penuh baru selesai, database hanya bisa di-restore hingga {{moment}}.',
          restoreNothingPending:
            'Restore belum bisa dilakukan sampai backup penuh pertama selesai. Backup sedang diproses.',
          restoreNothing:
            'Restore belum bisa dilakukan karena belum ada backup penuh yang selesai.',
          startFullBackup: 'Mulai backup penuh',
          fullBackupRequested: 'Backup penuh diminta.',
          notMeasuredYet: 'Belum diukur',
          refreshFailed:
            'Gagal memperbarui data. Angka terakhir tetap ditampilkan dan percobaan berikutnya berjalan dalam 30 detik.',
        },
        keepingUp: {
          keepingUp:
            'Databasus menyimpan perubahan secepat database menulisnya: {{writeRate}} ditulis, {{archiveRate}} disimpan.',
          fallingBehind:
            'Database menulis perubahan lebih cepat daripada Databasus menyimpannya, dengan selisih sekitar {{differenceRate}}: {{writeRate}} dibanding {{archiveRate}}.',
          fallingBehindBacklog:
            '{{unsavedAmount}} belum disimpan dan bertambah sekitar {{growthPerHour}} per jam.',
          catchingUp:
            'Databasus sedang menyimpan antrean perubahan: tersisa {{unsavedAmount}}, perkiraan {{duration}} lagi.',
          catchingUpWithoutEstimate:
            'Databasus sedang menyimpan antrean perubahan: tersisa {{unsavedAmount}}.',
          idle: 'Database hampir tidak menulis data. Perubahan baru mencapai penyimpanan dalam beberapa menit.',
          rebuildConsequence:
            'Dengan laju ini, Databasus akan memulai rantai backup baru dari backup penuh dalam sekitar {{duration}}.',
          limitConsequence:
            'Dengan laju ini, database akan menghapus perubahan yang belum diterima Databasus dalam sekitar {{duration}}.',
        },
        reasons: {
          systemIdentifierMismatch: {
            title: 'Alamat mengarah ke klaster lain',
            whatHappened:
              'Databasus berhenti menerima perubahan karena alamat mengarah ke klaster PostgreSQL lain. Cadangan yang ada tetap disimpan.',
            whatToDo:
              'Pulihkan perutean ke klaster asal. Databasus mencoba lagi secara otomatis dan menghapus kesalahan ini setelah aliran terverifikasi berjalan kembali. Klaster dengan versi mayor PostgreSQL lain yang didukung, misalnya yang ditingkatkan dengan pg_upgrade, diambil alih secara otomatis.',
          },
          streamingStopped: {
            title: 'Penyimpanan berhenti',
            whatHappened: 'Databasus berhenti menerima perubahan {{duration}} lalu.',
            whatToDo:
              'Databasus mencoba lagi secara otomatis. Jika terus berlanjut, periksa log Databasus.',
          },
          sourceUnreachable: {
            title: 'Database tidak dapat dijangkau',
            whatHappened: 'Databasus tidak dapat menjangkau database selama {{duration}}.',
            whatToDo: 'Pastikan server database berjalan dan bisa dijangkau dari Databasus.',
          },
          walChainBroken: {
            title: 'Perubahan di antara backup hilang',
            whatHappened:
              'Sebagian riwayat perubahan tidak pernah mencapai penyimpanan sehingga perubahan setelahnya tidak bisa di-restore.',
            whatToDo: 'Mulai backup penuh di tab Backup.',
            whatToDoPending: 'Backup penuh baru sedang diproses. Pantau di tab Backup.',
          },
          slotMissing: {
            title: 'Database berhenti menyimpan perubahan',
            whatHappened:
              'Database tidak lagi menyimpan perubahan untuk Databasus karena reservasi yang dibuat Databasus sudah hilang.',
            whatToDo:
              'Databasus membuat ulang reservasi saat streaming dimulai kembali, tetapi perubahan di antaranya hilang. Mulai backup penuh di tab Backup dan pastikan tidak ada yang menghapus reservasi di database.',
            whatToDoPending:
              'Databasus membuat ulang reservasi saat streaming dimulai kembali dan backup penuh baru sedang diproses. Pastikan tidak ada yang menghapus reservasi di database.',
          },
          slotLost: {
            title: 'Database menghapus perubahan yang belum disimpan',
            whatHappened: 'Database menghapus perubahan yang belum diterima Databasus.',
            whatToDo:
              'Databasus otomatis memulai ulang dengan backup penuh baru. Agar tidak terulang, percepat penyimpanan atau izinkan database menyimpan lebih banyak perubahan.',
          },
          archiveNotAdvancing: {
            title: 'Perubahan tidak mencapai penyimpanan',
            whatHappened:
              'Tidak ada perubahan baru yang mencapai penyimpanan selama {{duration}} meskipun database terus menulis.',
            whatToDo: 'Pastikan penyimpanan bisa dijangkau dan memiliki ruang kosong.',
          },
          archiveSlowerThanSource: {
            title: 'Penyimpanan terlalu lambat',
            whatHappened:
              'Database menulis lebih cepat daripada Databasus menyimpan. Antrean bertambah {{amount}} dalam 10 menit.',
            whatToDo:
              'Periksa kecepatan jaringan ke penyimpanan atau pindahkan penyimpanan lebih dekat ke Databasus.',
          },
          slotKeepsExtraWal: {
            title: 'Database menyimpan perubahan tambahan',
            whatHappened:
              'Selama {{duration}}, database menyimpan log perubahan untuk Databasus lebih banyak dari biasanya dan jumlahnya terus bertambah.',
            whatToDo: 'Pastikan server database memiliki ruang disk kosong.',
          },
          slotLimitApproaching: {
            title: 'Perubahan yang belum disimpan akan segera dihapus',
            whatHappened:
              'Dengan laju ini, database akan menghapus perubahan yang belum diterima Databasus dalam sekitar {{duration}}.',
            whatToDo:
              'Percepat penyimpanan atau naikkan <code>max_slot_wal_keep_size</code> di database.',
          },
          nearSlotRebuild: {
            title: 'Hampir harus memulai ulang',
            whatHappened:
              'Perubahan yang belum diterima Databasus mencapai {{amount}} dari batas {{limit}} yang membuat Databasus memulai ulang dari backup penuh.',
            whatToDo: 'Percepat penyimpanan atau naikkan batas di pengaturan backup.',
          },
          localQueueFilling: {
            title: 'Buffer Databasus mulai penuh',
            whatHappened: 'Buffer Databasus berisi {{amount}} dari {{limit}}.',
            whatToDo:
              'Databasus otomatis menjeda penerimaan saat buffer penuh. Periksa kecepatan penyimpanan.',
          },
          frequentRestarts: {
            title: 'Penerimaan sering dimulai ulang',
            whatHappened: 'Penerimaan dimulai ulang dalam satu jam terakhir: {{count}}.',
            whatToDo: 'Periksa log Databasus untuk mencari penyebabnya.',
          },
          forcedRotationRefused: {
            title: 'Perubahan saat sepi terlambat mencapai penyimpanan',
            whatHappened:
              'Database menolak menutup file perubahan tepat waktu sehingga perubahan saat sepi lebih lambat mencapai penyimpanan.',
            whatToDo:
              'Berikan izin kepada pengguna backup untuk menjalankan <code>pg_switch_wal()</code>.',
          },
        },
        notices: {
          noSlotWalLimit: {
            title: 'Perubahan yang disimpan tidak dibatasi',
            whatHappened: 'Database menyimpan perubahan untuk Databasus tanpa batas.',
            whatToDo:
              'Batas melindungi disk server database jika Databasus lama tidak berjalan. Konsekuensinya, backup penuh baru diperlukan saat batas tercapai. Atur dengan <code>max_slot_wal_keep_size</code>.',
          },
          slotKeepsExtraWalSteadily: {
            title: 'Database menyimpan perubahan tambahan',
            whatHappened:
              'Database menyimpan log perubahan untuk Databasus lebih banyak dari biasanya.',
            whatToDo:
              'Ini normal saat beban tinggi. Tidak perlu tindakan selama jumlahnya tidak bertambah.',
          },
          noFullBackupYet: {
            title: 'Belum ada backup penuh',
            whatHappened:
              'Backup penuh pertama belum selesai sehingga perubahan yang tersimpan belum bisa di-restore.',
            whatToDo: 'Tunggu sampai selesai atau mulai di tab Backup.',
          },
        },
        figures: {
          lastSaved: 'Perubahan terakhir disimpan',
          waitingToBeSaved: 'Menunggu disimpan',
          notMeasured: 'Belum diukur',
          averageHint: 'rata-rata 10 menit',
        },
        restoreTimeline: {
          title: 'Yang bisa di-restore',
          restorable: 'Bisa di-restore',
          lost: 'Tidak bisa di-restore',
          notSavedYet: 'Belum disimpan ke penyimpanan',
          lostSentence:
            'Database tidak bisa di-restore ke waktu antara {{from}} dan {{to}} karena perubahan ini tidak pernah mencapai penyimpanan.',
          moreLost: 'Rentang lain yang tidak bisa di-restore: {{count}}.',
          range: '{{from}} – {{to}}',
        },
        technicalDetails: { title: 'Detail teknis' },
        path: {
          database: 'Database',
          databasus: 'Databasus',
          storage: 'Penyimpanan',
          notReceivedYet: 'Belum diterima Databasus',
          rebuildLimit: 'Pada {{amount}}, Databasus memulai rantai baru dari backup penuh',
          allowanceLeft: 'Sisa ruang sebelum database menghapus perubahan: {{amount}}',
          nothingWaiting: 'Tidak ada yang menunggu',
          ratesCaption:
            'Kecepatan adalah rata-rata 10 menit terakhir, sedangkan jumlah adalah nilai saat ini. Database yang menulis dalam lonjakan bisa tetap menunjukkan kecepatan meskipun tidak ada antrean.',
          waitingInBuffer: 'Menunggu di buffer',
          pauseLimit: 'Penerimaan dijeda pada {{amount}}',
          receivingPaused: 'Penerimaan dijeda',
          nothingSavedYet: 'Belum ada yang disimpan',
          overLimit: 'Melebihi batas',
          ofLimit: '{{amount}} dari {{limit}}',
          notSavedYetAmount: 'Belum disimpan ke penyimpanan: {{amount}}',
          unknownAmount: 'Tidak diketahui',
        },
        tooltips: {
          notSavedYet:
            'Perubahan yang sudah ditulis database tetapi belum ada di penyimpanan: perubahan yang belum diterima Databasus ditambah yang menunggu di buffer. Istilah teknis: unarchived WAL.',
          notReceivedYet:
            'Perubahan yang disimpan database untuk Databasus karena belum diterima Databasus. Istilah teknis: replication slot lag.',
          rebuildLimit:
            'Setelah jumlah ini terlampaui, Databasus menghapus slot replikasi dan memulai rantai backup baru agar disk server database tidak penuh. Istilah teknis: WAL lag threshold.',
          allowanceLeft:
            'Seberapa banyak lagi database bisa menulis sebelum menghapus perubahan yang belum diterima Databasus. Istilah teknis: safe_wal_size, dibatasi max_slot_wal_keep_size.',
          waitingInBuffer:
            'Perubahan yang sudah diterima Databasus tetapi belum disimpan ke penyimpanan. Istilah teknis: local WAL queue.',
          pauseLimit:
            'Saat buffer mencapai ukuran ini, Databasus menjeda penerimaan sampai buffer terkuras. Istilah teknis: back pressure high watermark.',
          lastSaved:
            'Waktu file perubahan terbaru mencapai penyimpanan. Istilah teknis: newest archived WAL segment.',
          writeRate:
            'Kecepatan database menulis perubahan selama 10 menit terakhir. Istilah teknis: WAL write rate.',
          saveRate:
            'Kecepatan Databasus menyimpan perubahan ke penyimpanan selama 10 menit terakhir. Istilah teknis: WAL archive rate.',
        },
        charts: {
          keepingUpTitle: 'Apakah Databasus mengikuti laju penulisan?',
          unsavedTitle: 'Berapa banyak yang belum disimpan?',
          unsavedSubtitle: 'Termasuk yang belum diterima Databasus',
          bufferTitle: 'Buffer Databasus',
          databaseWrites: 'Penulisan database',
          savedToStorage: 'Disimpan ke penyimpanan',
          notSavedYet: 'Belum disimpan ke penyimpanan',
          notReceivedYet: 'Belum diterima Databasus',
          waitingInBuffer: 'Menunggu di buffer',
          pauseLimit: 'Penerimaan dijeda di sini',
          restarts: 'Restart',
          pauses: 'Jeda',
          notEnoughData:
            'Belum cukup data untuk periode ini. Grafik mungkin sudah tersedia untuk periode yang lebih singkat.',
          dataSince: 'Data sejak {{time}}',
          noMeasurements: 'Tidak ada pengukuran dari {{from}} hingga {{to}}.',
          perSecond: '{{amount}}/s',
        },
        details: {
          slotStatus: 'Status slot (wal_status)',
          allowance: 'Sisa kapasitas (safe_wal_size)',
          noLimit: 'Tanpa batas',
          averageSegmentWrite: 'Rata-rata waktu penulisan segmen',
          longestSegmentWrite: 'Waktu penulisan segmen terlama',
          uploadConcurrency: 'Unggahan bersamaan',
          walToStoredRatio: 'Rasio ukuran WAL terhadap ukuran tersimpan',
          walSegmentSize: 'Ukuran segmen WAL',
          sessionStart: 'Awal sesi streaming',
          streamerState: 'Status streamer',
          sourceState: 'Status sumber',
          restartsLastHour: 'Restart dalam satu jam terakhir',
          milliseconds: '{{value}} ms',
          notAvailable: 'Tidak tersedia',
          streamerStates: {
            running: 'Berjalan',
            notRunning: 'Tidak berjalan',
            notStarted: 'Belum dimulai',
          },
          sourceStates: {
            reachable: 'Dapat dijangkau',
            unreachable: 'Tidak dapat dijangkau',
            slotMissing: 'Dapat dijangkau, slot replikasi tidak ada',
          },
        },
        storageRestorability: {
          title: 'Sejauh mana setiap penyimpanan dapat memulihkan sendiri',
          upToBehind: 'Hingga {{moment}}, tertinggal {{duration}}',
          upTo: 'Hingga {{moment}}',
          notRestorable: 'Database belum dapat dipulihkan hanya dari penyimpanan ini',
        },
        durations: {
          seconds: '{{seconds}} dtk',
          minutes: '{{minutes}} mnt',
          hoursMinutes: '{{hours}} jam {{minutes}} mnt',
          daysHours: '{{days}} hari {{hours}} jam',
        },
      },
    },
  },
  instanceBackups: {
    title: 'Backup Databasus',
    description:
      'Menyimpan Databasus itu sendiri: pengguna, pengaturan, koneksi database, dan daftar backup. Jika server ini rusak, Anda dapat memulihkan Databasus dari backup ini di server lain.',
    retainSeparately:
      'Untuk memulihkan Databasus, diperlukan file backup Databasus dan kunci master yang mengenkripsinya. Simpan kunci tersebut dan akses ke setidaknya satu penyimpanan tujuan di luar server ini.',
    health: {
      notConfigured: 'Belum dikonfigurasi',
      initializing: 'Menunggu salinan pertama',
      healthy: 'Terlindungi',
      partial: 'Terlindungi sebagian',
      failed: 'Gagal',
      overdue: 'Terlambat',
      stopped: 'Dihentikan',
      resuming: 'Sedang dilanjutkan',
    },
    status: {
      titles: {
        notConfigured: 'Databasus belum di-backup',
        initializing: 'Menunggu backup Databasus pertama',
        healthy: 'Databasus sudah di-backup',
        partial: 'Beberapa penyimpanan tidak memiliki backup Databasus terbaru',
        failed: 'Backup Databasus terus gagal',
        overdue: 'Backup Databasus terlambat',
        stopped: 'Backup Databasus dihentikan',
        resuming: 'Backup Databasus sedang dilanjutkan',
      },
      lastBackup: 'Backup terakhir <time/>',
      noSuccessfulBackup: 'Belum ada backup yang berhasil.',
      storageError: '{{storage}}: {{error}}',
      refreshFailed: 'Status tidak dapat diperbarui, jadi mungkin sudah tidak terkini: {{reason}}',
    },
    incidents: {
      failed: 'Backup Databasus terus gagal',
      partial: 'Beberapa tujuan backup Databasus tidak memiliki salinan terbaru',
      overdue: 'Backup Databasus terlambat',
      stopped: 'Backup Databasus dihentikan karena tidak ada penyimpanan yang menerimanya',
      since: 'Sejak {{time}}',
      mailFailed: 'Email tentang masalah ini tidak dapat dikirim: {{error}}',
    },
    setup: {
      description: 'Pilih penyimpanan untuk mulai mem-backup Databasus.',
      start: 'Atur backup',
    },
    smtp: {
      missingTitle: 'Server email belum dikonfigurasi',
      missingDescription:
        'Email tentang backup Databasus yang gagal atau terlambat membutuhkan server email sistem.',
      configure: 'Konfigurasikan SMTP',
      addressMissing:
        'Akun ini tidak memiliki alamat email yang bisa menerima peringatan. Tambahkan alamat email di profil.',
    },
    destinations: {
      everyStorage: 'Backup ke semua penyimpanan',
      everyStorageDescription:
        'Termasuk penyimpanan yang nanti ditambahkan anggota workspace. Ini aman: backup dienkripsi dengan kunci master.',
      excludedPicker: 'Kecuali penyimpanan ini',
      excludedPickerPlaceholder: 'Pilih penyimpanan yang dikecualikan',
      picker: 'Penyimpanan tujuan',
      pickerPlaceholder: 'Pilih penyimpanan',
      choice: '{{storage}} ({{workspace}}, {{provider}})',
      none: 'Tidak ada penyimpanan yang menerima backup Databasus, jadi Databasus tidak di-backup.',
      unknownStorage: 'Penyimpanan tidak dikenal',
      storageInWorkspace: '<storage/> <details>(ruang kerja: <workspace/>)</details>',
      lastSuccess: 'Salinan terakhir yang berhasil: {{time}}',
      remove: 'Hapus {{storage}}',
      create: 'Buat penyimpanan',
      localWarning:
        'Penyimpanan lokal berada di server yang sama, jadi tidak melindungi jika server ini hilang.',
    },
    createDestination: {
      title: 'Buat penyimpanan tujuan',
      workspace: 'Ruang kerja untuk penyimpanan baru',
      newWorkspace: 'Buat ruang kerja baru',
      createWorkspace: 'Buat ruang kerja',
      continue: 'Lanjut',
      storageStep: 'Penyimpanan dibuat di ruang kerja {{workspace}} dan dipilih sebagai tujuan.',
    },
    settings: {
      title: 'Pengaturan',
      storages: 'Penyimpanan',
      schedule: 'Jadwal backup',
      retentionDays: 'Simpan salinan, hari',
      save: 'Simpan',
      saved: 'Pengaturan backup Databasus disimpan',
      firstBackupRequested: 'Pengaturan disimpan. Backup Databasus pertama sudah dimulai.',
      stopped:
        'Pengaturan disimpan. Backup Databasus dihentikan karena tidak ada penyimpanan yang menerimanya.',
    },
    history: {
      copies: 'Salinan di penyimpanan',
      copyWithError: '{{storage}} ({{workspace}}): {{status}} - {{error}}',
      copyUnavailable:
        '{{storage}} ({{workspace}}): penyimpanan sudah dihapus, jadi salinan tidak tersedia',
      title: 'Backup terbaru',
      start: 'Backup sekarang',
      started: 'Backup Databasus dimulai',
      startNeedsDestination: 'Pilih dan simpan tujuan sebelum memulai backup.',
      empty: 'Belum ada backup Databasus.',
      copy: '{{storage}} ({{workspace}}): {{status}}',
      showAll: 'Tampilkan semua',
      downloadBackup: 'Unduh backup {{time}}',
      showMore: 'Tampilkan lebih banyak',
    },
    backupStatuses: {
      inProgress: 'Sedang berjalan',
      completed: 'Berhasil',
      partial: 'Berhasil sebagian',
      failed: 'Gagal',
      interrupted: 'Terhenti',
    },
    copyStatuses: {
      pending: 'menunggu',
      uploading: 'mengunggah',
      retrying: 'mencoba lagi',
      stored: 'tersimpan',
      failed: 'gagal',
      interrupted: 'terhenti',
      deleted: 'dihapus',
    },
  },
  setupChoice: {
    title: 'Bagaimana ingin memulai?',
    continueSetup: 'Lanjutkan penyiapan Databasus',
    recover: 'Pulihkan Databasus dari backup',
    later: 'Anda juga dapat memulihkan backup nanti di pengaturan Databasus.',
    fileHint: 'Pilih file .dbbackup dari penyimpanan backup.',
    combine: 'Cara menggabungkan bagian backup',
    saveKey:
      'Kunci master saat ini juga akan diganti. Simpan dahulu jika perlu membuka backup dari instalasi ini.',
  },
  instanceRecovery: {
    open: 'Pulihkan dari backup',
    form: {
      title: 'Pulihkan dari file backup Databasus',
      description: 'Mengganti instalasi ini dengan status yang tersimpan di backup Databasus.',
      archive: 'File backup Databasus',
      archivePlaceholder: 'Pilih atau seret file',
      archiveHint: 'Unduh dari backup terbaru atau ambil dari penyimpanan.',
      archiveClear: 'Hapus file',
      archiveMissing: 'Pilih file backup Databasus.',
      masterKey: 'Kunci master instalasi sumber',
      masterKeyDescription:
        'Tempel kunci persis seperti saat disimpan. Kunci instalasi ini hanya membuka backup miliknya sendiri.',
      masterKeyMissing: 'Masukkan kunci master.',
      upload: 'Unggah dan periksa',
      uploading: 'Mengunggah file...',
      preparing: 'Memeriksa dan menyiapkan backup Databasus...',
      ready:
        'Hentikan server Databasus lama sebelum melanjutkan. Jika tidak, kedua server akan menjalankan backup yang sama.',
      snapshot: 'Snapshot {{time}}, dibuat oleh Databasus {{version}}.',
      releaseMismatch:
        'File ini dibuat oleh Databasus {{sourceRelease}}, sedangkan instalasi ini menjalankan {{runningRelease}}. Pulihkan dengan Databasus {{sourceRelease}}.',
      correctAndRetry:
        'Instalasi ini tidak diubah. Pilih file lain atau perbaiki kunci, lalu coba lagi.',
      applying:
        'Databasus sedang memulihkan backup dan mungkin tidak tersedia sebentar. Halaman ini tidak berarti pemulihan sudah selesai.',
      signInWithRestored:
        'Saat halaman masuk muncul, masuk dengan akun dan kata sandi dari backup Databasus.',
    },
    apply: {
      title: 'Ganti instalasi ini',
      description:
        'Akun, pengaturan, dan riwayat backup saat ini diganti dengan isi snapshot. Token API pribadi dalam snapshot akan berfungsi kembali, termasuk yang dihapus setelah snapshot dibuat. Sesi saat ini berakhir, lalu masuk kembali dengan akun dari backup Databasus.',
      confirmReplacement: 'Saya paham bahwa kondisi instalasi ini saat ini akan diganti',
      submit: 'Ganti instalasi ini',
    },
    discardedCleanup:
      'Penulisan dan penghapusan file yang belum selesai dari instance lama dibuang, bukan diulang: {{count}}. File-file tersebut mungkin perlu dibersihkan secara manual.',
    restoredSignIn:
      'Databasus dipulihkan dari backup. Masuk dengan akun dan kata sandi dari backup tersebut.',
    failures: {
      archiveInvalid: 'File ini bukan backup Databasus yang valid, atau kunci master tidak cocok.',
      archiveIncomplete: 'File backup Databasus tidak lengkap.',
      masterKeyInvalid: 'Kunci master tidak dapat mendekripsi file backup Databasus ini.',
      releaseMismatch: 'Backup Databasus dibuat oleh rilis Databasus yang lain.',
      schemaIncompatible:
        'Gunakan versi build Databasus yang membuat backup ini atau pilih backup lain.',
      insufficientDiskSpace: 'Kosongkan ruang di server Databasus lalu coba lagi.',
      importFailed:
        'Databasus tidak dapat mengimpor backup ini. Unggah kembali atau pilih backup lain.',
      expired: 'Pemulihan telah kedaluwarsa. Unggah kembali backup.',
      quiescenceFailed:
        'Databasus tidak dapat menghentikan semua tugas. Instalasi tetap utuh. Tunggu hingga tugas selesai lalu unggah kembali backup.',
      interrupted: 'Pemulihan terhenti. Unggah kembali backup.',
    },
  },
  authenticatorApp: {
    setup: {
      qrCodeAlt: 'Kode QR untuk dipindai dengan aplikasi autentikator',
      scan: 'Pindai kode QR dengan aplikasi autentikator, misalnya Google Authenticator, Microsoft Authenticator, atau 1Password. Jika halaman ini dimuat ulang, pindai kode yang terbaru.',
      secret: 'Atau masukkan kunci ini secara manual di aplikasi',
      copySecret: 'Salin kunci',
      secretCopied: 'Kunci disalin',
      copyFailed: 'Browser tidak mengizinkan penyalinan. Ketik kunci secara manual.',
    },
    code: {
      appCode: 'Kode dari aplikasi',
      recoveryCode: 'Kode pemulihan',
      useRecoveryCode: 'Gunakan kode pemulihan',
      useAppCode: 'Gunakan kode dari aplikasi',
      invalidAppCode: 'Kode harus terdiri dari 6 digit',
    },
    recoveryCodes: {
      title: 'Simpan kode pemulihan Anda',
      description:
        'Setiap kode bisa menggantikan kode aplikasi satu kali, misalnya jika ponsel Anda hilang. Kode hanya ditampilkan sekarang, jadi simpan di tempat yang aman, seperti pengelola kata sandi.',
      copy: 'Salin kode',
      copied: 'Kode disalin',
      copyFailed: 'Browser tidak mengizinkan penyalinan. Unduh kodenya sebagai gantinya.',
      download: 'Unduh',
      saved: 'Saya sudah menyimpan kode pemulihan',
    },
  },
  masterKey: {
    title: 'Kunci master',
    open: 'Unduh kunci master',
    description:
      'Databasus mengenkripsi backup dengan kunci ini. Jika server ini hilang, Anda memerlukan kunci ini untuk mendekripsi backup (termasuk backup Databasus sendiri)',
    loading: 'Mengambil kunci…',
    copy: 'Salin',
    copied: 'Tersalin',
    copyFailed: 'Browser tidak mengizinkan penyalinan. Unduh kuncinya saja.',
    download: 'Unduh',
    downloaded: 'Terunduh',
    codeRequired:
      'Instalasi ini mewajibkan autentikasi dua faktor saat masuk, jadi konfirmasi akses ke kunci dengan kode yang dikirim ke email Anda.',
    codeFailed: 'Jika kode tetap tidak masuk, salin kunci dari server secara manual.',
    appCodeRequired:
      'Instalasi ini mewajibkan autentikasi dua faktor saat masuk, jadi konfirmasi akses dengan kode dari aplikasi autentikator atau kode pemulihan yang belum dipakai.',
    proof: {
      sendCode: 'Kirim kode konfirmasi ke email saya',
      resendCode: 'Kirim kode baru',
      code: 'Kode konfirmasi',
      confirm: 'Lanjutkan',
      wrongCode: 'Kode salah atau sudah kedaluwarsa. Kirim kode baru.',
    },
    host: {
      toggle: 'Salin kunci langsung dari server',
      location:
        'Anda juga bisa menyalin file kunci langsung dari server: yaitu <code>databasus-data/secret.key</code> di folder tempat Anda memasang Databasus.',
    },
    onboarding: {
      title: 'Simpan kunci master',
      close: 'Sudah saya simpan di tempat aman',
      closeIn: 'Sudah saya simpan di tempat aman ({{seconds}})',
      stepOf: 'Langkah {{step}} dari {{total}}',
      next: 'Berikutnya',
      nextIn: 'Berikutnya ({{seconds}})',
      open: 'Buka Databasus',
      openIn: 'Buka Databasus ({{seconds}})',
      stagesLabel: 'Alur pemulihan',
      language: {
        title: 'Pilih bahasa antarmuka',
        label: 'Bahasa antarmuka',
      },
      legend: {
        databaseBackups: 'Backup database',
        databasusBackups: 'Backup Databasus',
      },
      scene: {
        storages: 'S3 / FTP / penyimpanan lain',
        server: 'Server',
        newServer: 'Server baru',
        masterKey: 'Kunci master Anda',
        serverLost: 'Hilang',
        serverRestored: 'Dipulihkan',
        databaseRunning: 'Berjalan',
        databaseRestored: 'Dipulihkan',
        cloudLost: 'Tidak tersedia',
        cloud: 'Cloud #{{number}}',
        regions: { america: 'Amerika', europe: 'Eropa' },
        providerExample: 'misalnya {{provider}}',
      },
      serverLoss: {
        title: 'Databasus mem-backup dirinya sendiri, jadi Anda bisa memulihkannya di server lain',
        stages: {
          backups: 'Databasus mem-backup database dan dirinya sendiri ke penyimpanan',
          serverLost: 'Server Databasus mati, database tetap berjalan',
          newServer: 'Anda menjalankan server baru',
          restore: 'Databasus memulihkan dirinya dari backup-nya dengan kunci master Anda',
          backupsContinue: 'Backup database berlanjut',
        },
      },
      cloudLoss: {
        title:
          'Anda bisa mem-backup ke 2 penyimpanan atau lebih sekaligus, agar tidak bergantung pada satu cloud atau region saja',
        stages: {
          backups: 'Databasus mem-backup ke kedua cloud',
          cloudLost: 'Cloud #{{number}} mati bersama servernya',
          newServer: 'Anda menjalankan server baru di cloud #{{number}}',
          databasusRestore: 'Databasus memulihkan dirinya dari backup-nya dengan kunci master Anda',
          databaseRestore: 'Databasus memulihkan database',
        },
      },
    },
  },
  instanceBackupNotices: {
    label: 'Pemberitahuan backup Databasus',
    resuming:
      'Databasus melanjutkan backup-nya. Databasus belum punya perlindungan sampai salinan baru selesai.',
    setup: 'Databasus belum mem-backup dirinya sendiri',
    setupDescription:
      'Pilih penyimpanan untuk backup Databasus agar Anda bisa memulihkannya jika server ini hilang',
    configure: 'Konfigurasikan',
    open: 'Buka backup Databasus',
    stale: 'Status tidak dapat diperbarui.',
  },
  storages: {
    refreshingSettings: 'Memuat ulang pengaturan penyimpanan…',
    multipart: {
      details: 'Detail teknis',
      initiate:
        'Unggahan kedua gagal dimulai. Minta administrator memeriksa apakah bucket mengizinkan unggahan multibagian.',
      part: 'Sebagian file kedua gagal diunggah. Periksa koneksi dan izin unggahan multibagian.',
      complete:
        'Unggahan kedua gagal diselesaikan. Minta administrator memeriksa apakah bucket mengizinkan unggahan multibagian.',
      read: 'File uji kedua gagal diverifikasi. Minta administrator memeriksa izin baca dan apakah file berubah.',
    },
    lock: {
      label: 'Kunci backup',
      days: 'hari',
      hint: 'Isi jumlah hari hanya jika bucket tidak memiliki masa perlindungan bawaan. Kosongkan untuk mengikuti aturan bucket tanpa memeriksa durasi minimum.',
      invalid: 'Masukkan jumlah hari berupa bilangan bulat positif.',
      tooLong: 'Durasi terlalu lama. Kurangi jumlah hari.',
      warning:
        'Bahkan administrator tidak dapat menghapus file lebih awal. Mengosongkan kolom atau membatalkan perubahan tidak mencabut perlindungan yang ada.',
      minimum: 'Perlindungan minimum dari penghapusan dalam hari: {{days}}',
      rules: 'Perlindungan mengikuti aturan bucket',
      failed:
        'Tidak dapat memverifikasi durasi perlindungan (hari: {{days}}). Minta administrator memeriksa durasi bawaan dan izin.',
      clearing:
        'Mengosongkan kolom menghentikan pemeriksaan. Pastikan dahulu aturan bucket memberi perlindungan yang cukup.',
      requirements: 'Persyaratan S3',
    },
    usageUnavailable: 'Penggunaan ruang cadangan tidak dapat diperbarui.',
    cleanup: {
      title: 'Pembersihan masih berlangsung',
      warning:
        'File backup yang tidak lagi diperlukan sedang dihapus, biasanya karena database dihapus atau beralih ke penyimpanan lain. Pembersihan biasanya cepat selesai. Jika penyimpanan ini dihapus sekarang, pembersihan otomatis akan berhenti dan file backup yang tersisa harus dihapus secara manual.',
      wait: 'Tunggu',
      deleteAnyway: 'Tetap hapus',
    },
    types: {
      local: 'Penyimpanan lokal',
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
    azureBlobAuthMethods: { accountKey: 'Kunci akun', connectionString: 'Connection string' },
    sftpAuthMethods: {
      both: 'Kata sandi dan private key',
      password: 'Kata sandi',
      privateKey: 'Private key',
    },
    list: {
      searchPlaceholder: 'Cari penyimpanan',
      noSearchResults: 'Tidak ada penyimpanan yang cocok dengan "{{query}}"',
      addStorage: 'Tambah penyimpanan',
      description: 'Penyimpanan adalah tempat menyimpan backup (disk lokal, S3, dll.)',
      backToList: '← Kembali ke penyimpanan',
    },
    card: {
      type: {
        local: 'Jenis: penyimpanan lokal',
        s3: 'Jenis: S3',
        nas: 'Jenis: NAS',
        azureBlob: 'Jenis: Azure Blob Storage',
        ftp: 'Jenis: FTP',
        sftp: 'Jenis: SFTP',
      },
    },
    config: {
      namePlaceholder: 'Masukkan nama...',
      settingsTitle: 'Pengaturan penyimpanan',
      removeConfirmation:
        'Yakin ingin menghapus penyimpanan ini? Tindakan ini tidak bisa dibatalkan.',
      removeBlockedByBackups:
        'Sebuah database di-backup ke penyimpanan ini atau masih menyimpan backup di dalamnya. Hapus dulu penyimpanan ini dari pengaturan backup database tersebut.',
      openDatabasusBackups: 'Buka backup Databasus',
    },
    actions: { testConnection: 'Uji koneksi' },
    connectionTestFailed: 'Pengujian penyimpanan gagal: {{error}}',
    connectionTestSucceeded: {
      title: 'Uji koneksi berhasil!',
      description: 'Koneksi penyimpanan berhasil diuji',
    },
    transfer: {
      title: 'Pindahkan penyimpanan ke ruang kerja lain',
      blockedByDatabases:
        'Penyimpanan ini dipakai beberapa database. Pindahkan atau hapus database terkait terlebih dahulu.',
      description: 'Pilih ruang kerja tujuan untuk penyimpanan ini.',
      targetWorkspace: 'Ruang kerja tujuan',
      selectWorkspace: 'Pilih ruang kerja',
      submit: 'Pindahkan',
    },
    fields: {
      path: 'Path',
      share: 'Share',
      domain: 'Domain',
      useSsl: 'Gunakan SSL',
      useSslTls: 'Gunakan SSL/TLS',
      skipTls: 'Lewati TLS',
      skipTlsVerify: 'Lewati verifikasi TLS',
      skipHostKey: 'Lewati host key',
      authMethod: 'Metode autentikasi',
      privateKey: 'Private key',
      credentials: 'Kredensial',
      s3Bucket: 'Bucket S3',
      region: 'Region',
      accessKey: 'Access key',
      secretKey: 'Secret key',
      endpoint: 'Endpoint',
      folderPrefix: 'Prefix folder',
      subPath: 'Sub-path',
      prefix: 'Prefix',
      blobPrefix: 'Prefix blob',
      virtualHost: 'Virtual host',
      storageClass: 'Kelas penyimpanan',
      connection: 'Koneksi',
      connectionString: 'Connection string',
      accountName: 'Nama akun',
      accountKey: 'Kunci akun',
      containerName: 'Nama container',
      userToken: 'Token pengguna',
    },
    edit: {
      namePlaceholder: 'Penyimpanan saya',
      advancedSettings: 'Pengaturan lanjutan',
      optionalPlaceholder: '{{example}} (opsional)',
      usernamePlaceholder: 'nama pengguna',
      passwordPlaceholder: 'kata sandi',
      remotePathTooltip: 'Path direktori remote untuk menyimpan backup (opsional)',
      local: {
        sameMachineWarning:
          'Backup disimpan di mesin Databasus dan hilang jika mesin itu rusak. Kami menyarankan penyimpanan cloud seperti S3',
        subPathTooltip:
          "Folder opsional di dalam folder data untuk backup penyimpanan ini (misalnya 'nfs/team-a'). Tidak bisa diubah setelah dibuat (jika diubah, backup akan hilang).",
        folderHint: 'Backup disimpan di <folder/>',
        mountHint:
          'Agar backup berada di disk lain, mount disk itu ke folder ini. Jika tidak, backup tetap berada di disk Databasus.',
      },
      s3: {
        cloudflareR2Guide: 'Bagaimana cara menggunakan Cloudflare R2?',
        neonPaste: {
          title: 'Tempel kredensial dari {{service}}',
          hint: 'Di Neon Console, klik Connect, pilih Storage, lalu salin blok .env. Buat kredensial terlebih dahulu agar blok berisi kuncinya.',
          pasteFromClipboard: 'Tempel dari clipboard',
          orEnterManually: 'atau isi detailnya secara manual',
          clipboardEmpty: 'Clipboard kosong',
          clipboardReadFailed: 'Gagal membaca clipboard. Periksa izin browser.',
          parsed: 'Kolom diisi dari kredensial Neon',
          parsedWithoutKeys:
            'Kolom sudah diisi, tetapi blok tidak berisi kunci. Buat kredensial di Neon Console lalu tempel blok lagi.',
          notNeonCredentials: 'Teks ini bukan blok kredensial Neon Object Storage',
          guide: 'Bagaimana cara menggunakan Neon Object Storage?',
        },
        invalidHost: 'Masukkan alamat server S3.',
        invalidScheme: 'Awali alamat dengan http:// atau https://.',
        removeCredentials: 'Hapus @ beserta nama pengguna atau kata sandi di depannya.',
        removeSuffix: 'Hapus tanda ? atau # dan semua karakter setelahnya.',
        invalidPath:
          'Pisahkan bagian jalur dengan satu garis miring dan gunakan paling banyak satu di akhir. Gunakan hanya huruf A-Z dan a-z, angka, serta karakter -._~. Tiap bagian tidak boleh hanya berupa satu atau dua titik.',
        disableVirtualHosting:
          'Di “Pengaturan lanjutan”, hapus centang “Gunakan gaya virtual-hosted”.',
        invalidRegion:
          'Masukkan wilayah AWS seperti us-east-1 atau kosongkan kolom ini untuk deteksi otomatis.',
        endpointTooltip:
          'URL endpoint khusus yang kompatibel dengan S3 (opsional, kosongkan untuk AWS S3)',
        prefixTooltip:
          "Prefix opsional untuk semua object key (misalnya 'backups/' atau 'my_team/'). Mungkin tidak berfungsi pada beberapa penyimpanan yang kompatibel dengan S3. Tidak bisa diubah setelah dibuat (jika diubah, backup akan hilang).",
        useVirtualHostedStyle: 'Gunakan gaya virtual-hosted',
        virtualHostTooltip:
          'Gunakan URL bergaya virtual-hosted (bucket.s3.region.amazonaws.com), bukan path-style (s3.region.amazonaws.com/bucket). Mungkin diperlukan jika muncul error COS.',
        skipTls: 'Lewati TLS',
        skipTlsVerifyTooltip:
          'Lewati verifikasi sertifikat TLS. Aktifkan jika penyimpanan yang kompatibel dengan S3 menggunakan sertifikat self-signed. Peringatan: ini mengurangi keamanan.',
        storageClassTooltip:
          'Kelas penyimpanan S3 untuk objek yang diunggah. Biarkan default untuk Standard. Beberapa penyedia menawarkan kelas lebih murah seperti One Zone IA. Jangan gunakan Glacier/Deep Archive karena file harus langsung tersedia untuk restore.',
      },
      nas: {
        shareWithSlashWarning:
          'Share harus berupa satu nama share. Gunakan kolom Path untuk subdirektori (misalnya Share: Databasus, Path: DB1)',
        useSslTooltip: 'Aktifkan enkripsi SSL/TLS untuk koneksi aman',
        domainTooltip:
          'Nama domain Windows (opsional, kosongkan jika tidak memakai autentikasi domain)',
        pathPlaceholder: '{{example}} (opsional, tanpa garis miring di awal)',
        pathTooltip: 'Path subdirektori di dalam share (opsional)',
      },
      azureBlob: {
        connectionStringTooltip: 'Connection string Azure Storage dari Azure Portal',
        endpointTooltip: 'URL endpoint khusus (opsional, kosongkan untuk Azure standar)',
        prefixTooltip:
          "Prefix opsional untuk semua nama blob (misalnya 'backups/' atau 'my_team/')",
      },
      ftp: {
        enableFtps: 'Aktifkan FTPS',
        useSslTooltip: 'Gunakan enkripsi TLS eksplisit (FTPS) untuk transfer file yang aman',
        skipCertificateVerification: 'Lewati verifikasi sertifikat',
        skipTlsVerifyTooltip:
          'Lewati verifikasi sertifikat TLS. Aktifkan jika server FTP menggunakan sertifikat self-signed. Peringatan: ini mengurangi keamanan.',
      },
      sftp: {
        savedPassword: 'Kata sandi tersimpan. Biarkan kosong untuk mempertahankannya.',
        savedPrivateKey: 'Private key tersimpan. Biarkan kosong untuk mempertahankannya.',
        requiredPassword: 'Masukkan kata sandi untuk metode ini.',
        requiredPrivateKey: 'Masukkan private key untuk metode ini.',
        privateKeyTooltip:
          'Tempel private key SSH (format PEM). Mendukung kunci RSA, DSA, ECDSA, dan Ed25519.',
        skipHostKeyVerification: 'Lewati verifikasi host key',
        skipHostKeyTooltip:
          'Lewati verifikasi host key SSH. Aktifkan jika kamu memercayai server. Peringatan: ini mengurangi keamanan.',
      },
    },
  },
};
