cli_sources = [
    'src/main.c',
    'src/utils/file_writer.c',
    'src/utils/mmkv_reader_adapter.c',
    'src/commands/common.c',
]

if host_machine.system() == 'windows'
    cli_sources += [
        'src/utils/args_u8_win.c',
        'src/utils/terminal_win.c',
        'src/commands/win32/system-id.c',
        'src/commands/win32/dump.c',
    ]
elif host_machine.system() == 'darwin'
    cli_sources += [
        'src/utils/args_u8_other.c',
        'src/utils/terminal_other.c',
        'src/commands/darwin/system-id.c',
        'src/commands/darwin/dump.c',
        'src/commands/darwin/discovery.c',
    ]
elif host_machine.system() == 'linux'
    cli_sources += [
        'src/utils/args_u8_other.c',
        'src/utils/terminal_other.c',
        'src/commands/linux/system-id.c',
        'src/commands/linux/dump.c',
    ]
else
    error('Unsupported platform: ' + host_machine.system())
endif

cli = executable(
    'qmpc-mmkv-cli',
    sources: cli_sources,
    c_args: [
        '-DQMPC_VERSION="@0@"'.format(meson.project_version()),
        '-DQMPC_COMMIT="@0@"'.format(get_option('commit')),
    ],
    include_directories: [include_directories('src')],
    dependencies: [libqmpc_dep],
    gnu_symbol_visibility: 'hidden',
    install: true,
)

if get_option('default_library') == 'static'
    subdir('tests')
endif
