#include <libqmpc/darwin/udid.h>
#include <stc/cstr.h>
#include <stdio.h>
#include <string.h>

typedef struct {
  const char* udid;
  uint32_t db;
  bool ok;
  const char* expected_name;
  const char* expected_key;
} udid_mmkv_fixture_t;

static const udid_mmkv_fixture_t kUdidMmkvFixtures[] = {
    {
        .udid = "9fabe8776f202dde1858319ef7020b2046aa3d78",
        .db = QMPC_MAC_UDID_DB_EKEY,
        .ok = true,
        .expected_name = "3jefi",
        .expected_key = "af696680032c40c6",
    },
    {
        .udid = "386b8fc58d4d9483517862625fe12988ac8ebfd3",
        .db = QMPC_MAC_UDID_DB_EKEY,
        .ok = true,
        .expected_name = "720f2j",
        .expected_key = "ff9d19c2fe1b48cd",
    },
    {
        .udid = "11023c9e68c98a6cd089bdd9641547805ab36db8",
        .db = QMPC_MAC_UDID_DB_EKEY,
        .ok = true,
        .expected_name = "55467g3",
        .expected_key = "43f3479a02a1086a",
    },
    {
        .udid = "40f15e62b47da78c3c1034841b35758e10b78309",
        .db = QMPC_MAC_UDID_DB_EKEY,
        .ok = true,
        .expected_name = "84j59i06",
        .expected_key = "973f0587551516a7",
    },
    {.udid = "", .db = QMPC_MAC_UDID_DB_EKEY, .ok = false},
    {.udid = "012345678901234567890123456789012345678", .db = QMPC_MAC_UDID_DB_EKEY, .ok = false},
    {.udid = "01234567890123456789012345678901234567890", .db = QMPC_MAC_UDID_DB_EKEY, .ok = false},
    {.udid = "012345678901234567890123456789012345678g", .db = QMPC_MAC_UDID_DB_EKEY, .ok = false},
    {.udid = "012345678901234567890123456789012345678A", .db = QMPC_MAC_UDID_DB_EKEY, .ok = false},
};

static bool cstr_equals_expected(const cstr* actual, const char* expected) {
  return strcmp(cstr_str(actual), expected) == 0 && (size_t)cstr_size(actual) == strlen(expected);
}

static void count_udid_cb(void* ctx, csview udid) {
  (void)udid;
  size_t* count = (size_t*)ctx;
  (*count)++;
}

static int test_udid_to_mmkv(void) {
  const size_t count = sizeof(kUdidMmkvFixtures) / sizeof(kUdidMmkvFixtures[0]);
  int failures = 0;

  for (size_t i = 0; i < count; ++i) {
    const udid_mmkv_fixture_t* f = &kUdidMmkvFixtures[i];
    bool case_failed = false;

    c_with(cstr name = cstr_init(), cstr_drop(&name)) {
      c_with(cstr key = cstr_init(), cstr_drop(&key)) {
        bool ok = qmpc_udid_to_mmkv(&name, &key, csview_from(f->udid), f->db);
        if (ok != f->ok) {
          fprintf(stderr, "case %zu (%s): expected %s, got %s\n", i, f->udid, f->ok ? "true" : "false",
                  ok ? "true" : "false");
          case_failed = true;
        } else if (f->ok) {
          if (!cstr_equals_expected(&name, f->expected_name)) {
            fprintf(stderr, "case %zu (%s): mmkv.name mismatch: expected \"%s\" (len=%zu), got \"%s\" (len=%zu)\n", i,
                    f->udid, f->expected_name, strlen(f->expected_name), cstr_str(&name), (size_t)cstr_size(&name));
            case_failed = true;
          }
          if (!cstr_equals_expected(&key, f->expected_key)) {
            fprintf(stderr, "case %zu (%s): mmkv.key mismatch: expected \"%s\" (len=%zu), got \"%s\" (len=%zu)\n", i,
                    f->udid, f->expected_key, strlen(f->expected_key), cstr_str(&key), (size_t)cstr_size(&key));
            case_failed = true;
          }
        }
      }
    }

    if (case_failed) {
      failures++;
    }
  }

  // Regression: NULL buf with size == 40 must return false without dereferencing NULL
  c_with(cstr name = cstr_init(), cstr_drop(&name)) {
    c_with(cstr key = cstr_init(), cstr_drop(&key)) {
      csview bad = {.buf = NULL, .size = QMPC_MAC_UDID_LEN};
      if (qmpc_udid_to_mmkv(&name, &key, bad, QMPC_MAC_UDID_DB_EKEY)) {
        fprintf(stderr, "NULL udid.buf with size=40 should fail\n");
        failures++;
      }
    }
  }

  // Regression: qmpc_udid_enum_from_plist bounds and NULL callback
  {
    uint8_t exact[43] = {0x5F, 0x10, 0x28};
    memcpy(exact + 3, "9fabe8776f202dde1858319ef7020b2046aa3d78", QMPC_MAC_UDID_LEN);
    size_t seen = 0;
    if (qmpc_udid_enum_from_plist(exact, sizeof(exact), NULL, &seen) != 0) failures++;
    if (qmpc_udid_enum_from_plist(exact, sizeof(exact) - 1, count_udid_cb, &seen) != 0) failures++;
    if (qmpc_udid_enum_from_plist(exact, sizeof(exact), count_udid_cb, &seen) != 1 || seen != 1) failures++;
  }

  if (failures > 0) {
    fprintf(stderr, "%d/%zu fixtures failed.\n", failures, count);
    return 1;
  }

  puts("qmpc_udid_to_mmkv fixtures passed.");
  return 0;
}

int main(int argc, char* argv[]) {
  if (argc == 2 && strcmp(argv[1], "udid_to_mmkv") == 0) return test_udid_to_mmkv();
  if (argc != 1) {
    fprintf(stderr, "usage: %s [udid_to_mmkv]\n", argv[0]);
    return 1;
  }
  return test_udid_to_mmkv();
}
