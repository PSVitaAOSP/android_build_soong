package config

import (
	"sort"
	"strconv"
	"strings"

	"android/soong/android"
)

// Cflags that should be filtered out when compiling with clang
var ClangUnknownCflags = sorted([]string{
	"-finline-functions",
	"-finline-limit=64",
	"-fno-canonical-system-headers",
	"-Wno-clobbered",
	"-fno-devirtualize",
	"-fno-tree-sra",
	"-fprefetch-loop-arrays",
	"-funswitch-loops",
	"-Werror=unused-but-set-parameter",
	"-Werror=unused-but-set-variable",
	"-Wmaybe-uninitialized",
	"-Wno-error=clobbered",
	"-Wno-error=maybe-uninitialized",
	"-Wno-error=unused-but-set-parameter",
	"-Wno-error=unused-but-set-variable",
	"-Wno-free-nonheap-object",
	"-Wno-literal-suffix",
	"-Wno-maybe-uninitialized",
	"-Wno-old-style-declaration",
	"-Wno-psabi",
	"-Wno-unused-but-set-parameter",
	"-Wno-unused-but-set-variable",
	"-Wno-unused-local-typedefs",
	"-Wunused-but-set-parameter",
	"-Wunused-but-set-variable",
	"-fdiagnostics-color",

	// arm + arm64 + mips + mips64
	"-fgcse-after-reload",
	"-frerun-cse-after-loop",
	"-frename-registers",
	"-fno-strict-volatile-bitfields",

	// arm + arm64
	"-fno-align-jumps",

	// arm
	"-mthumb-interwork",
	"-fno-builtin-sin",
	"-fno-caller-saves",
	"-fno-early-inlining",
	"-fno-move-loop-invariants",
	"-fno-partial-inlining",
	"-fno-tree-copy-prop",
	"-fno-tree-loop-optimize",

	// mips + mips64
	"-msynci",
	"-mno-synci",
	"-mno-fused-madd",

	// x86 + x86_64
	"-finline-limit=300",
	"-fno-inline-functions-called-once",
	"-mfpmath=sse",
	"-mbionic",
})

var ClangLibToolingUnknownCflags = []string{
	"-flto",
	"-fsanitize*",
}

func init() {
	pctx.StaticVariable("ClangExtraCflags", strings.Join([]string{
		"-D__compiler_offsetof=__builtin_offsetof",

		// Help catch common 32/64-bit errors.
		"-Werror=int-conversion",

		// Disable overly aggressive warning for macros defined with a leading underscore
		// This happens in AndroidConfig.h, which is included nearly everywhere.
		// TODO: can we remove this now?
		"-Wno-reserved-id-macro",

		// Disable overly aggressive warning for format strings.
		// Bug: 20148343
		"-Wno-format-pedantic",

		// Workaround for ccache with clang.
		// See http://petereisentraut.blogspot.com/2011/05/ccache-and-clang.html.
		"-Wno-unused-command-line-argument",

		// Force clang to always output color diagnostics. Ninja will strip the ANSI
		// color codes if it is not running in a terminal.
		"-fcolor-diagnostics",

		// http://b/29823425 Disable -Wexpansion-to-defined for Clang update to r271374
		"-Wno-expansion-to-defined",

		// http://b/36463318 Clang executes with an absolute path, so clang-provided
		// headers are now absolute.
		"-fdebug-prefix-map=$$PWD/=",

		// Empty unless a modern clang is selected, see ClangModernCflags.
		"${ClangModernCflags}",
	}, " "))

	pctx.StaticVariable("ClangExtraCppflags", strings.Join([]string{
		// Disable -Winconsistent-missing-override until we can clean up the existing
		// codebase for it.
		"-Wno-inconsistent-missing-override",

		// Bug: http://b/29823425 Disable -Wnull-dereference until the
		// new instances detected by this warning are fixed.
		"-Wno-null-dereference",

		// Enable clang's thread-safety annotations in libcxx.
		// Turn off -Wthread-safety-negative, to avoid breaking projects that use -Weverything.
		"-D_LIBCPP_ENABLE_THREAD_SAFETY_ANNOTATIONS",
		"-Wno-thread-safety-negative",
	}, " "))

	pctx.StaticVariable("ClangExtraTargetCflags", strings.Join([]string{
		"-nostdlibinc",
	}, " "))

	pctx.StaticVariable("ClangExtraNoOverrideCflags", strings.Join([]string{
		"-Werror=address-of-temporary",
		// Bug: http://b/29823425 Disable -Wnull-dereference until the
		// new cases detected by this warning in Clang r271374 are
		// fixed.
		//"-Werror=null-dereference",
		"-Werror=return-type",

		// Empty unless a modern clang is selected, see
		// ClangModernNoOverrideCflags.
		"${ClangModernNoOverrideCflags}",
	}, " "))

	pctx.VariableFunc("ClangModernCflags", func(config interface{}) (string, error) {
		if !ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return strings.Join(clangModernCflags, " "), nil
	})
	pctx.VariableFunc("ClangModernDeviceLdflags", func(config interface{}) (string, error) {
		if !ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return strings.Join(clangModernDeviceLdflags, " "), nil
	})
	// lld doesn't know --no-fix-cortex-a8 (not fixing is its default)
	pctx.VariableFunc("ArmClangNoFixCortexA8", func(config interface{}) (string, error) {
		if ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return "-Wl,--no-fix-cortex-a8", nil
	})
	pctx.VariableFunc("ClangModernDeviceCflags", func(config interface{}) (string, error) {
		if !ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return strings.Join(clangModernDeviceCflags, " "), nil
	})
	pctx.VariableFunc("ClangModernNoOverrideCflags", func(config interface{}) (string, error) {
		if !ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return strings.Join(clangModernNoOverrideCflags, " "), nil
	})
}

