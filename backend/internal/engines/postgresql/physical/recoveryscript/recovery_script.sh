#!/bin/sh
# Databasus physical-restore helper.
#
# Takes a restore bundle produced by the Databasus restore stream, decompresses
# what needs decompressing, runs pg_combinebackup over the full + incremental
# chain, and wires up WAL replay / point-in-time recovery.
#
# Usage:
#   sh databasus-recovery.sh [--pg-bin <dir>] [--combine-image <image>] [--target-time <utc-ts>] [--verify-backups] <bundle-url-or-path> [output-dir]
#
#   --pg-bin <dir>        directory holding the PostgreSQL tools (pg_combinebackup,
#                         pg_ctl) when they are not on PATH.
#   --combine-image <img> run pg_combinebackup inside this Docker image instead of on
#                         the host - for hosts that have zstd but no PostgreSQL tools.
#                         The host still decompresses the backup blobs and WAL with its
#                         zstd; only the version-specific pg_combinebackup runs in the
#                         container, and the started cluster needs no extra tools.
#   --target-time <ts>    point-in-time recovery target, a PostgreSQL-parseable UTC
#                         timestamp (e.g. '2026-06-12 14:30:00+00:00'). Replays WAL
#                         up to this point and promotes; omit to replay all shipped
#                         WAL (latest). Ignored when the bundle ships no WAL.
#   --verify-backups      check every unpacked backup against its backup_manifest with
#                         pg_verifybackup before folding the chain, so a damaged file
#                         fails here with the backup's name.
#   <bundle-url-or-path>  an http(s):// restore-stream URL (with its token) or a
#                         path to an already-downloaded .tar bundle.
#   [output-dir]          where to build the restore (default: databasus-restore).

set -eu

usage() {
    cat >&2 <<'USAGE'
usage: sh databasus-recovery.sh [--pg-bin <dir>] [--combine-image <image>] [--target-time <utc-ts>] [--verify-backups] <bundle-url-or-path> [output-dir]

  --pg-bin <dir>        directory holding the PostgreSQL tools (pg_combinebackup,
                        pg_ctl) when they are not on PATH
  --combine-image <img> run pg_combinebackup inside this Docker image instead of on
                        the host (decompression still uses the host's zstd)
  --target-time <ts>    point-in-time recovery target, a PostgreSQL-parseable UTC
                        timestamp (e.g. '2026-06-12 14:30:00+00:00'); omit to
                        replay all shipped WAL. Ignored when the bundle ships no WAL
  --verify-backups      check every backup against its manifest with pg_verifybackup
                        before pg_combinebackup
  <bundle-url-or-path>  an http(s):// restore-stream URL (with its token) or a
                        path to an already-downloaded .tar bundle
  [output-dir]          where to build the restore (default: databasus-restore)
USAGE
}

PG_BIN=""
COMBINE_IMAGE=""
TARGET_TIME=""
IS_VERIFY_BACKUPS=""
IS_AGENT=""
STAGING=/var/lib/postgresql/databasus-download
case "${1:-}" in
    --agent-prepare)
        rm -rf "$STAGING"
        mkdir -p "$STAGING/bundle"
        exit 0
        ;;
    --agent-extract)
        cd "$STAGING/bundle"
        export LC_ALL=C
        # Only regular members reach the command. GNU tar never creates links here.
        # shellcheck disable=SC2016 # The member command expands the name supplied by tar.
        tar -ixvvR --index-file=../databasus-index --to-command='
            set -euC
            case "$TAR_REALNAME" in
                /*|*..*|*[!A-Za-z0-9_./-]*) exit 1 ;;
            esac
            mkdir -p -- "$(dirname -- "$TAR_REALNAME")"
            cat >"$TAR_REALNAME"
        '

        # GNU tar accepts EOF without a trailer. Require both end blocks and reject skipped links.
        awk '
            $3 ~ /^[-d]/ && !zeros { next }
            /: \*\* Block of NULs \*\*$/ { zeros++; next }
            /: \*\* End of File \*\*$/ && zeros >= 2 { complete=1; next }
            { invalid=1 }
            END { exit (invalid || !complete) }
        ' ../databasus-index
        test -s MANIFEST.sha256
        exit 0
        ;;
    --agent-restore)
        IS_AGENT=1
        IS_VERIFY_BACKUPS=1
        shift
        ;;
esac

while [ $# -gt 0 ]; do
    case "$1" in
        --pg-bin)
            [ $# -ge 2 ] || {
                echo "error: --pg-bin needs a directory" >&2
                exit 2
            }
            PG_BIN="$2"
            shift 2
            ;;
        --pg-bin=*)
            PG_BIN="${1#*=}"
            shift
            ;;
        --combine-image)
            [ $# -ge 2 ] || {
                echo "error: --combine-image needs an image reference" >&2
                exit 2
            }
            COMBINE_IMAGE="$2"
            shift 2
            ;;
        --combine-image=*)
            COMBINE_IMAGE="${1#*=}"
            shift
            ;;
        --target-time)
            [ $# -ge 2 ] || {
                echo "error: --target-time needs a timestamp" >&2
                exit 2
            }
            TARGET_TIME="$2"
            shift 2
            ;;
        --target-time=*)
            TARGET_TIME="${1#*=}"
            shift
            ;;
        --verify-backups)
            IS_VERIFY_BACKUPS=1
            shift
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        --)
            shift
            break
            ;;
        -*)
            echo "error: unknown option '$1'" >&2
            usage
            exit 2
            ;;
        *)
            break
            ;;
    esac
done

SOURCE="${1:-}"
OUT_DIR="${2:-databasus-restore}"

if [ -n "$IS_AGENT" ]; then
    [ "$#" -eq 0 ] && [ -z "$COMBINE_IMAGE$PG_BIN" ] || exit 2
    OUT_DIR=/var/lib/postgresql/databasus-restore
elif [ -z "$SOURCE" ]; then
    usage
    exit 2
fi

require_tool() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "error: '$1' is required but was not found on PATH" >&2
        [ -n "${2:-}" ] && echo "       $2" >&2
        exit 1
    fi
}

# The restore builds the cluster inside <out>. If <out> itself is already a live PostgreSQL
# data or install directory (PG_VERSION, pg_hba.conf, the binaries, ...), the user almost
# certainly aimed the restore at the wrong place: we would write the cluster a level deeper
# and the existing one would keep being served. Refuse up front rather than clobber or
# silently restore into the wrong layout.
require_empty_target() {
    target="$1"
    [ -d "$target" ] || return 0

    for marker in PG_VERSION postgresql.conf pg_hba.conf base global postmaster.pid \
        bin/postgres bin/pg_ctl; do
        if [ -e "$target/$marker" ]; then
            echo "error: output directory '$target' already looks like a PostgreSQL data or install directory (found '$marker')" >&2
            echo "       Point the restore at an empty directory instead." >&2
            exit 1
        fi
    done
}

# Major version out of a `... (PostgreSQL) 18.1` banner.
pg_major_from_banner() {
    echo "$1" | sed -n 's/.*PostgreSQL) \([0-9][0-9]*\).*/\1/p'
}

