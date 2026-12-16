#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include <libqmpc/platform.h>
#include <libqmpc/utils/fs.h>
#include <libqmpc/utils/hex.h>
#include <libqmpc/utils/mmap.h>
#include <libqmpc/utils/str.h>

#define CHECK(expr)                                                    \
  do {                                                                 \
    if (!(expr)) {                                                     \
      fprintf(stderr, "line %d: CHECK failed: %s\n", __LINE__, #expr); \
      return 1;                                                        \
    }                                                                  \
  } while (0)

static int test_hex_utils(void) {
  c_with(cstr out = cstr_from("seed"), cstr_drop(&out)) {
    qmpc_hex_from_data_lower(&out, NULL, 4);
    CHECK(cstr_is_empty(&out));

    qmpc_hex_from_data_lower(&out, "ab", -1);
    CHECK(cstr_is_empty(&out));

    qmpc_hex_from_data_lower(&out, "ab", 0);
    CHECK(cstr_is_empty(&out));

    const uint8_t bytes[] = {0x0a, 0xff};
    qmpc_hex_from_data_lower(&out, bytes, sizeof(bytes));
    CHECK(cstr_equals(&out, "0aff"));
    qmpc_hex_from_data_upper(&out, bytes, sizeof(bytes));
    CHECK(cstr_equals(&out, "0AFF"));
  }

  uint64_t val = 123;
  CHECK(!qmpc_hex_sv_to_u64(&val, csview_from("")));
  CHECK(val == 0);
  val = 123;
  CHECK(!qmpc_hex_sv_to_u64(&val, (csview){NULL, 4}));
  CHECK(val == 0);
  val = 123;
  CHECK(!qmpc_hex_sv_to_u64(&val, csview_from("10000000000000000")));
  CHECK(val == 0);
  CHECK(qmpc_hex_sv_to_u64(&val, csview_from("0000000000000000ff")));
  CHECK(val == 0xff);
  CHECK(qmpc_hex_sv_to_u64(&val, csview_from("ffffffffffffffff")));
  CHECK(val == UINT64_MAX);
  CHECK(!qmpc_hex_str_to_u64(&val, NULL));
  CHECK(val == 0);

  puts("hex utils vectors passed.");
  return 0;
}

static int test_fs_and_mmap_utils(void) {
  CHECK(fopen_u8(NULL, "rb") == NULL);
  CHECK(fopen_u8("x", NULL) == NULL);
  CHECK(fopen_u8("", "rb") == NULL);
#ifdef QMPC_PLATFORM_WINDOWS
  CHECK(CreateFileU8(NULL, GENERIC_READ, FILE_SHARE_READ, NULL, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, NULL) ==
        INVALID_HANDLE_VALUE);
#endif
  CHECK(!qmpc_file_exists((csview){NULL, 0}));
  CHECK(!qmpc_dir_exists((csview){NULL, 4}));

  c_with(cstr p = qmpc_path_join_2((csview){NULL, 0}, "seg"), cstr_drop(&p)) {
    CHECK(cstr_equals(&p, "seg"));
    qmpc_path_join(&p, NULL);
    CHECK(cstr_equals(&p, "seg"));
  }

  qmpc_mmap_drop(NULL);
  qmpc_mmap_t m = {0};
  CHECK(qmpc_mmap_flush(&m));
  qmpc_mmap_drop(&m);
  CHECK(!qmpc_mmap_init(&m, NULL));
  CHECK(!qmpc_mmap_init_sv(&m, (csview){NULL, 0}));
  CHECK(!qmpc_mmap_init_writable(&m, NULL, 16));

  puts("fs and mmap utils vectors passed.");
  return 0;
}

static int test_str_utils(void) {
  const char sliced[] = "my key extra";
  CHECK(qmpc_str_eq_sv(csview_from("my key"), csview_from_n(sliced, 6)));
  CHECK(!qmpc_str_eq_sv(csview_from("my key"), csview_from(sliced)));
  CHECK(!qmpc_str_eq_sv(csview_from("my key"), csview_from("my kez")));

  CHECK(qmpc_str_eq_sv(csview_from(""), (csview){NULL, 0}));
  CHECK(qmpc_str_eq_sv((csview){NULL, 0}, (csview){NULL, 0}));
  CHECK(!qmpc_str_eq_sv((csview){NULL, 4}, (csview){NULL, 4}));
  CHECK(!qmpc_str_eq_sv((csview){"a", -1}, (csview){"a", -1}));

  CHECK(qmpc_str_eq_sv(csview_from_n("a\0b", 3), csview_from_n("a\0b", 3)));
  CHECK(!qmpc_str_eq_sv(csview_from_n("a\0b", 3), csview_from_n("a\0c", 3)));

  puts("str utils vectors passed.");
  return 0;
}

int main(void) {
  if (test_hex_utils() != 0) return 1;
  if (test_fs_and_mmap_utils() != 0) return 1;
  if (test_str_utils() != 0) return 1;
  return 0;
}
