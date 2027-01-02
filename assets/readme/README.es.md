<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>Herramienta de copia de seguridad de PostgreSQL</h3>
  <p>Databasus es una herramienta gratuita, de código abierto y autoalojada para respaldar PostgreSQL. Cree copias de seguridad en distintos almacenamientos (S3, Azure Blob Storage, FTP, etc.) con notificaciones sobre el progreso (Slack, Discord, Telegram, etc.). Con un enfoque en Point-in-Time Recovery con RPO/RTO bajos</p>
  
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
    <b>Español</b> •
    <a href="README.pt.md">Português</a> •
    <a href="README.zh.md">中文</a> •
    <a href="README.fr.md">Français</a> •
    <a href="README.id.md">Bahasa Indonesia</a>
  </p>

  <p>
    <a href="#-características">Características</a> •
    <a href="#-instalación">Instalación</a> •
    <a href="#-uso">Uso</a> •
    <a href="#-licencia">Licencia</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/es/" target="_blank"><strong>🌐 Sitio web de Databasus</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">Para servidores</th>
      <th align="center">Para computadoras</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#opción-1-instalación-con-un-agente-de-ia"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#opción-2-script-de-instalación-automatizado"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#opción-3-docker-run-sencillo"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#opción-4-configuración-con-docker-compose"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#opción-5-kubernetes-con-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/es/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/es/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ Características

### 📦 **Tipos de copia de seguridad**

- **Física**: copia a nivel de archivos de todo el clúster de la base de datos, sobre el mecanismo nativo de copias incrementales de PostgreSQL (leer más)
  - **Completa**: una copia íntegra y autocontenida del clúster
  - **Incremental**: guarda solo lo que cambió desde la última copia completa, así los respaldos se mantienen pequeños y rápidos
  - **Streaming de WAL**: captura de forma continua el flujo de escritura de la base de datos y habilita la recuperación a un punto en el tiempo (PITR). Pensado para la recuperación ante desastres y una pérdida de datos casi nula
  - **Alta disponibilidad (HA)**: admite cambios de timeline tras un cambio de primario en clústeres Patroni y CloudNativePG (CNPG) sin huecos: el WAL y las cadenas incrementales continúan en la nueva timeline
- **Lógica**: volcado nativo de la base de datos en el formato binario propio del motor (comprimido y apto para restauración en paralelo)

### 🔄 **Copias de seguridad programadas**

- **Programación flexible**: cada hora, diaria, semanal, mensual o cron
- **Horarios precisos**: ejecute los respaldos a la hora que quiera (por ejemplo, a las 4 AM, cuando baja el tráfico)
- **Compresión inteligente**: archivos de 4 a 8 veces más pequeños con compresión equilibrada (~20% de sobrecarga)

### 🧪 **Verificación de restauración** <a href="https://databasus.com/es/restore-verification/">(documentación)</a>

Databasus ejecuta una restauración real para confirmar que las copias sirven, en vez de comprobar solo que el archivo está intacto en disco o que cuadra la suma de verificación.

- **Disparadores**: después de cada copia o según una programación flexible (cada hora, diaria, semanal, mensual o cron)
- **Restauración real**: levanta un contenedor de base de datos, ejecuta la restauración y compara el tamaño restaurado con el de la copia
- **Informe**: enumera cada tabla con su recuento de filas
- **Notificaciones opcionales**: envíe el informe, o solo los avisos de fallo, por cualquier notificador configurado

### 🗑️ **Políticas de retención**

- **Periodo de tiempo**: conserve las copias durante un plazo fijo (por ejemplo, 7 días, 3 meses, 1 año)
- **Cantidad**: conserve un número fijo de las copias más recientes (por ejemplo, las últimas 30)
- **GFS (Grandfather-Father-Son)**: retención por capas. Conserve copias horarias, diarias, semanales, mensuales y anuales de forma independiente para tener un histórico detallado a largo plazo (requisito habitual en empresas)
- **Límites de tamaño**: fije topes por copia y de almacenamiento total para controlar el espacio ocupado

### 🗄️ **Múltiples destinos de almacenamiento** <a href="https://databasus.com/es/storages/">(ver compatibles)</a>

