mmkv_reader_adapter_test = executable(
    'mmkv-reader-adapter-test',
    [
        'mmkv_reader_adapter_test.c',
        '../src/utils/mmkv_reader_adapter.c',
    ],
    include_directories: [include_directories('../src')],
    dependencies: [libqmpc_dep],
)
test(
    'cli-mmkv-reader-adapter-plaintext',
    mmkv_reader_adapter_test,
    suite: ['cli', 'unit'],
)
