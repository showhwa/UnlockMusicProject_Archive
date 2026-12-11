#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <libqmpc/proc.h>
#include <libqmpc/utils/common.h>

#define i_type u16set, uint16_t
#include <stc/hset.h>

#define QMPC_PROC_VA(type, m, offset) ((type)(((const uint8_t*)(m)) + (uintptr_t)(offset)))

static inline bool qmpc_rva_in_bounds(uint32_t rva, uint64_t len, uint32_t bound_size) {
  return rva != 0 && rva <= bound_size && len <= (uint64_t)(bound_size - rva);
}

static inline const IMAGE_EXPORT_DIRECTORY* qmpc_proc_to_export_dir(const void* m, size_t module_size,
                                                                    const IMAGE_NT_HEADERS* pe, size_t pe_offset,
                                                                    uint32_t* out_bound_size) {
  uint32_t size_of_image = 0;
  uint32_t rva = 0;
  size_t opt_offset = 0;

  if (pe->FileHeader.Machine == IMAGE_FILE_MACHINE_I386) {
    opt_offset = pe_offset + offsetof(IMAGE_NT_HEADERS32, OptionalHeader);
    const size_t min_opt_size = offsetof(IMAGE_OPTIONAL_HEADER32, DataDirectory) + sizeof(IMAGE_DATA_DIRECTORY);
    if (opt_offset > module_size || module_size - opt_offset < min_opt_size) {
      return nullptr;
    }
    const IMAGE_NT_HEADERS32* pe32 = (const IMAGE_NT_HEADERS32*)pe;
    if (pe32->FileHeader.SizeOfOptionalHeader < min_opt_size ||
        pe32->OptionalHeader.Magic != IMAGE_NT_OPTIONAL_HDR32_MAGIC ||
        pe32->OptionalHeader.NumberOfRvaAndSizes <= IMAGE_DIRECTORY_ENTRY_EXPORT) {
      return nullptr;
    }
    size_of_image = pe32->OptionalHeader.SizeOfImage;
    rva = pe32->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_EXPORT].VirtualAddress;
  } else if (pe->FileHeader.Machine == IMAGE_FILE_MACHINE_AMD64) {
    opt_offset = pe_offset + offsetof(IMAGE_NT_HEADERS64, OptionalHeader);
    const size_t min_opt_size = offsetof(IMAGE_OPTIONAL_HEADER64, DataDirectory) + sizeof(IMAGE_DATA_DIRECTORY);
    if (opt_offset > module_size || module_size - opt_offset < min_opt_size) {
      return nullptr;
    }
    const IMAGE_NT_HEADERS64* pe64 = (const IMAGE_NT_HEADERS64*)pe;
    if (pe64->FileHeader.SizeOfOptionalHeader < min_opt_size ||
        pe64->OptionalHeader.Magic != IMAGE_NT_OPTIONAL_HDR64_MAGIC ||
        pe64->OptionalHeader.NumberOfRvaAndSizes <= IMAGE_DIRECTORY_ENTRY_EXPORT) {
      return nullptr;
    }
    size_of_image = pe64->OptionalHeader.SizeOfImage;
    rva = pe64->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_EXPORT].VirtualAddress;
  } else {
    return nullptr;
  }

  const size_t clamped_module = QMPC_MIN(module_size, (size_t)UINT32_MAX);
  const uint32_t bound_size = (uint32_t)QMPC_MIN((size_t)size_of_image, clamped_module);
  if (bound_size < opt_offset || pe->FileHeader.SizeOfOptionalHeader > bound_size - opt_offset) {
    return nullptr;
  }
  if (!qmpc_rva_in_bounds(rva, sizeof(IMAGE_EXPORT_DIRECTORY), bound_size)) {
    return nullptr;
  }

  *out_bound_size = bound_size;
  return QMPC_PROC_VA(const IMAGE_EXPORT_DIRECTORY*, m, rva);
}

void qmpc_proc_enum_pe_exports(const void* module, size_t module_size, qmpc_proc_enum_callback_t callback,
                               void* user_data) {
  if (module == nullptr || callback == nullptr || module_size < sizeof(IMAGE_DOS_HEADER)) {
    return;
  }

  const uint8_t* m = (const uint8_t*)module;
  const IMAGE_DOS_HEADER* dos_header = (const IMAGE_DOS_HEADER*)m;
  if (dos_header->e_magic != IMAGE_DOS_SIGNATURE || dos_header->e_lfanew <= 0) {
    return;
  }

  const size_t pe_offset = (size_t)dos_header->e_lfanew;
  if (pe_offset >= module_size || module_size - pe_offset < sizeof(uint32_t) + sizeof(IMAGE_FILE_HEADER)) {
    return;
  }
  const IMAGE_NT_HEADERS* nt = (const IMAGE_NT_HEADERS*)(m + pe_offset);
  if (nt->Signature != IMAGE_NT_SIGNATURE) {
    return;
  }

  uint32_t image_size = 0;
  const IMAGE_EXPORT_DIRECTORY* export_dir = qmpc_proc_to_export_dir(m, module_size, nt, pe_offset, &image_size);
  if (!export_dir) {
    return;
  }

  const uint32_t num_funcs = export_dir->NumberOfFunctions;
  const uint32_t num_names = export_dir->NumberOfNames;
  if (num_funcs == 0) {
    return;
  }
  if (!qmpc_rva_in_bounds(export_dir->AddressOfFunctions, (uint64_t)num_funcs * sizeof(uint32_t), image_size)) {
    return;
  }
  if (num_names > 0) {
    if (!qmpc_rva_in_bounds(export_dir->AddressOfNames, (uint64_t)num_names * sizeof(uint32_t), image_size) ||
        !qmpc_rva_in_bounds(export_dir->AddressOfNameOrdinals, (uint64_t)num_names * sizeof(uint16_t), image_size)) {
      return;
    }
  }

  const uint32_t* names = num_names > 0 ? QMPC_PROC_VA(const uint32_t*, m, export_dir->AddressOfNames) : nullptr;
  const uint16_t* ordinals =
      num_names > 0 ? QMPC_PROC_VA(const uint16_t*, m, export_dir->AddressOfNameOrdinals) : nullptr;
  const uint32_t* functions = QMPC_PROC_VA(const uint32_t*, m, export_dir->AddressOfFunctions);
  const uint32_t ord_base = (uint32_t)export_dir->Base;

  u16set s = u16set_init();
  for (uint32_t i = 0; i < num_names; i++) {
    uint16_t ord = ordinals[i];
    if (ord >= num_funcs) continue;

    uint32_t func_rva = functions[ord];
    if (func_rva == 0 || func_rva >= image_size) continue;

    uint32_t name_rva = names[i];
    if (name_rva == 0 || name_rva >= image_size) continue;

    const char* name = QMPC_PROC_VA(const char*, m, name_rva);
    if (memchr(name, '\0', image_size - name_rva) == nullptr) continue;

    const void* addr = QMPC_PROC_VA(const void*, m, func_rva);
    if (callback(addr, name, ord_base + ord, user_data)) {
      u16set_drop(&s);
      return;
    }
    u16set_insert(&s, ord);
  }

  for (uint32_t i = 0; i < num_funcs; i++) {
    if (i <= UINT16_MAX && u16set_contains(&s, (uint16_t)i)) continue;

    uint32_t func_rva = functions[i];
    if (func_rva == 0 || func_rva >= image_size) continue;

    const void* addr = QMPC_PROC_VA(const void*, m, func_rva);
    if (callback(addr, nullptr, ord_base + i, user_data)) {
      u16set_drop(&s);
      return;
    }
  }
  u16set_drop(&s);
}
