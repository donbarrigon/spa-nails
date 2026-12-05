import 'package:flutter_test/flutter_test.dart';
import 'package:shared/shared.dart';
import 'package:spa_nails_mobile/shell/app_shell.dart';

SessionUser _user({List<String> roles = const [], List<String> permissions = const []}) => SessionUser(
  id: '1',
  nickname: 'ana',
  name: 'Ana',
  avatar: '',
  email: 'ana@correo.com',
  phone: '+573001234567',
  roles: roles,
  permissions: permissions,
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
);

List<AppSection> _dashboard(SessionUser? user) => [
  for (final section in AppSection.values)
    if (section.inDashboard && section.visibleTo(user)) section,
];

void main() {
  test('el dashboard solo aparece con los permisos de cada sección', () {
    expect(_dashboard(null), isEmpty);
    expect(_dashboard(_user()), isEmpty);
    expect(_dashboard(_user(permissions: ['services.viewAny'])), [AppSection.catalog]);
    expect(_dashboard(_user(permissions: ['extras.viewAny', 'users.restore'])), [AppSection.extras, AppSection.trash]);
  });

  test('el admin y el comodín ven todo el dashboard', () {
    final all = [AppSection.catalog, AppSection.extras, AppSection.trash];
    expect(_dashboard(_user(roles: ['admin'])), all);
    expect(_dashboard(_user(permissions: ['*'])), all);
  });
}
