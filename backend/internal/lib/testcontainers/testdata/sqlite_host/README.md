# SQLite host test fixture

Servers that hold a SQLite database for the SQLite engine tests. Databasus reaches them only over SSH
and runs its SQLite reader there. **None of this material is secret**: the accounts exist only inside
containers built at test time, and the keys are those of [`../ssh_bastion`](../ssh_bastion/README.md).

The build context is the parent `testdata` directory, so the images reuse the bastion's
`authorized_keys`.

| File | What it is |
|---|---|
| `Dockerfile.debian` | Debian with glibc, coreutils and findutils. Build arguments add `sqlite3` for a writer process and replace `uname` to report another platform. |
| `Dockerfile.alpine` | Alpine with musl and the busybox tools. |
| `sshd_config` | Password and public key login, no forwarding. |
| `install_keys.sh` | Installs the bastion's public keys for every account. |

Neither image installs `sqlite3` unless asked, because a backup must work without it.

## Accounts

Every account signs in with the password `testpassword`, with `ssh_bastion/test_key`, or with
`ssh_bastion/test_key_passphrase` and the passphrase `testpassphrase`.

| Account | Role |
|---|---|
| `owner` | Owns the database files, member of the group `app` |
| `member` | Member of the group `app`, so group permissions decide its access |
| `outsider` | In no shared group, so only the permissions for others decide its access |