# Where the official postgres image expects PGDATA: PG 18 moved it under a version-specific
# path, PG <=17 keeps the flat one. The restored cluster must be bind-mounted here exactly.
container_pgdata() {
    if [ "${1:-0}" -ge 18 ] 2>/dev/null; then
        echo "/var/lib/postgresql/$1/docker"
    else
        echo "/var/lib/postgresql/data"
    fi
}

# Where to build the cluster under <out>, mirroring the image's PGDATA layout so a volume-root
# mount (-v <out>:/var/lib/postgresql on PG 18) finds it. PG 18 nests <major>/docker; PG <=17
# keeps <out>/data, which the user mounts straight at /var/lib/postgresql/data.
host_cluster_dir() {
    if [ "${2:-0}" -ge 18 ] 2>/dev/null; then
        echo "$1/$2/docker"
    else
        echo "$1/data"
    fi
}

# Dump pg_controldata for the reconstructed cluster in the C locale so its labels stay English
# (they are localized otherwise and the parse below would break). Runs the same way as
# pg_combinebackup: inside --combine-image, or off --pg-bin / PATH on the host.
control_data() {
    if [ -n "$COMBINE_IMAGE" ]; then
        docker run --rm --user "$(id -u):$(id -g)" -e LC_ALL=C -v "$OUT_ABS:$OUT_ABS" \
            "$COMBINE_IMAGE" pg_controldata "$DATA_DIR"
    else
        LC_ALL=C "${PG_BIN:+$PG_BIN/}pg_controldata" "$DATA_DIR"
    fi
}

# Read one "<label> setting:" value out of a captured pg_controldata dump.
control_setting() {
    echo "$2" | sed -n "s/^$1 setting: *//p" | tr -d '[:space:]'
}

# Major of the server inside --combine-image, so a PG 18 backup handed a postgres:17 image is caught
# before the user boots it. The host path gets this from pg_ctl --version; the container needs a run.
image_server_major() {
    pg_major_from_banner "$(docker run --rm "$COMBINE_IMAGE" postgres --version 2>/dev/null || true)"
}

# A base backup copies only the data directory. Debian/Ubuntu keep postgresql.conf, pg_hba.conf and
# pg_ident.conf in /etc/postgresql/<major>/<cluster> - outside it - so a cluster restored from such
# a source has no configuration and no server will start it. The general rule is any cluster whose
# config_file points outside data_directory; RPM, Arch, Alpine and the official image are unaffected.
list_missing_cluster_config() {
    for config in postgresql.conf pg_hba.conf pg_ident.conf; do
        [ ! -f "$DATA_DIR/$config" ] || continue

        case "$config" in
            pg_hba.conf) [ "$HAS_COPIED_HBA" != yes ] || continue ;;
            pg_ident.conf) [ "$HAS_COPIED_IDENT" != yes ] || continue ;;
        esac

        echo "$config"
    done
}

print_external_settings_instructions() {
    echo
    echo "================================================================================"
    echo "ACTION REQUIRED: the restored configuration points outside the data directory"
    echo "================================================================================"
    echo "  A base backup copies only the data directory. These settings name files or"
    echo "  directories outside it, which the backup does not contain:"
    printf '%s\n' "$1" | while IFS= read -r setting; do
        echo "    $setting"
    done
    echo
    echo "  The server will not start until each one works on this host. Either copy those"
    echo "  files to the same paths here, or give each setting a value for this host in"
    echo "  '$DATA_DIR/postgresql.auto.conf', which overrides the copied files:"
    echo "       ssl_cert_file, ssl_key_file, ssl_ca_file  -> this host's certificates, or ssl = off"
    echo "       unix_socket_directories                    -> '/var/run/postgresql' or '/tmp'"
    echo "       log_directory                              -> 'log', inside the data directory"
    echo "  The source's own TLS and access rules stay as they are; only this copy changes."
}

is_cluster_dir_complete() {
    for marker in PG_VERSION base global pg_wal; do
        if [ ! -e "$DATA_DIR/$marker" ]; then
            return 1
        fi
    done

    return 0
}

