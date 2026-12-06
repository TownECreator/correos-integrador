"""Pruebas locales de FastAPI: ejecuta python -m unittest discover -s tests -v."""
import os
import secrets
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import jwt
from fastapi.testclient import TestClient

from app.db import database
from app.main import app, hasher


class SecurityTests(unittest.TestCase):
    def setUp(self):
        self.folder = tempfile.TemporaryDirectory()
        self.environment = patch.dict(os.environ, {
            "AUTH_DB_PATH": str(Path(self.folder.name) / "users.sqlite"),
            "JWT_SECRET": secrets.token_hex(32),
        })
        self.environment.start()
        with database() as conn:
            conn.execute(
                "INSERT INTO users (username,password_hash,role) VALUES (?,?,?)",
                ("admin1", hasher.hash("ClaveAdminDePrueba2026"), "admin"),
            )
            conn.execute(
                "INSERT INTO users (username,password_hash,role) VALUES (?,?,?)",
                ("usuario1", hasher.hash("ClaveEmpleadoDePrueba2026"), "employee"),
            )
        self.api = TestClient(app)

    def tearDown(self):
        self.api.close()
        self.environment.stop()
        self.folder.cleanup()

    def get_token(self, user, password):
        response = self.api.post("/auth/login", json={"username": user, "password": password})
        self.assertEqual(response.status_code, 200, response.text)
        return response.json()["access_token"]

    def test_login_jwt_and_logout(self):
        token = self.get_token("usuario1", "ClaveEmpleadoDePrueba2026")
        claims = jwt.decode(token, os.environ["JWT_SECRET"], algorithms=["HS256"], issuer="correos-internos")
        self.assertEqual(claims["role"], "employee")
        self.assertTrue(claims["jti"])
        self.assertLessEqual(claims["exp"] - claims["iat"], 1800)
        headers = {"Authorization": "Bearer " + token}
        self.assertEqual(self.api.get("/auth/validate", headers=headers).status_code, 200)
        self.assertEqual(self.api.post("/auth/logout", headers=headers).status_code, 200)
        self.assertEqual(self.api.get("/auth/validate", headers=headers).status_code, 401)

    def test_reject_bad_login_and_admin_only_registration(self):
        invalid = self.api.post("/auth/login", json={"username": "usuario1", "password": "incorrecta"})
        self.assertEqual(invalid.status_code, 401)
        employee = self.get_token("usuario1", "ClaveEmpleadoDePrueba2026")
        employee_headers = {"Authorization": "Bearer " + employee}
        body = {"username": "nuevo", "password": "ClaveNuevaDePrueba2026"}
        self.assertEqual(self.api.post("/admin/users", json=body, headers=employee_headers).status_code, 403)
        self.assertEqual(self.api.get("/admin/users", headers=employee_headers).status_code, 403)
        admin = self.get_token("admin1", "ClaveAdminDePrueba2026")
        admin_headers = {"Authorization": "Bearer " + admin}
        self.assertEqual(self.api.post("/admin/users", json=body, headers=admin_headers).status_code, 201)
        self.assertEqual(self.api.post("/admin/users", json=body, headers=admin_headers).status_code, 409)
        self.assertEqual(self.api.post("/auth/login", json=body).status_code, 200)
        with database() as conn:
            row = conn.execute("SELECT password_hash FROM users WHERE username='nuevo'").fetchone()
        self.assertTrue(row["password_hash"].startswith("$argon2id$"))
        self.assertNotIn(body["password"], row["password_hash"])

    def test_five_failed_attempts_lock_login(self):
        for _ in range(5):
            response = self.api.post("/auth/login", json={"username": "usuario1", "password": "incorrecta"})
            self.assertEqual(response.status_code, 401)
        response = self.api.post("/auth/login", json={"username": "usuario1", "password": "ClaveEmpleadoDePrueba2026"})
        self.assertEqual(response.status_code, 429)


if __name__ == "__main__":
    unittest.main()
