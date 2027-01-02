<div align="center">
  <img src="../logo.svg" alt="Databasus Logo" width="250"/>

  <h3>Ferramenta de backup PostgreSQL</h3>
  <p>O Databasus é uma ferramenta gratuita, de código aberto e self-hosted para fazer backup de PostgreSQL. Crie backups em diferentes armazenamentos (S3, Azure Blob Storage, FTP, etc.) com notificações sobre o progresso (Slack, Discord, Telegram, etc.). Com foco em Point-in-Time Recovery com RPO/RTO baixos</p>
  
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
    <b>Português</b> •
    <a href="README.zh.md">中文</a> •
    <a href="README.fr.md">Français</a> •
    <a href="README.id.md">Bahasa Indonesia</a>
  </p>

  <p>
    <a href="#-recursos">Recursos</a> •
    <a href="#-instalação">Instalação</a> •
    <a href="#-como-usar">Como usar</a> •
    <a href="#-licença">Licença</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://databasus.com/pt/" target="_blank"><strong>🌐 Site do Databasus</strong></a>
  </p>

  <table align="center" width="100%">
    <tr>
      <th align="center">Para servidores</th>
      <th align="center">Para computadores</th>
    </tr>
    <tr>
      <td align="center" width="57%">
        <a href="#opção-1-instalação-com-um-agente-de-ia"><img src="../installers/ai.svg" alt="AI" width="56" height="36"/></a>
        <a href="#opção-2-script-de-instalação-automatizada"><img src="../installers/script.svg" alt="Script" width="80" height="36"/></a>
        <a href="#opção-3-um-docker-run-simples"><img src="../installers/docker.svg" alt="Docker" width="88" height="36"/></a>
        <a href="#opção-4-docker-compose"><img src="../installers/compose.svg" alt="Docker Compose" width="150" height="36"/></a>
        <a href="#opção-5-kubernetes-com-helm"><img src="../installers/helm.svg" alt="Helm" width="76" height="36"/></a>
      </td>
      <td align="center" width="800">
        <a href="https://databasus.com/pt/installation/?os=windows#desktop-download"><img src="../../website/public/images/installation/windows.svg" alt="Windows" title="Windows" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=ubuntu#desktop-download"><img src="../../website/public/images/installation/ubuntu.svg" alt="Ubuntu" title="Ubuntu" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=debian#desktop-download"><img src="../../website/public/images/installation/debian.svg" alt="Debian" title="Debian" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=fedora#desktop-download"><img src="../../website/public/images/installation/fedora.svg" alt="Fedora" title="Fedora" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=arch#desktop-download"><img src="../../website/public/images/installation/arch.svg" alt="Arch Linux" title="Arch Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=rocky#desktop-download"><img src="../../website/public/images/installation/rocky.svg" alt="Rocky Linux" title="Rocky Linux" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=alma#desktop-download"><img src="../../website/public/images/installation/alma.svg" alt="AlmaLinux" title="AlmaLinux" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=centos#desktop-download"><img src="../../website/public/images/installation/centos.svg" alt="CentOS" title="CentOS" width="30" height="30"/></a>
        <a href="https://databasus.com/pt/installation/?os=opensuse#desktop-download"><img src="../../website/public/images/installation/opensuse.svg" alt="openSUSE" title="openSUSE" width="30" height="30"/></a>
      </td>
    </tr>
  </table>

  <img src="../dashboard-dark.svg" alt="Databasus Dark Dashboard" width="800" style="margin-bottom: 10px;"/>

  <img src="../dashboard.svg" alt="Databasus Dashboard" width="800"/>
</div>

---

## ✨ Recursos

### 📦 **Tipos de backup**

- **Físico**: cópia em nível de arquivos de todo o cluster da base de dados, feita sobre o mecanismo nativo de backups incrementais do PostgreSQL (leia mais)
  - **Completo**: uma cópia integral e autossuficiente do cluster
  - **Incremental**: guarda apenas o que mudou desde o backup completo anterior, então os backups continuam pequenos e rápidos
  - **Streaming de WAL**: captura continuamente o fluxo de escrita da base, o que permite Point-in-time recovery (PITR). Feito para recuperação de desastres e perda de dados próxima de zero
  - **Alta disponibilidade (HA)**: suporta mudanças de timeline após a troca do primário em clusters Patroni e CloudNativePG (CNPG) sem lacunas: o WAL e as cadeias incrementais continuam na nova timeline
