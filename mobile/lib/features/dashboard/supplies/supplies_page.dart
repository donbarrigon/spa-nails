import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../widgets/dashboard_views.dart';
import 'internal_order_page.dart';
import 'open_container_page.dart';
import 'request_supplies_page.dart';

/// Lo que gasta el spa: los pedidos internos a la tienda y los envases que
/// se empiezan y se terminan.
class SuppliesPage extends StatefulWidget {
  const SuppliesPage({super.key});

  @override
  State<SuppliesPage> createState() => _SuppliesPageState();
}

class _SuppliesPageState extends State<SuppliesPage> {
  late Future<List<InternalOrder>> _orders = _loadOrders();
  late Future<List<SupplyContainer>> _containers = _loadContainers();
  var _busy = false;

  StoreAdminApi get _api => AppDeps.of(context).storeAdminApi;

  Future<List<InternalOrder>> _loadOrders() async =>
      userCan(context, 'internal_orders.viewAny') || userCan(context, 'internal_orders.create')
      ? _api.internalOrders()
      : const <InternalOrder>[];

  Future<List<SupplyContainer>> _loadContainers() async =>
      userCan(context, 'containers.viewAny') ? _api.containers() : const <SupplyContainer>[];

  void _reload() => setState(() {
    _orders = _loadOrders();
    _containers = _loadContainers();
  });

  Future<void> _push(Widget page) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => page));
    if (mounted) _reload();
  }

  Future<void> _run(Future<void> Function() action, String done) async {
    setState(() => _busy = true);
    try {
      await action();
      if (mounted) showMessage(context, done);
    } on ApiException catch (e) {
      if (mounted) showMessage(context, ApiErrors.of(e));
    } finally {
      if (mounted) {
        _busy = false;
        _reload();
      }
    }
  }

  Future<void> _finish(SupplyContainer container) async {
    if (await confirm(
      context,
      title: 'Terminar envase',
      message: '${container.description} sale de las existencias del spa.',
      action: 'Terminar',
    )) {
      await _run(() => _api.finishContainer(container.id), 'Terminamos el envase.');
    }
  }

  Future<void> _undo(SupplyContainer container) async {
    if (await confirm(
      context,
      title: 'Deshacer apertura',
      message: '${container.description} vuelve a contar como sin abrir.',
      action: 'Deshacer',
    )) {
      await _run(() => _api.undoContainer(container.id), 'El envase está sin abrir otra vez.');
    }
  }

  @override
  Widget build(BuildContext context) => DefaultTabController(
    length: 2,
    child: Scaffold(
      appBar: const AppTopBar(
        title: 'Insumos',
        showMenu: true,
        bottom: TabBar(
          tabs: [
            Tab(text: 'Pedidos'),
            Tab(text: 'Envases'),
          ],
        ),
      ),
      body: TabBarView(children: [_future(_orders, _orderList), _future(_containers, _containerList)]),
    ),
  );

  Widget _future<T>(Future<T> future, Widget Function(T) build) => FutureBuilder(
    future: future,
    builder: (context, snapshot) => switch (snapshot) {
      AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
      AsyncSnapshot(:final data?) => build(data),
      _ => const Center(child: CircularProgressIndicator()),
    },
  );

  Widget _orderList(List<InternalOrder> orders) => PageBody(
    spacing: 8,
    children: [
      if (userCan(context, 'internal_orders.create'))
        AppButton(label: 'Pedir insumos', icon: Icons.add, onPressed: () => _push(const RequestSuppliesPage())),
      if (orders.isEmpty) const EmptyView(icon: Icons.assignment_outlined, message: 'Todavía no hay pedidos internos.'),
      for (final order in orders)
        Card(
          margin: EdgeInsets.zero,
          child: ListTile(
            title: Text('Pedido ${order.id} · ${order.requesterName}'),
            subtitle: Text(
              [
                formatDate(order.createdAt),
                '${order.lines.length} ${order.lines.length == 1 ? 'producto' : 'productos'}',
                if (order.cost case final cost? when !order.pending) formatMoney(cost),
              ].join(' · '),
            ),
            trailing: InternalOrderChip(status: order.status),
            onTap: () => _push(InternalOrderPage(order: order)),
          ),
        ),
    ],
  );

  Widget _containerList(List<SupplyContainer> containers) {
    final text = Theme.of(context).textTheme;
    final open = [
      for (final c in containers)
        if (c.finishedAt == null) c,
    ];
    final finished = [
      for (final c in containers)
        if (c.finishedAt != null) c,
    ];
    return PageBody(
      spacing: 8,
      children: [
        if (userCan(context, 'containers.create'))
          AppButton(
            label: 'Empezar un envase',
            icon: Icons.add,
            onPressed: _busy ? null : () => _push(OpenContainerPage(open: open)),
          ),
        if (containers.isEmpty)
          const EmptyView(icon: Icons.sanitizer_outlined, message: 'Todavía no se ha empezado ningún envase.'),
        if (open.isNotEmpty) Text('Abiertos', style: text.titleMedium),
        for (final container in open) _container(container),
        if (finished.isNotEmpty) Text('Terminados', style: text.titleMedium),
        for (final container in finished) _container(container),
      ],
    );
  }

  Widget _container(SupplyContainer container) {
    final open = container.finishedAt == null;
    final canFinish = open && userCan(context, 'containers.update');
    final canUndo = open && (container.openedBy == currentUser(context)?.id || userCan(context, 'containers.delete'));
    return Card(
      margin: EdgeInsets.zero,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          ListTile(
            title: Text(container.description),
            subtitle: Text(
              [
                container.userId == null ? 'Todo el spa' : container.userName,
                'desde el ${formatDate(container.openedAt)}',
                '${open ? 'lleva' : 'duró'} ${container.duration(DateTime.now())}',
                if (container.yieldPercent == null) container.yieldLabel,
              ].join(' · '),
            ),
            trailing: container.lowYield ? const StatusChip(label: 'Rindió poco', tone: StatusTone.error) : null,
          ),
          if (container.yieldPercent case final used?)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
              child: ContainerLevel(percent: open ? container.leftPercent! : used, finished: !open),
            ),
          if (canFinish || canUndo)
            Padding(
              padding: const EdgeInsets.fromLTRB(8, 0, 8, 8),
              child: Wrap(
                spacing: 8,
                children: [
                  if (canUndo) AppButton.text(label: 'Deshacer', onPressed: _busy ? null : () => _undo(container)),
                  if (canFinish)
                    AppButton.outlined(
                      label: 'Terminar',
                      expand: false,
                      onPressed: _busy ? null : () => _finish(container),
                    ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// La barra de un envase: lo que le queda si está abierto, o lo que rindió
/// si se terminó, con el texto debajo.
class ContainerLevel extends StatelessWidget {
  const ContainerLevel({super.key, required this.percent, this.finished = false});

  final int percent;
  final bool finished;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final color = switch ((finished, percent)) {
      (true, < 70) || (false, < 10) => scheme.error,
      (false, < 40) => scheme.tertiary,
      _ => scheme.primary,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 4,
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(4),
          child: LinearProgressIndicator(
            value: percent.clamp(0, 100) / 100,
            minHeight: 8,
            color: color,
            backgroundColor: scheme.surfaceContainerHighest,
            semanticsLabel: finished ? 'Rindió' : 'Le queda',
            semanticsValue: '$percent %',
          ),
        ),
        Text(
          finished ? 'Rindió $percent %' : '$percent % · ${SupplyContainer.level(percent)}',
          style: Theme.of(context).textTheme.bodySmall,
        ),
      ],
    );
  }
}
