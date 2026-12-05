/// JS de las páginas de auth: login, registro, verificar correo, recuperar
/// contraseña y los enlaces para confirmar o deshacer cambios de la cuenta.
library;

import 'package:spa_nails_web/src/auth/forgot_password_page.dart';
import 'package:spa_nails_web/src/auth/login_page.dart';
import 'package:spa_nails_web/src/auth/register_page.dart';
import 'package:spa_nails_web/src/auth/reset_password_page.dart';
import 'package:spa_nails_web/src/auth/token_link_page.dart';
import 'package:spa_nails_web/src/auth/verify_email_page.dart';

void main() {
  initLoginPage();
  initRegisterPage();
  initVerifyEmailPage();
  initForgotPasswordPage();
  initResetPasswordPage();
  initTokenLinkPage();
}
