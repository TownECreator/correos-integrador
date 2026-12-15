import os
import sqlite3
from contextlib import contextmanager
from pathlib import Path


def database_path():
    return Path(os.getenv("AUTH_DB_PATH", "data/users.sqlite"))


def connect():
    path = database_path()
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    conn = sqlite3.connect(path)
    conn.row_factory = sqlite3.Row
    conn.execute("""CREATE TABLE IF NOT EXISTS users (
        username TEXT PRIMARY KEY,
        password_hash TEXT NOT NULL,
        role TEXT NOT NULL DEFAULT 'employee'
    )""")
    # Migra las bases creadas con la primera versión sin borrar las cuentas.
    columns = {row[1] for row in conn.execute("PRAGMA table_info(users)")}
    if "role" not in columns:
        conn.execute("ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'employee'")
    conn.execute("""CREATE TABLE IF NOT EXISTS disabled_users (
        username TEXT PRIMARY KEY
    )""")
    conn.execute("""CREATE TABLE IF NOT EXISTS login_attempts (
        username TEXT NOT NULL,
        ip TEXT NOT NULL,
        failures INTEGER NOT NULL DEFAULT 0,
        blocked_until INTEGER NOT NULL DEFAULT 0,
        PRIMARY KEY (username, ip)
    )""")
    conn.execute("""CREATE TABLE IF NOT EXISTS revoked_tokens (
        jti TEXT PRIMARY KEY,
        expires_at INTEGER NOT NULL
    )""")
    conn.commit()
    try:
        path.chmod(0o600)
    except OSError:
        pass
    return conn


@contextmanager
def database():
    db = connect()
    try:
        yield db
        db.commit()
    except BaseException:
        db.rollback()
        raise
    finally:
        db.close()