// A "modern" clang is one selected with LLVM_RELEASE_VERSION >= 10, for
// example the build machine's clang 21 packaged by
// device/sony/vita/build-env/package-host-clang.sh:
//
//   LLVM_PREBUILTS_VERSION=clang-21-host LLVM_RELEASE_VERSION=21
//
// The 8.1 tree was written for clang 5.0 (clang-4053586). A modern clang
// (the default: clang-r536225, AOSP's clang 19) builds it with the flags
// below, which are only added when one is selected, so a clang 5 build is
// unchanged.
func ClangIsModern(config android.Config) bool {
	v := config.Getenv("LLVM_RELEASE_VERSION")
	if v == "" {
		v = ClangDefaultShortVersion
	}
	if i := strings.IndexByte(v, '.'); i >= 0 {
		v = v[:i]
	}
	major, err := strconv.Atoi(v)
	return err == nil && major >= 10
}

var (
	// Overridable: a module can still ask for the opposite.
	clangModernCflags = []string{
		// C tentative definitions go to .common again (clang 11 made
		// -fno-common the default); 2017 code defines some globals in
		// headers.
		"-fcommon",

		// DWARF 4, not 5 (the default since clang 14): the GCC 4.9
		// binutils (as, gold, strip, objcopy) and the 8.1 host tools
		// predate DWARF 5. Only changes the version, -g still decides
		// whether there is debug info.
		"-fdebug-default-version=4",

		// No .llvm_addrsig sections (the default since clang 7 with the
		// integrated assembler); gold 2.25 doesn't know SHT_LLVM_ADDRSIG.
		"-fno-addrsig",
	}

	// arm device link flags, before the module's own.
	clangModernDeviceLdflags = []string{
		// The clang's own ld.lld, as AOSP from Android 10, instead of the
		// GCC 4.9 prebuilt's gold 2.25 that clang 5 used: it needs no
		// LLVM plugin for LTO. -Wl,--no-fix-cortex-a8, which lld doesn't
		// know, is left out for a modern clang (ArmClangNoFixCortexA8).
		"-fuse-ld=lld",
		// ThinLTO for all device code (see clangModernDeviceCflags). The
		// cache keeps relinks cheap; two backend threads per link, since
		// ninja already runs links in parallel.
		"-flto=thin",
		"-Wl,--thinlto-cache-dir=out/soong/.thinlto-cache",
		"-Wl,--thinlto-jobs=2",
	}

	// arm device compile flags: ThinLTO. Objects are LLVM bitcode, so
	// static libraries are archived with llvm-ar (the GCC 4.9 ar can't
	// index bitcode; cc/builder.go, cc/makevars.go).
	clangModernDeviceCflags = []string{
		"-flto=thin",
	}

	// Appended after every module's own flags.
	clangModernNoOverrideCflags = []string{
		// No warning is an error with a modern clang: old code, new
		// warnings. -Wno-error alone leaves explicit -Werror=<name> flags
		// and warnings that are errors by default alone, hence the list.
		"-Wno-error",

		// Warnings that are errors by default in newer clang (not errors
		// in clang 5, where they were at most warnings), so -Wno-error
		// alone doesn't downgrade them.
		"-Wno-error=implicit-function-declaration",
		"-Wno-error=implicit-int",
		"-Wno-error=incompatible-function-pointer-types",
		// (an error from clang 22)
		"-Wno-error=incompatible-pointer-types",

		// Diagnostics added since clang 5 to groups that modules turn
		// into errors themselves (-Werror=type-limits, ...), which
		// -Wno-error doesn't reach.
		"-Wno-error=tautological-constant-compare",
		"-Wno-error=tautological-type-limit-compare",
		"-Wno-error=tautological-unsigned-zero-compare",
		"-Wno-error=tautological-unsigned-enum-zero-compare",
		// Subgroups added since clang 5 to the groups the global flags
		// make errors (-Werror=pointer-to-int-cast, int-to-pointer-cast,
		// address, return-type, unused-but-set-*; clang 19's
		// DiagnosticGroups.td), e.g. void * to enum in libsepol's cil.
		"-Wno-error=void-pointer-to-enum-cast",
		"-Wno-error=void-pointer-to-int-cast",
		"-Wno-error=pointer-to-enum-cast",
		"-Wno-error=int-to-void-pointer-cast",
		"-Wno-error=pointer-bool-conversion",
		"-Wno-error=tautological-pointer-compare",
		"-Wno-error=return-type-c-linkage",
		"-Wno-error=unused-but-set-variable",
		"-Wno-error=unused-but-set-parameter",
		// No warning is an error with a modern clang: the -Werror=<name>
		// flags of the global flag lists (modules' own -Werror flags are
		// dropped, cc/cc.go and build/make core/binary.mk).
		"-Wno-error=address",
		"-Wno-error=address-of-temporary",
		"-Wno-error=date-time",
		"-Wno-error=format-security",
		"-Wno-error=int-conversion",
		"-Wno-error=int-to-pointer-cast",
		"-Wno-error=non-virtual-dtor",
		"-Wno-error=pointer-to-int-cast",
		"-Wno-error=return-type",
		"-Wno-error=sequence-point",

		// Module flags naming warnings that clang has since renamed or
		// dropped.
		"-Wno-unknown-warning-option",
	}
)

func ClangFilterUnknownCflags(cflags []string) []string {
	ret := make([]string, 0, len(cflags))
	for _, f := range cflags {
		if !inListSorted(f, ClangUnknownCflags) {
			ret = append(ret, f)
		}
	}

	return ret
}

func inListSorted(s string, list []string) bool {
	for _, l := range list {
		if s == l {
			return true
		} else if s < l {
			return false
		}
	}
	return false
}

func sorted(list []string) []string {
	sort.Strings(list)
	return list
}

// With a modern clang no warning is an error: drop the -Werror and
// -Werror=<name> flags modules set (the global ones are negated in
// ClangModernNoOverrideCflags).
func FilterWerror(config android.Config, flags []string) []string {
	if !ClangIsModern(config) {
		return flags
	}
	out := flags[:0:0]
	for _, f := range flags {
		if f == "-Werror" || strings.HasPrefix(f, "-Werror=") {
			continue
		}
		out = append(out, f)
	}
	return out
}
