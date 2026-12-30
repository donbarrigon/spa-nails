import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';

/// Configuración de la agenda: plazo para confirmar, cada cuánto hay un
/// horario, anticipación y hasta cuándo reserva el cliente; el plazo para
/// cancelar o reprogramar, la tolerancia de llegada y el recargo sugerido;
/// y los números del spa para llamar y WhatsApp.
class BookingSettingsPage extends StatefulWidget {
  const BookingSettingsPage({super.key});

  @override
  State<BookingSettingsPage> createState() => _BookingSettingsPageState();
}

class _BookingSettingsPageState extends State<BookingSettingsPage> {
  late Future<BookingSettings> _settings = _load();
  final _confirmation = TextEditingController();
  final _notice = TextEditingController();
  final _days = TextEditingController();
  final _phone = TextEditingController();
  final _whatsApp = TextEditingController();
  final _changeHours = TextEditingController();
  final _tolerance = TextEditingController();
  final _surcharge = TextEditingController();
  final _reminder = TextEditingController();
  var _surchargeKind = SurchargeKind.percent;
  var _taxEnabled = false;
  var _slot = 15;
  var _saving = false;
  Map<String, String> _fields = const {};
  String? _error;

  Future<BookingSettings> _load() async {
    final settings = await AppDeps.of(context).agendaAdminApi.settings();
    _confirmation.text = '${settings.confirmationMinutes}';
    _notice.text = '${settings.minNoticeMinutes}';
    _days.text = '${settings.daysAhead}';
    _phone.text = settings.contactPhone;
    _whatsApp.text = settings.contactWhatsApp;
    _changeHours.text = '${settings.changeHours}';
    _tolerance.text = '${settings.toleranceMinutes}';
    _surcharge.text = '${settings.surchargeValue}';
    _reminder.text = '${settings.reminderMinutes}';
    _surchargeKind = settings.surchargeKind;
    _taxEnabled = settings.taxEnabled;
    _slot = settings.slotMinutes;
    return settings;
  }

  @override
  void dispose() {
    for (final c in [
      _confirmation,
      _notice,
      _days,
      _phone,
      _whatsApp,
      _changeHours,
      _tolerance,
      _surcharge,
      _reminder,
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
      _fields = const {};
    });
    try {
      await AppDeps.of(context).agendaAdminApi.updateSettings(
        BookingSettings(
          confirmationMinutes: int.tryParse(_confirmation.text) ?? 0,
          slotMinutes: _slot,
          minNoticeMinutes: int.tryParse(_notice.text) ?? -1,
          daysAhead: int.tryParse(_days.text) ?? 0,
          contactPhone: _phone.text.trim(),
          contactWhatsApp: _whatsApp.text.trim(),
          changeHours: int.tryParse(_changeHours.text) ?? -1,
          toleranceMinutes: int.tryParse(_tolerance.text) ?? -1,
          surchargeKind: _surchargeKind,
          surchargeValue: int.tryParse(_surcharge.text) ?? -1,
          reminderMinutes: int.tryParse(_reminder.text) ?? -1,
          taxEnabled: _taxEnabled,
        ),
      );
      if (mounted) showMessage(context, 'Guardamos la configuración.');
    } on ApiException catch (e) {
      _fields = e.fields;
      _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
    } on Object catch (e) {
      _error = errorMessage(e);
    }
    if (mounted) setState(() => _saving = false);
  }