# Only the restored major is searched: an /etc/postgresql/16 hit next to a PG 17 backup is a
# different cluster and must not be offered. The cluster name is conventionally "main" but
# pg_createcluster allows any, so it is globbed rather than assumed.
list_debian_config_dirs() {
    for candidate in "/etc/postgresql/$RESTORED_MAJOR"/*/; do
        if [ -f "$candidate/postgresql.conf" ]; then
            echo "${candidate%/}"
        fi
    done
}

print_config_file_readability() {
    for config in postgresql.conf pg_hba.conf pg_ident.conf; do
        if [ ! -e "$1/$config" ]; then
            echo "         $config - not there"
        elif [ -r "$1/$config" ]; then
            echo "         $config - readable"
        else
            echo "         $config - NOT readable as '$(id -un)', copy it with sudo"
        fi
    done
}

# sudo is needed per directory, not globally: Debian ships pg_hba.conf tighter than postgresql.conf,
# and two clusters on one host can differ in ownership.
config_copy_prefix() {
    for config in postgresql.conf pg_hba.conf pg_ident.conf; do
        if [ -e "$1/$config" ] && [ ! -r "$1/$config" ]; then
            echo "sudo cp"
            return 0
        fi
    done

    echo "cp"
}

print_missing_config_instructions() {
    missing_cluster_config="$1"
    config_dirs="$(list_debian_config_dirs)"

    echo
    echo "================================================================================"
    echo "ACTION REQUIRED: the restored cluster has no configuration files"
    echo "================================================================================"
    echo "  Missing in $DATA_DIR:"
    for config in $missing_cluster_config; do
        echo "    $config"
    done
    echo
    echo "  Do all of this BEFORE the chown in step 1 above: while the directory is still yours the"
    echo "  recursive chown then picks these files up too, and no extra ownership fixing is needed."
    echo
    if is_cluster_dir_complete; then
        echo "  The data itself is complete - PG_VERSION, base, global and pg_wal are all there."
        echo "  This is NOT a wrong-directory problem: PostgreSQL on Debian/Ubuntu keeps its"
        echo "  configuration in /etc/postgresql/<major>/<cluster>, outside the data directory, and a"
        echo "  base backup copies only the data directory. Those files are not in the backup."
    else
        echo "  warning: '$DATA_DIR' is also missing parts of a cluster (PG_VERSION, base, global or"
        echo "           pg_wal). Treat the reconstruction itself as suspect before going further."
    fi
    echo
    echo "  1. Ask the SOURCE cluster where its configuration lives (works on any distribution;"
    echo "     needs superuser or pg_read_all_settings):"
    echo "       psql -h <source-host> -U postgres -Atc \"SHOW config_file\""
    echo "       psql -h <source-host> -U postgres -Atc \"SHOW hba_file\""
    echo "       psql -h <source-host> -U postgres -Atc \"SHOW ident_file\""
    echo

    if [ -z "$config_dirs" ]; then
        echo "  2. No PostgreSQL $RESTORED_MAJOR configuration was found under /etc/postgresql on this"
        echo "     host, so this is not the source machine. Copy the three files from the source to"
        echo "     '$DATA_DIR' - on Debian/Ubuntu they are in /etc/postgresql/$RESTORED_MAJOR/main."
    else
        echo "  2. Found a PostgreSQL $RESTORED_MAJOR configuration on this host:"
        for config_dir in $config_dirs; do
            echo "       $config_dir"
            print_config_file_readability "$config_dir"
            data_directory="$(sed -n "s/^[[:space:]]*data_directory[[:space:]]*=[[:space:]]*//p" \
                "$config_dir/postgresql.conf" 2>/dev/null | head -n1)"
            if [ -n "$data_directory" ]; then
                echo "         serves data_directory $data_directory"
            fi
        done
        echo "     (pg_lsclusters lists every cluster on a Debian/Ubuntu host.)"
        echo "     Copy them in - pick the cluster this backup came from:"
        for config_dir in $config_dirs; do
            echo "       $(config_copy_prefix "$config_dir") '$config_dir'/postgresql.conf '$config_dir'/pg_hba.conf \\"
            echo "          '$config_dir'/pg_ident.conf '$DATA_DIR'/"
        done
    fi

    echo
    echo "  3. Then edit '$DATA_DIR/postgresql.conf'. These point at paths that do not exist here and"
    echo "     will stop the server:"
    echo "       data_directory, hba_file, ident_file, external_pid_file  -> comment out"
    echo "       ssl, ssl_cert_file, ssl_key_file, ssl_ca_file            -> comment out, or copy the certs"
    echo "                                                                  ('ssl = on' alone fails:"
    echo "                                                                  it looks for server.crt here)"
    echo "       include_dir = 'conf.d'                                   -> mkdir '$DATA_DIR/conf.d'"
    echo "     In a container also set listen_addresses = '*' - Debian defaults it to localhost,"
    echo "     which leaves the published port dead."
    echo
    echo "  If the source host is gone and the originals are unobtainable, this is the minimum that"
    echo "  starts a cluster. Databasus does not write it for you - the access rules are yours to"
    echo "  decide, so review them first:"
    # No backslash escapes in anything printed here: dash - /bin/sh on the very distributions this
    # block is for - expands them in echo, so a printf '\n' would arrive split across lines.

    # A container needs listen_addresses or its published port stays dead; a host start is left on
    # PostgreSQL's own localhost default rather than widening exposure on the user's behalf.
    if [ -n "$COMBINE_IMAGE" ]; then
        echo "       echo \"listen_addresses = '*'\" > '$DATA_DIR/postgresql.conf'"
    else
        echo "       : > '$DATA_DIR/postgresql.conf'"
    fi
    echo "       { echo 'local all all peer'; echo 'host all all all scram-sha-256'; } > '$DATA_DIR/pg_hba.conf'"
    echo "       : > '$DATA_DIR/pg_ident.conf'"
    echo "       chmod 600 '$DATA_DIR'/*.conf"
    echo
    echo "  Not the same thing as a wrong directory. If you later hit this error while the three"
    echo "  files ARE in '$DATA_DIR', then what you mounted is not what the server uses as PGDATA."
    echo "  PostgreSQL $RESTORED_MAJOR in the official image expects:"
    if [ "${RESTORED_MAJOR:-0}" -ge 18 ] 2>/dev/null; then
        echo "       -v '$OUT_ABS:/var/lib/postgresql'   (PGDATA is nested at $CONTAINER_PGDATA)"
        echo "       or bind '$DATA_DIR' straight at '$CONTAINER_PGDATA'"
    else
        echo "       -v '$DATA_DIR:$CONTAINER_PGDATA'"
    fi
    echo "================================================================================"
}

# Resolve the PostgreSQL tools off --pg-bin when they are not on PATH; every later
# pg_combinebackup / pg_ctl lookup then finds them.
if [ -n "$PG_BIN" ]; then
    if [ ! -x "$PG_BIN/pg_combinebackup" ]; then
        echo "error: --pg-bin '$PG_BIN' has no executable pg_combinebackup" >&2
        exit 1
    fi

    PATH="$PG_BIN:$PATH"
    export PATH
fi

require_tool tar

# pg_combinebackup is version-specific. Either it is on the host (default) or it
# runs in --combine-image, in which case only Docker is required on the host.
if [ -n "$COMBINE_IMAGE" ]; then
    require_tool docker "needed to run pg_combinebackup inside '$COMBINE_IMAGE'"
