<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>Alat backup PostgreSQL</h3>
  <p>Databasus adalah alat gratis, open source, dan self-hosted untuk backup PostgreSQL. Buat backup ke berbagai penyimpanan (S3, Azure Blob Storage, FTP, dan lain-lain) dan dapatkan notifikasi progresnya (Slack, Discord, Telegram, dan lain-lain). Fokusnya Point-in-Time Recovery dengan RPO/RTO rendah</p>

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
    <a href="README.fr.md">Français</a> •
    <b>Bahasa Indonesia</b>
  </p>

  <p>
    <a href="#-fitur">Fitur</a> •
    <a href="#-instalasi">Instalasi</a> •
    <a href="#-penggunaan">Penggunaan</a> •
    <a href="#-lisensi">Lisensi</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/id/" target="_blank"><strong>🌐 Situs web Databasus</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">Untuk server</th>
      <th align="center">Untuk desktop</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#opsi-1-instalasi-dengan-agen-ai"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#opsi-2-skrip-instalasi-otomatis"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#opsi-3-docker-run-sederhana"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#opsi-4-setup-docker-compose"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#opsi-5-kubernetes-dengan-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/id/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/id/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ Fitur

### 📦 **Jenis backup**

- **Fisik**: salinan tingkat file dari seluruh cluster database lewat mekanisme backup inkremental native PostgreSQL (selengkapnya)
  - **Penuh**: salinan lengkap dan mandiri dari cluster
  - **Inkremental**: hanya menyimpan perubahan sejak backup penuh sebelumnya, jadi backup tetap kecil dan cepat
  - **WAL streaming**: menangkap aliran tulis database secara terus-menerus, sehingga Point-in-Time Recovery (PITR) bisa dilakukan. Dirancang untuk disaster recovery dan kehilangan data mendekati nol
  - **Ketersediaan tinggi (HA)**: mendukung perubahan timeline setelah pergantian primary pada cluster Patroni dan CloudNativePG (CNPG) tanpa celah: WAL dan rantai backup inkremental berlanjut di timeline baru
- **Logis**: dump native database dalam format biner khas engine-nya (terkompresi, cocok untuk restore paralel)

### 🔄 **Backup terjadwal**

- **Penjadwalan fleksibel**: per jam, harian, mingguan, bulanan, atau cron
- **Waktu presisi**: jalankan backup pada waktu tertentu (misalnya pukul 4 pagi saat trafik rendah)
- **Kompresi pintar**: hemat ruang 4-8x dengan kompresi seimbang (overhead sekitar 20%)

### 🧪 **Verifikasi restore** <a href="https://databasus.com/id/restore-verification/">(dokumentasi)</a>

Databasus melakukan restore sungguhan untuk memastikan backup bisa dipakai, bukan sekadar utuh di disk atau lolos pemeriksaan checksum.

- **Pemicu**: setelah setiap backup atau sesuai jadwal fleksibel (per jam, harian, mingguan, bulanan, atau cron)
- **Restore sungguhan**: menjalankan container database, melakukan restore, lalu membandingkan ukuran hasil restore dengan backup
- **Laporan**: mencantumkan setiap tabel beserta jumlah barisnya
- **Notifikasi opsional**: kirim laporan atau hanya alert kegagalan lewat kanal notifikasi yang sudah dikonfigurasi

### 🗑️ **Kebijakan retensi**

- **Periode waktu**: simpan backup untuk durasi tetap (misalnya 7 hari, 3 bulan, 1 tahun)
- **Jumlah**: simpan sejumlah backup terbaru (misalnya 30 terakhir)
- **GFS (Grandfather-Father-Son)**: retensi berlapis. Backup per jam, harian, mingguan, bulanan, dan tahunan disimpan terpisah untuk riwayat jangka panjang yang rinci (kebutuhan enterprise)
- **Batas ukuran**: tetapkan batas ukuran per backup dan total penyimpanan untuk mengendalikan pemakaian ruang

### 🗄️ **Berbagai tujuan penyimpanan** <a href="https://databasus.com/id/storages/">(lihat penyimpanan yang didukung)</a>

- **Penyimpanan lokal**: simpan backup di VPS/server kamu
- **Penyimpanan cloud**: S3, Azure Blob Storage, NAS, FTP, SFTP, Cloudflare R2, Neon Object Storage, dan lainnya
- **Aturan 3-2-1-1-0**: mendukung tiga salinan di dua media berbeda, satu di luar lokasi, satu tidak dapat diubah (aktifkan Object Lock di sisi penyedia) dan nol error yang dipastikan oleh verifikasi restore
- **Aman**: semua data tetap dalam kendali kamu
- **Beberapa penyimpanan sekaligus**: setiap backup disalin ke semua penyimpanan database. Kamu tidak bergantung pada satu cloud atau satu region, dan kehilangan satu penyimpanan tidak membuat kamu kehilangan backup

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **Notifikasi** <a href="https://databasus.com/id/notifiers/">(lihat kanal yang didukung)</a>