- **Almacenamiento local**: guarde las copias en su VPS o servidor
- **Almacenamiento en la nube**: S3, Azure Blob Storage, NAS, FTP, SFTP, Cloudflare R2, Neon Object Storage y más
- **Regla 3-2-1-1-0**: admite tres copias en dos soportes distintos, una fuera de las instalaciones, una inmutable (active Object Lock en el proveedor) y cero errores confirmados por la verificación de restauración
- **Seguro**: todos los datos quedan bajo su control
- **Varios almacenamientos a la vez**: cada copia de seguridad se copia en todos los almacenamientos de la base de datos. No depende de una sola nube ni de una sola región, y perder un almacenamiento no le deja sin copias

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **Notificaciones** <a href="https://databasus.com/es/notifiers/">(ver compatibles)</a>

- **Varios canales**: correo, Telegram, Slack, Discord, Teams, Mattermost, webhooks
- **Avisos en tiempo real**: notificaciones de éxito y de fallo
- **Integración con el equipo**: encaja bien en los flujos de trabajo DevOps

### 🔒 **Seguridad de nivel empresarial** <a href="https://databasus.com/es/security/">(documentación)</a>

- **Cifrado AES-256-GCM**: protección de nivel empresarial para los archivos de respaldo
- **Almacenamiento de confianza cero**: las copias están cifradas y resultan inútiles para un atacante, así que puede guardarlas sin riesgo en almacenamientos compartidos como S3, Azure Blob Storage, etc.
- **Cifrado de los secretos**: todo dato sensible se cifra y nunca se expone, ni siquiera en los registros o en los mensajes de error
- **Usuario de solo lectura**: Databasus usa por defecto un usuario de solo lectura para los respaldos y nunca guarda nada que pueda modificar sus datos
- **Autenticación de dos factores**: el inicio de sesión puede exigir un código enviado por correo o un código de una aplicación de autenticación (TOTP)

### 👥 **Adecuado para equipos** <a href="https://databasus.com/es/access-management/">(documentación)</a>

- **Espacios de trabajo**: agrupe bases de datos, notificadores y almacenamientos por proyecto o por equipo
- **Gestión de accesos**: decida quién puede ver o administrar cada base de datos con permisos basados en roles
- **Registros de auditoría**: siga toda la actividad del sistema y los cambios hechos por los usuarios
- **Roles de usuario**: asigne los roles de lector, miembro, administrador o propietario dentro de cada espacio de trabajo
- **Registros OpenTelemetry**: exporte los registros de la aplicación y de auditoría a un sistema externo (por defecto también se escriben en un archivo local)

### 🎨 **Cómodo de usar**

- **Interfaz cuidada por un diseñador**: limpia, intuitiva y trabajada al detalle
- **Temas claro y oscuro**: elija el aspecto que le convenga
- **Adaptada a móvil**: revise sus copias de seguridad desde cualquier sitio y cualquier dispositivo
- **Versión para servidores**: instale Databasus en un VPS para que las copias de seguridad se ejecuten según lo previsto incluso con el equipo apagado
- **Versión de escritorio**: programe y gestione las copias de seguridad desde su equipo sin necesidad de un servidor aparte
- **Soporte nativo para IA**: los agentes de IA pueden iniciar copias de seguridad y consultar su estado mediante el servidor MCP integrado o la API REST

### 💾 **Bases de datos compatibles**

