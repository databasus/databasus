<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>Инструмент для резервного копирования PostgreSQL</h3>
  <p>Databasus — бесплатный open source self-hosted инструмент для резервного копирования PostgreSQL. Делайте бекапы в разные хранилища (S3, Azure Blob Storage, FTP и другие) и получайте уведомления о ходе процесса (Slack, Discord, Telegram и другие). С фокусом на Point-in-Time Recovery с низкими RPO/RTO</p>
  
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
    <b>Русский</b> •
    <a href="README.es.md">Español</a> •
    <a href="README.pt.md">Português</a> •
    <a href="README.zh.md">中文</a> •
    <a href="README.fr.md">Français</a> •
    <a href="README.id.md">Bahasa Indonesia</a>
  </p>

  <p>
    <a href="#-возможности">Возможности</a> •
    <a href="#-установка">Установка</a> •
    <a href="#-использование">Использование</a> •
    <a href="#-лицензия">Лицензия</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/ru/" target="_blank"><strong>🌐 Сайт Databasus</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">Для серверов</th>
      <th align="center">Для компьютеров</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#вариант-1-установка-через-ии-агента"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#вариант-2-скрипт-установки"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#вариант-3-обычный-docker-run"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#вариант-4-docker-compose"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#вариант-5-kubernetes-через-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/ru/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/ru/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ Возможности

### 📦 **Типы бекапов**

- **Физические**: копия всего кластера базы данных на уровне файлов, построенная на нативном механизме инкрементальных бекапов PostgreSQL (подробнее)
  - **Полные**: самодостаточная копия кластера целиком
  - **Инкрементальные**: хранят только изменения с прошлого полного бекапа, поэтому остаются маленькими и быстрыми
  - **Стриминг WAL**: непрерывно захватывает поток записи базы и дает Point-in-time recovery (PITR). Сделан для аварийного восстановления с почти нулевой потерей данных
  - **Высокая доступность (HA)**: поддерживает смену timeline после переключения primary в кластерах Patroni и CloudNativePG (CNPG) без разрывов: WAL и цепочка инкрементальных бекапов продолжаются на новом timeline
- **Логические**: нативный дамп базы в бинарном формате конкретного движка (со сжатием, пригоден для параллельного восстановления)

### 🔄 **Бекапы по расписанию**

- **Гибкое расписание**: каждый час, день, неделю, месяц или по cron
- **Точное время**: запускайте бекапы в нужный момент (например, в 4 утра, когда трафика мало)
- **Умное сжатие**: файл выходит в 4-8 раз меньше при сбалансированном сжатии (накладные расходы около 20%)

### 🧪 **Проверка восстановления** <a href="https://databasus.com/ru/restore-verification/">(документация)</a>

Databasus по-настоящему восстанавливает бекап, чтобы убедиться, что им можно пользоваться, а не просто сверяет контрольную сумму или наличие файла на диске.

- **Запуск**: после каждого бекапа или по гибкому расписанию (каждый час, день, неделю, месяц или по cron)
- **Настоящее восстановление**: поднимает контейнер с базой, восстанавливает бекап и сверяет размер восстановленной базы с исходным
- **Отчет**: перечисляет все таблицы с числом строк в каждой
- **Уведомления (необязательно)**: отправляйте отчет или только сообщения о сбоях через любой настроенный канал

### 🗑️ **Политики хранения**

- **По сроку**: держите бекапы фиксированное время (например, 7 дней, 3 месяца, год)
- **По количеству**: держите фиксированное число последних бекапов (например, последние 30)
- **GFS (дед-отец-сын)**: многоуровневое хранение — часовые, дневные, недельные, месячные и годовые бекапы хранятся независимо друг от друга, чтобы получить подробную историю за долгий срок (требование крупных компаний)
- **Ограничения по объему**: задайте лимит на размер одного бекапа и на суммарный объем хранилища

### 🗄️ **Разные хранилища** <a href="https://databasus.com/ru/storages/">(смотреть все)</a>