- **Banyak kanal**: Email, Telegram, Slack, Discord, Teams, Mattermost, webhook
- **Update real-time**: notifikasi sukses dan gagal
- **Integrasi tim**: pas untuk alur kerja DevOps

### 🔒 **Keamanan kelas enterprise** <a href="https://databasus.com/id/security/">(dokumentasi)</a>

- **Enkripsi AES-256-GCM**: perlindungan kelas enterprise untuk file backup
- **Penyimpanan zero-trust**: backup terenkripsi dan tetap tidak berguna bagi penyerang, jadi kamu bisa menyimpannya dengan aman di penyimpanan bersama seperti S3, Azure Blob Storage, dan lain-lain
- **Enkripsi untuk secret**: semua data sensitif dienkripsi dan tidak pernah terekspos, bahkan di log atau pesan error
- **Pengguna read-only**: secara default Databasus memakai pengguna read-only untuk backup dan tidak pernah menyimpan apa pun yang bisa mengubah data kamu
- **Autentikasi dua faktor**: login bisa mewajibkan kode yang dikirim lewat email atau kode dari aplikasi autentikator (TOTP)

### 👥 **Cocok untuk tim** <a href="https://databasus.com/id/access-management/">(dokumentasi)</a>

- **Ruang kerja**: kelompokkan database, kanal notifikasi, dan penyimpanan untuk proyek atau tim berbeda
- **Manajemen akses**: atur siapa yang bisa melihat atau mengelola database tertentu dengan izin berbasis peran
- **Audit log**: lacak semua aktivitas sistem dan perubahan yang dibuat pengguna
- **Peran pengguna**: tetapkan peran viewer, member, admin, atau owner di dalam ruang kerja
- **Log OpenTelemetry**: ekspor log aplikasi dan audit ke sistem eksternal (secara default log juga ditulis ke file lokal)

### 🎨 **Ramah pengguna**

- **UI yang disempurnakan desainer**: antarmuka bersih dan intuitif, dibuat dengan perhatian pada detail
- **Tema gelap dan terang**: pilih tampilan yang cocok dengan alur kerja kamu
- **Adaptif di mobile**: cek backup dari mana saja dan perangkat apa pun
- **Versi server**: jalankan Databasus di VPS agar backup terjadwal tetap berjalan meski komputer dimatikan
- **Versi desktop**: jadwalkan dan kelola backup langsung dari komputer tanpa server terpisah
- **Dukungan bawaan untuk AI**: agen AI bisa memulai backup dan memeriksa statusnya melalui server MCP bawaan atau REST API

### 💾 **Database yang didukung**