else
    require_tool pg_combinebackup \
        "install the PostgreSQL client tools, pass --pg-bin <dir>, or use --combine-image <postgres-image>"
    if [ -n "$IS_VERIFY_BACKUPS" ]; then
        require_tool pg_verifybackup \
            "install the PostgreSQL client tools, pass --pg-bin <dir>, or use --combine-image <postgres-image>"
    fi
fi

require_empty_target "$OUT_DIR"

mkdir -p "$OUT_DIR"
OUT_ABS="$(cd "$OUT_DIR" && pwd)"
BUNDLE_DIR="$OUT_ABS/bundle"
# DATA_DIR is resolved once the backup's major version is known (it decides the layout).

# 1. Obtain the bundle.
case "$SOURCE" in
    "") BUNDLE_DIR=$STAGING/bundle ;;
    http://* | https://*)
        TAR_PATH="$OUT_ABS/restore.tar"
        echo "Downloading restore bundle..."
        if command -v curl >/dev/null 2>&1; then
            curl -fSL "$SOURCE" -o "$TAR_PATH"
        elif command -v wget >/dev/null 2>&1; then
            wget -O "$TAR_PATH" "$SOURCE"
        else
            echo "error: need curl or wget to download $SOURCE" >&2
            exit 1
        fi
        ;;
    *)
        TAR_PATH="$SOURCE"
        if [ ! -f "$TAR_PATH" ]; then
            echo "error: bundle file not found: $TAR_PATH" >&2
            exit 1
        fi
        ;;
esac

# 2. Extract.
if [ -z "$IS_AGENT" ]; then
    mkdir -p "$BUNDLE_DIR"
    echo "Extracting bundle..."
    tar -xf "$TAR_PATH" -C "$BUNDLE_DIR"
fi

# 3. Verify the transfer before touching the bytes (compressed WAL included).
if [ -n "$IS_AGENT" ]; then
    (
        cd "$BUNDLE_DIR" || exit 75
        export LC_ALL=C
        find . -type f ! -path ./MANIFEST.sha256 -printf '%P\0' >../databasus-files || exit 75
        sort -z ../databasus-files -o ../databasus-files || exit 75
        xargs -0 -r sha256sum -- <../databasus-files >../databasus-checksums || exit 75
        cmp MANIFEST.sha256 ../databasus-checksums || {
            [ "$?" -eq 1 ] || exit 75
            echo "error: checksum verification failed" >&2
            exit 1
        }
    )
elif [ -f "$BUNDLE_DIR/MANIFEST.sha256" ] && command -v sha256sum >/dev/null 2>&1; then
    echo "Verifying checksums..."
    (cd "$BUNDLE_DIR" && sha256sum -c MANIFEST.sha256 >/dev/null) ||
        {
            echo "error: checksum verification failed" >&2
            exit 1
        }
fi

# 4. Decompress each backup blob into its own directory, then fold the full +
#    incremental chain (oldest -> newest) with pg_combinebackup. Each backup ships as
#    <dir>/base.tar<ext> (still compressed) plus its <dir>/backup_manifest sidecar;
#    pg_combinebackup reads the manifest from the extracted directory.
echo "Reconstructing data directory with pg_combinebackup..."
RECON_DIR="$BUNDLE_DIR/recon"

copy_bundle_file() {
    if [ -n "$IS_AGENT" ] && [ -f "$1" ]; then
        cp "$1" "$2" || exit 75
    else
        cp "$1" "$2"
    fi
}

# Unpacks one backup of the bundle into $RECON_DIR/<name>.
unpack_backup() {
    src="$BUNDLE_DIR/$1"
    dst="$RECON_DIR/$1"
    mkdir -p "$dst"

    blob=""
    for candidate in "$src"/base.tar*; do
        if [ -e "$candidate" ]; then
            blob="$candidate"
            break
        fi
    done
    if [ -z "$blob" ]; then
        echo "error: backup '$1' has no base.tar payload" >&2
        exit 1
    fi

    case "$blob" in
        *.zst)
            require_tool zstd \
                "the backup is zstd-compressed; install zstd (e.g. apt-get install zstd / brew install zstd) and re-run"
            tar --use-compress-program=zstd -xf "$blob" -C "$dst"
            ;;
        *.gz)
            tar -xzf "$blob" -C "$dst"
            ;;
        *)
            tar -xf "$blob" -C "$dst"
            ;;
    esac

    copy_bundle_file "$src/backup_manifest" "$dst/backup_manifest"

    if [ -n "$IS_VERIFY_BACKUPS" ]; then
        verify_backup "$dst"
    fi

    if [ -n "$IS_AGENT" ]; then
        rm "$blob" || exit 75
    fi
}

# Checks one unpacked backup against its manifest. WAL is not parsed: the backup's own WAL is
# replayed at startup, and the WAL after it is checked by recovery itself.
verify_backup() {
    backup_dir="$1"
    if [ -n "$COMBINE_IMAGE" ]; then
        verify_output="$(docker run --rm --user "$(id -u):$(id -g)" -v "$OUT_ABS:$OUT_ABS" -w "$OUT_ABS" \
            "$COMBINE_IMAGE" pg_verifybackup --no-parse-wal "$backup_dir" 2>&1)" || verify_status=$?
    else
        verify_output="$(pg_verifybackup --no-parse-wal "$backup_dir" 2>&1)" || verify_status=$?
    fi

    if [ "${verify_status:-0}" -ne 0 ]; then
        echo "error: backup '$(basename "$backup_dir")' does not match its manifest:" >&2
        echo "$verify_output" >&2
        exit 1
    fi
}

if [ -n "$IS_VERIFY_BACKUPS" ]; then
    echo "Verifying backups against their manifests..."
fi

# POSIX sh has no arrays, so the positional parameters collect pg_combinebackup's input directories:
# a directory whose path holds a space stays one argument. The options were parsed above.
unpack_backup full
set -- "$RECON_DIR/full"
# The bundle numbers the incrementals incr-1, incr-2, ... without gaps and without zero padding, so a
# counter keeps incr-10 after incr-9 where a glob would sort it after incr-1.
incr_number=1
while [ -d "$BUNDLE_DIR/incr-$incr_number" ]; do
    unpack_backup "incr-$incr_number"
    set -- "$@" "$RECON_DIR/incr-$incr_number"
    incr_number=$((incr_number + 1))
