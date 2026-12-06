#include <libqmpc/utils/wstr.h>
#include "utils/args_u8.h"

#include <windows.h>

vec_cstr qmpc_argv_u8([[maybe_unused]] int argc, [[maybe_unused]] char** argv) {
  int arg_count = 0;
  LPWSTR* szArglist = CommandLineToArgvW(GetCommandLineW(), &arg_count);
  if (NULL == szArglist || arg_count <= 0) {
    if (szArglist) LocalFree(szArglist);
    return vec_cstr_init();
  }

  vec_cstr argv_u8 = vec_cstr_init();
  if (!vec_cstr_reserve(&argv_u8, arg_count)) {
    LocalFree(szArglist);
    return argv_u8;
  }
  for (int i = 0; i < arg_count; i++) {
    cstr arg = qmpc_wstr2utf8(szArglist[i], -1);
    if (!vec_cstr_push(&argv_u8, arg)) {
      cstr_drop(&arg);
      vec_cstr_drop(&argv_u8);
      argv_u8 = vec_cstr_init();
      break;
    }
  }
  LocalFree(szArglist);
  return argv_u8;
}
