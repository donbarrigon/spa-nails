import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/app_top_bar.dart';
import '../../components/message_banner.dart';
import '../../components/page_body.dart';
import '../../components/status_chip.dart';
import '../../core/bloc/bloc_provider.dart';
import '../../core/bloc/bloc_widgets.dart';
import '../../core/api.dart';
import '../../core/config.dart';
import '../../core/deps.dart';
import '../../core/layout.dart';
import '../../core/router.dart';
import '../auth/session/session_bloc.dart';
import '../catalog/service_detail_page.dart';

/// Inicio. Por ahora muestra los datos de la sesión, o invita a entrar.
class HomePage extends StatelessWidget {
  const HomePage({super.key});

  @override
  Widget build(BuildContext context) {
    final session = BlocProvider.of<SessionBloc>(context);
    final text = Theme.of(context).textTheme;

    return Scaffold(
      appBar: const AppTopBar(title: 'Inicio', showMenu: true),
      body: BlocBuilder<SessionState>(
        bloc: session,
        builder: (context, state) => PageBody(
          children: [
            Text(switch (state) {
              SessionActive(:final user) => 'Hola, ${user.name.split(' ').first}',
              _ => 'Te damos la bienvenida a ${AppConfig.appName}',
            }, style: text.headlineMedium),
            switch (state) {
              SessionActive(:final user, :final remember) => _SessionCard(user: user, remember: remember),
              SessionGuest(offline: true) => MessageBanner(
                'No pudimos conectar con el servidor para revisar tu sesión.',
                action: TextButton(
                  onPressed: () => session.add(const SessionChecked()),
                  child: const Text('Reintentar'),
                ),
              ),
              SessionGuest() => const _GuestCard(),
              SessionChecking() => const LinearProgressIndicator(),
            },
            if (state is! SessionChecking)
              _Promotions(key: ValueKey(state is SessionActive), signedIn: state is SessionActive),
          ],
        ),
      ),
    );
  }
}

class _GuestCard extends StatelessWidget {
  const _GuestCard();

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final compact = context.windowSize == WindowSize.compact;
    final buttons = [
      AppButton(label: 'Iniciar sesión', expand: compact, onPressed: () => Routes.toLogin(context)),
      AppButton.outlined(label: 'Crear cuenta', expand: compact, onPressed: () => Routes.toRegister(context)),
    ];

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Inicia sesión para ver tus datos', style: text.titleMedium),
            const SizedBox(height: 4),
            Text(
              'Con tu cuenta puedes reservar y ver tus citas.',
              style: text.bodyMedium?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant),
            ),
            const SizedBox(height: 20),
            if (compact)
              Column(spacing: 10, children: buttons)
            else
              Wrap(spacing: 12, runSpacing: 10, children: buttons),
          ],
        ),
      ),
    );
  }
}

class _SessionCard extends StatelessWidget {
  const _SessionCard({required this.user, required this.remember});

  final SessionUser user;
  final bool remember;