done

# The backup's major version is its PG_VERSION (host-side file, so this works in --combine-image
# mode too). It decides where the cluster goes under <out>, mirroring the image's PGDATA layout.
RESTORED_MAJOR="$(tr -d '[:space:]' <"$RECON_DIR/full/PG_VERSION" 2>/dev/null || true)"
DATA_DIR="$(host_cluster_dir "$OUT_ABS" "$RESTORED_MAJOR")"

# A data directory can only be started by a server of its own major version - the classic
# "restored 17, started 18" failure. On the host that server is pg_ctl; with --combine-image it is
# the image that both folds the chain and, per the instructions below, boots it. Asked before
# pg_combinebackup runs so a mismatch surfaces here instead of as its unrelated-looking failure.
if [ -z "$COMBINE_IMAGE" ]; then
    SERVER_MAJOR="$(pg_major_from_banner "$(pg_ctl --version 2>/dev/null || true)")"
    SERVER_SOURCE="the PostgreSQL installation"
    SERVER_REMEDY="install PostgreSQL $RESTORED_MAJOR (or pass --pg-bin <dir> pointing at it)"
else
    SERVER_MAJOR="$(image_server_major)"
    SERVER_SOURCE="image '$COMBINE_IMAGE'"
    SERVER_REMEDY="pass --combine-image postgres:$RESTORED_MAJOR"
fi

if [ -n "$RESTORED_MAJOR" ] && [ -n "$SERVER_MAJOR" ] && [ "$RESTORED_MAJOR" != "$SERVER_MAJOR" ]; then
    echo "error: restored cluster is PostgreSQL $RESTORED_MAJOR but $SERVER_SOURCE provides PostgreSQL $SERVER_MAJOR" >&2
    echo "       A cluster can only be started by its own major version - $SERVER_REMEDY and re-run." >&2
    exit 1
fi

# Refuse to restore onto an already-initialized cluster at the target path - e.g. a volume the
# postgres image already booted once (PG 18 leaves it at <out>/<major>/docker). That is the exact
# empty-DB trap: we would write a second cluster the server never serves.
if [ -e "$DATA_DIR/PG_VERSION" ]; then
    echo "error: target cluster path '$DATA_DIR' already holds a PostgreSQL cluster" >&2
    echo "       This is usually a previous restore or a volume the postgres image already initialized." >&2
    echo "       Clear '$OUT_ABS' and re-run so the restored cluster is the only one there." >&2
    exit 1
fi

mkdir -p "$(dirname "$DATA_DIR")"
rm -rf "$DATA_DIR"
if [ -n "$IS_AGENT" ] && [ "$#" -eq 1 ]; then
    pg_combinebackup --dry-run "$1" -o "$DATA_DIR"
    mv --no-copy -T "$1" "$DATA_DIR"
elif [ -n "$COMBINE_IMAGE" ]; then
    # Run pg_combinebackup in the container as the host user (so the output stays
    # host-owned and the later chmod / WAL-wiring on the host can touch it) and bind
    # the output dir at its own absolute path so the input directories and $DATA_DIR resolve the
    # same inside and out.
    docker run --rm --user "$(id -u):$(id -g)" -v "$OUT_ABS:$OUT_ABS" -w "$OUT_ABS" \
        "$COMBINE_IMAGE" pg_combinebackup "$@" -o "$DATA_DIR"
else
    pg_combinebackup "$@" -o "$DATA_DIR"
fi
chmod 700 "$DATA_DIR"

if [ -n "$IS_AGENT" ]; then
    rm -rf "$RECON_DIR" || exit 75
fi

