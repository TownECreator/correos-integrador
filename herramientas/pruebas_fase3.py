"""Pruebas de seguridad del servidor Go, sin librerías externas.

Instrucciones: ejecutar con --help y consultar README.md. Este programa solicita
credenciales únicamente durante su ejecución y NUNCA las escribe al reporte.
"""

import argparse
import getpass
import json
import secrets
import sqlite3
from datetime import datetime, timezone
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.parse import quote
from urllib.request import Request, urlopen


def call(base, method, path, token="", payload=None):
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = Request(base.rstrip("/") + path, data=data, headers=headers, method=method)
    try:
        with urlopen(req, timeout=8) as response:
            raw = response.read()
            return response.status, json.loads(raw) if raw else {}
    except HTTPError as exc:
        # No presentar los cuerpos de error: podrían cambiar y contener datos.
        exc.close()
        return exc.code, {}
    except (URLError, TimeoutError, OSError) as exc:
        raise RuntimeError("No se pudo conectar con el servidor Go. Verifica el puerto 8080.") from exc


def credentials(label, default):
    print("\nCuenta de " + label)
    username = input(f"Usuario [{default}]: ").strip().lower() or default
    password = getpass.getpass("Contraseña (no se mostrará): ")
    if not password:
        raise RuntimeError("Las contraseñas no pueden estar vacías")
    return username, password


def login(base, user, password):
    status, body = call(base, "POST", "/api/login", payload={"username": user, "password": password})
    return status, body.get("token", ""), body.get("role", "")


class Results:
    def __init__(self):
        self.rows = []

    def add(self, code, description, expected, observed, passed):
        state = "CUMPLE" if passed else "NO CUMPLE"
        print(f"{code:7} | {state:9} | {description} | {observed}")
        self.rows.append((code, description, expected, observed, state))

    def save(self):
        folder = Path("evidencias")
        folder.mkdir(parents=True, exist_ok=True)
        stamp = datetime.now(timezone.utc).strftime("%Y%m%d_%H%M%S_%f")
        target = folder / f"resultados_fase3_{stamp}.md"
        # No contiene credenciales, tokens, claves ni el texto de los correos.
        lines = ["# Resultados locales – Seguridad Fase 3", "",
                 "Fecha UTC: " + datetime.now(timezone.utc).isoformat(timespec="seconds"), "",
                 "| Prueba | Descripción | Esperado | Obtenido | Estado |",
                 "| --- | --- | --- | --- | --- |"]
        for code, desc, expected, actual, state in self.rows:
            lines.append(f"| {code} | {desc} | {expected} | {actual} | {state} |")
        lines.extend(["", "**Importante:** estos resultados corresponden a esta ejecución.",
                      "Añadir capturas reales y revisar cada caso antes de incorporarlo al PDF.",
                      "No incluir contraseñas, tokens ni claves de cifrado."])
        with target.open("x", encoding="utf-8") as stream:
            stream.write("\n".join(lines) + "\n")
        return target


def check_hash(db_path, username, password):
    path = Path(db_path)
    if not path.exists():
        return "BD local no disponible", False
    try:
        with sqlite3.connect(path) as db:
            row = db.execute("SELECT password_hash FROM users WHERE username=?", (username,)).fetchone()
    except sqlite3.Error:
        return "No se pudo consultar SQLite", False
    ok = bool(row and row[0].startswith("$argon2id$") and row[0] != password)
    return "hash Argon2id" if ok else "hash no verificado", ok


def check_encryption(path, marker):
    file = Path(path)
    if not file.exists():
        return "Archivo de correos no disponible", False
    try:
        data = file.read_bytes()
        record = json.loads(data)
        ok = (isinstance(record, dict) and record.get("version") == 1
              and bool(record.get("nonce")) and bool(record.get("ciphertext"))
              and marker.encode("utf-8") not in data)
    except (OSError, ValueError):
        ok = False
    return "formato cifrado AES-GCM" if ok else "cifrado no verificado", ok