- **Lógico**: dump nativo da base no formato binário do próprio motor (comprimido, adequado para restauração em paralelo)

### 🔄 **Backups agendados**

- **Agendamento flexível**: de hora em hora, diário, semanal, mensal ou cron
- **Horário exato**: rode os backups no horário que quiser (por exemplo, às 4h da manhã, quando o tráfego é menor)
- **Compressão inteligente**: arquivos de 4-8x menores com compressão balanceada (cerca de ~20% de tempo a mais)

### 🧪 **Verificação de restauração** <a href="https://databasus.com/pt/restore-verification/">(docs)</a>

O Databasus faz uma restauração de verdade para confirmar que os backups servem, em vez de apenas checar se o arquivo está inteiro no disco ou conferir o checksum.

- **Gatilhos**: após cada backup ou em um agendamento flexível (de hora em hora, diário, semanal, mensal ou cron)
- **Restauração real**: sobe um contêiner de base de dados, executa a restauração e compara o tamanho restaurado com o do backup
- **Relatório**: lista cada tabela com a contagem de linhas
- **Notificações opcionais**: envie o relatório ou apenas os alertas de falha por qualquer notificador configurado

### 🗑️ **Políticas de retenção**

- **Período de tempo**: mantenha os backups por um prazo fixo (por exemplo, 7 dias, 3 meses, 1 ano)
- **Quantidade**: mantenha um número fixo dos backups mais recentes (por exemplo, os últimos 30)
- **GFS (Grandfather-Father-Son)**: retenção em camadas. Guarde backups de hora em hora, diários, semanais, mensais e anuais de forma independente, para um histórico de longo prazo detalhado (requisito de empresas)
- **Limites de tamanho**: defina um teto por backup e um teto total para controlar o uso do armazenamento

### 🗄️ **Vários destinos de armazenamento** <a href="https://databasus.com/pt/storages/">(ver suportados)</a>

- **Armazenamento local**: mantenha os backups no seu VPS ou servidor
- **Armazenamento na nuvem**: S3, Azure Blob Storage, NAS, FTP, SFTP, Cloudflare R2, Neon Object Storage e outros
- **Regra 3-2-1-1-0**: suporta três cópias em duas mídias diferentes, uma fora do local, uma imutável (ative o Object Lock no provedor) e zero erros confirmados pela verificação de restauração
- **Seguro**: todos os dados continuam sob o seu controle
- **Vários armazenamentos ao mesmo tempo**: cada backup é copiado para todos os armazenamentos do banco de dados. Você não depende de uma única nuvem ou região, e perder um armazenamento não deixa você sem backups

<img src="../databasus-cloud-independence.gif" alt="How backups to several clouds keep Databasus independent of one cloud or region" width="800" loading="lazy"/>

### 📱 **Notificações** <a href="https://databasus.com/pt/notifiers/">(ver suportados)</a>

- **Vários canais**: e-mail, Telegram, Slack, Discord, Teams, Mattermost, webhooks
- **Em tempo real**: notificações de sucesso e de falha
- **Integração com a equipe**: feito para o dia a dia de DevOps

### 🔒 **Segurança de nível empresarial** <a href="https://databasus.com/pt/security/">(docs)</a>

- **Criptografia AES-256-GCM**: proteção de nível empresarial para os arquivos de backup
- **Armazenamento zero-trust**: os backups são criptografados e continuam inúteis para um atacante, então você pode guardá-los com segurança em armazenamentos compartilhados como S3, Azure Blob Storage, etc.
- **Criptografia de segredos**: qualquer dado sensível é criptografado e nunca fica exposto, nem em logs nem em mensagens de erro
- **Usuário somente leitura**: por padrão, o Databasus usa um usuário somente leitura para os backups e nunca guarda nada capaz de alterar os seus dados
- **Autenticação de dois fatores**: o login pode exigir um código enviado por e-mail ou um código de um aplicativo autenticador (TOTP)

