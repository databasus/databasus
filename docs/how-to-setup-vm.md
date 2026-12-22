# Setting up the development VM

Clone the repository and run Docker, tests and coding agents on Ubuntu (the guest). Keep your editor and browser on your own computer (the host).

- **Already have an Ubuntu VM or remote server?** Check the [requirements](#requirements), then [prepare Ubuntu](#preparing-the-guest).
- **Need a VM?** Follow the instructions for [Fedora or Ubuntu](#linux-hosts), [macOS](#macos-host) or [Windows](#windows-host).
- **Running tests directly on Windows x64?** See [Native Windows tools](testing.md#native-windows-tools) for supported suites.

## Requirements

### Guest system

Use Ubuntu LTS 24.04 or later with its own kernel. The [CloudNativePG tests](testing.md#cloudnativepg-physical-backup-tests) need a kernel module and privileged containers. Use a full VM or server with [rootful Docker](#docker).

### CPU

Allocate at least 4 logical CPUs (`nproc`) and at most about 75% of the host's CPUs so it stays responsive during tests. With fewer than 6 host CPUs, use a remote server.

On Linux, identify sibling threads with `lscpu -e=CPU,CORE` and pin whole cores in Incus. The Incus example uses `4-15,20-31` on a Ryzen 9 7950X. Adjust it for your CPU. Lima and WSL take a count.

### Memory

Allocate at least 32 GiB, preferably 40 GiB. Leave enough physical RAM for the host. If both won't fit, use a remote server.

### Disk

Use ext4 for `/` (`findmnt -no FSTYPE /`). Plan for at least 200 GiB total. `mise run doctor` requires **100 GiB free** on `/`. Check `df -B1 /` and free space or expand the filesystem if needed. [Parallel tests](testing.md#reference-machine) also need room for Docker and temporary files.

## Preparing the guest

Run the following commands **on Ubuntu**. For Incus, connect with `ssh ubuntu@10.77.0.10` or `incus exec dev -- su - ubuntu`. On a remote server, use its SSH address.

### Client libraries

The [bundled clients](../assets/tools/README.md) need a recent `libpq5` and the old ncurses and tinfo library names. Install these packages before running [native Desktop tests](testing.md#native-desktop-tests).

```sh
sudo apt-get update
sudo apt-get install -y postgresql-common
sudo /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh -y
sudo apt-get install -y patchelf libedit2 libncurses6 libtinfo6 libpq5 libmariadb3 libgnutls30 zstd netcat-openbsd xvfb xauth bubblewrap apparmor-utils
for library in libncurses libtinfo; do
    library_path=$(dpkg-query -L "${library}6" | grep "/${library}[.]so[.]6$")
    sudo ln -sf "$library_path" "${library_path%.6}.5"
done
```

### Docker

Install rootful Docker Engine and the Compose plugin [from Docker's Ubuntu repository](https://docs.docker.com/engine/install/ubuntu/). Run `sudo usermod -aG docker "$USER"`, log out and back in, then verify with `docker run --rm hello-world`.

### inotify limits for CloudNativePG tests

Set these minimums for k3s. Keep any higher values already configured.

```sh
sudo tee /etc/sysctl.d/90-databasus-k3s.conf >/dev/null <<'EOF'
fs.inotify.max_user_instances = 1024
fs.inotify.max_user_watches = 1048576
EOF
sudo sysctl --system
```

### Bridge netfilter for CloudNativePG tests

Load the module now and at boot so iptables handles bridged traffic.

```sh
sudo modprobe br_netfilter
echo br_netfilter | sudo tee /etc/modules-load.d/br_netfilter.conf
```

Check that `sysctl net.bridge.bridge-nf-call-iptables` reports `1`.

### mise and the checkout

Enable mise for interactive shells and put its shims on the editor's PATH.

```sh
curl https://mise.run | sh
echo 'eval "$(~/.local/bin/mise activate bash)"' >> ~/.bashrc
echo 'export PATH="$HOME/.local/bin:$HOME/.local/share/mise/shims:$PATH"' >> ~/.profile
exec bash -l
```

Clone the repository and install the [pinned tools](../mise.toml). Install the [commit hook](../hk.pkl) once per clone. Worktrees share it.

```sh
git clone https://github.com/databasus/databasus.git ~/databasus
cd ~/databasus
mise install --locked --include-task-tools
hk install --mise
```

If postinstall reports a dependency error, run `mise run dev:dependencies` to diagnose it. [`.env.example`](../.env.example) provides defaults. Put only your overrides in `.env`.

### Browser for coding agents

Install the frontend's pinned Chromium for `chrome-devtools`. Configure `BROWSER_HEADLESS` in `.env` if needed.

```sh
pnpm --dir frontend exec playwright install --with-deps --no-shell chromium
```

On Ubuntu 24.04, allow user namespaces for this Chromium build. Keep its sandbox enabled.

```sh
sudo tee /etc/apparmor.d/playwright-chromium >/dev/null <<'EOF'
abi <abi/4.0>,
include <tunables/global>

profile playwright-chromium @{HOME}/.cache/ms-playwright/chromium-*/chrome-linux*/chrome flags=(unconfined) {
  userns,

  include if exists <local/playwright-chromium>
}
EOF
sudo apparmor_parser -r /etc/apparmor.d/playwright-chromium
```

## Checking the VM

1. Run `mise run doctor` from the checkout. Follow the link on each failed line until the command exits with code 0.
2. Set up [port forwarding](#ssh-and-zed-on-the-host) and run `mise run run` on Ubuntu to start the database, fixtures, backend, frontend and website.
3. Open [localhost:5173](http://localhost:5173) on your computer and sign in.
4. Run `mise run test` manually for the [full test suite](testing.md#checking-work).

## SSH and Zed on the host

Use a separate key or token scoped to this repository inside the VM. **Never forward the host's SSH agent.** Guest processes could use your unlocked keys.

Lima and WSL forward ports automatically. For Incus or a remote server, add this to `~/.ssh/config` on your computer. Adjust the address, user and identity file.

```
Host dev
  HostName 10.77.0.10
  User ubuntu
  IdentityFile ~/.ssh/id_ed25519
  ServerAliveInterval 30
  LocalForward 3000 127.0.0.1:3000
  LocalForward 4005 127.0.0.1:4005
  LocalForward 5173 127.0.0.1:5173
  LocalForward 5437 127.0.0.1:5437
```

Run `ssh dev` or `zed ssh://dev/~/databasus` and keep the session open. The frontend (5173) proxies `/api` to the backend (4005). Port 3000 serves the website. Remove the 5437 forward unless you use a local database client.

## Coding agents

### Read-only sandbox for Codex reviews

On Ubuntu 24.04, run this from the checkout as your regular user. It should print the first line of `AGENTS.md`.

```sh
codex -s read-only sandbox -- head -n 1 AGENTS.md
```

If you see a user namespace error such as `bwrap: loopback: Failed RTM_NEWADDR: Operation not permitted`, check loaded and local AppArmor profiles.

```sh
sudo aa-status | grep -i bwrap
sudo grep -R -nF -- /usr/bin/bwrap /etc/apparmor.d
```

If a profile covers `/usr/bin/bwrap`, follow its package instructions. A [second profile can break Bubblewrap](https://github.com/openai/codex/issues/38715). If the namespace check failed and no profile covers it, load Ubuntu's profile and repeat the sandbox check.

```sh
sudo apt update
sudo apt install bubblewrap apparmor-profiles
sudo install -m 0644 /usr/share/apparmor/extra-profiles/bwrap-userns-restrict \
  /etc/apparmor.d/bwrap-userns-restrict
sudo apparmor_parser -r /etc/apparmor.d/bwrap-userns-restrict
```

### Context limit for coding agents

Set these limits where the agent runs, then start a new session.

| Agent | File | Setting |
|---|---|---|
| Claude Code | `~/.claude/settings.json`, under `env` | `"CLAUDE_CODE_AUTO_COMPACT_WINDOW": "400000"` |
| Codex | `/etc/codex/config.toml`, top level | `model_auto_compact_token_limit = 300000` |

Remove the old `model_auto_compact_token_limit = 350000` override in `~/.codex/config.toml` if present. User settings take precedence.

### Letting an agent use your own browser

Only on request, enable remote debugging in the host's Chrome at `chrome://inspect/#remote-debugging` for `host-browser`. **Any guest process that can reach port 9222 can control your signed-in tabs.** Turn debugging off when finished.

- Linux or remote server — add `RemoteForward 9222 127.0.0.1:9222` to the SSH entry and reconnect.
- macOS — run `ssh -R 9222:127.0.0.1:9222 lima-dev`.
- Windows — WSL mirrored networking reaches the host's `localhost` directly.

## Linux hosts

On Fedora and Ubuntu, use [Incus](https://linuxcontainers.org/incus/docs/main/). Run these commands **on the host**.

### Step 1. Install Incus

Check `lsmod | grep kvm` and `ls -l /dev/kvm`. If KVM is unavailable, check SVM or VT-x in the BIOS.

- Fedora — `sudo dnf install incus incus-agent qemu-kvm edk2-ovmf`
- Ubuntu — `sudo apt install incus qemu-system`. For newer packages see [Incus installation](https://linuxcontainers.org/incus/docs/main/installing/).

```sh
sudo systemctl enable --now incus
sudo usermod -aG incus-admin "$USER"
```

Log out and back in for group membership to apply.

### Step 2. Set up the network

Check `ip route`. If `10.77.0.0/24` is taken, substitute an unused subnet throughout, including the VM and SSH addresses.

```sh
incus network create incusbr0 ipv4.address=10.77.0.1/24 ipv4.nat=true ipv6.address=none
incus profile device add default eth0 nic network=incusbr0 name=eth0
```

**Fedora** — allow DHCP and DNS on the trusted bridge.

```sh
sudo firewall-cmd --zone=trusted --change-interface=incusbr0 --permanent
sudo firewall-cmd --reload
```

**Ubuntu** — allow bridge traffic through ufw.

```sh
sudo ufw allow in on incusbr0
sudo ufw route allow in on incusbr0
sudo ufw route allow out on incusbr0
```

If Docker on the host blocks forwarded traffic, install this unit to allow traffic on `incusbr0` across Docker restarts. Skip it for Podman.

```sh
sudo tee /etc/systemd/system/incus-docker-forward.service >/dev/null <<'EOF'
[Unit]
Description=Let Incus bridge traffic through Docker's FORWARD drop policy
After=docker.service
PartOf=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh -c 'iptables -C DOCKER-USER -i incusbr0 -j ACCEPT 2>/dev/null || iptables -I DOCKER-USER -i incusbr0 -j ACCEPT'
ExecStart=/bin/sh -c 'iptables -C DOCKER-USER -o incusbr0 -j ACCEPT 2>/dev/null || iptables -I DOCKER-USER -o incusbr0 -j ACCEPT'
ExecStop=-/usr/sbin/iptables -D DOCKER-USER -i incusbr0 -j ACCEPT
ExecStop=-/usr/sbin/iptables -D DOCKER-USER -o incusbr0 -j ACCEPT

[Install]
WantedBy=docker.service
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now incus-docker-forward.service
sudo iptables -S DOCKER-USER
```

Verify both rules appear in the output.

### Step 3. Choose where the VM disk lives

Check `findmnt -no FSTYPE /` on the host and choose one pool. Keep VM images out of btrfs copy-on-write and snapshots to avoid slow synchronous writes and retained blocks. Recreate a broken VM from scratch.

**Free partition or second disk** — use LVM. **Creating the pool erases the selected partition.** Replace `<partition>` with the unused device name.

```sh
incus storage create vms lvm source=/dev/<partition> lvm.vg_name=incus
```

**ext4 host** — use a directory pool.

```sh
incus storage create vms dir
```

**btrfs host without a spare partition** — use a separate subvolume. Verify `lsattr` shows `C` before creating the pool.

```sh
sudo btrfs subvolume create /var/lib/incus-vms
sudo chattr +C /var/lib/incus-vms
lsattr -d /var/lib/incus-vms
incus storage create vms dir source=/var/lib/incus-vms
```

### Step 4. Create the VM

Create a key with `ssh-keygen -t ed25519` if needed. Adjust the [CPU list](#cpu), memory and disk size before running this example.

```sh
cat > /tmp/dev-cloud-init.yaml <<EOF
#cloud-config
package_update: true
packages: [openssh-server, git, curl, build-essential]
ssh_authorized_keys:
  - $(cat ~/.ssh/id_ed25519.pub)
EOF

incus init images:ubuntu/24.04/cloud dev --vm -s vms \
  -c limits.cpu=4-15,20-31 \
  -c limits.memory=40GiB \
  -c boot.autostart=true \
  -c cloud-init.user-data="$(cat /tmp/dev-cloud-init.yaml)" \
  -d root,size=200GiB

incus config device override dev eth0 ipv4.address=10.77.0.10
incus start dev
incus exec dev -- cloud-init status --wait
```

Continue with [Preparing the guest](#preparing-the-guest).

- Resize memory live with `incus config set dev limits.memory=48GiB`.
- To change CPUs, run `incus stop dev`, `incus config set dev limits.cpu=...` and `incus start dev`.
- To rebuild, save your work before `incus delete -f dev`. This deletes the VM. Repeat step 4.
- **Disposable VMs only.** `incus config device set dev root io.cache=unsafe` skips fsync. A host crash or power loss can corrupt the filesystem and force a rebuild.

## macOS host

Use Lima with Apple's virtualization framework. Adjust the [CPU count](#cpu) and memory first. macOS can be slow to reclaim guest memory. `--mount-none` keeps your home directory private.

```sh
limactl start --name dev --vm-type=vz --cpus 12 --memory 40 --disk 200 --mount-none template:ubuntu-lts
limactl shell dev
```

For SSH, put `Include ~/.lima/*/ssh.config` first in `~/.ssh/config` and connect to `lima-dev`. [Prepare Ubuntu](#preparing-the-guest) inside Lima, including rootful Docker. OrbStack is suitable only for frontend and website work.

## Windows host

Install Ubuntu with `wsl --install -d Ubuntu-24.04`. Adjust the [CPU count](#cpu) and memory in `%UserProfile%\.wslconfig`.

```ini
[wsl2]
memory=40GB
processors=24

[experimental]
autoMemoryReclaim=gradual
```

Run `wsl --shutdown`, then `wsl -d Ubuntu-24.04`. [Prepare Ubuntu](#preparing-the-guest) as your WSL user. Install Docker Engine inside Ubuntu and keep the checkout under `~/databasus`. Avoid Docker Desktop integration and `/mnt/c`. Verify `sudo modprobe br_netfilter` succeeds before CloudNativePG tests.

## When something does not work

| Symptom | Action |
|---|---|
| No VM address | Check the [bridge firewall rules](#step-2-set-up-the-network). |
| Wrong VM address | Set `dhcp-identifier: mac` on the guest's netplan interface and run `sudo netplan apply`. |
| No internet after installing Docker on the host | Check the [Docker forwarding unit](#step-2-set-up-the-network). |
| Host memory stays low after tests | Release the guest's page cache with `sync; echo 1 \| sudo tee /proc/sys/vm/drop_caches` in the guest. |
| VM image stays large after deleting files | Run `sudo fstrim -av` in the guest to report freed blocks to the host. |
| SSH reports `bind: Address already in use` | Check whether an existing session already forwards those ports. |
| SSH host key changed | Verify the VM was rebuilt before removing the old key with `ssh-keygen -R 10.77.0.10`. |