- **Локальное хранилище**: держите бекапы на своем VPS или сервере
- **Облачные хранилища**: S3, Azure Blob Storage, NAS, FTP, SFTP, Cloudflare R2, Neon Object Storage и другие
- **Правило 3-2-1-1-0**: поддерживает три копии на двух разных носителях, одну вне площадки, одну неизменяемую (включите Object Lock на стороне провайдера) и ноль ошибок, что подтверждает проверка восстановления
- **Безопасно**: все данные остаются под вашим контролем
- **Несколько хранилищ сразу**: каждый бекап копируется во все хранилища базы. Вы не зависите от одного облака или региона, а потеря одного хранилища не оставит вас без бекапов

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **Уведомления** <a href="https://databasus.com/ru/notifiers/">(смотреть все)</a>

- **Много каналов**: почта, Telegram, Slack, Discord, Teams, Mattermost, вебхуки
- **Мгновенно**: уведомления об успехе и о сбое
- **Для команды**: удобно встраивается в DevOps-процессы

### 🔒 **Безопасность корпоративного уровня** <a href="https://databasus.com/ru/security/">(документация)</a>

- **Шифрование AES-256-GCM**: защита файлов бекапов на корпоративном уровне
- **Хранилище с нулевым доверием**: бекапы зашифрованы и бесполезны для злоумышленника, поэтому их можно спокойно держать в общих хранилищах вроде S3, Azure Blob Storage и других
- **Шифрование секретов**: любые чувствительные данные шифруются и никогда не раскрываются, даже в логах и сообщениях об ошибках
- **Доступ только на чтение**: по умолчанию Databasus работает под read-only пользователем и не хранит ничего, что позволило бы изменить ваши данные
- **Двухфакторная аутентификация**: для входа можно требовать код из письма или код из приложения-аутентификатора (TOTP)

### 👥 **Подходит командам** <a href="https://databasus.com/ru/access-management/">(документация)</a>

- **Рабочие пространства**: группируйте базы, каналы уведомлений и хранилища по проектам или командам
- **Управление доступом**: решайте на уровне ролей, кто может смотреть и настраивать конкретные базы
- **Журнал аудита**: отслеживайте все действия в системе и изменения, которые сделали пользователи
- **Роли пользователей**: назначайте роль наблюдателя, участника, администратора или владельца внутри рабочего пространства
- **Логи через OpenTelemetry**: выгружайте логи приложения и журнал аудита во внешнюю систему (по умолчанию они еще и пишутся в локальный файл)

### 🎨 **Удобный интерфейс**

- **Интерфейс от дизайнера**: чистый и понятный, с вниманием к деталям
- **Темная и светлая темы**: выбирайте, что вам приятнее
- **Адаптив для мобильных**: проверяйте бекапы откуда угодно и с любого устройства
- **Серверная версия**: установите Databasus на VPS, чтобы бекапы по расписанию запускались даже при выключенном компьютере
- **Десктопная версия**: настраивайте расписание и управляйте бекапами прямо на своем компьютере без отдельного сервера
- **Нативная поддержка ИИ**: ИИ-агенты могут запускать бекапы и проверять их статус через встроенный MCP-сервер или REST API

### 💾 **Поддерживаемые базы данных**

