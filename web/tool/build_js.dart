/// Compila cada página de `web/web/<página>.dart` a
/// `backend/resources/js/dart/<página>.js`. Vite toma esos archivos como
/// entradas: los sirve en desarrollo y los versiona en `npm run build`.
///
///   dart run tool/build_js.dart          una vez, para producción (-O2, sin source maps)
///   dart run tool/build_js.dart --watch  desarrollo: recompila al guardar
///
/// Lo lanzan los scripts de backend/package.json, así que normalmente no hace
/// falta correrlo a mano: `laravel dev` usa `dev:dart` y `npm run build` usa
/// `build:dart`.
library;

import 'dart:async';
import 'dart:io';

final _web = Directory.fromUri(Platform.script.resolve('..'));
final _root = _web.parent;
final _entries = Directory('${_web.path}/web');
final _out = Directory('${_root.path}/backend/resources/js/dart');

/// Código que usan las páginas: si cambia, se recompilan todas.
final _shared = [
  Directory('${_web.path}/lib'),
  Directory('${_root.path}/packages/shared/lib'),
  Directory('${_root.path}/packages/client/lib'),
];

Future<void> main(List<String> args) async {
  final watch = args.contains('--watch');
  _out.createSync(recursive: true);
  _removeStale();

  final ok = await _compileAll(dev: watch);
  if (!watch) {
    exit(ok ? 0 : 1);
  }
  _watch();
}

List<File> _pages() =>
    _entries.listSync().whereType<File>().where((f) => f.path.endsWith('.dart')).toList()
      ..sort((a, b) => a.path.compareTo(b.path));

String _name(File page) => page.uri.pathSegments.last.replaceFirst(RegExp(r'\.dart$'), '');

/// Borra el JS de páginas que ya no existen.
void _removeStale() {
  final names = _pages().map(_name).toSet();
  for (final file in _out.listSync().whereType<File>()) {
    final base = file.uri.pathSegments.last.split('.').first;
    if (!names.contains(base)) file.deleteSync();
  }
}

Future<bool> _compileAll({required bool dev}) async {
  final results = await Future.wait([for (final page in _pages()) _compile(page, dev: dev)]);
  return results.every((ok) => ok);
}

Future<bool> _compile(File page, {required bool dev}) async {
  final name = _name(page);
  final out = '${_out.path}/$name.js';
  final watch = Stopwatch()..start();
  final result = await Process.run('dart', [
    'compile',
    'js',
    if (dev) '-O1' else '-O2',
    if (!dev) '--no-source-maps',
    '-o',
    out,
    page.path,
  ], workingDirectory: _web.path);
  File('$out.deps').deleteSyncIfExists();

  if (result.exitCode != 0) {
    stderr.writeln('✗ $name.dart\n${result.stdout}${result.stderr}');
    return false;
  }
  stdout.writeln('✓ js/dart/$name.js (${watch.elapsedMilliseconds} ms)');
  return true;
}

/// Linux no avisa de cambios en subcarpetas con `watch(recursive: true)`,
/// así que se vigila cada carpeta por separado.
void _watch() {
  final dirs = [
    _entries,
    for (final root in _shared.where((d) => d.existsSync())) ...[
      root,
      ...root.listSync(recursive: true).whereType<Directory>(),
    ],
  ];

  final changed = <String>{};
  Timer? debounce;
  for (final dir in dirs) {
    dir.watch().listen((event) {
      if (!event.path.endsWith('.dart')) return;
      changed.add(event.path);
      debounce?.cancel();
      debounce = Timer(const Duration(milliseconds: 300), () async {
        final paths = {...changed};
        changed.clear();
        final onlyPages = paths.every((p) => File(p).parent.path == _entries.path);
        if (onlyPages) {
          _removeStale();
          await Future.wait([
            for (final p in paths)
              if (File(p).existsSync()) _compile(File(p), dev: true),
          ]);
        } else {
          await _compileAll(dev: true);
        }
      });
    });
  }
  stdout.writeln('Vigilando el Dart de la web…');
}

extension on File {
  void deleteSyncIfExists() {
    if (existsSync()) deleteSync();
  }
}