- **PostgreSQL**: de 12 a 16 (lógica), de 17 a 19 (lógica y física)
- **MySQL**: 5.7, 8.0, 8.4, 9 y 26
- **MariaDB**: 5.5, 10, 11, 12 y 13
- **MongoDB**: 4.2+, 5, 6, 7, 8 y 9
- **SQLite**: 3
- **PostgreSQL gestionado**: [Neon](https://databasus.com/es/faq/neon/) y [Supabase](https://databasus.com/es/faq/supabase/)
- **Archivos y carpetas**: si junto a la base de datos hay algo más que necesita copia de seguridad, como código o configuraciones

### 🐳 **Autoalojado y seguro**

- **Basado en Docker**: fácil de desplegar y de mantener
- **La privacidad primero**: todos sus datos se quedan en su infraestructura
- **Código abierto**: licencia Apache 2.0, puede revisar cada línea de código
- **SSH integrado**: conéctese a su Databasus por un túnel SSH

### 📦 Instalación <a href="https://databasus.com/es/installation/">(documentación)</a>

Puede instalar Databasus en un servidor de cinco formas:

- Agente de IA
- Script automatizado (recomendado)
- Docker run sencillo
- Configuración con Docker Compose
- Kubernetes con Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Instalación

### Opción 1: instalación con un agente de IA

Envíe estas instrucciones a su agente de IA. Le pedirá acceso SSH a su servidor.

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### Opción 2: script de instalación automatizado

El script de instalación se encarga de:

- ✅ Instalar Docker con Docker Compose (si aún no están instalados)
- ✅ Configurar Databasus
- ✅ Dejar el arranque automático listo para cuando se reinicie el sistema

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### Opción 3: Docker run sencillo

La forma más fácil de ejecutar Databasus:

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_La misma imagen está en el registro de GitHub: use `ghcr.io/databasus/databasus:latest` si Docker Hub le limita la descarga._

Este único comando hace lo siguiente:

- ✅ Arranca Databasus
- ✅ Guarda todos los datos en el directorio `./databasus-data`
- ✅ Vuelve a arrancar solo cuando se reinicia el sistema

### Opción 4: configuración con Docker Compose

Cree un archivo `docker-compose.yml` con esta configuración:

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

Después ejecute:

```bash
docker compose up -d
```

### Opción 5: Kubernetes con Helm

Para despliegues en Kubernetes, instale directamente desde el registro OCI.

_Añada `--set image.repository=ghcr.io/databasus/databasus` a cualquiera de los comandos siguientes para descargar la imagen de GHCR en lugar de Docker Hub._

**Con ClusterIP + port-forward (desarrollo y pruebas):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**Con LoadBalancer (entornos en la nube):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**Con Ingress (acceso por dominio):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

Para más opciones (NodePort, TLS, HTTPRoute para Gateway API), consulte el [README del chart de Helm](../../deploy/helm/README.md).

---

## 🚀 Uso

1. **Cree la primera cuenta**: abra `http://localhost:4005` y regístrese. La primera cuenta creada en una instancia es la que la administra
2. **Añada su primera base de datos para respaldar**: pulse "New Database" y siga el asistente
3. **Configure la programación**: elija entre intervalos horarios, diarios, semanales, mensuales o cron
4. **Indique la conexión a la base de datos**: introduzca sus credenciales y los datos de conexión
5. **Elija el almacenamiento**: seleccione dónde guardar las copias (local, S3, Azure Blob Storage, etc.)
6. **Configure la política de retención**: elija periodo de tiempo, cantidad o GFS para controlar cuánto se conservan las copias
7. **Añada notificaciones** (opcional): configure avisos por correo, Telegram, Slack, Mattermost o webhook
8. **Guarde y arranque**: Databasus validará la configuración y pondrá en marcha la programación de respaldos

### 🔑 Restablecer la contraseña <a href="https://databasus.com/es/password/">(documentación)</a>

Si necesita restablecer la contraseña, use el comando integrado:

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

Sustituya `owner@example.com` por la dirección de correo real de la cuenta cuya contraseña quiere restablecer.

Si no recuerda qué dirección administra la instancia, liste las cuentas de administrador:

```bash
docker exec -it databasus ./main --list-admins
```

La salida nombra cada cuenta de administrador con su correo electrónico, nombre visible, fecha de creación y estado de actividad, y marca la que la instancia reconoce como su administrador. No imprime ninguna contraseña ni su hash.

Para dar de alta una cuenta sin registrarse en el navegador, por ejemplo desde un script de despliegue, créela desde la consola:

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` admite `admin` o `member`, la contraseña necesita al menos 8 caracteres y `--name` fija, si lo desea, el nombre visible. En una instancia que todavía no tiene ninguna cuenta, la primera debe usar `--role=admin` y pasa a administrar la instancia. Para cambiar la contraseña, use `--new-password`.

### 💾 Respaldar el propio Databasus

Databasus está pensado para poder recuperarse aunque se pierda o se corrompa su propio servidor. Puede respaldarse a sí mismo y le ayuda a guardar la clave a salvo:

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**Databasus hace copias de sí mismo por defecto.** Una instalación nueva queda protegida desde el primer momento, así que no tiene que pensar en cómo respaldar Databasus por separado.

- **Dónde se guarda:** una copia de la base de datos interna va a los mismos almacenamientos que las copias de sus bases de datos.
- **Por qué es seguro:** la copia se cifra con la clave maestra, así que puede guardarse junto a sus otras copias.
- **Elegir almacenamientos:** para dejar fuera algunos almacenamientos, exclúyalos en **Databasus settings → Databasus backups**. Para elegir los almacenamientos usted mismo, desactive allí **Back up to every storage**.

**Guarde la clave maestra por separado.** Databasus le pide que la descargue en su primera visita, y también se guarda en `./databasus-data/secret.key`. Sin ella no se puede descifrar ninguna copia: ni las de Databasus ni las de sus bases de datos. Guárdela como los códigos de recuperación de la autenticación en dos pasos: en un lugar seguro y fuera del servidor de Databasus.

Es preferible un almacenamiento remoto a un disco local del mismo servidor.

Consulte [cómo respaldar y recuperar Databasus](https://databasus.com/es/faq/#backup-databasus).

---

## 🛡️ Ingeniería de seguridad y fiabilidad

Consulte el [proceso completo de seguridad y fiabilidad](https://databasus.com/es/security/#security-and-reliability-engineering).

Antes de cada versión, Databasus ejecuta comprobaciones automáticas para reducir el riesgo de vulnerabilidades, filtraciones de datos y copias de seguridad que no se puedan restaurar:

- **Análisis de seguridad:** buscan vulnerabilidades conocidas en el código, las dependencias y las imágenes de contenedores, además de secretos expuestos.
- **Pruebas de restauración:** ejecutan ciclos completos de copia de seguridad y restauración en contenedores reales para cada motor y versión principal compatibles.
- **Requisitos de publicación:** las pruebas, las compilaciones y las comprobaciones de seguridad deben pasar. Los hallazgos críticos de CodeQL abiertos en el análisis de la versión bloquean su publicación.

Además de estas comprobaciones, Databasus se somete periódicamente a auditorías de pentesters y de herramientas de seguridad con IA. Comunique las vulnerabilidades de forma privada siguiendo [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme); estos informes tienen prioridad.

Las vulnerabilidades corregidas se publican como avisos, con CVE cuando se asigna, en la [página Security del repositorio](https://github.com/databasus/databasus/security). Los avisos publicados muestran un producto fiable, con mantenimiento activo y curtido por el uso real. Cada aviso de esa página es un agujero que se encontró y se cerró antes de que lo encontraran los atacantes. Las herramientas que nadie audita no tienen nada que publicar, lo que no significa que no tengan nada que corregir: simplemente nadie ha buscado todavía.

### Requisitos de S3 Object Lock

Indique días solo en un bucket con Object Lock activo y sin plazo predeterminado. Databasus verifica la protección irreversible COMPLIANCE de cada versión desde el inicio de la carga. Si deja el campo vacío, se aplican las reglas del bucket y la protección se comprueba al borrar. Pause las cargas y pruebas y espere a que terminen antes de cambiar las reglas. Un plazo explícito puede anular una regla nueva entre la consulta y la escritura.

Permita consultar la configuración de Object Lock, los plazos de retención y el estado de Legal Hold, fijar los plazos y listar, leer y borrar versiones. Si no fijó un plazo mínimo al subir la copia de seguridad, Databasus puede eliminarla del catálogo aunque S3 deniegue o no admita esas consultas. Un bloqueo oculto puede dejar archivos en el bucket e impedir definitivamente la restauración.

Si indica un mínimo de días y Databasus no puede confirmar que S3 guardó el objeto, la escritura falla y la limpieza queda pendiente. Si deja el campo vacío y se pierde la respuesta, Databasus puede reintentar la carga y completarla. Si se pierde la respuesta, hay un bloqueo o no se puede borrar con seguridad un archivo reemplazable, elimine los archivos de prueba tras vencer la protección.

Antes de actualizar, coteje los archivos y borrados pendientes con el destino actual. No se pueden reconstruir destinos anteriores y podrían borrarse versiones del bucket equivocado de forma permanente. La migración registra el destino actual de los archivos y borrados pendientes sin historial de direcciones.

---

## 📝 Licencia

Este proyecto está publicado bajo la licencia Apache 2.0. Consulte el archivo [LICENSE](../../LICENSE) para los detalles

## 💬 Comunidad

Únase a nuestra gran comunidad de desarrolladores, DBA e ingenieros DevOps. Converse con nosotros en Telegram [@databasus_community](https://t.me/databasus_community) y en [Discord](https://databasus.com/discord).

- [Databasus en la wiki oficial de PostgreSQL](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [Databasus en el catálogo CNCF Landscape](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
