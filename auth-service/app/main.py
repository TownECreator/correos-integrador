"""Servicio FastAPI independiente; contraseñas con Argon2id y tokens JWT HS256."""
import os
import re
import secrets
import sqlite3
from datetime import datetime, timedelta, timezone

import jwt
from argon2 import PasswordHasher
from argon2.exceptions import VerificationError
from fastapi import FastAPI, Header, HTTPException, Request
from pydantic import BaseModel

from .db import database

app = FastAPI(title="Autenticación - Correos Internos")
hasher = PasswordHasher()
USER_PATTERN = re.compile(r"^[a-z0-9_.-]{1,32}$")


class Credentials(BaseModel):
    username: str
    password: str


class NewUser(BaseModel):
    username: str
    password: str


def jwt_secret():
    secret = os.getenv("JWT_SECRET", "")
    if len(secret) < 32:
        raise RuntimeError("Configura JWT_SECRET con al menos 32 caracteres aleatorios")
    return secret


def validated_claims(authorization: str | None):
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(status_code=401, detail="Sesión inválida")
    try:
        payload = jwt.decode(
            authorization.removeprefix("Bearer "),
            jwt_secret(),
            algorithms=["HS256"],
            issuer="correos-internos",
            options={"require": ["exp", "iat", "iss", "sub", "role", "jti"]},
        )
        username = payload["sub"]
        if not USER_PATTERN.fullmatch(username) or payload["role"] not in ("admin", "employee"):
            raise ValueError("Usuario inválido")
    except (jwt.PyJWTError, ValueError):
        raise HTTPException(status_code=401, detail="Sesión inválida") from None
    return payload


def active_user(authorization: str | None):
    payload = validated_claims(authorization)
    with database() as db:
        row = db.execute("SELECT role FROM users WHERE username=? AND username NOT IN (SELECT username FROM disabled_users)", (payload["sub"],)).fetchone()
        revoked = db.execute("SELECT 1 FROM revoked_tokens WHERE jti=?", (payload["jti"],)).fetchone()
    if not row or row["role"] != payload["role"] or revoked:
        raise HTTPException(status_code=401, detail="Sesión inválida")
    return payload["sub"]


def require_admin(authorization: str | None):
    username = active_user(authorization)
    with database() as db:
        row = db.execute("SELECT role FROM users WHERE username=? AND username NOT IN (SELECT username FROM disabled_users)", (username,)).fetchone()
    if row is None or row["role"] != "admin":
        raise HTTPException(status_code=403, detail="Solo un administrador puede gestionar usuarios")
    return username


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/auth/login")
def login(creds: Credentials, request: Request):
    username = creds.username.strip().lower()
    if not USER_PATTERN.fullmatch(username):
        raise HTTPException(status_code=401, detail="Credenciales inválidas")
    ip = request.client.host if request.client else "desconocido"
    now = datetime.now(timezone.utc)
    now_seconds = int(now.timestamp())
    denied = False
    blocked = False
    role = None
    with database() as db:
        db.execute("BEGIN IMMEDIATE")
        attempt = db.execute(
            "SELECT failures, blocked_until FROM login_attempts WHERE username=? AND ip=?",
            (username, ip),
        ).fetchone()
        if attempt and attempt["blocked_until"] > now_seconds:
            blocked = True
        else:
            # Tras cumplir el bloqueo anterior, comienza un contador limpio.
            if attempt and attempt["blocked_until"] > 0:
                db.execute("DELETE FROM login_attempts WHERE username=? AND ip=?", (username, ip))
                attempt = None
            row = db.execute("SELECT password_hash, role FROM users WHERE username=? AND username NOT IN (SELECT username FROM disabled_users)", (username,)).fetchone()
            valid = False
            if row:
                try:
                    valid = hasher.verify(row["password_hash"], creds.password)
                except VerificationError:
                    pass
            if valid:
                role = row["role"]
                db.execute("DELETE FROM login_attempts WHERE username=? AND ip=?", (username, ip))
                db.execute("DELETE FROM revoked_tokens WHERE expires_at < ?", (now_seconds,))
            else:
                denied = True
                failures = (attempt["failures"] if attempt else 0) + 1
                until = now_seconds + 300 if failures >= 5 else 0
                db.execute("""INSERT INTO login_attempts (username, ip, failures, blocked_until)
                    VALUES (?, ?, ?, ?)
                    ON CONFLICT(username, ip) DO UPDATE SET
                        failures=excluded.failures, blocked_until=excluded.blocked_until""",
                    (username, ip, failures, until))
    if blocked:
        raise HTTPException(status_code=429, detail="Cuenta bloqueada temporalmente; espera cinco minutos")
    if denied:
        raise HTTPException(status_code=401, detail="Credenciales inválidas")
    token = jwt.encode(
        {"sub": username, "iss": "correos-internos", "iat": now,
         "exp": now + timedelta(minutes=30), "role": role,
         "jti": secrets.token_hex(16)},
        jwt_secret(), algorithm="HS256",
    )
    return {"access_token": token, "token_type": "bearer"}


