#include "hdd_read_test.h"

#include <stdarg.h>
#include <stdio.h>
#include <string.h>

static const QMPC_DEVICE k_device = (QMPC_DEVICE)(uintptr_t)0xDEADBEEF;

static int g_case_failures = 0;
static const char* g_case = "";

#if defined(__GNUC__)
__attribute__((format(printf, 1, 2)))
#endif
static void failf(const char* fmt, ...) {
  va_list ap;
  fprintf(stderr, "%s: ", g_case);
  va_start(ap, fmt);
  vfprintf(stderr, fmt, ap);
  va_end(ap);
  fputc('\n', stderr);
  g_case_failures++;
}

static void dump_bytes(const char* label, const void* data, size_t len) {
  fprintf(stderr, "  %s (%llu bytes)", label, (unsigned long long)len);
  if (data == nullptr) {
    fprintf(stderr, ": NULL\n");
    return;
  }
  const uint8_t* bytes = data;
  const size_t shown = len > 256u ? 256u : len;
  for (size_t i = 0; i < shown; i++) {
    if (i % 16u == 0) fprintf(stderr, "\n   ");
    fprintf(stderr, " %02x", (unsigned)bytes[i]);
  }
  if (shown < len) fprintf(stderr, "\n   ...");
  fputc('\n', stderr);
}

static void check_handle(QMPC_DEVICE device, size_t step_no) {
  if (device == k_device) return;
  failf("step %llu: handle 0x%llx, expected 0xdeadbeef", (unsigned long long)step_no,
        (unsigned long long)(uintptr_t)device);
}

static void check_code(uint32_t got, uint32_t expected, size_t step_no) {
  if (got == expected) return;
  failf("step %llu: ioctl 0x%08lx, expected 0x%08lx", (unsigned long long)step_no, (unsigned long)got,
        (unsigned long)expected);
}

static void check_input(const ioctl_step* step, const void* in_buf, uint32_t in_len, size_t step_no) {
  if (step->in == nullptr) {
    if (in_buf == nullptr && in_len == 0) return;
    failf("step %llu: input buffer %s, length %lu; expected NULL, length 0", (unsigned long long)step_no,
          in_buf ? "non-NULL" : "NULL", (unsigned long)in_len);
    if (in_buf != nullptr) dump_bytes("got", in_buf, in_len);
    return;
  }
  if (in_buf == nullptr) {
    failf("step %llu: input buffer NULL, expected %llu bytes", (unsigned long long)step_no,
          (unsigned long long)step->in_len);
    dump_bytes("expected", step->in, step->in_len);
    return;
  }
  if ((size_t)in_len != step->in_len) {
    failf("step %llu: input length %lu, expected %llu", (unsigned long long)step_no, (unsigned long)in_len,
          (unsigned long long)step->in_len);
    dump_bytes("got", in_buf, in_len);
    dump_bytes("expected", step->in, step->in_len);
    return;
  }
  const uint8_t* got = in_buf;
  for (size_t i = 0; i < step->in_len; i++) {
    if (got[i] == step->in[i]) continue;
    failf("step %llu: input differs at offset %llu: got 0x%02x, expected 0x%02x", (unsigned long long)step_no,
          (unsigned long long)i, (unsigned)got[i], (unsigned)step->in[i]);
    dump_bytes("got", got, in_len);
    dump_bytes("expected", step->in, step->in_len);
    return;
  }
}

static const ioctl_step* g_steps = nullptr;
static size_t g_nsteps = 0;
static size_t g_step = 0;

/* A request that does not match the step is recorded, then if step->ok is true the scripted
   output is applied and the call returns TRUE so later steps and the string checks still run. */
static qmpc_ioctl_bool_t QMPC_IOCTL_CALL scripted_ioctl(QMPC_DEVICE device, qmpc_ioctl_dword_t code, void* in_buf,
                                                        qmpc_ioctl_dword_t in_len, void* out_buf,
                                                        qmpc_ioctl_dword_t out_len, qmpc_ioctl_dword_t* bytes_returned,
                                                        qmpc_ioctl_overlapped_t overlapped) {
  (void)overlapped;
  if (g_step >= g_nsteps) {
    failf("step %llu: unexpected ioctl 0x%08lx", (unsigned long long)(g_step + 1), (unsigned long)code);
    return false;
  }

  const ioctl_step* step = &g_steps[g_step];
  const size_t step_no = g_step + 1;
  g_step++;

  check_handle(device, step_no);
  check_code(code, step->code, step_no);
  check_input(step, in_buf, in_len, step_no);

  if (!step->ok) {
    if (bytes_returned != nullptr) *bytes_returned = 0;
    return false;
  }

  size_t written = 0;
  if (out_buf != nullptr && out_len > 0) {
    memset(out_buf, 0, out_len);
    written = step->out_len;
    if (written > out_len) written = out_len;
    if (written > 0 && step->out != nullptr) memcpy(out_buf, step->out, written);
  }
  if (bytes_returned != nullptr) *bytes_returned = (qmpc_ioctl_dword_t)written;
  return true;
}

static void check_field(const char* field, cstr* value, const char* expected) {
  const char* got = cstr_str(value);
  if (strcmp(got, expected) == 0) return;
  failf("%s expected \"%s\", got \"%s\"", field, expected, got);
}

int hdd_read_test_run_case(const hdd_case* spec) {
  g_case_failures = 0;
  g_case = spec->name;
  g_steps = spec->steps;
  g_nsteps = spec->nsteps;
  g_step = 0;

  fprintf(stderr, "== %s\n", spec->name);

  qmpc_hwid_hdd_id_t id;
  qmpc_hwid_hdd_id_init(&id);
  id.ioctl_ = scripted_ioctl;

  const bool ok = spec->read(&id, k_device, spec->drive_id);
  if (g_step != spec->nsteps) {
    failf("ioctl script used %llu of %llu steps", (unsigned long long)g_step, (unsigned long long)spec->nsteps);
  }
  if (ok != spec->expect_ok) {
    failf("returned %s, expected %s", ok ? "true" : "false", spec->expect_ok ? "true" : "false");
  }
  check_field("serial", &id.s1_serial, spec->serial);
  check_field("model", &id.s2_model, spec->model);
  check_field("revision", &id.s3_revision, spec->revision);
  qmpc_hwid_hdd_id_deinit(&id);

  fprintf(stderr, "%s: %s\n", spec->name, g_case_failures == 0 ? "ok" : "failed");
  return g_case_failures;
}

int main(void) {
  int failures = 0;
  failures += test_hdd1_read_with_admin();
  failures += test_hdd2_read_ide_via_scsi();
  failures += test_hdd3_read_without_admin();
  failures += test_hdd4_read_smart();
  if (failures == 0) {
    puts("HDD read ioctl tests passed.");
    return 0;
  }
  fprintf(stderr, "HDD read ioctl tests: %d failure(s).\n", failures);
  return 1;
}