# Included configuration and postgresql.auto.conf can carry independent recovery targets;
# PostgreSQL rejects competing target kinds before an appended target can take effect.
configuration_paths() {
    awk '
        function get_path(value, path, position, character) {
            sub(/^[[:space:]]*(=[[:space:]]*)?/, "", value)
            if (substr(value, 1, 1) != "\047") {
                sub(/[[:space:]#].*$/, "", value)
                return value
            }
            path = ""
            for (position = 2; position <= length(value); position++) {
                character = substr(value, position, 1)
                if (character == "\047") {
                    if (substr(value, position + 1, 1) != "\047") return path
                    position++
                } else if (character == "\\") {
                    character = substr(value, ++position, 1)
                }
                path = path character
            }
            return path
        }
        function normalize_path(path, parts, count, position, depth, normalized) {
            if (substr(path, 1, 1) != "/") return path

            count = split(path, parts, "/")
            depth = 0
            for (position = 1; position <= count; position++) {
                if (parts[position] == "" || parts[position] == ".") continue
                if (parts[position] == "..") {
                    if (depth > 0) depth--
                } else {
                    parts[++depth] = parts[position]
                }
            }

            normalized = ""
            for (position = 1; position <= depth; position++) normalized = normalized "/" parts[position]

            return normalized == "" ? "/" : normalized
        }
        {
            line = $0
            sub(/^[[:space:]]*/, "", line)
            if (match(tolower(line), /^(include(_if_exists|_dir)?|data_directory|hba_file|ident_file)([[:space:]]*=|[[:space:]]+)/)) {
                directive = substr(line, 1, RLENGTH)
                sub(/[[:space:]=].*$/, "", directive)
                print NR
                print tolower(directive)
                print normalize_path(get_path(substr(line, RLENGTH + 1)))
            }
        }
    ' "$1"
}

discover_source_directory() (
    config=$1
    [ -f "$config" ] && [ ! -L "$config" ] || return 0

    config_directory=$(cd "$(dirname "$config")" && pwd -P)
    config="$config_directory/$(basename "$config")"
    case "$config" in "$CONFIGURATION_ROOT"/*) ;; *) return 0 ;; esac

    if printf '%s\n' "$CONFIGURATION_ANCESTORS" | grep -Fxq "$config"; then
        return 0
    fi

    CONFIGURATION_ANCESTORS="$CONFIGURATION_ANCESTORS$config
"

    configuration_paths "$config" >"$config.databasus-source-includes"
    while IFS= read -r line_number && IFS= read -r directive && IFS= read -r include_path; do
        case "$directive" in hba_file|ident_file) continue ;; esac

        if [ "$directive" = data_directory ]; then
            case "$include_path" in
                /*) printf '%s\n' "${include_path%/}" >"$CONFIGURATION_SOURCE_DIRECTORY" ;;
            esac
            continue
        fi

        source_directory=$(cat "$CONFIGURATION_SOURCE_DIRECTORY")
        if [ -n "$source_directory" ]; then
            case "$include_path" in
                "$source_directory"/*) include_path="$CONFIGURATION_ROOT/${include_path#"$source_directory"/}" ;;
            esac
        fi
        case "$include_path" in /*) ;; *) include_path="$config_directory/$include_path" ;; esac

        if [ "$directive" = include_dir ]; then
            if [ -d "$include_path" ]; then
                find "$include_path" -maxdepth 1 -type f -name '*.conf' ! -name '.*' |
                    LC_ALL=C sort | while IFS= read -r included_config; do
                        discover_source_directory "$included_config"
                    done
            fi
        else
            discover_source_directory "$include_path"
        fi
    done <"$config.databasus-source-includes"
    rm "$config.databasus-source-includes"
)

sanitize_configuration_file() (
    config=$1
    [ -f "$config" ] && [ ! -L "$config" ] || return 0

    config_directory=$(cd "$(dirname "$config")" && pwd -P)
    config="$config_directory/$(basename "$config")"
    case "$config" in "$CONFIGURATION_ROOT"/*) ;; *) return 0 ;; esac

    if grep -Fxq "$config" "$CONFIGURATION_VISITED"; then
        return 0
    fi

    printf '%s\n' "$config" >>"$CONFIGURATION_VISITED"

    relative_directory=${config_directory#"$CONFIGURATION_ROOT"}
    root_prefix=""
    while [ -n "$relative_directory" ]; do
        root_prefix="../$root_prefix"
        relative_directory=${relative_directory%/*}
    done

    configuration_paths "$config" >"$config.databasus-includes"
    : >"$config.databasus-rewrites"

    while IFS= read -r line_number && IFS= read -r directive && IFS= read -r include_path; do
        [ "$directive" != data_directory ] || continue

        case "$directive" in
            hba_file|ident_file)
                printf '%s no\n' "$directive" >>"$CONFIGURATION_AUTHENTICATION"
                authentication_path=$include_path
                if [ -n "$SOURCE_CONFIGURATION_ROOT" ]; then
                    case "$authentication_path" in
                        "$SOURCE_CONFIGURATION_ROOT"/*) authentication_path=${authentication_path#"$SOURCE_CONFIGURATION_ROOT"/} ;;
                    esac
                fi

                case "$authentication_path" in /*) continue ;; esac

                authentication_file="$CONFIGURATION_ROOT/$authentication_path"
                if [ -f "$authentication_file" ] && [ ! -L "$authentication_file" ]; then
                    authentication_directory=$(cd "$(dirname "$authentication_file")" && pwd -P)
                    case "$authentication_directory/" in
                        "$CONFIGURATION_ROOT/"*)
                            authentication_path="${authentication_directory#"$CONFIGURATION_ROOT"}/$(basename "$authentication_file")"
                            printf '%s\n%s\n%s\n' "$line_number" "$directive" "$RUNTIME_DATA_DIR/${authentication_path#/}" >>"$config.databasus-rewrites"
                            printf '%s yes\n' "$directive" >>"$CONFIGURATION_AUTHENTICATION"
                            ;;
                    esac
                fi

                continue
                ;;
        esac

        if [ -n "$SOURCE_CONFIGURATION_ROOT" ]; then
            case "$include_path" in
                "$SOURCE_CONFIGURATION_ROOT"/*)
                    include_path="$root_prefix${include_path#"$SOURCE_CONFIGURATION_ROOT"/}"
                    printf '%s\n%s\n%s\n' "$line_number" "$directive" "$include_path" >>"$config.databasus-rewrites"
                    ;;
            esac
        fi

        case "$include_path" in /*) ;; *) include_path="$config_directory/$include_path" ;; esac

        if [ "$directive" = include_dir ]; then
            if [ -d "$include_path" ]; then
                find "$include_path" -maxdepth 1 -type f -name '*.conf' ! -name '.*' |
                    LC_ALL=C sort | while IFS= read -r included_config; do
                        sanitize_configuration_file "$included_config"
                    done
            fi
        else
            sanitize_configuration_file "$include_path"
        fi
    done <"$config.databasus-includes"
    rm "$config.databasus-includes"

    awk -v has_hba="$(test -f "$DATA_DIR/pg_hba.conf" && echo yes || echo no)" \
        -v has_ident="$(test -f "$DATA_DIR/pg_ident.conf" && echo yes || echo no)" '
        FILENAME == ARGV[1] {
            line_number = $0
            getline directive
            getline path
            quoted_path = ""
            for (position = 1; position <= length(path); position++) {
                character = substr(path, position, 1)
                if (character == "\047" || character == "\\") quoted_path = quoted_path character
                quoted_path = quoted_path character
            }
            rewrites[line_number] = directive " \047" quoted_path "\047"
            next
        }
        {
            if (FNR in rewrites) {
                print rewrites[FNR]
                next
            }

            setting = tolower($0)
            sub(/^[[:space:]]*/, "", setting)
            if (setting ~ /^(primary_conninfo|primary_slot_name|restore_command|archive_command|archive_library|archive_mode|data_directory|external_pid_file|recovery_target([_][a-z]+)?)([[:space:]]*=|[[:space:]]+)/) next
            if (has_hba == "yes" && setting ~ /^hba_file([[:space:]]*=|[[:space:]]+)/) next
            if (has_ident == "yes" && setting ~ /^ident_file([[:space:]]*=|[[:space:]]+)/) next

            print
        }
    ' "$config.databasus-rewrites" "$config" >"$config.databasus-tmp"
    rm "$config.databasus-rewrites"
    chmod 600 "$config.databasus-tmp"
    mv "$config.databasus-tmp" "$config"
)

