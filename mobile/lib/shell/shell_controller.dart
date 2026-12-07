import 'package:flutter/foundation.dart';

import 'app_shell.dart';

/// La sección que muestra el shell. Un aviso que lleva a otra sección (ej. a
/// la agenda de un día) la cambia desde fuera del menú.
class ShellController extends ValueNotifier<AppSection> {
  ShellController() : super(AppSection.home);

  /// El día que abre la agenda; `null` = hoy.
  DateTime? agendaDay;

  void show(AppSection section, {DateTime? agendaDay}) {
    if (section == AppSection.agenda) this.agendaDay = agendaDay;
    if (value == section) {
      notifyListeners();
    } else {
      value = section;
    }
  }
}
