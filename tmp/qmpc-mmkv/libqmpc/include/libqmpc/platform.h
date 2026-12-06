#pragma once

/* Target platform */
#if defined(_WIN32) || defined(_WIN64)
#define QMPC_PLATFORM_WINDOWS 1
#elif defined(__APPLE__) && defined(__MACH__)
#define QMPC_PLATFORM_DARWIN 1
#elif defined(__linux__)
#define QMPC_PLATFORM_LINUX 1
#endif

/* Target architecture */
#if defined(__x86_64__) || defined(__amd64__) || defined(_M_X64) || defined(_M_AMD64)
#define QMPC_ARCH_X64 1
#elif defined(__i386__) || defined(_M_IX86)
#define QMPC_ARCH_X32 1
#elif defined(__aarch64__) || defined(__arm64__) || defined(_M_ARM64)
#define QMPC_ARCH_ARM64 1
#endif