# Operators such as CloudNativePG keep certificates, the socket directory and logs outside the data
# directory, and a base backup copies none of them. A server started from the copy stops at the first
# missing one, so every such setting is reported, even where a later file may override it. Paths under
# the source's own data directory travel with the copy and are not reported.
list_external_settings() {
    while IFS= read -r config; do
        awk -v source_root="$SOURCE_CONFIGURATION_ROOT" -v config_name="${config#"$CONFIGURATION_ROOT"/}" '
            {
                line = $0
                sub(/^[[:space:]]*/, "", line)
                if (!match(tolower(line), /^(ssl_cert_file|ssl_key_file|ssl_ca_file|ssl_crl_file|ssl_crl_dir|ssl_dh_params_file|krb_server_keyfile|log_directory|unix_socket_directories)([[:space:]]*=|[[:space:]]+)/)) next

                setting = substr(line, 1, RLENGTH)
                sub(/[[:space:]=].*$/, "", setting)
                value = substr(line, RLENGTH + 1)
                sub(/^[[:space:]]*(=[[:space:]]*)?/, "", value)
                if (substr(value, 1, 1) == "\047") {
                    value = substr(value, 2)
                    sub(/\047.*$/, "", value)
                } else {
                    sub(/[[:space:]#].*$/, "", value)
                }

                count = split(value, paths, ",")
                for (position = 1; position <= count; position++) {
                    path = paths[position]
                    gsub(/^[[:space:]]+|[[:space:]]+$/, "", path)
                    if (substr(path, 1, 1) != "/") continue
                    if (source_root != "" && (path == source_root || index(path, source_root "/") == 1)) continue

                    printf "%s = \047%s\047    (%s)\n", tolower(setting), value, config_name
                    break
                }
            }
        ' "$config"
    done
}

CONFIGURATION_ROOT=$(cd "$DATA_DIR" && pwd -P)
RUNTIME_DATA_DIR=$DATA_DIR
if [ -n "$COMBINE_IMAGE" ]; then
    RUNTIME_DATA_DIR=$(container_pgdata "$RESTORED_MAJOR")
fi

SOURCE_CONFIGURATION_ROOT=""
CONFIGURATION_SOURCE_DIRECTORY="$DATA_DIR/.databasus-source-directory"
CONFIGURATION_ANCESTORS=""
SOURCE_CONFIGURATION_ROOTS=""

# An absolute include can precede the setting that identifies its source directory.
while :; do
    printf '%s\n' "$SOURCE_CONFIGURATION_ROOT" >"$CONFIGURATION_SOURCE_DIRECTORY"
    discover_source_directory "$DATA_DIR/postgresql.conf"
    discover_source_directory "$DATA_DIR/postgresql.auto.conf"
    discovered_root=$(cat "$CONFIGURATION_SOURCE_DIRECTORY")
    [ "$discovered_root" != "$SOURCE_CONFIGURATION_ROOT" ] || break

    if printf '%s\n' "$SOURCE_CONFIGURATION_ROOTS" | grep -Fxq "$discovered_root"; then
        echo "error: copied configuration has inconsistent source data-directory paths" >&2
        exit 1
    fi

    SOURCE_CONFIGURATION_ROOT=$discovered_root
    SOURCE_CONFIGURATION_ROOTS="$SOURCE_CONFIGURATION_ROOTS$discovered_root
"
done

rm "$CONFIGURATION_SOURCE_DIRECTORY"

CONFIGURATION_VISITED="$DATA_DIR/.databasus-configuration-visited"
CONFIGURATION_AUTHENTICATION="$DATA_DIR/.databasus-authentication-paths"
: >"$CONFIGURATION_VISITED"
: >"$CONFIGURATION_AUTHENTICATION"
sanitize_configuration_file "$DATA_DIR/postgresql.conf"
sanitize_configuration_file "$DATA_DIR/postgresql.auto.conf"
EXTERNAL_SETTINGS=$(list_external_settings <"$CONFIGURATION_VISITED")
HAS_COPIED_HBA=$(awk '$1 == "hba_file" { has_file = $2 } END { print has_file }' "$CONFIGURATION_AUTHENTICATION")
HAS_COPIED_IDENT=$(awk '$1 == "ident_file" { has_file = $2 } END { print has_file }' "$CONFIGURATION_AUTHENTICATION")
rm "$CONFIGURATION_VISITED" "$CONFIGURATION_AUTHENTICATION"
rm -f "$DATA_DIR/standby.signal" "$DATA_DIR/recovery.signal"
{
    echo "archive_mode = off"
    echo "archive_command = ''"
    echo "archive_library = ''"
} >>"$DATA_DIR/postgresql.auto.conf"

# 5. Wire up WAL replay / PITR when the bundle ships WAL. A per-backup restore
#    ships none - its combined directory is already consistent, so we stop here.
WAL_DIR="$BUNDLE_DIR/wal"
if [ -d "$WAL_DIR" ] && [ -n "$(ls -A "$WAL_DIR" 2>/dev/null)" ]; then
    # Inflate every shipped WAL segment now, on the host, into a plaintext archive *inside the
    # data directory*. restore_command is then a plain `cp` from a path relative to PGDATA, so it
    # resolves whether the cluster is started on the host (pg_ctl -D) or in a container where
    # PGDATA is bind-mounted - the WAL travels with the cluster either way. It also never invokes
    # zstd (the host already decompressed it), so the postgres image needs no extra tools.
    PLAIN_WAL_DIR="$DATA_DIR/databasus_wal_restore"
    mkdir -p "$PLAIN_WAL_DIR"
    for seg in "$WAL_DIR"/*; do
        [ -e "$seg" ] || continue

        case "$seg" in
            *.zst)
                require_tool zstd \
                    "the shipped WAL is zstd-compressed; install zstd and re-run"
                zstd -dqc "$seg" >"$PLAIN_WAL_DIR/$(basename "${seg%.zst}")"
                ;;
            *)
                copy_bundle_file "$seg" "$PLAIN_WAL_DIR/"
                ;;
        esac
    done

    # PostgreSQL runs restore_command with the working directory set to PGDATA and %f/%p
    # substituted, so a path relative to PGDATA is portable across host and container starts. A
    # missing segment makes cp exit non-zero, which is the end-of-archive signal. Only double
    # quotes inside, so the value stays safely wrapped in single quotes.
    restore_command="cp \"databasus_wal_restore/%f\" \"%p\""

    # Recovery follows the timeline the bundle selected along its timeline line, rather than the
    # highest .history PostgreSQL happens to find, so a stray history file cannot change the path.
    TARGET_TIMELINE=""
    if [ -f "$BUNDLE_DIR/RECOVERY_TARGET_TIMELINE" ]; then
        TARGET_TIMELINE="$(tr -d '[:space:]' <"$BUNDLE_DIR/RECOVERY_TARGET_TIMELINE")"
        case "$TARGET_TIMELINE" in
            "" | *[!0-9]*)
                echo "error: the bundle names an invalid recovery target timeline" >&2
                exit 1
                ;;
        esac
    fi

    {
        echo "archive_mode = off"
        echo "archive_command = ''"
        echo "restore_command = '$restore_command'"
        if [ -n "$TARGET_TIMELINE" ]; then
            echo "recovery_target_timeline = '$TARGET_TIMELINE'"
        fi
        if [ -n "$TARGET_TIME" ]; then
            echo "recovery_target_time = '$TARGET_TIME'"
            echo "recovery_target_action = 'promote'"
        fi
    } >>"$DATA_DIR/postgresql.auto.conf"
    touch "$DATA_DIR/recovery.signal"

    # PostgreSQL aborts archive recovery if these five parameters are lower than they were on the
    # primary - they size shared-memory structures the WAL replay reconstructs. The primary's values
    # live in the control file, which is exactly what CheckRequiredParameterValues() compares against,
    # so pinning them >= those values lets recovery proceed without the user passing -c flags by hand.
    CONTROL_OUT="$(control_data 2>/dev/null || true)"
    MAX_CONNECTIONS="$(control_setting max_connections "$CONTROL_OUT")"
    MAX_WORKER_PROCESSES="$(control_setting max_worker_processes "$CONTROL_OUT")"
    MAX_WAL_SENDERS="$(control_setting max_wal_senders "$CONTROL_OUT")"
    MAX_PREPARED_XACTS="$(control_setting max_prepared_xacts "$CONTROL_OUT")"
    MAX_LOCKS_PER_XACT="$(control_setting max_locks_per_xact "$CONTROL_OUT")"

    if [ -n "$MAX_CONNECTIONS$MAX_WORKER_PROCESSES$MAX_WAL_SENDERS$MAX_PREPARED_XACTS$MAX_LOCKS_PER_XACT" ]; then
        {
            echo "# databasus restore: WAL replay needs these >= the primary's values (read from the"
            echo "# backup's control file via pg_controldata); safe to lower or remove after promotion."
            [ -n "$MAX_CONNECTIONS" ] && echo "max_connections = $MAX_CONNECTIONS"
            [ -n "$MAX_WORKER_PROCESSES" ] && echo "max_worker_processes = $MAX_WORKER_PROCESSES"
            [ -n "$MAX_WAL_SENDERS" ] && echo "max_wal_senders = $MAX_WAL_SENDERS"
            [ -n "$MAX_PREPARED_XACTS" ] && echo "max_prepared_transactions = $MAX_PREPARED_XACTS"
            [ -n "$MAX_LOCKS_PER_XACT" ] && echo "max_locks_per_transaction = $MAX_LOCKS_PER_XACT"
        } >>"$DATA_DIR/postgresql.auto.conf"
    else
        echo "warning: could not read the primary's parameters from the control file." >&2
        echo "         If recovery aborts with 'insufficient parameter settings', raise" >&2
        echo "         max_connections, max_worker_processes, max_wal_senders," >&2
        echo "         max_prepared_transactions and max_locks_per_transaction to at least" >&2
        echo "         the primary's values and restart." >&2
    fi
fi

if [ -n "$IS_AGENT" ]; then
    rm -rf "$STAGING" || exit 75
fi

CONTAINER_PGDATA="$(container_pgdata "$RESTORED_MAJOR")"

echo
echo "Restore prepared at: $DATA_DIR"
echo "Next steps:"
if [ -n "$COMBINE_IMAGE" ]; then
    # The image's postgres runs as uid 999; the host's own postgres user is a different account, so
    # naming it here would hand the cluster to the wrong owner.
    echo "  1. Give the cluster to the uid the postgres image runs as:"
    echo "       sudo chown -R 999:999 '$DATA_DIR'"
    echo "  2. Start PostgreSQL ${RESTORED_MAJOR:-<major>} with a matching postgres:${RESTORED_MAJOR:-<major>} image"
    echo "     (the image needs no extra tools - the host already decompressed the backup and WAL):"
    if [ "${RESTORED_MAJOR:-0}" -ge 18 ] 2>/dev/null; then
        # PG 18: PGDATA is nested under the volume, so mounting <out> as the volume root works -
        # this is what a docker-compose '- ./pgdata:/var/lib/postgresql' expects.
        echo "       docker run -e POSTGRES_PASSWORD=... -v '$OUT_ABS:/var/lib/postgresql' postgres:$RESTORED_MAJOR"
        echo "     (or bind '$DATA_DIR' straight at '$CONTAINER_PGDATA')."
    else
        echo "       docker run -e POSTGRES_PASSWORD=... -v '$DATA_DIR:$CONTAINER_PGDATA' postgres:${RESTORED_MAJOR:-<major>}"
    fi
else
    PG_CTL="pg_ctl"
    [ -n "$PG_BIN" ] && PG_CTL="$PG_BIN/pg_ctl"

    echo "  1. Ensure the directory is owned by the postgres OS user:"
    echo "       chown -R postgres:postgres '$DATA_DIR'"
    echo "  2. Start PostgreSQL against it (as the postgres user), e.g.:"
    echo "       $PG_CTL -D '$DATA_DIR' start"
    echo "     or point your server's data_directory at it."
fi

MISSING_CLUSTER_CONFIG="$(list_missing_cluster_config)"

if [ -n "$MISSING_CLUSTER_CONFIG" ] || [ -n "$EXTERNAL_SETTINGS" ]; then
    echo
    echo "     It will not start yet - see ACTION REQUIRED below."
fi

if [ -n "$MISSING_CLUSTER_CONFIG" ]; then
    print_missing_config_instructions "$MISSING_CLUSTER_CONFIG"
fi

if [ -n "$EXTERNAL_SETTINGS" ]; then
    print_external_settings_instructions "$EXTERNAL_SETTINGS"
fi