- **PostgreSQL**: 12 hingga 16 (logis), 17 hingga 19 (logis dan fisik)
- **MySQL**: 5.7, 8.0, 8.4, 9 dan 26
- **MariaDB**: 5.5, 10, 11, 12 dan 13
- **MongoDB**: 4.2+, 5, 6, 7, 8 dan 9
- **SQLite**: 3
- **PostgreSQL terkelola**: [Neon](https://databasus.com/id/faq/neon/) dan [Supabase](https://databasus.com/id/faq/supabase/)
- **File dan folder**: kalau ada hal lain di samping database yang juga perlu di-backup, seperti kode atau konfigurasi

### 🐳 **Self-hosted dan aman**

- **Berbasis Docker**: deployment dan pengelolaan mudah
- **Mengutamakan privasi**: semua data tetap di infrastruktur kamu
- **Open source**: lisensi Apache 2.0, setiap baris kode bisa diperiksa
- **SSH bawaan**: hubungkan ke Databasus lewat tunnel SSH

### 📦 Instalasi <a href="https://databasus.com/id/installation/">(dokumentasi)</a>

Ada lima cara memasang Databasus di server:

- Agen AI
- Skrip otomatis (direkomendasikan)
- Docker run sederhana
- Setup Docker Compose
- Kubernetes dengan Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Instalasi

### Opsi 1: Instalasi dengan agen AI

Kirimkan prompt ini ke agen AI. Agen akan meminta akses SSH ke server kamu.

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### Opsi 2: Skrip instalasi otomatis

Skrip instalasi akan:

- ✅ Memasang Docker dengan Docker Compose (jika belum terpasang)
- ✅ Menyiapkan Databasus
- ✅ Mengatur startup otomatis saat sistem reboot

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### Opsi 3: Docker run sederhana

Cara termudah menjalankan Databasus:

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_Image yang sama ada di registry GitHub, gunakan `ghcr.io/databasus/databasus:latest` kalau Docker Hub membatasi laju pull kamu._

Satu perintah ini akan:

- ✅ Menjalankan Databasus
- ✅ Menyimpan semua data di direktori `./databasus-data`
- ✅ Restart otomatis saat sistem reboot

### Opsi 4: Setup Docker Compose

Buat file `docker-compose.yml` dengan konfigurasi berikut:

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

Lalu jalankan:

```bash
docker compose up -d
```

### Opsi 5: Kubernetes dengan Helm

Untuk deployment Kubernetes, pasang langsung dari registry OCI.

_Tambahkan `--set image.repository=ghcr.io/databasus/databasus` ke salah satu perintah di bawah untuk mengambil image dari GHCR, bukan Docker Hub._

**Dengan ClusterIP + port-forward (pengembangan/pengujian):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**Dengan LoadBalancer (lingkungan cloud):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**Dengan Ingress (akses berbasis domain):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

Untuk opsi lain (NodePort, TLS, HTTPRoute untuk Gateway API), lihat [README chart Helm](../../deploy/helm/README.md).

---

## 🚀 Penggunaan

1. **Buat akun pertama**: buka `http://localhost:4005` dan daftar. Akun pertama yang dibuat di sebuah instance akan mengelolanya
2. **Tambahkan database pertama untuk backup**: klik "New Database" dan ikuti wizard setup
3. **Atur jadwal**: pilih interval per jam, harian, mingguan, bulanan, atau cron
4. **Isi koneksi database**: masukkan kredensial dan detail koneksi database kamu
5. **Pilih penyimpanan**: tentukan tempat menyimpan backup (lokal, S3, Azure Blob Storage, dan lain-lain)
6. **Atur kebijakan retensi**: pilih periode waktu, jumlah, atau GFS untuk mengatur berapa lama backup disimpan
7. **Tambahkan notifikasi** (opsional): atur notifikasi email, Telegram, Slack, Mattermost, atau webhook
8. **Simpan dan mulai**: Databasus akan memvalidasi pengaturan dan memulai jadwal backup

### 🔑 Reset password <a href="https://databasus.com/id/password/">(dokumentasi)</a>

Kalau perlu reset password, gunakan perintah reset password bawaan:

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

Ganti `owner@example.com` dengan alamat email akun yang password-nya ingin kamu reset.

Jika kamu tidak ingat alamat mana yang mengelola instance, tampilkan daftar akun administrator:

```bash
docker exec -it databasus ./main --list-admins
```

Output-nya mencantumkan setiap akun administrator beserta alamat email, nama tampilan, tanggal pembuatan, dan status aktifnya, lalu menandai akun yang dikenali instance sebagai administrator. Tidak ada informasi terkait password yang ditampilkan.

Untuk membuat akun tanpa mendaftar lewat browser, misalnya dari skrip deployment, buat dari konsol:

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` berisi `admin` atau `member`, password minimal 8 karakter, dan `--name` opsional untuk mengatur nama tampilan. Di instance yang belum punya akun, akun pertama harus memakai `--role=admin` dan akan mengelola instance. Untuk mengganti kata sandi, gunakan `--new-password`.

### 💾 Backup Databasus itu sendiri

Databasus dirancang agar tetap bisa dipulihkan meski server-nya sendiri hilang atau rusak. Databasus bisa membackup dirinya sendiri dan membantu kamu menyimpan kunci dengan aman:

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**Databasus mem-backup dirinya sendiri secara default.** Instalasi baru sudah terlindungi sejak awal, jadi kamu tidak perlu memikirkan cara mem-backup Databasus secara terpisah.

- **Disimpan di mana:** salinan database internal disimpan ke penyimpanan yang sama dengan backup database kamu.
- **Kenapa aman:** salinan ini dienkripsi dengan kunci utama, jadi aman disimpan bersama backup lainnya.
- **Memilih penyimpanan:** untuk tidak memakai beberapa penyimpanan, kecualikan penyimpanan itu di **Databasus settings → Databasus backups**. Untuk memilih penyimpanan sendiri, matikan **Back up to every storage** di sana.

**Simpan kunci utama secara terpisah.** Databasus meminta kamu mengunduhnya pada kunjungan pertama, dan kunci ini juga tersimpan di `./databasus-data/secret.key`. Tanpa kunci ini, backup Databasus maupun backup database tidak bisa didekripsi. Simpan kunci ini seperti kode pemulihan autentikasi dua faktor: di tempat yang aman dan tidak di server Databasus.

Utamakan penyimpanan remote daripada disk lokal di server yang sama.

Lihat [cara membuat backup dan memulihkan Databasus](https://databasus.com/id/faq/#backup-databasus).

---

## 🛡️ Rekayasa keamanan dan keandalan

Lihat [proses keamanan dan keandalan selengkapnya](https://databasus.com/id/security/#security-and-reliability-engineering).

Sebelum setiap rilis, Databasus menjalankan pemeriksaan otomatis untuk mengurangi risiko kerentanan, kebocoran data, dan backup yang tidak bisa di-restore:

- **Pemindaian keamanan** mencari kerentanan yang diketahui pada kode, dependency, dan image container, serta secret yang bocor.
- **Pengujian restore** menjalankan siklus backup dan restore lengkap pada container database sungguhan untuk setiap engine dan versi mayor yang didukung.
- **Syarat rilis** mewajibkan pengujian, build, dan pemeriksaan keamanan lolos. Temuan CodeQL kritis yang masih terbuka pada analisis rilis memblokir publikasi.

Selain pemeriksaan ini, Databasus diaudit secara berkala oleh pentester dan alat keamanan berbasis AI. Laporkan kerentanan secara privat melalui [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme); laporan keamanan ditangani lebih dahulu.

Kerentanan yang sudah diperbaiki dipublikasikan sebagai advisory, beserta CVE bila sudah ditetapkan, di [halaman Security repositori](https://github.com/databasus/databasus/security). Advisory yang dipublikasikan menunjukkan produk yang andal, dikelola secara aktif, dan sudah teruji dalam pemakaian nyata. Setiap advisory di halaman itu adalah celah yang ditemukan dan ditutup sebelum penyerang menemukannya. Alat yang tidak pernah diaudit memang tidak punya apa pun untuk dipublikasikan, tetapi bukan berarti tidak ada yang perlu diperbaiki: hanya saja belum ada yang mencari.

### Persyaratan S3 Object Lock

Isi jumlah hari hanya jika Object Lock aktif tanpa durasi bawaan. Databasus memverifikasi perlindungan COMPLIANCE yang tidak bisa dibatalkan untuk setiap versi sejak unggahan dimulai. Jika kosong, aturan bucket berlaku dan perlindungan diperiksa saat penghapusan. Jeda unggahan dan pengujian lalu tunggu hingga selesai sebelum mengubah aturan. Durasi eksplisit dapat menimpa aturan baru antara pemeriksaan dan penulisan.

Izinkan Databasus membaca konfigurasi Object Lock, masa retensi, dan status Legal Hold, menetapkan masa retensi, serta melihat daftar versi, membaca, dan menghapus versi. Jika tidak ada masa retensi minimum saat pengunggahan, Databasus dapat menghapus entri katalog meskipun S3 menolak atau tidak mendukung pemeriksaan kebijakan tersebut. Jika ada penguncian yang tidak terdeteksi, sebagian file bisa tertinggal di bucket dan backup tidak bisa dipulihkan lagi.

Jika kamu menetapkan jumlah hari minimum dan Databasus tidak dapat memastikan apakah S3 menyimpan objek, penulisan gagal dan pembersihan tetap tertunda. Jika kolom kosong dan respons hilang, Databasus dapat mencoba lagi dan berhasil menyelesaikan unggahan. Jika respons hilang, file terkunci atau file pengganti bisa ikut terhapus, hapus file uji setelah masa perlindungan berakhir.

Sebelum memperbarui, cocokkan file dan antrean penghapusan dengan tujuan saat ini. Tujuan lama tidak dapat dipulihkan dan versi di bucket yang salah bisa terhapus permanen. Migrasi mencatat tujuan saat ini untuk file yang ada dan penghapusan tertunda tanpa riwayat alamat.

---

## 📝 Lisensi

Proyek ini menggunakan lisensi Apache 2.0 License. Lihat file [LICENSE](../../LICENSE) untuk detailnya

## 💬 Komunitas

Bergabunglah dengan komunitas besar developer, DBA, dan engineer DevOps kami. Mari berdiskusi bersama kami di Telegram [@databasus_community](https://t.me/databasus_community) dan [Discord](https://databasus.com/discord).

- [Databasus di Wiki resmi PostgreSQL](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [Databasus di CNCF Landscape](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