### 👥 **Adequado para equipes** <a href="https://databasus.com/pt/access-management/">(docs)</a>

- **Espaços de trabalho**: agrupe bases de dados, notificadores e armazenamentos por projeto ou por equipe
- **Gestão de acessos**: controle quem pode ver ou gerenciar cada base de dados, com permissões por papel
- **Logs de auditoria**: acompanhe todas as atividades do sistema e as alterações feitas pelos usuários
- **Papéis de usuário**: atribua os papéis de viewer, member, admin ou owner dentro dos espaços de trabalho
- **Logs em OpenTelemetry**: exporte os logs da aplicação e de auditoria para um sistema externo (por padrão eles também são gravados em um arquivo local)

### 🎨 **Interface agradável**

- **UI cuidada por designer**: interface limpa e intuitiva, feita com atenção aos detalhes
- **Tema claro e escuro**: escolha o visual que combina com o seu trabalho
- **Adaptada para celular**: confira os seus backups de onde estiver, em qualquer dispositivo
- **Versão para servidores**: instale o Databasus em um VPS para que os backups agendados continuem rodando mesmo com o computador desligado
- **Versão para desktop**: agende e gerencie backups direto do seu computador, sem precisar de um servidor separado
- **Suporte nativo à IA**: os agentes de IA podem iniciar backups e consultar o status de cada um pelo servidor MCP integrado ou pela API REST

### 💾 **Bases de dados suportadas**