  static String _date(DateTime date) {
    final d = date.toLocal();
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(d.day)}/${two(d.month)}/${d.year}';
  }

  static String _method(TwoFactorMethod method) => switch (method) {
    TwoFactorMethod.email => 'Por correo',
    TwoFactorMethod.whatsapp => 'Por WhatsApp',
    TwoFactorMethod.totp => 'App de autenticación',
  };

  StatusChip _verified(bool verified) => verified
      ? const StatusChip(label: 'Verificado', tone: StatusTone.success)
      : const StatusChip(label: 'Sin verificar', tone: StatusTone.warning);

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;

    final rows = <(String, Widget)>[
      ('Nombre', Text(user.name)),
      ('Usuario', Text('@${user.nickname}')),
      ('Correo', Text(user.email)),
      ('Estado del correo', _verified(user.emailVerified)),
      if (user.pendingEmail case final email?) ('Correo por confirmar', Text(email)),
      ('Teléfono', Text(user.phone)),
      ('Estado del teléfono', _verified(user.phoneVerified)),
      if (user.pendingPhone case final phone?) ('Teléfono por confirmar', Text(phone)),
      (
        'Verificación en dos pasos',
        switch (user.twoFactor) {
          null => const StatusChip(label: 'Desactivada', tone: StatusTone.neutral),
          final method => StatusChip(label: _method(method), tone: StatusTone.success),
        },
      ),
      (
        'Google',
        user.googleLinked
            ? const StatusChip(label: 'Vinculado', tone: StatusTone.success)
            : const StatusChip(label: 'No vinculado', tone: StatusTone.neutral),
      ),
      ('Roles', Text(user.roles.isEmpty ? 'Sin roles' : user.roles.join(', '))),
      ('Cuenta creada', Text(_date(user.createdAt))),
      ('Recordar sesión', Text(remember ? 'Sí, en este dispositivo' : 'No')),
    ];

    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 18, 20, 20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('TU SESIÓN', style: text.labelSmall?.copyWith(color: scheme.onSurfaceVariant, letterSpacing: 1)),
            const SizedBox(height: 8),
            for (final (i, (label, value)) in rows.indexed) ...[
              if (i > 0) const Divider(),
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 10),
                child: Row(
                  spacing: 16,
                  children: [
                    Expanded(
                      flex: 2,
                      child: Text(label, style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant)),
                    ),
                    Expanded(
                      flex: 3,
                      child: Align(
                        alignment: Alignment.centerRight,
                        child: DefaultTextStyle.merge(
                          style: text.bodyMedium?.copyWith(fontWeight: FontWeight.w500),
                          textAlign: TextAlign.right,
                          child: value,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Las promociones vigentes y, con sesión, el aviso con las que el usuario
/// no ha visto (quedan vistas al mostrarlo).
class _Promotions extends StatefulWidget {
  const _Promotions({super.key, required this.signedIn});

  final bool signedIn;

  @override
  State<_Promotions> createState() => _PromotionsState();
}

class _PromotionsState extends State<_Promotions> {
  late final Future<List<Promotion>> _promotions = AppDeps.of(context).billingApi.promotions();

  @override
  void initState() {
    super.initState();
    if (widget.signedIn) WidgetsBinding.instance.addPostFrameCallback((_) => _announce());
  }

  Future<void> _announce() async {
    final api = AppDeps.of(context).billingApi;
    try {
      final unseen = await api.promotions(unseen: true);
      if (unseen.isEmpty || !mounted) return;
      for (final p in unseen) {
        await api.markPromotionSeen(p.id);
      }
      if (!mounted) return;
      await showDialog<void>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(unseen.length == 1 ? unseen.first.title : 'Promociones nuevas'),
          content: SizedBox(
            width: 420,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                spacing: 12,
                children: [for (final p in unseen) _PromotionCard(p, compact: unseen.length == 1)],
              ),
            ),
          ),
          actions: [TextButton(onPressed: () => Navigator.of(context).pop(), child: const Text('Entendido'))],
        ),
      );
    } on Object catch (_) {
      // El aviso es un extra: sin él la página sigue igual.
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder(
    future: _promotions,
    builder: (context, snapshot) {
      final promotions = snapshot.data ?? const <Promotion>[];
      if (promotions.isEmpty) return const SizedBox.shrink();
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 12,
        children: [
          const SizedBox(height: 8),
          Text('Promociones', style: Theme.of(context).textTheme.titleLarge),
          for (final p in promotions) _PromotionCard(p),
        ],
      );
    },
  );
}

class _PromotionCard extends StatelessWidget {
  const _PromotionCard(this.promotion, {this.compact = false});

  final Promotion promotion;

  /// Sin repetir el título (ya va en el título del aviso).
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final muted = text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);
    final image = backendUrl(promotion.imageUrl);
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: promotion.serviceIds.length == 1
            ? () => Navigator.of(
                context,
              ).push(MaterialPageRoute<void>(builder: (_) => ServiceDetailPage(serviceId: promotion.serviceIds.first)))
            : null,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (image != null)
              AspectRatio(
                aspectRatio: 2,
                child: Image.network(image, fit: BoxFit.cover, errorBuilder: (_, _, _) => const SizedBox.shrink()),
              ),
            Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 4,
                children: [
                  if (!compact) Text(promotion.title, style: text.titleMedium),
                  Text(promotion.kind.describe(promotion.value, formatMoney), style: text.titleSmall),
                  if (promotion.description.isNotEmpty) Text(promotion.description),
                  Text(
                    'Hasta el ${formatLongDay(promotion.endsAt.subtract(const Duration(seconds: 1))).toLowerCase()}',
                    style: muted,
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
