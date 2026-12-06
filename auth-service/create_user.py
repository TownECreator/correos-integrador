"""Alta de usuarios por administrador: python create_user.py nombre_usuario"""
import getpass
import re
import sqlite3
import sys

from argon2 import PasswordHasher
from app.db import database


def main():
    if len(sys.argv) not in (2, 3) or (len(sys.argv) == 3 and sys.argv[2] != "--admin"):
        print("Uso: python create_user.py nombre_usuario [--admin]")
        return 1
    username = sys.argv[1].strip().lower()
    role = "admin" if len(sys.argv) == 3 else "employee"
    if not re.fullmatch(r"[a-z0-9_.-]{1,32}", username):
        print("Usuario inválido: 1 a 32 caracteres (letras minúsculas, números, _, -, .)")
        return 1
    password = getpass.getpass("Contraseña nueva: ")
    if len(password) < 12 or len(password) > 128:
        print("Usa una contraseña de entre 12 y 128 caracteres")
        return 1
    confirm = getpass.getpass("Confirmar contraseña: ")
    if password != confirm:
        print("Las contraseñas no coinciden")
        return 1
    hashed = PasswordHasher().hash(password)
    try:
        with database() as db:
            db.execute("INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)", (username, hashed, role))
    except sqlite3.IntegrityError:
        print("El usuario ya existe")
        return 1
    print("Usuario creado:", username, "(rol:", role + ")")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
