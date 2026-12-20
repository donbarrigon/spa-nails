import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import '../../../components/app_top_bar.dart';

/// Si este equipo escanea con la cámara. En los demás se usa un lector USB o
/// Bluetooth, que escribe el código en el campo como un teclado.
bool get canScan => switch (defaultTargetPlatform) {
  TargetPlatform.android || TargetPlatform.iOS => true,
  _ => false,
};

/// Abre la cámara y responde el primer código de barras que lea; `null` si
/// se cerró sin leer.
Future<String?> scanBarcode(BuildContext context) => Navigator.of(
  context,
  rootNavigator: true,
).push(MaterialPageRoute<String>(fullscreenDialog: true, builder: (_) => const _ScannerPage()));

/// El botón de escanear, para el final de un campo. No sale si el equipo no
/// tiene con qué.
class ScanButton extends StatelessWidget {
  const ScanButton({super.key, required this.onScanned});

  final ValueChanged<String> onScanned;

  @override
  Widget build(BuildContext context) => canScan
      ? IconButton(
          tooltip: 'Escanear código de barras',
          icon: const Icon(Icons.barcode_reader),
          onPressed: () async {
            final code = await scanBarcode(context);
            if (code != null && context.mounted) onScanned(code);
          },
        )
      : const SizedBox.shrink();
}

class _ScannerPage extends StatefulWidget {
  const _ScannerPage();

  @override
  State<_ScannerPage> createState() => _ScannerPageState();
}

class _ScannerPageState extends State<_ScannerPage> {
  // Solo códigos de productos: un QR de la caja no sirve.
  final _controller = MobileScannerController(
    formats: const [
      BarcodeFormat.ean13,
      BarcodeFormat.ean8,
      BarcodeFormat.upcA,
      BarcodeFormat.upcE,
      BarcodeFormat.code128,
      BarcodeFormat.code39,
    ],
  );
  var _done = false;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _detected(BarcodeCapture capture) {
    final code = capture.barcodes.map((b) => b.rawValue ?? '').where((c) => c.isNotEmpty).firstOrNull;
    if (_done || code == null) return;
    // La cámara sigue leyendo mientras se cierra la pantalla.
    _done = true;
    Navigator.of(context).pop(code);
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppTopBar(
      title: 'Escanear',
      actions: [
        IconButton(
          tooltip: 'Linterna',
          icon: const Icon(Icons.flashlight_on_outlined),
          onPressed: _controller.toggleTorch,
        ),
      ],
    ),
    body: MobileScanner(
      controller: _controller,
      onDetect: _detected,
      errorBuilder: (context, error) => Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Text(
            error.errorCode == MobileScannerErrorCode.permissionDenied
                ? 'Permite la cámara en los ajustes del celular para escanear.'
                : 'No se pudo abrir la cámara. Escribe el código a mano.',
            textAlign: TextAlign.center,
          ),
        ),
      ),
      overlayBuilder: (context, _) => const Align(
        alignment: Alignment.bottomCenter,
        child: Padding(
          padding: EdgeInsets.all(32),
          child: Text('Apunta al código de barras', style: TextStyle(color: Colors.white, fontSize: 16)),
        ),
      ),
    ),
  );
}