@app.post("/auth/logout")
def logout(authorization: str | None = Header(default=None)):
    active_user(authorization)
    payload = validated_claims(authorization)
    with database() as db:
        db.execute("INSERT OR IGNORE INTO revoked_tokens (jti, expires_at) VALUES (?, ?)",
                   (payload["jti"], payload["exp"]))
    return {"message": "Sesión revocada"}


@app.get("/auth/validate")
def validate(authorization: str | None = Header(default=None)):
    username = active_user(authorization)
    with database() as db:
        row = db.execute("SELECT role FROM users WHERE username=? AND username NOT IN (SELECT username FROM disabled_users)", (username,)).fetchone()

    if row is None:
        raise HTTPException(status_code=401, detail="Sesión inválida")
    return {"username": username, "role": row["role"]}


@app.get("/users/{username}/exists")
def user_exists(username: str, authorization: str | None = Header(default=None)):
    active_user(authorization)
    username = username.strip().lower()
    if not USER_PATTERN.fullmatch(username):
        return {"exists": False}
    with database() as db:
        result = db.execute("SELECT 1 FROM users WHERE username=? AND username NOT IN (SELECT username FROM disabled_users)", (username,)).fetchone()
    return {"exists": result is not None}


@app.get("/admin/users")
def list_users(authorization: str | None = Header(default=None)):
    require_admin(authorization)
    with database() as db:
        rows = db.execute("SELECT username, role FROM users WHERE username NOT IN (SELECT username FROM disabled_users) ORDER BY username").fetchall()
    return {"users": [{"username": row["username"], "role": row["role"]} for row in rows]}


@app.post("/admin/users", status_code=201)
def register_user(data: NewUser, authorization: str | None = Header(default=None)):
    require_admin(authorization)
    username = data.username.strip().lower()
    if not USER_PATTERN.fullmatch(username):
        raise HTTPException(status_code=400, detail="Usuario inválido: usa entre 1 y 32 letras, números, puntos o guiones")
    if len(data.password) < 12 or len(data.password) > 128:
        raise HTTPException(status_code=400, detail="La contraseña debe tener entre 12 y 128 caracteres")
    hashed = hasher.hash(data.password)
    try:
        with database() as db:
            db.execute("INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'employee')", (username, hashed))
    except sqlite3.IntegrityError:
        raise HTTPException(status_code=409, detail="El usuario ya existe. Elige otro nombre") from None
    return {"message": "Usuario registrado correctamente", "username": username}


@app.delete("/admin/users/{username}")
def delete_user(username: str, authorization: str | None = Header(default=None)):
    actor = require_admin(authorization)
    username = username.strip().lower()

    if not USER_PATTERN.fullmatch(username):
        raise HTTPException(
            status_code=400,
            detail="Usuario inválido"
        )

    if username == actor:
        raise HTTPException(
            status_code=403,
            detail="No puedes eliminar tu propia cuenta"
        )

    with database() as db:
        db.execute("BEGIN IMMEDIATE")

        admin = db.execute(
            "SELECT 1 FROM users WHERE username=? AND role='admin' "
            "AND username NOT IN (SELECT username FROM disabled_users)",
            (actor,)
        ).fetchone()

        if not admin:
            raise HTTPException(
                status_code=403,
                detail="Acceso administrativo denegado"
            )

        target = db.execute(
            "SELECT role FROM users WHERE username=? "
            "AND username NOT IN (SELECT username FROM disabled_users)",
            (username,)
        ).fetchone()

        if target is None:
            raise HTTPException(
                status_code=404,
                detail="Usuario no encontrado"
            )

        if target["role"] == "admin":
            total = db.execute(
                "SELECT COUNT(*) FROM users WHERE role='admin' "
                "AND username NOT IN (SELECT username FROM disabled_users)"
            ).fetchone()[0]

            if total <= 1:
                raise HTTPException(
                    status_code=403,
                    detail="Debe conservarse un administrador activo"
                )

        db.execute(
            "INSERT INTO disabled_users (username) VALUES (?)",
            (username,)
        )

        db.execute(
            "DELETE FROM login_attempts WHERE username=?",
            (username,)
        )

    return {
        "message": "Usuario eliminado correctamente",
        "username": username
    }
