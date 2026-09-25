#!/bin/bash
# The linker for arm device code when a modern clang is selected (see
# ClangIsModern in cc/config/clang.go): the GCC 4.9 prebuilt's ld.gold, as
# clang 5 used, minus the options a modern clang's driver adds for Android
# targets that gold 2.25 doesn't know.
#   --no-rosegment   added by clang >= 9 for Android when not linking with lld
here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
case "$(uname -m)" in
aarch64) tag=linux-arm64 ;;
*) tag=linux-x86 ;;
esac
args=()
for a in "$@"; do
	case "$a" in
	--no-rosegment) ;;
	*) args+=("$a") ;;
	esac
done
exec "$here/prebuilts/gcc/$tag/arm/arm-linux-androideabi-4.9/arm-linux-androideabi/bin/ld.gold" "${args[@]}"
