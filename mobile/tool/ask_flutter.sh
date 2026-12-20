#!/usr/bin/env bash
# Pregunta si se inicia Flutter. Lo llama el script `dev` de backend/package.json,
# o sea `laravel dev`, antes de arrancar los demás procesos.

# Sin teclado no hay a quién preguntarle.
[[ -t 0 ]] || exit 0

mobile="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

read -rp "¿Iniciar también Flutter? [s/N] " answer
[[ "$answer" =~ ^[sSyY] ]] || exit 0

# Va en su propia ventana porque el hot reload (r / R) necesita el teclado.
# Espera al backend para no compilar las dos cosas a la vez.
gnome-terminal --title="Flutter" --working-directory="$mobile" -- bash -c '
  echo "Esperando al backend en localhost:8000..."
  until (exec 3<>/dev/tcp/localhost/8000) 2>/dev/null; do sleep 1; done
  nice -n 19 flutter run -d linux --dart-define-from-file=env.json
  exec bash' || echo "No se pudo abrir la ventana de Flutter; sigo con el backend." >&2
exit 0
