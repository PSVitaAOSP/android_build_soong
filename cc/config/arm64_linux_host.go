// Copyright 2026 The Android Open Source Project
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"strings"

	"android/soong/android"
)

// Native aarch64 Linux host. There is no prebuilt glibc sysroot for this
// host, so host code is built against the build machine's own glibc and
// GNU toolchain (binutils for as/ld/ar/objcopy, gcc's crt files and libgcc)
// found under /usr, with the linux-arm64 clang from prebuilts/clang/host.
//
// The flags below make that environment look like the x86 host's glibc 2.15
// sysroot (prebuilts/gcc/linux-x86/host/x86_64-linux-glibc2.15-4.8), which the
// 8.1 host code was written against:
//   - the compat include dir provides the headers that sysroot carries and a
//     newer glibc doesn't: xlocale.h (gone since glibc 2.26, libc++ needs it)
//     and the libc++-aware stdatomic.h that maps to <atomic> in C++
//   - glibc >= 2.24 deprecates readdir_r & co., which -Werror host code uses
//   - char is unsigned on aarch64; host tools assume x86's signed char
//     (e.g. `char c; while ((c = getopt(...)) != -1)` would never end)

const linuxArm64CompatInclude = "prebuilts/gcc/linux-arm64/host/aarch64-linux-gnu-compat/include"

var (
	linuxArm64Cflags = []string{
		"-D_FILE_OFFSET_BITS=64",
		"-D_LARGEFILE_SOURCE=1",
		"-fsigned-char",
		"-Wno-deprecated-declarations",
		"-isystem " + linuxArm64CompatInclude,
	}

	linuxArm64ClangCflags = append(ClangFilterUnknownCflags(linuxCflags),
		ClangFilterUnknownCflags(linuxArm64Cflags)...)

	// gold, like the x86 host's x86_64-linux-glibc2.15-4.8 ld: bfd ld (the
	// system default) also resolves the DT_NEEDED libraries of the shared
	// libraries it links against, and without -rpath-link to soong's
	// per-module output dirs fails on e.g. libsparse-host.so's libz-host.so
	linuxArm64Ldflags = []string{
		"-fuse-ld=gold",
	}

	linuxArm64ClangLdflags = append(ClangFilterUnknownCflags(linuxLdflags), linuxArm64Ldflags...)
)

const (
	linuxArm64GccVersion = "7"
)

func init() {
	pctx.StaticVariable("LinuxArm64GccVersion", linuxArm64GccVersion)
	pctx.StaticVariable("LinuxArm64GccRoot", "/usr")
	pctx.StaticVariable("LinuxArm64GccTriple", "aarch64-linux-gnu")

	pctx.StaticVariable("LinuxArm64Cflags",
		strings.Join(append(append([]string{}, linuxCflags...), linuxArm64Cflags...), " "))
	pctx.StaticVariable("LinuxArm64Ldflags",
		strings.Join(append(append([]string{}, linuxLdflags...), linuxArm64Ldflags...), " "))
	pctx.StaticVariable("LinuxArm64ClangCflags",
		strings.Join(append(linuxArm64ClangCflags, "${LinuxArm64ClangModernCflags}"), " "))

	// A modern clang (see ClangIsModern) doesn't carry the
	// `asm(".cpu generic+crc")` that external/zlib's crc32_aarch64() puts
	// in front of its crc32x/w/h/b statements over to those statements
	// ("instruction requires: crc"; clang 5 did). Enable the CRC extension for the
	// whole host build instead: host code only runs on the build machine,
	// and the compiler never emits CRC instructions unless asked to (zlib
	// still checks HWCAP_CRC32 before using them).
	pctx.VariableFunc("LinuxArm64ClangModernCflags", func(config interface{}) (string, error) {
		if !ClangIsModern(config.(android.Config)) {
			return "", nil
		}
		return "-march=armv8-a+crc", nil
	})
	pctx.StaticVariable("LinuxArm64ClangLdflags", strings.Join(linuxArm64ClangLdflags, " "))
}

type toolchainLinuxArm64 struct {
	toolchain64Bit
}

func (t *toolchainLinuxArm64) Name() string {
	return "arm64"
}

func (t *toolchainLinuxArm64) GccRoot() string {
	return "${config.LinuxArm64GccRoot}"
}

func (t *toolchainLinuxArm64) GccTriple() string {
	return "${config.LinuxArm64GccTriple}"
}

func (t *toolchainLinuxArm64) GccVersion() string {
	return linuxArm64GccVersion
}

// Binutils are the system's, in /usr/bin (not /usr/<triple>/bin).
func (t *toolchainLinuxArm64) ToolPath() string {
	return "/usr/bin"
}

func (t *toolchainLinuxArm64) Cflags() string {
	return "${config.LinuxArm64Cflags}"
}

func (t *toolchainLinuxArm64) Cppflags() string {
	return ""
}

func (t *toolchainLinuxArm64) Ldflags() string {
	return "${config.LinuxArm64Ldflags}"
}

func (t *toolchainLinuxArm64) IncludeFlags() string {
	return ""
}

func (t *toolchainLinuxArm64) ClangTriple() string {
	return "aarch64-linux-gnu"
}

func (t *toolchainLinuxArm64) ClangCflags() string {
	return "${config.LinuxArm64ClangCflags}"
}

func (t *toolchainLinuxArm64) ClangCppflags() string {
	return ""
}

func (t *toolchainLinuxArm64) ClangLdflags() string {
	return "${config.LinuxArm64ClangLdflags}"
}

func (t *toolchainLinuxArm64) AvailableLibraries() []string {
	return linuxAvailableLibraries
}

func (t *toolchainLinuxArm64) Bionic() bool {
	return false
}

var toolchainLinuxArm64Singleton Toolchain = &toolchainLinuxArm64{}

func linuxArm64ToolchainFactory(arch android.Arch) Toolchain {
	return toolchainLinuxArm64Singleton
}

func init() {
	registerToolchainFactory(android.Linux, android.Arm64, linuxArm64ToolchainFactory)
}