  @override
  Widget build(BuildContext context) {
    final canUpdate = userCan(context, 'settings.update');
    Widget number(String label, TextEditingController controller, String field, String helper) => AppTextField(
      label: label,
      controller: controller,
      helper: helper,
      enabled: canUpdate,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      error: _fields[field],
    );

    return Scaffold(
      appBar: const AppTopBar(title: 'Configuración', showMenu: true),
      body: FutureBuilder(
        future: _settings,
        builder: (context, snapshot) => switch (snapshot) {
          AsyncSnapshot(hasError: true, :final error) => FailureView(
            message: errorMessage(error!),
            onRetry: () => setState(() {
              _settings = _load();
            }),
          ),
          AsyncSnapshot(hasData: true) => PageBody(
            children: [
              Text('Agenda', style: Theme.of(context).textTheme.titleLarge),
              number(
                'Plazo para confirmar (minutos)',
                _confirmation,
                'confirmation_minutes',
                'Si la manicurista no confirma en este tiempo, le avisamos al encargado y la cita sale marcada.',
              ),
              DropdownButtonFormField<int>(
                initialValue: _slot,
                decoration: InputDecoration(labelText: 'Un horario cada', errorText: _fields['slot_minutes']),
                items: [
                  for (final m in BookingSettings.slotChoices) DropdownMenuItem(value: m, child: Text('$m minutos')),
                ],
                onChanged: canUpdate ? (m) => setState(() => _slot = m ?? _slot) : null,
              ),
              number(
                'Anticipación mínima (minutos)',
                _notice,
                'min_notice_minutes',
                'El cliente no puede reservar con menos tiempo que este.',
              ),
              number('Días para reservar', _days, 'days_ahead', 'Hasta cuántos días adelante reserva el cliente.'),
              number(
                'Recordatorio (minutos antes)',
                _reminder,
                'reminder_minutes',
                'Le recordamos al cliente su cita confirmada por la app y por correo o WhatsApp, si los eligió. '
                    '0 = sin recordatorio.',
              ),
              const SizedBox(height: 8),
              Text('Cancelar y reprogramar', style: Theme.of(context).textTheme.titleLarge),
              number(
                'Plazo para cambiar (horas antes)',
                _changeHours,
                'change_hours',
                'Con al menos estas horas el cliente cancela o reprograma solo; con menos, envía una solicitud.',
              ),
              number(
                'Tolerancia de llegada (minutos)',
                _tolerance,
                'tolerance_minutes',
                'Si pasa este tiempo y nadie marcó "en atención", le avisamos al encargado.',
              ),
              DropdownButtonFormField<SurchargeKind>(
                initialValue: _surchargeKind,
                decoration: InputDecoration(labelText: 'Recargo sugerido', errorText: _fields['surcharge_kind']),
                items: [for (final k in SurchargeKind.values) DropdownMenuItem(value: k, child: Text(k.label))],
                onChanged: canUpdate ? (k) => setState(() => _surchargeKind = k ?? _surchargeKind) : null,
              ),
              number(
                _surchargeKind == SurchargeKind.percent ? 'Porcentaje de lo cancelado' : 'Monto (pesos)',
                _surcharge,
                'surcharge_value',
                'Se sugiere al aprobar una cancelación tarde; quien la aprueba decide si lo cobra. 0 = sin recargo.',
              ),
              const SizedBox(height: 8),
              Text('Cuentas', style: Theme.of(context).textTheme.titleLarge),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Cobrar IVA'),
                subtitle: const Text(
                  'Con la tarifa de cada producto y servicio, incluida en el precio. Lo que ya está en una '
                  'cuenta conserva la suya.',
                ),
                value: _taxEnabled,
                onChanged: canUpdate ? (on) => setState(() => _taxEnabled = on) : null,
              ),
              const SizedBox(height: 8),
              Text('Contacto', style: Theme.of(context).textTheme.titleLarge),
              AppTextField(
                label: 'Teléfono del spa',
                controller: _phone,
                helper: 'El botón de llamar en los mensajes del cliente. Vacío = sin botón.',
                enabled: canUpdate,
                keyboardType: TextInputType.phone,
                error: _fields['contact_phone'],
              ),
              AppTextField(
                label: 'WhatsApp del spa',
                controller: _whatsApp,
                helper: 'Con código de país si no es de aquí. Vacío = sin botón de WhatsApp.',
                enabled: canUpdate,
                keyboardType: TextInputType.phone,
                error: _fields['contact_whatsapp'],
              ),
              if (_error case final error?) MessageBanner(error),
              if (canUpdate) AppButton(label: 'Guardar', loading: _saving, onPressed: _save),
            ],
          ),
          _ => const Center(child: CircularProgressIndicator()),
        },
      ),
    );
  }
}
