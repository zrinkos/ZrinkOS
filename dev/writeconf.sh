#!/usr/bin/env bash
# Modified by ZrinkOS on 2026-12-21: seed the local default App Store and drop upstream store URLs. See NOTICE.
set -euo pipefail

if [[ $# -ne 2 && $# -ne 3 ]]; then
	echo "usage: writeconf.sh DEVROOT CASAOS_REPO [STORE_SOURCE]" >&2
	exit 1
fi

DEVROOT=$(cd "$1" && pwd)
CASAOS_REPO=$(cd "$2" && pwd)
STORE_SOURCE="${3:-${ZRINKOS_STORE:-}}"
SHELL="$CASAOS_REPO/build/sysroot/usr/share/casaos/shell"
ETC="$DEVROOT/etc"
RUN="$DEVROOT/run"
LIB="$DEVROOT/lib"
LOG="$DEVROOT/log"
DATA="$DEVROOT/data"
WWW="$DEVROOT/www"
DEFAULT_STORE="$LIB/appstore/default"

mkdir -p "$ETC" "$RUN" "$LIB" "$LOG" "$DATA" "$DATA/AppData" "$WWW" "$LIB/db" "$LIB/conf" "$LIB/appstore" "$LIB/apps"

# Seed the local default store from the ZrinkOS starter store when a source is
# given (a directory or a store zip): AppManagement reads it as $AppStorePath/default.
seed_store() {
	local source=$1
	if [[ -z "$source" ]]; then
		echo "warning: ZRINKOS_STORE is not set; the dev App Store has no starter apps" >&2
		return 0
	fi
	if [[ ! -e "$source" ]]; then
		echo "warning: store not found at $source; the dev App Store has no starter apps" >&2
		return 0
	fi
	rm -rf "$DEFAULT_STORE"
	mkdir -p "$DEFAULT_STORE"
	if [[ -d "$source" ]]; then
		cp -R "$source/." "$DEFAULT_STORE/"
	elif [[ "$source" == *.zip ]]; then
		if command -v python3 >/dev/null 2>&1; then
			python3 - "$source" "$DEFAULT_STORE" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1]) as archive:
    archive.extractall(sys.argv[2])
PY
		elif command -v unzip >/dev/null 2>&1; then
			unzip -q "$source" -d "$DEFAULT_STORE"
		else
			rm -rf "$DEFAULT_STORE"
			echo "warning: cannot extract $source (need python3 or unzip); the dev App Store has no starter apps" >&2
			return 0
		fi
	else
		rm -rf "$DEFAULT_STORE"
		echo "warning: store at $source is neither a directory nor a .zip; the dev App Store has no starter apps" >&2
		return 0
	fi
	if [[ ! -d "$DEFAULT_STORE/Apps" ]]; then
		rm -rf "$DEFAULT_STORE"
		echo "warning: $source has no Apps/ directory; the dev App Store has no starter apps" >&2
	fi
}
seed_store "$STORE_SOURCE"

cat >"$ETC/gateway.ini" <<EOF
[common]
runtimepath=$RUN

[gateway]
port=8081
address=127.0.0.1
tlscert=
tlskey=
httpsport=0
LogPath=$LOG
LogSaveName=gateway
LogFileExt=log
EOF

cat >"$ETC/message-bus.conf" <<EOF
[common]
RuntimePath=$RUN

[app]
LogPath=$LOG
LogSaveName=message-bus
LogFileExt=log
DBPath=$LIB
EOF

cat >"$ETC/user-service.conf" <<EOF
[common]
RuntimePath=$RUN

[app]
LogPath=$LOG
LogSaveName=user-service
LogFileExt=log
DBPath=$LIB/db
UserDataPath=$LIB
FirstAdmin=web
EOF

cat >"$ETC/local-storage.conf" <<EOF
[common]
RuntimePath=$RUN

[app]
LogPath=$LOG
LogSaveName=local-storage
LogFileExt=log
DBPath=$LIB/db
ShellPath=$SHELL

[server]
USBAutoMount=
EnableMergerFS=false
EOF

cat >"$ETC/app-management.conf" <<EOF
[common]
RuntimePath=$RUN

[app]
LogPath=$LOG
LogSaveName=app-management
LogFileExt=log
AppStorePath=$LIB/appstore
AppsPath=$LIB/apps
DataPath=$LIB
EOF

cat >"$ETC/casaos.conf" <<EOF
[common]
RuntimePath=$RUN

[app]
PAGE_SIZE = 10
LogPath=$LOG
LogSaveName=log
LogFileExt=log
DBPath=$LIB
ShellPath=$SHELL
UserDataPath=$LIB/conf

[server]
RunMode=release
SambaMainConfig=managed
ImageManaged=false

[file]
ManagementRoots=$DATA
EOF

cat >"$LIB/fake-disks.json" <<'EOF'
{
  "blockdevices": [
    {
      "name": "vda",
      "path": "/dev/vda",
      "type": "disk",
      "tran": "sata",
      "size": 10737418240,
      "ro": false,
      "rm": false,
      "hotplug": false,
      "serial": "FAKEVDA",
      "subsystems": "block:scsi:pci",
      "children": [
        {
          "name": "vda1",
          "path": "/dev/vda1",
          "type": "part",
          "fstype": "ext4",
          "mountpoint": "/",
          "size": 10737418240,
          "uuid": "11111111-1111-1111-1111-111111111111",
          "fssize": "10737418240",
          "fsused": "1073741824",
          "fsavail": "9663676416"
        }
      ]
    },
    {
      "name": "vdb",
      "path": "/dev/vdb",
      "type": "disk",
      "tran": "sata",
      "size": 21474836480,
      "ro": false,
      "rm": false,
      "hotplug": false,
      "serial": "FAKEVDB",
      "subsystems": "block:scsi:pci",
      "children": [
        {
          "name": "vdb1",
          "path": "/dev/vdb1",
          "type": "part",
          "fstype": "ext4",
          "mountpoint": "",
          "size": 21474836480,
          "uuid": "22222222-2222-2222-2222-222222222222",
          "fssize": "21474836480",
          "fsused": "0",
          "fsavail": "21474836480"
        }
      ]
    }
  ]
}
EOF
