#!/usr/bin/env python3
"""Проверяет реальные HTTP-сценарии каркаса; принимает путь к заранее собранному server."""

import json
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
HTTP = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def request(base, path, method="GET"):
    """Отправляет method на base + path; возвращает пару (HTTP-статус, тело bytes)."""
    try:
        with HTTP.open(urllib.request.Request(base + path, method=method), timeout=2) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()


def scenario(binary, enabled):
    """Запускает binary с временными данными и enabled inventory; проверяет HTTP и штатную остановку."""
    with tempfile.TemporaryDirectory(prefix="mp01-http-") as directory:
        work = Path(directory)
        manifest = (ROOT / "platform.yaml").read_text()
        if not enabled:
            manifest = manifest.replace("id: inventory\n    enabled: true", "id: inventory\n    enabled: false")
        (work / "platform.yaml").write_text(manifest)
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            port = listener.getsockname()[1]
        config = {
            "address": f"127.0.0.1:{port}", "manifest": "platform.yaml",
            "frontend_root": str(ROOT / "frontend"), "seed_root": str(ROOT / "configs/seeds/legacy"),
            "paths": {name: str(work / "var" / name) for name in ("data", "cache", "tmp", "logs")},
        }
        # JSON является подмножеством YAML и сохраняет пути без ручного экранирования.
        (work / "config.yaml").write_text(json.dumps(config))
        with (work / "server.log").open("w+") as log:
            process = subprocess.Popen([str(binary), "-config", str(work / "config.yaml")], cwd=ROOT, stdout=log, stderr=log)
            base = f"http://127.0.0.1:{port}"
            try:
                for _ in range(100):
                    if process.poll() is not None:
                        log.seek(0)
                        raise AssertionError(log.read())
                    try:
                        if request(base, "/healthz")[0] == 200:
                            break
                    except OSError:
                        time.sleep(0.05)
                else:
                    log.seek(0)
                    raise AssertionError("Сервер не открыл порт: " + log.read())
                paths = {
                    "/": 200, "/healthz": 200, "/app/main.js": 200,
                    "/shared/style.css": 200, "/shared/platform.js": 200, "/fallback.js": 200,
                    "/modules/core/entities/scheme_editor/index.html": 200,
                    "/api/tree": 200, "/api/scheme/current": 200,
                    "/api/inventory/status": 200 if enabled else 404,
                    "/api/discovery/hosts": 200 if enabled else 404,
                    "/modules/extensions/inventory/index.html": 200 if enabled else 404,
                    "/modules/extensions/inventory/status.js": 200 if enabled else 404,
                    "/modules/extensions/inventory/discovery/index.html": 200 if enabled else 404,
                    "/platform.yaml": 404, "/go.mod": 404, "/configs/seeds/legacy/discovery/hosts.json": 404,
                    "/var/data/modules/inventory/hosts.json": 404, "/var/data/security/": 404,
                    "/shared/": 404, "/.git/config": 404,
                }
                for path, expected in paths.items():
                    status, _ = request(base, path)
                    assert status == expected, f"inventory={enabled}, {path}: {status} != {expected}"
                assert b'Navigation' in request(base, "/")[1]
                assert request(base, "/healthz", "POST")[0] == 405
                assert request(base, "/api/inventory/status", "POST")[0] == (405 if enabled else 404)
                modules = json.loads(request(base, "/api/core/modules")[1])
                assert any(module["id"] == "inventory" for module in modules) == enabled
                if enabled:
                    assert json.loads(request(base, "/api/inventory/status")[1])["status"] == "ok"
                    for host in json.loads(request(base, "/api/discovery/hosts")[1]):
                        assert not {"password", "key", "login"}.intersection(host)
                scheme = request(base, "/api/scheme/current")[1]
                mutation = urllib.request.Request(base + "/api/scheme/current", data=scheme,
                                                  headers={"Content-Type": "application/json"}, method="POST")
                with HTTP.open(mutation, timeout=2) as response:
                    assert response.status == 204
                assert json.loads(request(base, "/api/scheme/current")[1]) == json.loads(scheme)
                module_dir = work / "var/data/modules/inventory"
                assert module_dir.exists() == enabled
                print(f"inventory={'включён' if enabled else 'отключён'}: HTTP-сценарий пройден ({len(paths)} путей, методы, схема, метаданные)")
            finally:
                process.terminate()
                try:
                    process.wait(timeout=12)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()
            assert process.returncode == 0, f"Нештатная остановка: {process.returncode}"


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("Использование: python3 tests/http_smoke.py /tmp/mp01-server")
    for state in (True, False):
        scenario(Path(sys.argv[1]).resolve(), state)