- **PostgreSQL**: de 12 a 16 (lógico), de 17 a 19 (lógico e físico)
- **MySQL**: 5.7, 8.0, 8.4, 9 e 26
- **MariaDB**: 5.5, 10, 11, 12 e 13
- **MongoDB**: 4.2+, 5, 6, 7, 8 e 9
- **SQLite**: 3
- **PostgreSQL gerenciado**: [Neon](https://databasus.com/pt/faq/neon/) e [Supabase](https://databasus.com/pt/faq/supabase/)
- **Arquivos e pastas**: se junto ao banco de dados há mais alguma coisa que precisa de backup, como código ou configurações

### 🐳 **Self-hosted e seguro**

- **Baseado em Docker**: fácil de implantar e de manter
- **Privacidade em primeiro lugar**: todos os seus dados ficam na sua infraestrutura
- **Código aberto**: licença Apache 2.0, você pode inspecionar cada linha do código
- **SSH integrado**: conecte-se ao seu Databasus por um túnel SSH

### 📦 Instalação <a href="https://databasus.com/pt/installation/">(docs)</a>

Você pode instalar o Databasus em um servidor de cinco formas:

- agente de IA
- script automatizado (recomendado)
- um `docker run` simples
- Docker Compose
- Kubernetes com Helm

<img src="../healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Instalação

### Opção 1: instalação com um agente de IA

Envie este prompt ao seu agente de IA. Ele vai pedir acesso SSH ao seu servidor.

```text
Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install the latest version of Databasus.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.
```

### Opção 2: script de instalação automatizada

O script de instalação vai:

- ✅ instalar o Docker com Docker Compose (se ainda não estiverem instalados)
- ✅ configurar o Databasus
- ✅ deixar a inicialização automática pronta para quando o sistema reiniciar

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh \
| sudo bash
```

### Opção 3: um `docker run` simples

A forma mais fácil de rodar o Databasus:

```bash
docker run -d \
  --name databasus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  databasus/databasus:latest
```

_A mesma imagem está no registry do GitHub: use `ghcr.io/databasus/databasus:latest` se o Docker Hub limitar o seu download._

Esse único comando vai:

- ✅ iniciar o Databasus
- ✅ guardar todos os dados no diretório `./databasus-data`
- ✅ reiniciar automaticamente quando o sistema for reiniciado

### Opção 4: Docker Compose

Crie um arquivo `docker-compose.yml` com esta configuração:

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

Depois rode:

```bash
docker compose up -d
```

### Opção 5: Kubernetes com Helm

Para implantações em Kubernetes, instale direto do registry OCI.

_Adicione `--set image.repository=ghcr.io/databasus/databasus` a qualquer um dos comandos abaixo para baixar a imagem do GHCR em vez do Docker Hub._

**Com ClusterIP + port-forward (desenvolvimento e testes):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace
```

```bash
kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005
```

**Com LoadBalancer (ambientes na nuvem):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set service.type=LoadBalancer
```

```bash
kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005
```

**Com Ingress (acesso por domínio):**

```bash
helm install databasus oci://ghcr.io/databasus/charts/databasus \
  -n databasus --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=backup.example.com
```

Para mais opções (NodePort, TLS, HTTPRoute do Gateway API), veja o [README do chart Helm](../../deploy/helm/README.md).

---

## 🚀 Como usar

1. **Crie a primeira conta**: acesse `http://localhost:4005` e cadastre-se. A primeira conta criada em uma instância é quem a administra
2. **Adicione a sua primeira base de dados para backup**: clique em "New Database" e siga o assistente de configuração
3. **Configure o agendamento**: escolha entre intervalos de hora em hora, diário, semanal, mensal ou cron
4. **Informe a conexão com a base**: preencha as credenciais e os dados de conexão da sua base de dados
5. **Escolha o armazenamento**: selecione onde guardar os backups (local, S3, Azure Blob Storage, etc.)
6. **Configure a política de retenção**: escolha período de tempo, quantidade ou GFS para definir por quanto tempo os backups ficam guardados
7. **Adicione notificações** (opcional): configure notificações por e-mail, Telegram, Slack, Mattermost ou webhook
8. **Salve e inicie**: o Databasus valida as configurações e começa a seguir o agendamento dos backups

### 🔑 Redefinir a senha <a href="https://databasus.com/pt/password/">(docs)</a>

Se precisar redefinir a senha, use o comando de redefinição já incluído:

```bash
docker exec -it databasus ./main --new-password="YourNewSecurePassword123" --email="owner@example.com"
```

Troque `owner@example.com` pelo e-mail da conta cuja senha você quer redefinir.

Se você não lembra qual endereço administra a instância, liste as contas de administrador:

```bash
docker exec -it databasus ./main --list-admins
```

A saída nomeia cada conta de administrador com seu e-mail, nome de exibição, data de criação e estado de atividade, e marca aquela que a instância reconhece como seu administrador. Nenhuma senha ou hash de senha é impresso.

Para criar uma conta sem passar pelo cadastro no navegador, por exemplo a partir de um script de deploy, use o console:

```bash
docker exec -it databasus ./main --create-user --email="ops@example.com" --password="YourSecurePassword123" --role=admin
```

`--role` aceita `admin` ou `member`, a senha precisa ter pelo menos 8 caracteres e `--name` define, se quiser, o nome de exibição. Em uma instância que ainda não tem nenhuma conta, a primeira precisa usar `--role=admin` e passa a administrar a instância. Para trocar a senha, use `--new-password`.

### 💾 Fazer backup do próprio Databasus

O Databasus foi feito para continuar recuperável mesmo que o próprio servidor seja perdido ou corrompido. Ele pode fazer backup de si mesmo e ajuda você a guardar a chave em segurança:

<img src="../databasus-self-backup.gif" alt="How Databasus restores itself from its own backup" width="800" loading="lazy"/>

**O Databasus faz backup de si mesmo por padrão.** Uma instalação nova já vem protegida, então você não precisa pensar em como fazer backup do Databasus separadamente.

- **Onde fica:** uma cópia do banco de dados interno é salva nos mesmos armazenamentos dos backups dos seus bancos de dados.
- **Por que é seguro:** a cópia é criptografada com a chave mestra, então pode ficar junto aos seus outros backups.
- **Escolher armazenamentos:** para deixar alguns armazenamentos de fora, exclua-os em **Databasus settings → Databasus backups**. Para escolher os armazenamentos você mesmo, desative lá **Back up to every storage**.

**Guarde a chave mestra à parte.** O Databasus pede que você a baixe no primeiro acesso, e ela também fica no arquivo `./databasus-data/secret.key`. Sem ela, não dá para descriptografar nem os backups do Databasus nem os backups das suas bases de dados. Guarde-a como os códigos de recuperação da autenticação em dois fatores: em um lugar seguro e fora do servidor do Databasus.

Prefira um armazenamento remoto a um disco local no mesmo servidor.

Veja [como fazer backup do Databasus e recuperá-lo](https://databasus.com/pt/faq/#backup-databasus).

---

## 🛡️ Engenharia de segurança e confiabilidade

Veja o [processo completo de segurança e confiabilidade](https://databasus.com/pt/security/#security-and-reliability-engineering).

Antes de cada versão, o Databasus executa verificações automáticas para reduzir o risco de vulnerabilidades, vazamentos de dados e backups que não possam ser restaurados:

- **Análises de segurança** buscam vulnerabilidades conhecidas no código, nas dependências e nas imagens de contêineres, além de segredos expostos.
- **Testes de restauração** executam ciclos completos de backup e restauração em contêineres reais para cada mecanismo e versão principal compatíveis.
- **Requisitos de publicação** exigem que testes, builds e verificações de segurança passem. Alertas críticos do CodeQL abertos na análise da versão bloqueiam a publicação.

Além dessas verificações, o Databasus é auditado periodicamente por pentesters e por ferramentas de segurança com IA. Relate vulnerabilidades de forma privada seguindo [SECURITY.md](https://github.com/databasus/databasus?tab=security-ov-file#readme); esses relatos têm prioridade.

As vulnerabilidades corrigidas são publicadas como advisories, com CVE quando atribuído, na [página Security do repositório](https://github.com/databasus/databasus/security). Os advisories publicados mostram um produto confiável, com manutenção ativa e já testado no uso real. Cada advisory nessa página é uma brecha encontrada e fechada antes que atacantes chegassem a ela. Ferramentas que ninguém audita não têm nada a publicar, o que não significa que não tenham nada a corrigir: ninguém procurou ainda.

### Requisitos do S3 Object Lock

Informe os dias apenas em buckets com Object Lock ativo e sem prazo padrão. O Databasus verifica a proteção irreversível COMPLIANCE de cada versão desde o início do envio. Em branco, valem as regras do bucket e a proteção é verificada na exclusão. Pause os envios e testes e aguarde a conclusão antes de alterar as regras. O prazo explícito pode substituir uma regra criada entre a consulta e a gravação.

Permita consultar as configurações do Object Lock, os prazos de retenção e o status de Legal Hold, definir prazos e listar, ler e excluir versões. Se você não definiu um prazo mínimo no envio, o Databasus pode remover o backup do catálogo mesmo que o S3 negue ou não aceite essas consultas. Um bloqueio oculto pode deixar arquivos no bucket e impedir a restauração em definitivo.

Se você definir um prazo mínimo e o Databasus não puder confirmar que o S3 armazenou o objeto, a gravação falhará e a limpeza ficará pendente. Se deixar o campo vazio e a resposta se perder, o Databasus poderá tentar novamente e concluir o envio. Se a resposta se perder, houver bloqueio ou a exclusão de um arquivo substituível for insegura, remova os arquivos de teste após o prazo.

Antes de atualizar, confira os arquivos e exclusões pendentes no destino atual. Destinos anteriores não podem ser recuperados e versões de outro bucket podem ser excluídas definitivamente. A migração registra o destino atual dos arquivos e das exclusões pendentes sem histórico de endereços.

---

## 📝 Licença

Este projeto está sob a licença Apache 2.0 - veja o arquivo [LICENSE](../../LICENSE) para mais detalhes

## 💬 Comunidade

Entre na nossa grande comunidade de desenvolvedores, DBAs e engenheiros de DevOps. Converse com a gente no Telegram [@databasus_community](https://t.me/databasus_community) e no [Discord](https://databasus.com/discord).

- [Databasus na wiki oficial do PostgreSQL](https://wiki.postgresql.org/wiki/Ecosystem:Backup#Databasus_-_PostgreSQL_backup_tool)
- [Databasus no catálogo CNCF Landscape](https://landscape.cncf.io/?item=app-definition-and-development--database--databasus)
