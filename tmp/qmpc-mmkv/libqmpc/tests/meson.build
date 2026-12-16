# Unit / vector tests for libqmpc.
# Internal helpers need private headers under src/; public API tests use libqmpc_dep.

libqmpc_internal_dep = declare_dependency(
    link_with: qmpc_lib,
    include_directories: [qmpc_inc, qmpc_private_inc],
    dependencies: [stc_dep],
)

crypto_test = executable(
    'crypto-test',
    'crypto_test.c',
    dependencies: libqmpc_dep,
)
test(
    'crypto-aes-vectors',
    crypto_test,
    args: ['aes'],
    suite: ['crypto', 'unit'],
)
test(
    'crypto-hash-vectors',
    crypto_test,
    args: ['hashes'],
    suite: ['crypto', 'unit'],
)

hdd_helper_test = executable(
    'hdd-helper-test',
    'hwid/hdd/hdd_helper_test.c',
    dependencies: libqmpc_internal_dep,
)
test(
    'hdd-identify-string',
    hdd_helper_test,
    args: ['identify'],
    suite: ['hwid', 'unit'],
)

mmkv_test = executable(
    'mmkv-test',
    'mmkv_test.c',
    dependencies: libqmpc_dep,
)
test('mmkv-varint', mmkv_test, args: ['varint'], suite: ['mmkv', 'unit'])
test(
    'mmkv-robustness',
    mmkv_test,
    args: ['robustness'],
    suite: ['mmkv', 'unit'],
)

hdd_read_test = executable(
    'hdd-read-test',
    [
        'hwid/hdd/hdd_read_test.c',
        'hwid/hdd/hdd1_read_with_admin_test.c',
        'hwid/hdd/hdd2_read_ide_via_scsi_test.c',
        'hwid/hdd/hdd3_read_without_admin_test.c',
        'hwid/hdd/hdd4_read_smart_test.c',
    ],
    dependencies: libqmpc_dep,
)
test('hdd-read-test', hdd_read_test, suite: ['hwid', 'unit'])

utils_common_test = executable(
    'utils-common-test',
    'utils/utils_test.c',
    dependencies: libqmpc_dep,
)
test('utils-common', utils_common_test, suite: ['utils', 'unit'])

if host_machine.system() == 'windows'
    utils_wstr_test = executable(
        'utils-wstr-test',
        'utils/wstr_test.c',
        dependencies: libqmpc_dep,
    )
    test(
        'utils-wstr2utf8',
        utils_wstr_test,
        args: ['wstr2utf8'],
        suite: ['utils', 'unit'],
    )
    test(
        'utils-utf82wstr',
        utils_wstr_test,
        args: ['utf82wstr'],
        suite: ['utils', 'unit'],
    )
endif

darwin_udid_test = executable(
    'darwin-udid-test',
    'darwin/udid_test.c',
    dependencies: libqmpc_dep,
)
test(
    'darwin-udid-to-mmkv',
    darwin_udid_test,
    args: ['udid_to_mmkv'],
    suite: ['darwin', 'unit'],
)