def run(args):
    print("=== VERIFICACIÓN DE SEGURIDAD – FASE 3 ===")
    print("Utiliza cuentas de PRUEBA ya existentes. Las claves no se guardarán.")
    print("Se enviará y eliminará un correo ficticio entre los dos empleados.")
    print("El correo de prueba será eliminado de ambas bandejas al terminar.")
    print("Para interrumpir antes de ingresar datos, presiona Ctrl+C.")
    admin, admin_pass = credentials("administrador", "admin1")
    employee_a, pass_a = credentials("empleado A, remitente", "usuario1")
    employee_b, pass_b = credentials("empleado B, destinatario", "usuario2")
    employee_c, pass_c = credentials("empleado C, persona ajena", "usuario3")
    names = {admin, employee_a, employee_b, employee_c}
    if len(names) != 4:
        raise RuntimeError("Necesitas cuatro cuentas distintas: un administrador y tres empleados")

    base = args.url.rstrip("/")
    status, _ = call(base, "GET", "/health")
    if status != 200:
        raise RuntimeError("El servidor Go no respondió correctamente en /health")
    admin_status, admin_token, admin_role = login(base, admin, admin_pass)
    if admin_status != 200 or admin_role != "admin":
        raise RuntimeError("No se pudo iniciar sesión como administrador. Revisa esa cuenta")
    tokens = {}
    for user, password in [(employee_a, pass_a), (employee_b, pass_b), (employee_c, pass_c)]:
        status, token, role = login(base, user, password)
        if status != 200 or role != "employee":
            raise RuntimeError("No se pudo iniciar sesión como empleado: " + user)
        tokens[user] = token
    result = Results()
    result.add("PS-01", "Inicio correcto de empleado", "HTTP 200", "HTTP 200", True)

    wrong_status, _ = call(base, "POST", "/api/login", payload={
        "username": employee_a, "password": "incorrecta_" + secrets.token_hex(6)})
    result.add("PS-02", "Rechazo de contraseña incorrecta", "HTTP 401", f"HTTP {wrong_status}", wrong_status == 401)

    no_token_status, _ = call(base, "GET", "/api/inbox")
    result.add("PS-03", "Bandeja sin token", "HTTP 401", f"HTTP {no_token_status}", no_token_status == 401)

    # Se usa un identificador nuevo para no alterar correos anteriores.
    marker = "PRUEBA-SEGURIDAD-" + secrets.token_hex(9)
    message = {"receiver": employee_b, "subject": "Prueba Fase 3", "body": marker}
    sent_status, created = call(base, "POST", "/api/messages", tokens[employee_a], message)
    msg_id = created.get("id", "") if isinstance(created, dict) else ""
    sent_ok = sent_status == 201 and bool(msg_id)
    result.add("PS-06", "Envío permitido entre empleados", "HTTP 201", f"HTTP {sent_status}", sent_ok)

    if sent_ok:
        id_path = "/api/messages/" + quote(msg_id, safe="")
        read_other, _ = call(base, "GET", id_path, tokens[employee_c])
        delete_other, _ = call(base, "DELETE", id_path, tokens[employee_c])
        # Fase 4: se oculta la existencia de correos ajenos con 404 en ambas operaciones.
        result.add("PS-04", "Lectura y borrado ajenos denegados", "HTTP 404 y 404",
                   f"HTTP {read_other} y {delete_other}", read_other == 404 and delete_other == 404)
        read_own, own_data = call(base, "GET", id_path, tokens[employee_b])
        read_ok = read_own == 200 and own_data.get("body") == marker
        result.add("PS-06", "Lectura permitida al destinatario", "HTTP 200", f"HTTP {read_own}", read_ok)
        disk, encrypted = check_encryption(args.mail_data, marker)
        result.add("PS-17", "Cifrado en reposo de mensajes", "AES-256-GCM", disk, encrypted)
        del_b, _ = call(base, "DELETE", id_path, tokens[employee_b])
        del_a, _ = call(base, "DELETE", id_path, tokens[employee_a])
        result.add("PS-06", "Eliminación desde ambos buzones", "HTTP 200 y 200",
                   f"HTTP {del_b} y {del_a}", del_a == 200 and del_b == 200)
    else:
        result.add("PS-04", "Acceso a correo ajeno", "HTTP 404", "NO EJECUTADA", False)
        result.add("PS-17", "Cifrado de mensajes", "AES-256-GCM", "NO EJECUTADA", False)

    users_status, _ = call(base, "GET", "/api/admin/users", tokens[employee_a])
    activity_status, _ = call(base, "GET", "/api/admin/activity", tokens[employee_a])
    result.add("PS-05", "Empleado no puede administrar ni consultar registros",
               "HTTP 403 y 403", f"HTTP {users_status} y {activity_status}",
               users_status == 403 and activity_status == 403)

    spoof_status, _ = call(base, "POST", "/api/messages", tokens[employee_a], {
        "receiver": employee_b, "subject": "Identidad ajena", "body": "Solicitud de prueba",
        "sender": admin,
    })
    result.add("PS-09", "Intento de suplantar remitente", "HTTP 400",
               f"HTTP {spoof_status}", spoof_status == 400)
    external_status, _ = call(base, "POST", "/api/messages", tokens[employee_a], {
        "receiver": "otro@ejemplo.com", "subject": "Externo", "body": "Prueba",
    })
    result.add("PS-10", "Destinatario externo rechazado", "HTTP 400",
               f"HTTP {external_status}", external_status == 400)
    unsafe_status, _ = call(base, "POST", "/api/messages", tokens[employee_a], {
        "receiver": employee_b, "subject": "<script>alert(1)</script>", "body": "Prueba",
    })
    result.add("PS-12", "Asunto malicioso rechazado", "HTTP 400",
               f"HTTP {unsafe_status}", unsafe_status == 400)

    data_status, report = call(base, "GET", "/api/admin/activity", admin_token)
    entries = report.get("events", []) if isinstance(report, dict) else []
    metrics = report.get("metrics", {}) if isinstance(report, dict) else {}
    ok_audit = data_status == 200 and isinstance(entries, list) and len(entries) > 0 and \
        isinstance(metrics, dict) and metrics.get("total", 0) > 0 and \
        any(item.get("origin") and item.get("status_code") for item in entries)
    result.add("PS-16", "Auditoría accesible al administrador", "HTTP 200 y eventos con origen",
               f"HTTP {data_status}; {len(entries)} eventos", ok_audit)

    hash_status, hash_ok = check_hash(args.auth_db, employee_a, pass_a)
    result.add("PS-07", "Hash con sal en SQLite", "Argon2id", hash_status, hash_ok)

    # Comprobación de revocación central. Solo se invalida la sesión de esta prueba.
    logout_status, _ = call(base, "POST", "/api/logout", tokens[employee_c])
    revoked_status, _ = call(base, "GET", "/api/inbox", tokens[employee_c])
    result.add("PS-03", "Sesión invalidada después de logout", "HTTP 200 y 401",
               f"HTTP {logout_status} y {revoked_status}",
               logout_status == 200 and revoked_status == 401)

    target = result.save()
    passed = sum(row[4] == "CUMPLE" for row in result.rows)
    print(f"\nComprobaciones satisfactorias: {passed}/{len(result.rows)}")
    print("Resultados guardados en:", target)
    print("ATENCIÓN: PS-08 (bloqueo de cinco intentos) se prueba aparte para no bloquear cuentas reales.")
    print("Las pruebas de VPN, VLAN, TLS y adjuntos están pendientes de integración.")
    print("No uses el reporte como evidencia única: añade capturas reales al PDF.")


def main():
    parser = argparse.ArgumentParser(description="Pruebas reales de seguridad del sistema de correos")
    parser.add_argument("--url", default="http://127.0.0.1:8080", help="Dirección del servidor Go")
    parser.add_argument("--auth-db", default="auth-service/data/users.sqlite", help="Ruta local de usuarios SQLite")
    parser.add_argument("--mail-data", default="app-go/data/messages.json", help="Ruta local de mensajes cifrados")
    args = parser.parse_args()
    try:
        run(args)
    except (KeyboardInterrupt, EOFError):
        print("\nPrueba cancelada; no se guardaron credenciales.")
    except RuntimeError as exc:
        print("\n[AVISO]", exc)


if __name__ == "__main__":
    main()