- **PostgreSQL**: с 12 по 16 (логические), с 17 по 19 (логические и физические)
- **MySQL**: 5.7, 8.0, 8.4, 9 и 26
- **MariaDB**: 5.5, 10, 11, 12 и 13
- **MongoDB**: 4.2+, 5, 6, 7, 8 и 9
- **SQLite**: 3
- **Облачный PostgreSQL**: [Neon](https://databasus.com/ru/faq/neon/) и [Supabase](https://databasus.com/ru/faq/supabase/)
- **Файлы и папки**: если рядом с базой лежит что-то еще, что нужно бекапить, например код или конфиги

### 🐳 **Self-hosted и безопасно**

- **На Docker**: просто развернуть и просто обслуживать
- **Приватность в приоритете**: все данные остаются на вашей инфраструктуре
- **Open source**: лицензия Apache 2.0, каждую строчку кода можно прочитать
- **Встроенный SSH**: подключайтесь к своему Databasus через SSH-туннель

### 📦 Установка <a href="https://databasus.com/ru/installation/">(документация)</a>

Установить Databasus на сервер можно пятью способами:

- ИИ-агент
- Скрипт установки (рекомендуется)
- Обычный docker run
- Docker Compose
- Kubernetes через Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Установка

### Вариант 1: установка через ИИ-агента

Отправьте этот промпт ИИ-агенту. Он попросит доступ к вашему серверу по SSH.

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### Вариант 2: скрипт установки

Скрипт установки:

- ✅ Поставит Docker с Docker Compose (если их еще нет)
- ✅ Развернет Databasus
- ✅ Настроит автозапуск после перезагрузки системы

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### Вариант 3: обычный docker run

Самый простой способ запустить Databasus:

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_Тот же образ лежит в реестре GitHub: возьмите `ghcr.io/databasus/databasus:latest`, если Docker Hub ограничивает вам скачивание._

Одна эта команда:

- ✅ Запустит Databasus
- ✅ Сохранит все данные в каталог `./databasus-data`
- ✅ Поднимет сервис автоматически после перезагрузки системы

### Вариант 4: Docker Compose

Создайте файл `docker-compose.yml` с такой конфигурацией:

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

Затем запустите:

```bash
docker compose up -d
```

### Вариант 5: Kubernetes через Helm

Для Kubernetes ставьте прямо из OCI-реестра.

_Добавьте `--set image.repository=ghcr.io/databasus/databasus` к любой команде ниже, чтобы скачать образ из GHCR, а не из Docker Hub._

**С ClusterIP и port-forward (разработка и тесты):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**С LoadBalancer (облачные окружения):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**С Ingress (доступ по домену):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

Остальные варианты (NodePort, TLS, HTTPRoute для Gateway API) описаны в [README чарта Helm](../../deploy/helm/README.md).

---

## 🚀 Использование

1. **Создайте первую учетную запись**: перейдите на `http://localhost:4005` и зарегистрируйтесь. Первая учетная запись, созданная на инстансе, им и управляет
2. **Добавьте первую базу для бекапа**: нажмите "New Database" и пройдите мастер настройки
3. **Настройте расписание**: выберите интервал — каждый час, день, неделю, месяц или cron
4. **Укажите подключение к базе**: введите учетные данные и параметры соединения
5. **Выберите хранилище**: решите, где хранить бекапы (локально, S3, Azure Blob Storage и так далее)
6. **Настройте политику хранения**: по сроку, по количеству или GFS — так вы определите, сколько бекапы живут
7. **Добавьте уведомления** (необязательно): почта, Telegram, Slack, Mattermost или вебхук
8. **Сохраните и запустите**: Databasus проверит настройки и начнет делать бекапы по расписанию

### 🔑 Сброс пароля <a href="https://databasus.com/ru/password/">(документация)</a>

Если нужно сбросить пароль, воспользуйтесь встроенной командой:

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

Замените `owner@example.com` на настоящий адрес почты учетной записи, которой меняете пароль.

Если вы не помните, какой адрес управляет инстансом, выведите список учетных записей администраторов:

```bash
docker exec -it databasus ./main --list-admins
```

В выводе перечислены все учетные записи администраторов с их email, именем, датой создания и состоянием активности, а та, которую инстанс считает своим администратором, отмечена отдельно. Пароли и их хеши не выводятся.

Чтобы завести учетную запись без регистрации в браузере, например из скрипта деплоя, создайте ее из консоли:

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` принимает `admin` или `member`, пароль должен быть не короче 8 символов, а `--name` задает отображаемое имя, если оно нужно. На инстансе, где еще нет ни одной учетной записи, первая должна создаваться с `--role=admin` и станет администратором инстанса. Для смены пароля используйте `--new-password`.

### 💾 Бекап самого Databasus

Databasus устроен так, чтобы его можно было восстановить, даже если его собственный сервер пропадет или выйдет из строя. Он умеет бекапить сам себя и помогает сохранить ключ:

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**Databasus бекапит себя по умолчанию.** Новая инсталляция защищена из коробки, так что думать, как отдельно бекапить сам Databasus, не придется.

- **Куда:** копия внутренней базы сохраняется в те же хранилища, что и бекапы ваших баз.
- **Почему это безопасно:** копия зашифрована мастер-ключом, поэтому ее можно хранить рядом с остальными бекапами.
- **Выбор хранилищ:** чтобы не бекапить в какие-то хранилища, исключите их в **Databasus settings → Databasus backups**. Чтобы выбрать хранилища самому, выключите там **Back up to every storage**.

**Сохраните мастер-ключ отдельно.** Databasus предложит скачать его при первом входе, а еще он хранится в файле `./databasus-data/secret.key`. Без него не расшифровать ни бекапы Databasus, ни бекапы ваших баз. Храните его так же, как резервные коды двухфакторной аутентификации: в надежном месте и не на сервере Databasus.

Лучше выбрать удаленное хранилище, а не локальный диск на том же сервере.

Подробнее — в [инструкции, как забекапить и восстановить Databasus](https://databasus.com/ru/faq/#backup-databasus).

---

## 🛡️ Инженерия безопасности и надежности

Подробности — в [описании процесса обеспечения безопасности и надежности](https://databasus.com/ru/security/#security-and-reliability-engineering).

Перед каждым релизом Databasus запускает автоматические проверки, чтобы снизить риск уязвимостей, утечек данных и бекапов, которые нельзя восстановить:

- **Проверки безопасности** ищут известные уязвимости в коде, зависимостях и образах контейнеров, а также утекшие секреты.
- **Тесты восстановления** проходят полный цикл создания бекапа и восстановления на настоящих контейнерах баз данных для каждой поддерживаемой СУБД и мажорной версии.
- **Условия выпуска** требуют успешного прохождения тестов, сборок и проверок безопасности. Открытые критичные находки CodeQL в анализе релиза блокируют публикацию.

Помимо этих проверок, Databasus регулярно проверяется пентестерами и AI-инструментами безопасности. Об уязвимостях сообщайте конфиденциально по [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme); такие сообщения мы разбираем в первую очередь.

Исправленные уязвимости мы публикуем как advisories, с CVE там, где он присвоен, на [странице Security репозитория](https://github.com/databasus/databasus/security). Опубликованные advisories показывают, что продуктом активно занимаются, а его надежность закалена реальной эксплуатацией. Каждый advisory на этой странице — дыра, которую нашли и закрыли раньше атакующих. Инструментам, которые никто не проверяет, публиковать нечего. Это не значит, что им нечего чинить: просто там еще никто не искал.

### Требования к S3 Object Lock

Указывайте срок только для бакета с включенным Object Lock без срока по умолчанию. Databasus проверяет необратимую защиту COMPLIANCE каждой версии с начала загрузки. Если оставить поле пустым, действуют правила бакета. Databasus проверит защиту при удалении. Перед сменой правил приостановите загрузки и проверки подключения и дождитесь завершения записи. Между проверкой и записью явный срок может перекрыть новое правило.

Разрешите читать настройки Object Lock, сроки защиты и статус Legal Hold, задавать сроки, просматривать список версий, читать и удалять их. Если при загрузке вы не указали минимальный срок, Databasus может удалить запись из каталога, даже когда S3 запрещает или не поддерживает чтение этих правил. Из-за скрытой блокировки часть файлов может остаться в бакете, а возможность восстановить бекап будет потеряна навсегда.

Если вы задали минимальный срок защиты и Databasus не смог выяснить, сохранил ли S3 объект, запись завершится ошибкой, а задача очистки останется в очереди. Если поле срока пустое, при потере ответа Databasus может повторить попытку и успешно завершить загрузку. При потере ответа, блокировке или риске удалить замененный файл тестовые файлы могут остаться. Удалите их после окончания защиты.

Перед обновлением сверьте адрес хранилища для всех файлов и задач очистки. Прежние адреса восстановить нельзя. Если бакет менялся, можно безвозвратно удалить одноименные версии в другом бакете. При миграции Databasus запишет текущий адрес для существующих файлов и задач удаления без истории адресов.

---

## 📝 Лицензия

Проект распространяется под лицензией Apache 2.0, подробности — в файле [LICENSE](../../LICENSE)

## 💬 Сообщество

Вступайте в наше большое сообщество разработчиков, DBA и DevOps-инженеров. Общаемся в Telegram [@databasus_community](https://t.me/databasus_community) и в [Discord](https://databasus.com/discord).

- [Databasus в официальной вики PostgreSQL](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [Databasus в каталоге CNCF Landscape](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
